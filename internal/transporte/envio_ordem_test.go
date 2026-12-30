package transporte

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Com itens na fila e ping pendente, o ping sai antes dos itens (mesmo com o cliente deixando a fila cheia).
func TestEnvioPingAntesDaFila(t *testing.T) {
	envios := make(chan *filaEnvio, 1)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		// filaEnvio sem iniciar rodar(): a fila e o ping ficam pendentes juntos e só então o escritor começa.
		envios <- &filaEnvio{ws: ws, sinal: make(chan struct{}, 1), fechadoCh: make(chan struct{}), fila: make([]itemEnvio, 0, 16)}
	}))
	defer ts.Close()

	cli, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(ts.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer cli.Close()
	env := <-envios
	defer env.Fechar()

	for i := 0; i < 5; i++ {
		if !env.EnviarBinario([]byte("item")) {
			t.Fatalf("enfileirar item %d falhou", i)
		}
	}
	if !env.EnviarPing() {
		t.Fatal("EnviarPing falhou")
	}

	ordem := make(chan string, 16)
	cli.SetPingHandler(func(string) error {
		ordem <- "ping"
		return cli.WriteControl(websocket.PongMessage, nil, time.Now().Add(time.Second))
	})
	go func() {
		for {
			_, b, err := cli.ReadMessage()
			if err != nil {
				close(ordem)
				return
			}
			ordem <- "msg:" + string(b)
		}
	}()

	go env.rodar()

	vistos := make([]string, 0, 6)
	limite := time.After(3 * time.Second)
	for len(vistos) < 6 {
		select {
		case s, ok := <-ordem:
			if !ok {
				t.Fatalf("conexão fechou antes: %v", vistos)
			}
			vistos = append(vistos, s)
		case <-limite:
			t.Fatalf("timeout esperando frames: %v", vistos)
		}
	}
	if vistos[0] != "ping" {
		t.Fatalf("o ping deveria sair antes dos itens da fila: %v", vistos)
	}
	for i := 1; i < 6; i++ {
		if vistos[i] != "msg:item" {
			t.Fatalf("ordem inesperada dos itens: %v", vistos)
		}
	}
}

// Depois de FecharCom, um cliente travado com a fila cheia não segura o encerramento além do prazo total (~2 s).
func TestEnvioFecharComTempoLimitado(t *testing.T) {
	lis := novoPipeListener()
	envios := make(chan *filaEnvio, 1)
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		envios <- novoEnvio(ws)
	}))
	ts.Listener = lis
	ts.Start()
	defer ts.Close()

	dialer := websocket.Dialer{NetDialContext: lis.DialContext, HandshakeTimeout: 3 * time.Second}
	cli, _, err := dialer.Dial("ws://127.0.0.1:1/ws", nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer cli.Close() // nunca lê: o net.Pipe trava qualquer escrita do servidor
	env := <-envios
	defer env.Fechar()

	if !env.EnviarBinario([]byte("bloqueia")) {
		t.Fatal("enfileirar falhou")
	}
	inicio := time.Now()
	env.FecharCom(websocket.CloseGoingAway, "servidor reiniciando")
	select {
	case <-env.FechadoCh():
		if d := time.Since(inicio); d > 3500*time.Millisecond {
			t.Fatalf("fechou depois do prazo: %v", d)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("FecharCom não fechou o cliente travado no prazo total")
	}
}
