package transporte

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/gorilla/websocket"
)

// O jogo para no desligamento; um pedido HTTP preso não pode deixar as abas
// abertas vendo o mundo congelado enquanto o servidor espera por ele.
func TestDesligamentoFechaAbasAntesDeEsperarPedidos(t *testing.T) {
	banco, err := jogo.Abrir(filepath.Join(t.TempDir(), "desliga.db"))
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Sorte: jogo.CriarSorteio(3)})
	povo := jogo.NewMoradores(mundo, banco, 0)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	porta := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	srv := NewServidor(mundo, banco, povo, Config{Host: "127.0.0.1", Porta: porta, LimiteContas: 5})

	ctx, cancel := context.WithCancel(context.Background())
	fim := make(chan error, 1)
	go func() { fim <- srv.Rodar(ctx) }()
	defer func() { cancel(); <-fim }()

	var aba *websocket.Conn
	for i := 0; i < 100 && aba == nil; i++ {
		aba, _, err = websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d/ws", porta), http.Header{})
		if err != nil {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if aba == nil {
		t.Fatalf("abrir WebSocket: %v", err)
	}
	defer aba.Close()

	// Pedido preso: anuncia um corpo que nunca chega.
	preso, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", porta))
	if err != nil {
		t.Fatal(err)
	}
	defer preso.Close()
	fmt.Fprintf(preso, "POST /api/entrar HTTP/1.1\r\nHost: 127.0.0.1\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\n{")
	time.Sleep(200 * time.Millisecond)

	inicio := time.Now()
	cancel()
	_ = aba.SetReadDeadline(inicio.Add(3 * time.Second))
	for err == nil {
		_, _, err = aba.ReadMessage()
	}
	var fechou *websocket.CloseError
	if !errors.As(err, &fechou) || fechou.Code != websocket.CloseGoingAway {
		t.Fatalf("a aba não foi fechada com 1001 logo no desligamento (após %v): %v", time.Since(inicio), err)
	}
}
