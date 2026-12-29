package transporte

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

// pipeListener permite testar filaEnvio sobre net.Pipe() (buffer zero: bloqueio 100% determinístico).
type pipeListener struct {
	ch   chan net.Conn
	done chan struct{}
	once sync.Once
	addr net.Addr
}

func novoPipeListener() *pipeListener {
	return &pipeListener{
		ch:   make(chan net.Conn, 8),
		done: make(chan struct{}),
		addr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1},
	}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *pipeListener) Addr() net.Addr { return l.addr }

func (l *pipeListener) DialContext(_ context.Context, _, _ string) (net.Conn, error) {
	c1, c2 := net.Pipe()
	select {
	case l.ch <- c2:
		return c1, nil
	case <-l.done:
		_ = c1.Close()
		_ = c2.Close()
		return nil, net.ErrClosed
	}
}

func novoServidorTeste2Fases(t *testing.T, opcoes *jogo.OpcoesMundo) *servidorTeste {
	t.Helper()
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	if opcoes == nil {
		opcoes = &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()}
	}
	if opcoes.Agora == 0 {
		opcoes.Agora = time.Now().UnixMilli()
	}
	mundo := jogo.NewMundo(banco, opcoes)
	povo := jogo.NewMoradores(mundo, banco, 2)
	srv := NewServidor(mundo, banco, povo, Config{
		Host:         "127.0.0.1",
		Porta:        0,
		CodigoFonte:  "https://example.com/vale",
		LimiteContas: 50,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	st := &servidorTeste{t: t, srv: srv, http: h, parar: make(chan struct{}), feito: make(chan struct{})}
	go func() {
		defer close(st.feito)
		tk := time.NewTicker(25 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-st.parar:
				return
			case <-tk.C:
				snap := srv.rede.proximoQuadro()
				srv.mundo.Travar()
				srv.mundo.Tick(time.Now().UnixMilli())
				srv.rede.CapturarQuadro(snap)
				srv.mundo.Destravar()
				srv.rede.TransmitirQuadro(snap)
			}
		}
	}()
	t.Cleanup(func() {
		close(st.parar)
		<-st.feito
		srv.rede.Fechar()
		h.Close()
		srv.Parar()
		srv.mundo.Travar()
		srv.mundo.SalvarTudo()
		srv.mundo.Destravar()
		_ = banco.Fechar()
	})
	return st
}

func TestEnvioG2OverflowIsolado(t *testing.T) {
	lis := novoPipeListener()
	enviosCh := make(chan *filaEnvio, 4)

	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		env := novoEnvio(ws)
		// Drena leituras (Pong/Close) no lado servidor como em produção, evitando
		// bloqueio no net.Pipe() sem buffer quando o cliente saudável responde Pong.
		go func() {
			for {
				if _, _, err := ws.ReadMessage(); err != nil {
					return
				}
			}
		}()
		enviosCh <- env
	}))
	ts.Listener = lis
	ts.Start()
	defer ts.Close()

	dialer := websocket.Dialer{
		NetDialContext:   lis.DialContext,
		HandshakeTimeout: 3 * time.Second,
	}
	wsURL := "ws://127.0.0.1:1/ws"

	// 1. Cliente saudável (lê continuamente) + cliente lento (nunca lê -> trava no net.Pipe).
	cliSaudavel, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial saudavel: %v", err)
	}
	defer cliSaudavel.Close()
	envSaudavel := <-enviosCh
	defer envSaudavel.Fechar()

	cliLento, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial lento: %v", err)
	}
	defer cliLento.Close()
	envLento := <-enviosCh
	defer envLento.Fechar()

	recebidos := make(chan []byte, 32)
	pingRecebido := make(chan struct{}, 4)
	cliSaudavel.SetPingHandler(func(string) error {
		select {
		case pingRecebido <- struct{}{}:
		default:
		}
		return cliSaudavel.WriteControl(websocket.PongMessage, nil, time.Now().Add(time.Second))
	})
	go func() {
		for {
			_, b, err := cliSaudavel.ReadMessage()
			if err != nil {
				close(recebidos)
				return
			}
			recebidos <- b
		}
	}()

	// Estoura envioMaxMsgs no cliente lento sem nunca travar quem chama.
	fechouLento := false
	for i := 0; i < envioMaxMsgs+8; i++ {
		if !envLento.EnviarBinario([]byte{1, 2, 3, byte(i)}) {
			fechouLento = true
			break
		}
	}
	if !fechouLento || !envLento.Fechado() {
		t.Fatalf("esperava close-on-overflow no cliente lento (fechouLento=%v fechado=%v)", fechouLento, envLento.Fechado())
	}

	// Cliente saudável continua recebendo mensagens e ping normalmente.
	if !envSaudavel.EnviarPing() {
		t.Fatal("EnviarPing falhou no cliente saudável")
	}
	for i := 0; i < 10; i++ {
		if !envSaudavel.EnviarBinario([]byte("ok")) {
			t.Fatalf("EnviarBinario %d falhou no cliente saudável", i)
		}
	}
	for i := 0; i < 10; i++ {
		select {
		case b, ok := <-recebidos:
			if !ok || string(b) != "ok" {
				t.Fatalf("saudável recebeu %q ok=%v", b, ok)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("timeout esperando msg %d do cliente saudável", i)
		}
	}
	select {
	case <-pingRecebido:
	case <-time.After(3 * time.Second):
		t.Fatal("timeout esperando ping no cliente saudável")
	}
	if envSaudavel.Fechado() {
		t.Fatal("cliente saudável não deveria ter fechado")
	}

	// 2. Overflow por bytes (envioMaxBytes = 128 KiB) com menos de 64 mensagens.
	cliBytes, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial bytes: %v", err)
	}
	defer cliBytes.Close()
	envBytes := <-enviosCh
	defer envBytes.Fechar()

	bloco := bytes.Repeat([]byte{'A'}, 20*1024) // 20 KiB
	fechouBytes := false
	for i := 0; i < 12; i++ {
		if !envBytes.EnviarBinario(bloco) {
			fechouBytes = true
			break
		}
	}
	if !fechouBytes || !envBytes.Fechado() {
		t.Fatalf("esperava overflow por bytes (fechou=%v fechado=%v)", fechouBytes, envBytes.Fechado())
	}
}

