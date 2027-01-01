// Ponte stdio → HTTP para aplicativos que só falam MCP por stdio (ex.: Claude Desktop).
// Uso: VALE_CHAVE=eco_... go run ./cmd/ponte   (VALE_URL opcional; fora de localhost exige https://, salvo com VALE_PERMITIR_HTTP=1 em rede isolada de teste)
//
// Cada mensagem JSON-RPC lida do stdin é enviada por POST a {VALE_URL}/mcp
// com Authorization: Bearer <chave>; a resposta volta no stdout. Notificações
// (sem resposta) não produzem saída, como no SDK.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	ponteTimeoutHTTP = 75 * time.Second
	ponteMaxResposta = 4 << 20 // 4 MiB por resposta JSON-RPC/SSE
)

func ehLoopbackPonte(host string) bool {
	switch strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), ".")) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

// validarURLPonte impede envio acidental da chave Bearer em http:// fora de loopback,
// salvo quando VALE_PERMITIR_HTTP=1 for definido explicitamente para testes em rede local.
func validarURLPonte(raw string, permitirHTTP bool) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("VALE_URL inválida: %q", raw)
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return u.String(), nil
	case "http":
		if ehLoopbackPonte(u.Hostname()) || permitirHTTP {
			return u.String(), nil
		}
		return "", errors.New("recusando enviar VALE_CHAVE por http:// fora de localhost; use https:// (ou VALE_PERMITIR_HTTP=1 apenas em rede isolada de teste)")
	default:
		return "", fmt.Errorf("esquema não suportado em VALE_URL: %q (use https:// ou http://localhost)", u.Scheme)
	}
}

func lerCorpoLimitado(r io.Reader, limite int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, limite+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limite {
		return nil, fmt.Errorf("resposta excede o limite de %d bytes", limite)
	}
	return raw, nil
}

func main() {
	rawURL := os.Getenv("VALE_URL")
	if rawURL == "" {
		rawURL = "http://localhost:3737/mcp"
	}
	alvo, err := validarURLPonte(rawURL, os.Getenv("VALE_PERMITIR_HTTP") == "1")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	chave := os.Getenv("VALE_CHAVE")
	if chave == "" {
		fmt.Fprintln(os.Stderr, "Defina VALE_CHAVE com a chave gerada no painel \"Eco\" do jogo.")
		os.Exit(1)
	}

	cli := &http.Client{Timeout: ponteTimeoutHTTP}
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	for {
		linha, err := in.ReadBytes('\n')
		if len(bytes.TrimSpace(linha)) > 0 {
			req, rerr := http.NewRequest("POST", alvo, bytes.NewReader(bytes.TrimSpace(linha)))
			if rerr != nil {
				fmt.Fprintln(os.Stderr, rerr)
				os.Exit(1)
			}
			req.Header.Set("content-type", "application/json")
			req.Header.Set("accept", "application/json, text/event-stream")
			req.Header.Set("authorization", "Bearer "+chave)
			resp, derr := cli.Do(req)
			if derr != nil {
				fmt.Fprintf(os.Stderr, "Não consegui falar com %s. O servidor do jogo está no ar e a chave é válida? %v\n", alvo, derr)
				os.Exit(1)
			}
			raw, lerr := lerCorpoLimitado(resp.Body, ponteMaxResposta)
			resp.Body.Close()
			if lerr != nil {
				fmt.Fprintf(os.Stderr, "Erro ao ler resposta de %s: %v\n", alvo, lerr)
				os.Exit(1)
			}
			if resp.StatusCode == http.StatusUnauthorized {
				fmt.Fprintf(os.Stderr, "Chave recusada por %s (401).\n", alvo)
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
