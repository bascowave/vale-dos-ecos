// Envio assíncrono limitado por conexão WebSocket (G2): uma goroutine escritora dedicada
// por socket com fila FIFO limitada por mensagens e bytes. Se o cliente travar e estourar
// o limite, o socket é fechado imediatamente (close-on-overflow) — nunca descarta deltas
// silenciosamente nem bloqueia o tick do mundo ou o ping de outros clientes.
package transporte

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

const (
	envioMaxMsgs      = 64
	envioMaxBytes     = 131072 // 128 KiB
	envioPrazoEscrita = 5 * time.Second
	envioPrazoFechar  = 2 * time.Second // tempo total para esvaziar a fila depois de FecharCom
	envioPrazoClose   = 2 * time.Second // prazo do frame Close
)

type itemEnvio struct {
	tipo int
	dado []byte
}

// filaEnvio encapsula a escrita serializada e não-bloqueante de um único *websocket.Conn.
// Ordem de trava: folha (nunca adquire nenhuma outra trava enquanto segura f.mu).
type filaEnvio struct {
	ws *websocket.Conn

	mu         sync.Mutex
	fila       []itemEnvio
	head       int
	bytes      int
	pingPend   bool
	querFechar bool
	fecharCode int
	fecharMsg  string
	fecharAte  time.Time // limite total para esvaziar a fila depois de FecharCom

	sinal      chan struct{}
	fechadoCh  chan struct{}
	fechado    atomic.Bool
	fecharOnce sync.Once
}

func novoEnvio(ws *websocket.Conn) *filaEnvio {
	f := &filaEnvio{
		ws:        ws,
		fila:      make([]itemEnvio, 0, 16),
		sinal:     make(chan struct{}, 1),
		fechadoCh: make(chan struct{}),
	}
	go f.rodar()
	return f
}

func (f *filaEnvio) notificar() {
	select {
	case f.sinal <- struct{}{}:
	default:
	}
}

// Fechado informa se a conexão já foi encerrada (por erro de escrita, overflow ou Fechar).
func (f *filaEnvio) Fechado() bool {
	return f.fechado.Load()
}

// FechadoCh é fechado quando o escritor termina/encerra o socket.
func (f *filaEnvio) FechadoCh() <-chan struct{} {
	return f.fechadoCh
}

// EnviarTexto enfileira um frame WebSocket de texto.
func (f *filaEnvio) EnviarTexto(s string) bool {
	return f.enfileirar(websocket.TextMessage, []byte(s))
}

// EnviarTextoBytes enfileira um slice imutável como frame WebSocket de texto.
func (f *filaEnvio) EnviarTextoBytes(b []byte) bool {
	return f.enfileirar(websocket.TextMessage, b)
}

// EnviarBinario enfileira um slice imutável como frame WebSocket binário (VEP-v2).
func (f *filaEnvio) EnviarBinario(b []byte) bool {
	return f.enfileirar(websocket.BinaryMessage, b)
}

// EnviarPing agenda um Ping WebSocket na goroutine escritora (nunca bloqueia quem chama).
func (f *filaEnvio) EnviarPing() bool {
	if f.fechado.Load() {
		return false
	}
	f.mu.Lock()
	if f.fechado.Load() || f.querFechar {
		f.mu.Unlock()
		return false
	}
	f.pingPend = true
	f.mu.Unlock()
	f.notificar()
	return true
}

// FecharCom solicita o envio de um frame Close antes de encerrar o socket.
func (f *filaEnvio) FecharCom(codigo int, motivo string) {
	if f.fechado.Load() {
		return
	}
	f.mu.Lock()
	if f.fechado.Load() || f.querFechar {
		f.mu.Unlock()
		return
	}
	f.querFechar = true
	f.fecharCode = codigo
	f.fecharMsg = motivo
	f.fecharAte = time.Now().Add(envioPrazoFechar)
	f.mu.Unlock()
	f.notificar()
	// Se a fila não esvaziar (cliente travado ou escrita já em curso), fecha o socket à força no prazo total.
	time.AfterFunc(envioPrazoFechar, f.Fechar)
}

func (f *filaEnvio) enviarClose(code int, msg string) {
	if f.ws != nil {
		_ = f.ws.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(code, msg),
			time.Now().Add(envioPrazoClose),
		)
	}
}