func TestVEPv2FluxoCompleto(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{
		Agora:      time.Now().UnixMilli(),
		Eventos:    true,
		Covil:      true,
		Conquistas: jogo.FaseMostrar,
	})

	resp, reg := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome":  "ProtoV2",
		"senha": "senha forte proto v2",
	}, "")
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %v", resp.StatusCode, reg)
	}
	tok := reg["token"].(string)

	u, _ := url.Parse(st.http.URL)
	u.Scheme = "ws"
	u.Path = "/ws"
	org := "http://" + u.Host

	dialer := websocket.Dialer{
		Subprotocols: []string{protocolo.SubprotocoloV2, protocolo.SubprotocoloV1},
	}
	ws, upResp, err := dialer.Dial(u.String(), http.Header{"Origin": []string{org}})
	if err != nil {
		t.Fatalf("dial vale-v2: %v", err)
	}
	defer ws.Close()
	if ws.Subprotocol() != protocolo.SubprotocoloV2 || upResp.Header.Get("Sec-WebSocket-Protocol") != protocolo.SubprotocoloV2 {
		t.Fatalf("subprotocolo=%q header=%q, esperava %q", ws.Subprotocol(), upResp.Header.Get("Sec-WebSocket-Protocol"), protocolo.SubprotocoloV2)
	}

	// 1. Handshake OP_HELLO_C -> OP_HELLO_S.
	hcBytes, err := protocolo.CodificarHelloC(protocolo.HelloC{
		ProtoVer:   int(protocolo.VersaoProto),
		SchemaHash: protocolo.SchemaHash,
		Caps:       1,
		Rx:         14,
		Ry:         11,
		Hidden:     false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, hcBytes); err != nil {
		t.Fatal(err)
	}
	_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	mt, raw, err := ws.ReadMessage()
	if err != nil || mt != websocket.BinaryMessage {
		t.Fatalf("esperava OP_HELLO_S binário: mt=%d err=%v", mt, err)
	}
	fr, err := protocolo.DecodificarFrame(raw)
	if err != nil || fr.Cab.Opcode != protocolo.OpHelloS || fr.HelloS == nil {
		t.Fatalf("OP_HELLO_S inválido: fr=%+v err=%v", fr, err)
	}
	hs := fr.HelloS
	if hs.ProtoVer != 2 || hs.SchemaHash != protocolo.SchemaHash || hs.MundoHash != st.srv.rede.catalogo.MundoHash {
		t.Fatalf("HelloS incompatível: %+v", hs)
	}
	if hs.DadosURL != "/dados."+st.srv.versao+".json" || hs.MapaURL != "/mapa."+st.srv.versao+".bin" {
		t.Fatalf("URLs inesperadas: dados=%q mapa=%q", hs.DadosURL, hs.MapaURL)
	}
	if !hs.Conquistas || !hs.EventosAtivo || !hs.CovilAtivo || hs.TickHz != 20 || hs.Epoch != 1 {
		t.Fatalf("flags/meta HelloS inesperados: %+v", hs)
	}

	lerAte := func(pred func(*protocolo.FrameDecodificado) bool, wait time.Duration) *protocolo.FrameDecodificado {
		t.Helper()
		fim := time.Now().Add(wait)
		for time.Now().Before(fim) {
			_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
			mtype, data, err := ws.ReadMessage()
			if err != nil {
				t.Fatalf("erro lendo frame VEP-v2: %v", err)
			}
			if mtype != websocket.BinaryMessage {
				t.Fatalf("esperava frame binário em vale-v2, veio tipo=%d (%s)", mtype, data)
			}
			f, err := protocolo.DecodificarFrame(data)
			if err != nil {
				t.Fatalf("erro decodificando frame VEP-v2: %v", err)
			}
			if pred(f) {
				return f
			}
		}
		t.Fatal("timeout esperando frame VEP-v2")
		return nil
	}

	// 2. entrar -> OP_JSON_COLD (entrou + eu_cold) -> OP_KEYFRAME (epoch 1, seq 0).
	if err := ws.WriteJSON(map[string]any{"t": "entrar", "token": tok}); err != nil {
		t.Fatal(err)
	}
	viuEntrou := false
	viuEuCold := false
	var kf1 *protocolo.TickFrame
	lerAte(func(f *protocolo.FrameDecodificado) bool {
		if f.Cab.Opcode == protocolo.OpJSONCold {
			var obj map[string]any
			if json.Unmarshal(f.JSONCold, &obj) == nil {
				if obj["t"] == "entrou" {
					viuEntrou = true
				} else if obj["t"] == "eu_cold" {
					if obj["contratos"] != nil && obj["quadros"] != nil && obj["equipado"] != nil {
						viuEuCold = true
					}
				}
			}
		}
		if f.Cab.Opcode == protocolo.OpKeyframe && f.Tick != nil {
			kf1 = f.Tick
		}
		return viuEntrou && viuEuCold && kf1 != nil
	}, 5*time.Second)

	if kf1.Epoch != 1 || kf1.Seq != 0 || kf1.RoomID != jogo.SalaMundo || len(kf1.Spawns) == 0 || kf1.EuHot == nil {
		t.Fatalf("OP_KEYFRAME inicial inesperado: epoch=%d seq=%d room=%d spawns=%d euHot=%v",
			kf1.Epoch, kf1.Seq, kf1.RoomID, len(kf1.Spawns), kf1.EuHot != nil)
	}

	// 3. Movimento -> OP_TICK com (epoch 1, seq >= 1).
	if err := ws.WriteJSON(map[string]any{"t": "dir", "x": 1, "y": 0}); err != nil {
		t.Fatal(err)
	}
	tkFrame := lerAte(func(f *protocolo.FrameDecodificado) bool {
		return f.Cab.Opcode == protocolo.OpTick && f.Tick != nil && f.Tick.Epoch == 1 && f.Tick.Seq >= 1
	}, 5*time.Second)
	if tkFrame.Tick.IsKeyframe {
		t.Fatal("esperava OP_TICK, recebeu OP_KEYFRAME")
	}

	// 4. OP_VIEWPORT (com clamp [11..22]x[11..17]).
	if err := ws.WriteMessage(websocket.BinaryMessage, protocolo.CodificarViewport(99, 3)); err != nil {
		t.Fatal(err)
	}
	var rxObs, ryObs int
	fimVP := time.Now().Add(2 * time.Second)
	for time.Now().Before(fimVP) {
		for _, c := range st.srv.rede.snapshotConexoes() {
			c.stMu.Lock()
			if c.protoV2.Load() && c.helloFeito {
				rxObs, ryObs = c.rx, c.ry
			}
			c.stMu.Unlock()
		}
		if rxObs == vpMaxX && ryObs == vpMinY {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if rxObs != vpMaxX || ryObs != vpMinY {
		t.Fatalf("OP_VIEWPORT clamp falhou: got (%d,%d), want (%d,%d)", rxObs, ryObs, vpMaxX, vpMinY)
	}

	// 5. OP_RESYNC -> OP_KEYFRAME com epoch 2, seq 0.
	resyncBytes := protocolo.CodificarResync(protocolo.ResyncMsg{
		Epoch:  1,
		Seq:    tkFrame.Tick.Seq,
		Reason: protocolo.ResyncSeqGap,
	})
	if err := ws.WriteMessage(websocket.BinaryMessage, resyncBytes); err != nil {
		t.Fatal(err)
	}
	kfResync := lerAte(func(f *protocolo.FrameDecodificado) bool {
		return f.Cab.Opcode == protocolo.OpKeyframe && f.Tick != nil && f.Tick.Epoch == 2 && f.Tick.Seq == 0
	}, 5*time.Second)
	if !kfResync.Cab.Urgent {
		t.Fatal("OP_KEYFRAME de resync deveria vir com Urgent=true")
	}

	// 6. OP_VISIBILITY (hidden=true -> hidden=false) -> OP_KEYFRAME com epoch 3, seq 0.
	if err := ws.WriteMessage(websocket.BinaryMessage, protocolo.CodificarVisibility(true)); err != nil {
		t.Fatal(err)
	}
	fimVis := time.Now().Add(2 * time.Second)
	for time.Now().Before(fimVis) {
		oculto := false
		for _, c := range st.srv.rede.snapshotConexoes() {
			c.stMu.Lock()
			if c.protoV2.Load() && c.helloFeito && c.hidden {
				oculto = true
			}
			c.stMu.Unlock()
		}
		if oculto {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, protocolo.CodificarVisibility(false)); err != nil {
		t.Fatal(err)
	}
	lerAte(func(f *protocolo.FrameDecodificado) bool {
		return f.Cab.Opcode == protocolo.OpKeyframe && f.Tick != nil && f.Tick.Epoch == 3 && f.Tick.Seq == 0
	}, 5*time.Second)

	// 7. Schema mismatch em OP_HELLO_C -> degrada limpo para vale-v1 JSON ("mundo").
	wsBad, _, err := dialer.Dial(u.String(), http.Header{"Origin": []string{org}})
	if err != nil {
		t.Fatalf("dial downgrade: %v", err)
	}
	defer wsBad.Close()
	badHello, _ := protocolo.CodificarHelloC(protocolo.HelloC{ProtoVer: 2, SchemaHash: 0xDEADBEEF})
	if err := wsBad.WriteMessage(websocket.BinaryMessage, badHello); err != nil {
		t.Fatal(err)
	}
	_ = wsBad.SetReadDeadline(time.Now().Add(3 * time.Second))
	mtBad, rawBad, err := wsBad.ReadMessage()
	if err != nil || mtBad != websocket.TextMessage {
		t.Fatalf("esperava fallback TextMessage após mismatch: mt=%d err=%v", mtBad, err)
	}
	var mundoFallback map[string]any
	if err := json.Unmarshal(rawBad, &mundoFallback); err != nil || mundoFallback["t"] != "mundo" {
		t.Fatalf("fallback não devolveu mundo legado: %v", err)
	}
}

func TestLegacyValeV1Compatibilidade(t *testing.T) {
	st := novoServidorTeste2Fases(t, nil)
	_, reg := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome":  "LegadoV1",
		"senha": "senha forte legado v1",
	}, "")
	tok := reg["token"].(string)

	u, _ := url.Parse(st.http.URL)
	u.Scheme = "ws"
	u.Path = "/ws"
	org := "http://" + u.Host

	dialer := websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV1}}
	ws, _, err := dialer.Dial(u.String(), http.Header{"Origin": []string{org}})
	if err != nil {
		t.Fatalf("dial vale-v1: %v", err)
	}
	defer ws.Close()
	if ws.Subprotocol() != protocolo.SubprotocoloV1 {
		t.Fatalf("subprotocolo=%q, esperava vale-v1", ws.Subprotocol())
	}

	_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	mt, raw, err := ws.ReadMessage()
	if err != nil || mt != websocket.TextMessage {
		t.Fatalf("esperava boas-vindas texto: mt=%d err=%v", mt, err)
	}
	var mundo map[string]any
	if err := json.Unmarshal(raw, &mundo); err != nil || mundo["t"] != "mundo" || mundo["chao"] == nil {
		t.Fatalf("mundo v1 inválido: %v", err)
	}

	if err := ws.WriteJSON(map[string]any{"t": "entrar", "token": tok}); err != nil {
		t.Fatal(err)
	}
	viuEntrou, viuEu, viuQ := false, false, false
	fim := time.Now().Add(5 * time.Second)
	for time.Now().Before(fim) && !(viuEntrou && viuEu && viuQ) {
		_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
		mtype, msg, err := ws.ReadMessage()
		if err != nil {
			t.Fatalf("erro lendo v1: %v", err)
		}
		if mtype != websocket.TextMessage {
			t.Fatalf("vale-v1 recebeu tipo=%d", mtype)
		}
		var m map[string]any
		if json.Unmarshal(msg, &m) == nil {
			switch m["t"] {
			case "entrou":
				viuEntrou = true
			case "eu":
				viuEu = true
			case "q":
				viuQ = true
			}
		}
	}
	if !viuEntrou || !viuEu || !viuQ {
		t.Fatalf("vale-v1 incompleto: entrou=%v eu=%v q=%v", viuEntrou, viuEu, viuQ)
	}
}

