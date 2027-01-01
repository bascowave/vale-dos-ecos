package transporte

import (
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

func TestMapaBlocosEndpointEParidade(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{
		Agora: time.Now().UnixMilli(),
	})
	cli := &http.Client{
		Transport: &http.Transport{DisableCompression: true},
	}
	defer cli.CloseIdleConnections()

	fazerReq := func(metodo, rota string, hdr map[string]string) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequest(metodo, st.http.URL+rota, nil)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := cli.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", metodo, rota, err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, b
	}

	rota := "/mapa-blocos." + st.srv.versao + ".bin"
	nb := st.srv.blocosLado
	lado := st.srv.mundo.Mapa.Lado
	chao := st.srv.mundo.Mapa.Chao
	if nb < 2 || len(st.srv.blocosMapa) != nb*nb {
		t.Fatalf("blocosLado=%d len(blocosMapa)=%d inesperado para lado=%d", nb, len(st.srv.blocosMapa), lado)
	}

	// 1. GET válido com múltiplos blocos e duplicado para validar deduplicação e ordem estável.
	cx, cy := nb/2, nb/2
	coords := [][2]int{{0, 0}, {cx, cy}, {1, 0}}
	bParam := fmt.Sprintf("0:0,%d:%d,0:0,1:0,%d:%d", cx, cy, cx, cy)
	resp, raw := fazerReq(http.MethodGet, rota+"?z=0&b="+bParam, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status=%d body=%s", rota, resp.StatusCode, raw)
	}
	if !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("Cache-Control sem immutable: %q", resp.Header.Get("Cache-Control"))
	}
	if resp.Header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("Content-Type inesperado: %q", resp.Header.Get("Content-Type"))
	}
	if resp.Header.Get("Content-Encoding") != "" {
		t.Fatalf("sem Accept-Encoding: gzip não deveria comprimir, veio %q", resp.Header.Get("Content-Encoding"))
	}
	etag := resp.Header.Get("ETag")
	if etag == "" {
		t.Fatal("resposta sem ETag")
	}
	if len(raw) != 4+len(coords)*132 {
		t.Fatalf("tamanho=%d, want %d", len(raw), 4+len(coords)*132)
	}
	if raw[0] != 1 || raw[1] != uint8(TamanhoBlocoMapa) {
		t.Fatalf("cabeçalho inválido: ver=%d tam=%d", raw[0], raw[1])
	}
	if count := binary.LittleEndian.Uint16(raw[2:4]); int(count) != len(coords) {
		t.Fatalf("count=%d, want %d (dedup)", count, len(coords))
	}
	for i, c := range coords {
		off := 4 + i*132
		if int(raw[off]) != c[0] || int(raw[off+1]) != c[1] || raw[off+2] != 0 || raw[off+3] != 0 {
			t.Fatalf("bloco %d meta=%v, want [%d %d 0 0]", i, raw[off:off+4], c[0], c[1])
		}
		dados := raw[off+4 : off+132]
		for dy := 0; dy < TamanhoBlocoMapa; dy++ {
			for dx := 0; dx < TamanhoBlocoMapa; dx++ {
				k := dy*TamanhoBlocoMapa + dx
				b := dados[k>>1]
				got := b & 0x0F
				if k&1 == 1 {
					got = (b >> 4) & 0x0F
				}
				x := c[0]*TamanhoBlocoMapa + dx
				y := c[1]*TamanhoBlocoMapa + dy
				want := jogo.T.Agua
				if x < lado && y < lado {
					want = chao[y*lado+x] & 0x0F
				}
				if got != want {
					t.Fatalf("bloco (%d,%d) tile (%d,%d): got=%d want=%d", c[0], c[1], dx, dy, got, want)
				}
			}
		}
	}

	// 2. If-None-Match -> 304 Not Modified.
	resp304, body304 := fazerReq(http.MethodGet, rota+"?z=0&b="+bParam, map[string]string{
		"If-None-Match": etag,
	})
	if resp304.StatusCode != http.StatusNotModified || len(body304) != 0 {
		t.Fatalf("304 falhou: status=%d len=%d", resp304.StatusCode, len(body304))
	}

	// 3. HEAD -> 200 sem corpo, com ETag e Content-Length.
	respHead, bodyHead := fazerReq(http.MethodHead, rota+"?b=0:0", nil)
	if respHead.StatusCode != http.StatusOK || len(bodyHead) != 0 {
		t.Fatalf("HEAD falhou: status=%d len=%d", respHead.StatusCode, len(bodyHead))
	}
	if respHead.Header.Get("ETag") == "" || respHead.Header.Get("Content-Length") != strconv.Itoa(4+132) {
		t.Fatalf("HEAD headers inesperados: etag=%q cl=%q", respHead.Header.Get("ETag"), respHead.Header.Get("Content-Length"))
	}

	// 4. 1 bloco (136 B < 256 B) não comprime mesmo com Accept-Encoding: gzip.
	respPeq, bodyPeq := fazerReq(http.MethodGet, rota+"?b=0:0", map[string]string{
		"Accept-Encoding": "gzip",
	})
	if respPeq.StatusCode != http.StatusOK || respPeq.Header.Get("Content-Encoding") != "" || len(bodyPeq) != 4+132 {
		t.Fatalf("1 bloco não deveria comprimir: status=%d ce=%q len=%d", respPeq.StatusCode, respPeq.Header.Get("Content-Encoding"), len(bodyPeq))
	}

	// 5. Gzip com Accept-Encoding: gzip quando >= 256 B (2+ blocos).
	respGz, bodyGz := fazerReq(http.MethodGet, rota+"?b="+bParam, map[string]string{
		"Accept-Encoding": "gzip",
	})
	if respGz.StatusCode != http.StatusOK || respGz.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("gzip esperado para 3 blocos: status=%d ce=%q", respGz.StatusCode, respGz.Header.Get("Content-Encoding"))
	}
	if !strings.Contains(respGz.Header.Get("Vary"), "Accept-Encoding") {
		t.Fatalf("Vary sem Accept-Encoding: %q", respGz.Header.Get("Vary"))
	}
	if rawGz := gunzipBytes(t, bodyGz); len(rawGz) != len(raw) {
		t.Fatalf("gunzip len=%d, want %d", len(rawGz), len(raw))
	} else {
		for i := range raw {
			if rawGz[i] != raw[i] {
				t.Fatalf("gunzip divergiu no byte %d: got=%d want=%d", i, rawGz[i], raw[i])
			}
		}
	}

	// 6. Rejeições 400.
	muitos := make([]string, maxBlocosPorReq+1)
	for i := range muitos {
		muitos[i] = "0:0"
	}
	casos400 := []string{
		rota,
		rota + "?b=",
		rota + "?b=,,,",
		rota + "?b=" + strings.Repeat(",", 50),
		rota + "?b=0:0&extra=1",
		rota + "?b=0:0&x=" + strings.Repeat("a", 520),
		rota + "?b=" + strings.Repeat("0", 321),
		rota + "?b=" + strings.Join(muitos, ","),
		rota + fmt.Sprintf("?b=%d:0", nb),
		rota + fmt.Sprintf("?b=0:%d", nb),
		rota + "?b=-1:0",
		rota + "?b=0:-1",
		rota + "?b=4",
		rota + "?b=4:",
		rota + "?b=:4",
		rota + "?b=0:0:0",
		rota + "?b=a:b",
		rota + "?b=+0:0",
		rota + "?b=0:0,",
		rota + "?z=1&b=0:0",
		rota + "?z=-1&b=0:0",
		rota + "?z=abc&b=0:0",
		rota + "?z=&b=0:0",
		rota + "?z=0&z=1&b=0:0",
		rota + "?b=0:0&b=1:1",
		rota + "?b=0:0&;x=1",
		rota + "?b=0:0&%ZZ=1",
		rota + "?b=0:0&x=%ZZ",
		rota + "?b=0:0&&",
		rota + "?b=00:00",
	}
	for _, q := range casos400 {
		r, _ := fazerReq(http.MethodGet, q, nil)
		if r.StatusCode != http.StatusBadRequest {
			t.Fatalf("GET %s: status=%d, want 400", q, r.StatusCode)
		}
	}

	// 6b. Rate limit por IP (limiteBlocosPorIP/10min) com IP dedicado via X-Vale-Client-IP.
	st.srv.cfg.ProxySegredo = "segredo-teste-blocos"
	hdrRL := map[string]string{
		"x-vale-client-ip":     "198.51.100.200",
		"x-vale-proxy-segredo": "segredo-teste-blocos",
	}
	var status429 int
	for i := 0; i < limiteBlocosPorIP+5; i++ {
		r, _ := fazerReq(http.MethodGet, rota+"?b=0:0", hdrRL)
		if r.StatusCode == http.StatusTooManyRequests {
			status429 = r.StatusCode
			if r.Header.Get("Retry-After") == "" {
				t.Fatal("429 sem Retry-After")
			}
			break
		}
		if r.StatusCode != http.StatusOK {
			t.Fatalf("iteração %d: status=%d, want 200/429", i, r.StatusCode)
		}
	}
	if status429 != http.StatusTooManyRequests {
		t.Fatalf("esperava 429 após estourar limite de blocos")
	}

	// 7. Handshake HelloS inclui MapaBlocosURL esperado.
	u, _ := url.Parse(st.http.URL)
	u.Scheme = "ws"
	u.Path = "/ws"
	dialer := websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV2}}
	ws, _, err := dialer.Dial(u.String(), http.Header{"Origin": []string{"http://" + u.Host}})
	if err != nil {
		t.Fatalf("dial v2: %v", err)
	}
	defer ws.Close()
	hc, err := protocolo.CodificarHelloC(protocolo.HelloC{
		ProtoVer: int(protocolo.VersaoProto), SchemaHash: protocolo.SchemaHash, Rx: 14, Ry: 11,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, hc); err != nil {
		t.Fatal(err)
	}
	_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	mt, data, err := ws.ReadMessage()
	if err != nil || mt != websocket.BinaryMessage {
		t.Fatalf("ler OP_HELLO_S: mt=%d err=%v", mt, err)
	}
	fr, err := protocolo.DecodificarFrame(data)
	if err != nil || fr.Cab.Opcode != protocolo.OpHelloS || fr.HelloS == nil {
		t.Fatalf("OP_HELLO_S inválido: %+v err=%v", fr, err)
	}
	if fr.HelloS.MapaBlocosURL != rota {
		t.Fatalf("HelloS.MapaBlocosURL=%q, want %q", fr.HelloS.MapaBlocosURL, rota)
	}
}

