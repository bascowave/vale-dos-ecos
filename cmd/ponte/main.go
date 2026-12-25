// Ponte stdio → HTTP para aplicativos que só falam MCP por stdio (ex.: Claude Desktop).
// Uso: VALE_CHAVE=eco_... go run ./cmd/ponte   (VALE_URL opcional)
//
// Cada mensagem JSON-RPC lida do stdin é enviada por POST a {VALE_URL}/mcp
// com Authorization: Bearer <chave>; a resposta volta no stdout. Notificações
// (sem resposta) não produzem saída, como no SDK.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	url := os.Getenv("VALE_URL")
	if url == "" {
		url = "http://localhost:3737/mcp"
	}
	chave := os.Getenv("VALE_CHAVE")
	if chave == "" {
		fmt.Fprintln(os.Stderr, "Defina VALE_CHAVE com a chave gerada no painel \"Eco\" do jogo.")
		os.Exit(1)
	}

	cli := &http.Client{}
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	for {
		linha, err := in.ReadBytes('\n')
		if len(bytes.TrimSpace(linha)) > 0 {
			req, rerr := http.NewRequest("POST", url, bytes.NewReader(bytes.TrimSpace(linha)))
			if rerr != nil {
				fmt.Fprintln(os.Stderr, rerr)
				os.Exit(1)
			}
			req.Header.Set("content-type", "application/json")
			req.Header.Set("accept", "application/json, text/event-stream")
			req.Header.Set("authorization", "Bearer "+chave)
			resp, derr := cli.Do(req)
			if derr != nil {
				fmt.Fprintf(os.Stderr, "Não consegui falar com %s. O servidor do jogo está no ar e a chave é válida? %v\n", url, derr)
				os.Exit(1)
			}
			raw, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusUnauthorized {
				fmt.Fprintf(os.Stderr, "Chave recusada por %s (401).\n", url)
				os.Exit(1)
			}
			// Resposta SSE: extrai as linhas "data: ..."; JSON puro passa direto.
			ct := resp.Header.Get("content-type")
			if strings.Contains(ct, "text/event-stream") {
				var msgs [][]byte
				for _, ln := range strings.Split(string(raw), "\n") {
					if strings.HasPrefix(ln, "data:") {
						msgs = append(msgs, []byte(strings.TrimSpace(strings.TrimPrefix(ln, "data:"))))
					}
				}
				for _, m := range msgs {
					out.Write(m)
					out.WriteByte('\n')
				}
			} else if len(bytes.TrimSpace(raw)) > 0 {
				out.Write(bytes.TrimSpace(raw))
				out.WriteByte('\n')
			}
			out.Flush()
		}
		if err != nil {
			return // EOF
		}
	}
}