func gunzipBytes(t *testing.T, comp []byte) []byte {
	t.Helper()
	r, err := gzip.NewReader(bytes.NewReader(comp))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer r.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("gunzip ReadAll: %v", err)
	}
	return out
}

func TestHTTPCacheDadosMapaECompressao(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{
		Agora:      time.Now().UnixMilli(),
		Eventos:    true,
		Covil:      true,
		Conquistas: jogo.FaseMostrar,
	})
	cli := &http.Client{
		Transport: &http.Transport{DisableCompression: true},
	}
	defer cli.CloseIdleConnections()

	fazerGET := func(rota string, hdr map[string]string) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, st.http.URL+rota, nil)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := cli.Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", rota, err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, b
	}

	// 1. /dados.<ver>.json: gzip + immutable + ETag + 304 + sem chao base64 + covil.fases.
	rotaDados := "/dados." + st.srv.versao + ".json"
	resp, gzDados := fazerGET(rotaDados, map[string]string{"Accept-Encoding": "gzip"})
	if resp.StatusCode != 200 {
		t.Fatalf("%s status=%d", rotaDados, resp.StatusCode)
	}
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("%s esperava Content-Encoding: gzip, veio %q", rotaDados, resp.Header.Get("Content-Encoding"))
	}
	if !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("%s Cache-Control sem immutable: %q", rotaDados, resp.Header.Get("Cache-Control"))
	}
	etagDados := resp.Header.Get("ETag")
	if etagDados == "" {
		t.Fatalf("%s sem ETag", rotaDados)
	}
	rawDados := gunzipBytes(t, gzDados)
	var dados map[string]any
	if err := json.Unmarshal(rawDados, &dados); err != nil {
		t.Fatalf("unmarshal dados: %v", err)
	}
	if _, temChao := dados["chao"]; temChao {
		t.Fatal("/dados.<ver>.json não deve conter chao base64")
	}
	if dados["versao"] != st.srv.versao || dados["lado"] != float64(jogo.MAPA_LADO) {
		t.Fatalf("dados metadados inesperados: versao=%v lado=%v", dados["versao"], dados["lado"])
	}
	if covil, ok := dados["covil"].(map[string]any); !ok || len(covil["masmorras"].([]any)) != len(jogo.MASMORRAS) || covil["masmorras"].([]any)[1].(map[string]any)["fases"] == nil {
		t.Fatalf("dados.covil deveria trazer fases estáticas: %v", dados["covil"])
	}
	// Verifica que o catálogo derivado de /dados.<ver>.json gera o mesmo MundoHash de OP_HELLO_S.
	chavesDe := func(v any) []string {
		mp, _ := v.(map[string]any)
		out := make([]string, 0, len(mp))
		for k := range mp {
			out = append(out, k)
		}
		return out
	}
	criaturasDados := chavesDe(dados["criaturas"])
	if ev, ok := dados["eventos"].(map[string]any); ok {
		criaturasDados = append(criaturasDados, chavesDe(ev["criaturas"])...)
	}
	if cv, ok := dados["covil"].(map[string]any); ok {
		criaturasDados = append(criaturasDados, chavesDe(cv["criaturas"])...)
	}
	if ds, ok := dados["desafios"].(map[string]any); ok {
		criaturasDados = append(criaturasDados, chavesDe(ds)...)
	}
	perDados := map[string]string{}
	if pm, ok := dados["pericias"].(map[string]any); ok {
		for k, v := range pm {
			if s, ok := v.(string); ok {
				perDados[k] = s
			}
		}
	}
	catDados := protocolo.NovoCatalogo(chavesDe(dados["itens"]), criaturasDados, chavesDe(dados["recursos"]), perDados)
	if catDados.MundoHash != st.srv.rede.catalogo.MundoHash {
		t.Fatalf("MundoHash divergiu: dados=%q servidor=%q", catDados.MundoHash, st.srv.rede.catalogo.MundoHash)
	}
	resp304, body304 := fazerGET(rotaDados, map[string]string{"Accept-Encoding": "gzip", "If-None-Match": etagDados})
	if resp304.StatusCode != http.StatusNotModified || len(body304) != 0 {
		t.Fatalf("%s 304 falhou: status=%d len=%d", rotaDados, resp304.StatusCode, len(body304))
	}

	// 2. /mapa.<ver>.bin: 4-bit round-trip exato de todos os tiles (lado×lado) + immutable + gzip.
	rotaMapa := "/mapa." + st.srv.versao + ".bin"
	resp, gzMapa := fazerGET(rotaMapa, map[string]string{"Accept-Encoding": "gzip"})
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("%s status=%d cc=%q", rotaMapa, resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("%s esperava Content-Encoding: gzip, veio %q", rotaMapa, resp.Header.Get("Content-Encoding"))
	}
	rawMapa := gunzipBytes(t, gzMapa)
	esperadoChao := st.srv.mundo.Mapa.Chao
	if len(rawMapa) != len(esperadoChao)/2 {
		t.Fatalf("mapa 4-bit len=%d, want %d", len(rawMapa), len(esperadoChao)/2)
	}
	for i := 0; i < len(esperadoChao); i++ {
		b := rawMapa[i/2]
		var got uint8
		if i%2 == 0 {
			got = b & 0x0F
		} else {
			got = (b >> 4) & 0x0F
		}
		if got != esperadoChao[i] {
			t.Fatalf("tile %d divergiu: got=%d want=%d", i, got, esperadoChao[i])
		}
	}

	// 3. /arte/pessoa.bin: NÃO pode ter Content-Encoding: gzip, mas TEM ETag + 304.
	resp, rawPessoa := fazerGET("/arte/pessoa.bin", map[string]string{"Accept-Encoding": "gzip"})
	if resp.StatusCode != 200 || len(rawPessoa) == 0 {
		t.Fatalf("pessoa.bin status=%d len=%d", resp.StatusCode, len(rawPessoa))
	}
	if ce := resp.Header.Get("Content-Encoding"); ce != "" {
		t.Fatalf("pessoa.bin NÃO pode ter Content-Encoding, veio %q", ce)
	}
	etagPessoa := resp.Header.Get("ETag")
	if etagPessoa == "" {
		t.Fatal("pessoa.bin sem ETag")
	}
	resp, _ = fazerGET("/arte/pessoa.bin", map[string]string{"If-None-Match": etagPessoa})
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("pessoa.bin 304 falhou: %d", resp.StatusCode)
	}

	// 4. /jogo.js: DEVE ter Content-Encoding: gzip + ETag + 304.
	resp, gzJogo := fazerGET("/jogo.js", map[string]string{"Accept-Encoding": "gzip"})
	if resp.StatusCode != 200 || resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("jogo.js status=%d ce=%q", resp.StatusCode, resp.Header.Get("Content-Encoding"))
	}
	if rawJS := gunzipBytes(t, gzJogo); len(rawJS) == 0 {
		t.Fatal("jogo.js descomprimido vazio")
	}
	etagJS := resp.Header.Get("ETag")
	if etagJS == "" {
		t.Fatal("jogo.js sem ETag")
	}
	resp, body304 = fazerGET("/jogo.js", map[string]string{"Accept-Encoding": "gzip", "If-None-Match": etagJS})
	if resp.StatusCode != http.StatusNotModified || len(body304) != 0 {
		t.Fatalf("jogo.js 304 falhou: status=%d len=%d", resp.StatusCode, len(body304))
	}

	// 5. /dom.js, /protocolo.js e /api/conquistas (pré-comprimido em RAM com ETag + 304).
	for _, rota := range []string{"/dom.js", "/protocolo.js", "/wiki.json", "/api/conquistas"} {
		r, body := fazerGET(rota, map[string]string{"Accept-Encoding": "gzip"})
		if r.StatusCode != 200 || len(body) == 0 || r.Header.Get("ETag") == "" {
			t.Fatalf("%s falhou: status=%d len=%d etag=%q", rota, r.StatusCode, len(body), r.Header.Get("ETag"))
		}
		r304, _ := fazerGET(rota, map[string]string{"If-None-Match": r.Header.Get("ETag")})
		if r304.StatusCode != http.StatusNotModified {
			t.Fatalf("%s 304 falhou: %d", rota, r304.StatusCode)
		}
	}
}