func TestFatiarMapaBlocosBordasEVazio(t *testing.T) {
	if nb, blocos := fatiarMapaBlocos(nil, 0); nb != 0 || blocos != nil {
		t.Fatalf("mapa vazio: nb=%d len=%d", nb, len(blocos))
	}

	// Mapa 18×18 (não múltiplo de 16) -> grade 2×2 com bordas preenchidas por T.Agua.
	lado := 18
	chao := make([]uint8, lado*lado)
	for i := range chao {
		chao[i] = uint8(i % 14)
	}
	nb, blocos := fatiarMapaBlocos(chao, lado)
	if nb != 2 || len(blocos) != 4 {
		t.Fatalf("18×18: nb=%d len=%d, want 2, 4", nb, len(blocos))
	}
	blocoCanto := blocos[3] // (bx=1, by=1) cobre x=16..31, y=16..31
	for dy := 0; dy < TamanhoBlocoMapa; dy++ {
		for dx := 0; dx < TamanhoBlocoMapa; dx++ {
			k := dy*TamanhoBlocoMapa + dx
			b := blocoCanto[k>>1]
			got := b & 0x0F
			if k&1 == 1 {
				got = (b >> 4) & 0x0F
			}
			x, y := TamanhoBlocoMapa+dx, TamanhoBlocoMapa+dy
			want := jogo.T.Agua
			if x < lado && y < lado {
				want = chao[y*lado+x] & 0x0F
			}
			if got != want {
				t.Fatalf("canto (%d,%d): got=%d want=%d", x, y, got, want)
			}
		}
	}

	// Servidor sem blocos pré-computados responde 404 sem panic.
	srv := &Servidor{}
	req := httptest.NewRequest(http.MethodGet, "/mapa-blocos.test.bin?b=0:0", nil)
	rec := httptest.NewRecorder()
	srv.servirMapaBlocos(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("sem blocos: status=%d, want 404", rec.Code)
	}
}