// Fechar encerra o escritor e o socket imediatamente, zerando a fila para o GC.
func (f *filaEnvio) Fechar() {
	f.fecharOnce.Do(func() {
		f.fechado.Store(true)
		f.mu.Lock()
		clear(f.fila)
		f.fila = nil
		f.head = 0
		f.bytes = 0
		f.pingPend = false
		f.mu.Unlock()
		close(f.fechadoCh)
		if f.ws != nil {
			_ = f.ws.Close()
		}
	})
}

func (f *filaEnvio) enfileirar(tipo int, dado []byte) bool {
	if f.fechado.Load() {
		return false
	}
	if len(dado) > protocolo.MaxFrame {
		f.Fechar()
		return false
	}
	f.mu.Lock()
	if f.fechado.Load() || f.querFechar {
		f.mu.Unlock()
		return false
	}
	pendentes := len(f.fila) - f.head
	// Close-on-overflow: estourar 64 mensagens ou 128 KiB em fila fecha apenas este cliente lento.
	// Uma única mensagem válida em fila vazia (ex.: boasVindas legado vale-v1) é sempre aceita.
	if pendentes >= envioMaxMsgs || (pendentes > 0 && f.bytes+len(dado) > envioMaxBytes) {
		f.mu.Unlock()
		f.Fechar()
		return false
	}
	f.fila = append(f.fila, itemEnvio{tipo: tipo, dado: dado})
	f.bytes += len(dado)
	f.mu.Unlock()
	f.notificar()
	return true
}

func (f *filaEnvio) rodar() {
	defer f.Fechar()
	for {
		if f.fechado.Load() {
			return
		}
		f.mu.Lock()
		if f.fechado.Load() {
			f.mu.Unlock()
			return
		}
		// Ordem: ping, fila, fechar. Depois de FecharCom, a fila só escoa até fecharAte; vencido o prazo, fecha.
		if f.querFechar && !time.Now().Before(f.fecharAte) {
			code, msg := f.fecharCode, f.fecharMsg
			f.mu.Unlock()
			f.enviarClose(code, msg)
			return
		}
		if f.pingPend {
			f.pingPend = false
			prazo := time.Now().Add(envioPrazoEscrita)
			if f.querFechar && f.fecharAte.Before(prazo) {
				prazo = f.fecharAte
			}
			f.mu.Unlock()
			if f.ws != nil {
				if err := f.ws.WriteControl(websocket.PingMessage, nil, prazo); err != nil {
					return
				}
			}
			continue
		}
		if f.head < len(f.fila) {
			item := f.fila[f.head]
			// Zera o slot no array de apoio para não reter referências a fatias já enviadas.
			f.fila[f.head] = itemEnvio{}
			f.head++
			f.bytes -= len(item.dado)
			if f.head == len(f.fila) {
				if cap(f.fila) > envioMaxMsgs*2 {
					f.fila = make([]itemEnvio, 0, 16)
				} else {
					f.fila = f.fila[:0]
				}
				f.head = 0
				f.bytes = 0
			} else if f.head >= 32 && f.head*2 >= len(f.fila) {
				rem := copy(f.fila, f.fila[f.head:])
				clear(f.fila[rem:])
				f.fila = f.fila[:rem]
				f.head = 0
			}
			prazo := time.Now().Add(envioPrazoEscrita)
			if f.querFechar && f.fecharAte.Before(prazo) {
				prazo = f.fecharAte
			}
			f.mu.Unlock()
			if f.ws != nil {
				if err := f.ws.SetWriteDeadline(prazo); err != nil {
					return
				}
				if err := f.ws.WriteMessage(item.tipo, item.dado); err != nil {
					return
				}
			}
			continue
		}
		// FecharCom só fecha depois de esvaziar a fila (ou vencer o prazo): o aviso enfileirado antes chega antes do Close.
		if f.querFechar {
			code, msg := f.fecharCode, f.fecharMsg
			f.mu.Unlock()
			f.enviarClose(code, msg)
			return
		}
		f.mu.Unlock()

		select {
		case <-f.sinal:
		case <-f.fechadoCh:
			return
		}
	}
}