func TestMCPLoteRateLimitEGzip(t *testing.T) {
	st := novoServidorTeste2Fases(t, nil)

	_, reg := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome":  "AgenteLote",
		"senha": "senha forte agente lote",
	}, "")
	tok := reg["token"].(string)
	_, chResp := st.jsonReq("POST", "/api/chave", map[string]any{}, tok)
	chave := chResp["chave"].(string)
	auth := map[string]string{"Authorization": "Bearer " + chave}

	conta, ok := st.srv.banco.ContaPorNome("AgenteLote")
	if !ok {
		t.Fatal("conta AgenteLote não encontrada")
	}

	// 1. Lote com 11 pedidos (> mcpMaxLote=10) deve ser recusado com HTTP 400.
	lote11 := make([]any, 11)
	for i := range lote11 {
		lote11[i] = map[string]any{"jsonrpc": "2.0", "id": i + 1, "method": "ping"}
	}
	resp, _ := st.req("POST", "/mcp", lote11, auth)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("lote > 10 deveria retornar 400, veio %d", resp.StatusCode)
	}

	// 2. Lote de 5 pedidos cobra 5 fichas no balde (e 48 lotes de 5 = 240, 49º dá 429).
	lote5 := make([]any, 5)
	for i := range lote5 {
		lote5[i] = map[string]any{"jsonrpc": "2.0", "id": i + 1, "method": "ping"}
	}
	resp, b := st.req("POST", "/mcp", lote5, auth)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("lote de 5 falhou: %d %s", resp.StatusCode, b)
	}
	var out5 []any
	if err := json.Unmarshal(b, &out5); err != nil || len(out5) != 5 {
		t.Fatalf("lote de 5 resposta inesperada: %s", b)
	}
	st.srv.mcp.mu.Lock()
	gasto := len(st.srv.mcp.baldes[conta].tempos)
	st.srv.mcp.mu.Unlock()
	if gasto != 5 {
		t.Fatalf("lote de 5 deveria cobrar 5 fichas, cobrou %d", gasto)
	}

	for i := 1; i < 48; i++ { // 48 * 5 = 240
		r, _ := st.req("POST", "/mcp", lote5, auth)
		if r.StatusCode != http.StatusOK {
			t.Fatalf("lote #%d deveria passar (240/min), veio %d", i+1, r.StatusCode)
		}
	}
	resp429, _ := st.req("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 999, "method": "ping"}, auth)
	if resp429.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("241ª chamada deveria retornar 429, veio %d", resp429.StatusCode)
	}

	// 3. Resposta >= 1024 B (tools/list cacheado) comprime com gzip quando Accept-Encoding: gzip.
	_, reg2 := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome":  "AgenteGzip",
		"senha": "senha forte agente gzip",
	}, "")
	_, ch2 := st.jsonReq("POST", "/api/chave", map[string]any{}, reg2["token"].(string))
	chave2 := ch2["chave"].(string)

	cli := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	defer cli.CloseIdleConnections()
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	req, _ := http.NewRequest(http.MethodPost, st.http.URL+"/mcp", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+chave2)
	req.Header.Set("Accept-Encoding", "gzip")
	rGz, err := cli.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer rGz.Body.Close()
	comp, _ := io.ReadAll(rGz.Body)
	if rGz.StatusCode != http.StatusOK || rGz.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("tools/list gzip falhou: status=%d ce=%q", rGz.StatusCode, rGz.Header.Get("Content-Encoding"))
	}
	plain := gunzipBytes(t, comp)
	var tl map[string]any
	if err := json.Unmarshal(plain, &tl); err != nil {
		t.Fatalf("unmarshal tools/list gunzip: %v", err)
	}
	if res, ok := tl["result"].(map[string]any); !ok || len(res["tools"].([]any)) < 12 {
		t.Fatalf("tools/list inválido: %v", tl)
	}
}

