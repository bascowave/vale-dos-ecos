// Teste de carga: N navegadores simulados por WebSocket, cada um com sua rotina.
// Uso: go run ./cmd/bots -- 50 30     (50 jogadores por 30 segundos)
// O servidor precisa aceitar muitos cadastros: inicie-o com LIMITE_CONTAS=10000 e, de preferência, BANCO=:memory:
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	n := flag.Int("n", 50, "jogadores")
	seg := flag.Int("seg", 30, "segundos de medição")
	flag.Parse()
	args := flag.Args()
	if len(args) >= 2 {
		fmt.Sscan(args[0], n)
		fmt.Sscan(args[1], seg)
	}
	base := os.Getenv("VALE_URL")
	if base == "" {
		base = "http://localhost:3737"
	}
	u, err := url.Parse(base)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	wsBase := "ws" + strings.TrimPrefix(u.String(), "http") + "/ws"
	alvos := []string{"pinheiro", "cobre", "cardume_lambari", "erva_sol"}
	loteBytes := make([]byte, 4)
	rand.Read(loteBytes)
	lote := strings.ToUpper(hex.EncodeToString(loteBytes)[:5])

	var mu sync.Mutex
	var bytesTot, quadros, ganhos int64
	var intervalos []float64
	ultimo := make([]time.Time, *n)
	var ultimoMu sync.Mutex

	criar := func(i int) (*websocket.Conn, error) {
		senha := make([]byte, 16)
		rand.Read(senha)
		body, _ := json.Marshal(map[string]string{"nome": fmt.Sprintf("Bot%s%d", lote, i), "senha": hex.EncodeToString(senha)})
		resp, err := http.Post(base+"/api/registrar", "application/json", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var j struct {
			Token string `json:"token"`
			Erro  string `json:"erro"`
		}
		if err := json.Unmarshal(raw, &j); err != nil {
			return nil, err
		}
		if j.Token == "" {
			return nil, fmt.Errorf("%s", j.Erro)
		}
		ws, _, err := websocket.DefaultDialer.Dial(wsBase, nil)
		if err != nil {
			return nil, err
		}
		entrar, _ := json.Marshal(map[string]any{"t": "entrar", "token": j.Token})
		plano, _ := json.Marshal(map[string]any{
			"t": "plano",
			"plano": map[string]any{
				"passos": []map[string]any{
					{"acao": "coletar", "alvo": alvos[i%len(alvos)], "quantidade": 20},
					{"acao": "vender"},
				},
				"repetir": 0,
			},
		})
		ws.WriteMessage(websocket.TextMessage, entrar)
		ws.WriteMessage(websocket.TextMessage, plano)
		go func(idx int, c *websocket.Conn) {
			defer c.Close()
			for {
				_, d, err := c.ReadMessage()
				if err != nil {
					return
				}
				mu.Lock()
				bytesTot += int64(len(d))
				var m struct {
					T string `json:"t"`
					F []struct {
						K string `json:"k"`
					} `json:"f"`
				}
				if json.Unmarshal(d, &m) == nil && m.T == "q" {
					quadros++
					now := time.Now()
					ultimoMu.Lock()
					if !ultimo[idx].IsZero() {
						intervalos = append(intervalos, float64(now.Sub(ultimo[idx]).Microseconds())/1000)
					}
					ultimo[idx] = now
					ultimoMu.Unlock()
					for _, f := range m.F {
						if f.K == "item" {
							ganhos++
						}
					}
				}
				mu.Unlock()
			}
		}(i, ws)
		return ws, nil
	}

	conns := make([]*websocket.Conn, 0, *n)
	for i := 0; i < *n; i += 10 {
		var wg sync.WaitGroup
		res := make([]*websocket.Conn, 10)
		var errs []error
		var emu sync.Mutex
		for k := 0; k < 10 && i+k < *n; k++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				c, err := criar(idx)
				if err != nil {
					emu.Lock()
					errs = append(errs, err)
					emu.Unlock()
					return
				}
				res[idx] = c
			}(i + k)
		}
		wg.Wait()
		if len(errs) > 0 {
			fmt.Fprintln(os.Stderr, errs[0])
			os.Exit(1)
		}
		for _, c := range res {
			if c != nil {
				conns = append(conns, c)
			}
		}
	}
	fmt.Printf("%d jogadores conectados. Medindo por %ds…\n", len(conns), *seg)
	mu.Lock()
	bytesTot, quadros, ganhos = 0, 0, 0
	mu.Unlock()
	ultimoMu.Lock()
	for i := range ultimo {
		ultimo[i] = time.Time{}
	}
	ultimoMu.Unlock()

	time.Sleep(time.Duration(*seg) * time.Second)

	mu.Lock()
	b, q, g := bytesTot, quadros, ganhos
	iv := append([]float64(nil), intervalos...)
	mu.Unlock()
	sort.Float64s(iv)
	mediana, p99 := 0.0, 0.0
	if len(iv) > 0 {
		mediana = iv[len(iv)>>1]
		p99 = iv[int(float64(len(iv))*0.99)]
	}
	nn := float64(len(conns))
	fmt.Printf("Por jogador: %.1f KB/s, %.1f quadros/s. Intervalo entre quadros do 1º: mediana %.0f ms, p99 %.0f ms.\n",
		float64(b)/nn/float64(*seg)/1024, float64(q)/nn/float64(*seg), mediana, p99)
	_ = g
	for _, c := range conns {
		c.WriteMessage(websocket.TextMessage, []byte(`{"t":"parar"}`))
		c.Close()
	}
	time.Sleep(300 * time.Millisecond)
}