func TestCalcularVersaoMudaComMapaEDados(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{
		Agora: time.Now().UnixMilli(),
	})
	m := st.srv.mundo
	base := calcularVersao(m)
	if base != calcularVersao(m) {
		t.Fatalf("calcularVersao não determinístico")
	}

	casasOrig := m.Mapa.Casas
	m.Mapa.Casas = append([]jogo.Casa(nil), casasOrig...)
	if len(m.Mapa.Casas) > 0 {
		m.Mapa.Casas[0].X++
	} else {
		m.Mapa.Casas = append(m.Mapa.Casas, jogo.Casa{X: 1, Y: 1, L: 2, A: 2})
	}
	vCasas := calcularVersao(m)
	m.Mapa.Casas = casasOrig
	if vCasas == base {
		t.Fatalf("mudar Casas não alterou calcularVersao (%q)", base)
	}

	chao0 := m.Mapa.Chao[0]
	m.Mapa.Chao[0] = (chao0 + 1) % 15
	vChao := calcularVersao(m)
	m.Mapa.Chao[0] = chao0
	if vChao == base {
		t.Fatalf("mudar Chao[0] não alterou calcularVersao (%q)", base)
	}

	chave := jogo.OrdemItens()[0]
	origItem := jogo.ITENS[chave]
	modItem := origItem
	modItem.Preco++
	jogo.ITENS[chave] = modItem
	defer func() { jogo.ITENS[chave] = origItem }()
	if vItem := calcularVersao(m); vItem == base {
		t.Fatalf("mudar preço de %s não alterou calcularVersao (%q)", chave, base)
	}
}