func TestVEPv2DesafiosEFolegoIntegracao(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{Folego: true, Eventos: true})

	_, reg := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome":  "HeroinaV2",
		"senha": "senha forte desafios v2",
	}, "")
	tok := reg["token"].(string)
	conta, ok := st.srv.banco.ContaPorNome("HeroinaV2")
	if !ok {
		t.Fatal("conta HeroinaV2 não encontrada")
	}

	u, _ := url.Parse(st.http.URL)
	u.Scheme = "ws"
	u.Path = "/ws"
	org := "http://" + u.Host

	dialer := websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV2, protocolo.SubprotocoloV1}}
	conn, resp, err := dialer.Dial(u.String(), http.Header{"Origin": []string{org}})
	if err != nil {
		t.Fatalf("dial v2: %v", err)
	}
	defer conn.Close()
	if resp.Header.Get("Sec-WebSocket-Protocol") != protocolo.SubprotocoloV2 {
		t.Fatalf("esperava vale-v2, veio %q", resp.Header.Get("Sec-WebSocket-Protocol"))
	}

	helloC, err := protocolo.CodificarHelloC(protocolo.HelloC{
		ProtoVer: int(protocolo.VersaoProto), SchemaHash: protocolo.SchemaHash, Rx: 16, Ry: 12,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, helloC); err != nil {
		t.Fatal(err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	mt, b, err := conn.ReadMessage()
	if err != nil || mt != websocket.BinaryMessage {
		t.Fatalf("ler OP_HELLO_S: mt=%d err=%v", mt, err)
	}
	fr, err := protocolo.DecodificarFrame(b)
	if err != nil || fr.Cab.Opcode != protocolo.OpHelloS || fr.HelloS == nil {
		t.Fatalf("OP_HELLO_S inválido: %+v err=%v", fr, err)
	}
	if !fr.HelloS.FolegoAtivo {
		t.Fatal("OP_HELLO_S deveria indicar folegoAtivo=true")
	}

	// Entra no jogo e gera um miniboss de desafio perto do jogador.
	if err := conn.WriteJSON(map[string]any{"t": "entrar", "token": tok}); err != nil {
		t.Fatal(err)
	}
	var viuFolegoCold bool
	var viuDesafioSpawn bool

	// Aguarda eu_cold inicial com folego.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !viuFolegoCold {
		_ = conn.SetReadDeadline(deadline)
		mt, raw, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("ler frames iniciais: %v", err)
		}
		if mt != websocket.BinaryMessage {
			continue
		}
		f, err := protocolo.DecodificarFrame(raw)
		if err != nil {
			t.Fatalf("decodificar frame inicial: %v", err)
		}
		if f.Cab.Opcode == protocolo.OpJSONCold {
			var obj map[string]any
			if json.Unmarshal(f.JSONCold, &obj) == nil && obj["t"] == "eu_cold" && obj["folego"] != nil {
				viuFolegoCold = true
			}
		}
	}
	if !viuFolegoCold {
		t.Fatal("eu_cold inicial deveria conter folego quando Folego=true")
	}

	// Invoca o desafio "gosma_mae" próximo ao jogador e confirma SpawnFlagDesafio no OP_TICK/OP_KEYFRAME.
	st.srv.mundo.Travar()
	p := st.srv.mundo.Jogadores[conta]
	if p == nil {
		st.srv.mundo.Destravar()
		t.Fatal("jogador não entrou no mundo")
	}
	st.srv.mundo.Surgir("gosma_mae", p.X+1, p.Y, jogo.EVENTO_DESAFIO+"teste", 100)
	st.srv.mundo.Destravar()

	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !viuDesafioSpawn {
		_ = conn.SetReadDeadline(deadline)
		mt, raw, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("ler spawn desafio: %v", err)
		}
		if mt != websocket.BinaryMessage {
			continue
		}
		f, err := protocolo.DecodificarFrame(raw)
		if err != nil {
			t.Fatalf("decodificar frame spawn: %v", err)
		}
		if f.Tick != nil {
			for _, sp := range f.Tick.Spawns {
				if sp.Kind == protocolo.SpawnCriatura && st.srv.rede.catalogo.CriaturaNome(sp.TipoIdx) == "gosma_mae" {
					if sp.Flags&(protocolo.SpawnFlagEvento|protocolo.SpawnFlagDesafio) == (protocolo.SpawnFlagEvento | protocolo.SpawnFlagDesafio) {
						viuDesafioSpawn = true
					}
				}
			}
		}
	}
	if !viuDesafioSpawn {
		t.Fatal("miniboss de desafio deveria chegar via VEP-v2 com SpawnFlagEvento|SpawnFlagDesafio")
	}
}

func TestVEPv2ChatBatchingECooldownGlobal(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{})

	_, regV2 := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome":  "FalanteV2",
		"senha": "senha forte chat v2",
	}, "")
	_, regV1 := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome":  "OuvinteV1",
		"senha": "senha forte chat v1",
	}, "")
	tokV2 := regV2["token"].(string)
	tokV1 := regV1["token"].(string)
	contaV2, okV2 := st.srv.banco.ContaPorNome("FalanteV2")
	contaV1, okV1 := st.srv.banco.ContaPorNome("OuvinteV1")
	if !okV2 || !okV1 {
		t.Fatalf("contas não encontradas: v2=%v v1=%v", okV2, okV1)
	}

	u, _ := url.Parse(st.http.URL)
	u.Scheme = "ws"
	u.Path = "/ws"
	org := "http://" + u.Host

	// Conecta cliente V2.
	dialV2 := websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV2}}
	cV2, _, err := dialV2.Dial(u.String(), http.Header{"Origin": []string{org}})
	if err != nil {
		t.Fatalf("dial v2: %v", err)
	}
	defer cV2.Close()
	hc, _ := protocolo.CodificarHelloC(protocolo.HelloC{ProtoVer: int(protocolo.VersaoProto), SchemaHash: protocolo.SchemaHash, Rx: 16, Ry: 12})
	if err := cV2.WriteMessage(websocket.BinaryMessage, hc); err != nil {
		t.Fatal(err)
	}
	_ = cV2.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := cV2.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	if err := cV2.WriteJSON(map[string]any{"t": "entrar", "token": tokV2}); err != nil {
		t.Fatal(err)
	}

	// Conecta cliente legado V1 (deve continuar recebendo {"t":"chat"} individual).
	dialV1 := websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV1}}
	cV1, _, err := dialV1.Dial(u.String(), http.Header{"Origin": []string{org}})
	if err != nil {
		t.Fatalf("dial v1: %v", err)
	}
	defer cV1.Close()
	if err := cV1.WriteJSON(map[string]any{"t": "entrar", "token": tokV1}); err != nil {
		t.Fatal(err)
	}

	// Espera ambos entrarem.
	esperarEntrada := time.Now().Add(3 * time.Second)
	for time.Now().Before(esperarEntrada) {
		st.srv.mundo.Travar()
		ok := st.srv.mundo.Jogadores[contaV2] != nil && st.srv.mundo.Jogadores[contaV1] != nil
		st.srv.mundo.Destravar()
		if ok {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	// 3 personagens falam no mesmo intervalo: V2 recebe em lote {"t":"chats","lista":[...]}; V1 recebe {"t":"chat"} individuais.
	_, _ = st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome":  "FalanteExtra",
		"senha": "senha forte chat extra",
	}, "")
	conta3, ok3 := st.srv.banco.ContaPorNome("FalanteExtra")
	if !ok3 {
		t.Fatal("conta FalanteExtra não encontrada")
	}
	st.srv.mundo.Travar()
	pV2 := st.srv.mundo.Jogadores[contaV2]
	pV1 := st.srv.mundo.Jogadores[contaV1]
	p3 := st.srv.mundo.Entrar(conta3)
	if res := st.srv.mundo.Falar(pV2, "msg um", false, false); !res.Ok {
		st.srv.mundo.Destravar()
		t.Fatalf("Falar 1: %s", res.Erro)
	}
	if res := st.srv.mundo.Falar(pV1, "msg dois", false, false); !res.Ok {
		st.srv.mundo.Destravar()
		t.Fatalf("Falar 2: %s", res.Erro)
	}
	if res := st.srv.mundo.Falar(p3, "msg tres", false, false); !res.Ok {
		st.srv.mundo.Destravar()
		t.Fatalf("Falar 3: %s", res.Erro)
	}
	st.srv.mundo.Destravar()

	// Envia 4 mensagens globais em rajada pelo WS de cV2: 3 consomem a rajada, a 4ª aciona o limite suave global.
	for i := 1; i <= 4; i++ {
		if err := cV2.WriteJSON(map[string]any{"t": "chat", "texto": "rajada " + string(rune('0'+i))}); err != nil {
			t.Fatal(err)
		}
	}

	// Cliente V2 deve receber lote {"t":"chats","lista":[...]} com as 3 mensagens e o erro de cooldown na 4ª.
	esperadas := map[string]bool{"msg um": true, "msg dois": true, "msg tres": true}
	recebidosV2 := map[string]bool{}
	viuLoteChats := false
	viuErroCooldown := false
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && (len(recebidosV2) < 3 || !viuErroCooldown) {
		_ = cV2.SetReadDeadline(deadline)
		mt, raw, err := cV2.ReadMessage()
		if err != nil {
			t.Fatalf("ler v2: %v (chats=%v lote=%v cooldown=%v)", err, recebidosV2, viuLoteChats, viuErroCooldown)
		}
		if mt != websocket.BinaryMessage {
			continue
		}
		f, err := protocolo.DecodificarFrame(raw)
		if err != nil || f.Cab.Opcode != protocolo.OpJSONCold {
			continue
		}
		var obj map[string]any
		if json.Unmarshal(f.JSONCold, &obj) != nil {
			continue
		}
		if obj["t"] == "chats" {
			viuLoteChats = true
			if lista, ok := obj["lista"].([]any); ok {
				for _, it := range lista {
					if m, ok := it.(map[string]any); ok {
						if txt, ok := m["texto"].(string); ok && esperadas[txt] {
							recebidosV2[txt] = true
						}
					}
				}
			}
		} else if obj["t"] == "erro" {
			if txt, _ := obj["texto"].(string); strings.Contains(txt, "chat global") {
				viuErroCooldown = true
			}
		}
	}
	if !viuLoteChats || len(recebidosV2) != 3 || !viuErroCooldown {
		t.Fatalf("batching/cooldown V2 inesperado: lote=%v chats=%v cooldown=%v", viuLoteChats, recebidosV2, viuErroCooldown)
	}

	// Cliente legado V1 deve receber mensagens individuais {"t":"chat"}.
	recebidosV1 := map[string]bool{}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && len(recebidosV1) < 3 {
		_ = cV1.SetReadDeadline(deadline)
		mt, raw, err := cV1.ReadMessage()
		if err != nil {
			t.Fatalf("ler v1: %v (chats=%v)", err, recebidosV1)
		}
		if mt != websocket.TextMessage {
			continue
		}
		var obj map[string]any
		if json.Unmarshal(raw, &obj) == nil && obj["t"] == "chat" {
			if txt, ok := obj["texto"].(string); ok && esperadas[txt] {
				recebidosV1[txt] = true
			}
		}
	}
	if len(recebidosV1) != 3 {
		t.Fatalf("esperava 3 chats individuais em vale-v1, veio %v", recebidosV1)
	}
}
