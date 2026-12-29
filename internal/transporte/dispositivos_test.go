package transporte

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func conectarWSSessao(t *testing.T, st *servidorMFATeste, cookieKV string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(st.http.URL, "http") + "/ws"
	hdr := http.Header{
		"Origin": {st.http.URL},
		"Cookie": {cookieKV},
	}
	dialer := websocket.Dialer{Subprotocols: []string{"vale-v1"}}
	conn, resp, err := dialer.Dial(wsURL, hdr)
	if err != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Fatalf("dial ws (status=%d): %v", status, err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	if err := conn.WriteJSON(map[string]any{"t": "entrar"}); err != nil {
		t.Fatalf("ws enviar entrar: %v", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("ws aguardando entrou: %v", err)
		}
		var ev map[string]any
		if json.Unmarshal(msg, &ev) == nil && ev["t"] == "entrou" {
			return conn
		}
	}
}

func aguardarSessaoInvalidaWS(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("esperava sessao_invalida no WS antes de erro: %v", err)
		}
		var ev map[string]any
		if json.Unmarshal(msg, &ev) == nil && ev["t"] == "sessao_invalida" {
			return
		}
	}
}

func TestDispositivosConectadosSemMFAAoVivoEExpulsaoWS(t *testing.T) {
	st := novoServidorMFATeste(t, false, true)
	orig := st.http.URL
	uaWin := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0.0.0 Safari/537.36"
	uaMob := "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 Version/18.1 Mobile/15E148 Safari/604.1"
	uaLin := "Mozilla/5.0 (X11; Linux x86_64; rv:132.0) Gecko/20100101 Firefox/132.0"

	// Conta sem MFA: cadastra no Windows (sessão 1) e entra no iPhone (sessão 2) e Linux (sessão 3).
	resp, _, raw := st.req("POST", "/api/registrar", map[string]any{"nome": "LiaDisp", "senha": "frase-forte-dispositivos", "cookie": true}, map[string]string{"Origin": orig, "User-Agent": uaWin})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", resp.StatusCode, raw)
	}
	ckWin, _ := cookieDe(resp, "vale_0")
	if ckWin == "" {
		t.Fatalf("cookie sessão Windows ausente: %v", resp.Header.Values("Set-Cookie"))
	}

	st.avancar(2 * time.Minute)
	resp, _, raw = st.req("POST", "/api/entrar", map[string]any{"nome": "LiaDisp", "senha": "frase-forte-dispositivos", "cookie": true}, map[string]string{"Origin": orig, "User-Agent": uaMob})
	if resp.StatusCode != 200 {
		t.Fatalf("entrar iPhone: %d %s", resp.StatusCode, raw)
	}
	ckMob, _ := cookieDe(resp, "vale_0")

	st.avancar(2 * time.Minute)
	resp, _, raw = st.req("POST", "/api/entrar", map[string]any{"nome": "LiaDisp", "senha": "frase-forte-dispositivos", "cookie": true}, map[string]string{"Origin": orig, "User-Agent": uaLin})
	if resp.StatusCode != 200 {
		t.Fatalf("entrar Linux: %d %s", resp.StatusCode, raw)
	}
	ckLin, _ := cookieDe(resp, "vale_0")

	// Conecta WebSocket em todas as 3 sessões.
	wsWin := conectarWSSessao(t, st, ckWin)
	wsMob := conectarWSSessao(t, st, ckMob)
	wsLin := conectarWSSessao(t, st, ckLin)

	// Gera chave Eco para confirmar que encerrar sessões não a derruba.
	hdrWin := map[string]string{"Origin": orig, "Cookie": ckWin, "User-Agent": uaWin}
	resp, mChave, raw := st.req("POST", "/api/chave", map[string]any{}, hdrWin)
	if resp.StatusCode != 200 {
		t.Fatalf("gerar chave: %d %s", resp.StatusCode, raw)
	}
	chaveEco, _ := mChave["chave"].(string)

	// Outra conta para validar isolamento.
	resp, _, raw = st.req("POST", "/api/registrar", map[string]any{"nome": "BetoIso", "senha": "frase-forte-isolamento", "cookie": true}, map[string]string{"Origin": orig, "User-Agent": uaWin})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar Beto: %d %s", resp.StatusCode, raw)
	}
	ckBeto, _ := cookieDe(resp, "vale_0")
	hdrBeto := map[string]string{"Origin": orig, "Cookie": ckBeto, "User-Agent": uaWin}

	// GET /api/conta/dispositivos lista as 3 sessões mesmo sem MFA, com a atual no topo.
	resp, mDisp, raw := st.req("GET", "/api/conta/dispositivos", nil, map[string]string{"Cookie": ckWin})
	if resp.StatusCode != 200 {
		t.Fatalf("GET dispositivos: %d %s", resp.StatusCode, raw)
	}
	if mDisp["mfaAtivo"] != false || int(mDisp["totalSessoes"].(float64)) != 3 {
		t.Fatalf("resumo dispositivos inesperado: %v", mDisp)
	}
	if strings.Contains(string(raw), strings.TrimPrefix(ckWin, "vale_0=")) {
		t.Fatal("resposta vazou token de sessão")
	}
	sessoes := mDisp["sessoes"].([]any)
	primeira := sessoes[0].(map[string]any)
	if primeira["atual"] != true || primeira["rotulo"] != "Chrome · Windows" {
		t.Fatalf("sessão atual deveria ficar no topo: %v", primeira)
	}
	var idLin string
	for _, item := range sessoes {
		sm := item.(map[string]any)
		if sm["rotulo"] == "Firefox · Linux" {
			idLin = sm["id"].(string)
		}
	}
	if idLin == "" {
		t.Fatalf("sessão Linux ausente: %v", sessoes)
	}

	// Beto não consegue revogar a sessão da Lia.
	resp, _, _ = st.req("POST", "/api/conta/dispositivos/sessoes/revogar", map[string]any{"id": idLin}, hdrBeto)
	if resp.StatusCode != 404 {
		t.Fatalf("Beto deveria receber 404 ao tentar revogar sessão de outra conta, veio %d", resp.StatusCode)
	}

	// Lia desconecta individualmente o Firefox/Linux → WS Linux cai na hora, WS Windows e iPhone seguem.
	resp, mRev, raw := st.req("POST", "/api/conta/dispositivos/sessoes/revogar", map[string]any{"id": idLin}, hdrWin)
	if resp.StatusCode != 200 || mRev["ok"] != true || mRev["eraAtual"] != false {
		t.Fatalf("revogar sessão Linux: %d %s", resp.StatusCode, raw)
	}
	aguardarSessaoInvalidaWS(t, wsLin)

	// Sessão Linux não acessa mais a API.
	resp, _, _ = st.req("GET", "/api/conta/dispositivos", nil, map[string]string{"Cookie": ckLin})
	if resp.StatusCode != 401 {
		t.Fatalf("sessão Linux revogada deveria retornar 401, veio %d", resp.StatusCode)
	}

	// Lia encerra todas as outras sessões → WS iPhone cai na hora; Windows e chave Eco continuam vivos.
	resp, mOutras, raw := st.req("POST", "/api/conta/dispositivos/sessoes/revogar-outras", map[string]any{}, hdrWin)
	if resp.StatusCode != 200 || int(mOutras["removidas"].(float64)) != 1 {
		t.Fatalf("revogar outras: %d %s", resp.StatusCode, raw)
	}
	aguardarSessaoInvalidaWS(t, wsMob)

	// WS Windows continua respondendo sem desconexão.
	if err := wsWin.WriteJSON(map[string]any{"t": "ping"}); err != nil {
		t.Fatalf("WS Windows deveria continuar ativo: %v", err)
	}
	// Chave Eco continua válida.
	if _, ok := st.srv.banco.ContaDaChave(chaveEco); !ok {
		t.Fatal("chave Eco foi derrubada por revogar-outras")
	}

	// /api/mfa/status também devolve sessoesAtivas = 1 para o resumo do cartão Perfil → Conta.
	resp, mSt, raw := st.req("POST", "/api/mfa/status", map[string]any{}, hdrWin)
	if resp.StatusCode != 200 || int(mSt["sessoesAtivas"].(float64)) != 1 {
		t.Fatalf("mfa/status sessoesAtivas: %d %s", resp.StatusCode, raw)
	}

	// Trilha de segurança contém os eventos esperados em ordem decrescente.
	resp, mAtv, raw := st.req("GET", "/api/conta/seguranca/atividade?limite=10", nil, map[string]string{"Cookie": ckWin})
	if resp.StatusCode != 200 {
		t.Fatalf("GET atividade: %d %s", resp.StatusCode, raw)
	}
	eventos := mAtv["eventos"].([]any)
	if len(eventos) < 3 {
		t.Fatalf("esperava ao menos 3 eventos (chave, sessão revogada, outras sessões), veio %v", eventos)
	}
	tipos := make([]string, 0, len(eventos))
	for _, ev := range eventos {
		tipos = append(tipos, ev.(map[string]any)["tipo"].(string))
	}
	if tipos[0] != jogo.EventoOutrasSessoesRevogadas || tipos[1] != jogo.EventoSessaoRevogada || tipos[2] != jogo.EventoChaveEcoCriada {
		t.Fatalf("ordem de eventos inesperada: %v", tipos)
	}
}

func TestNavegadoresConfiaveisRevogacaoIndividualETrilhaCompleta(t *testing.T) {
	st := novoServidorMFATeste(t, true, true)
	orig := st.http.URL
	ua1 := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0.0.0 Safari/537.36"
	ua2 := "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_7) AppleWebKit/605.1.15 Version/18.0 Safari/605.1.15"

	resp, _, raw := st.req("POST", "/api/registrar", map[string]any{"nome": "NinaMFA", "senha": "frase-forte-nina-mfa", "cookie": true}, map[string]string{"Origin": orig, "User-Agent": ua1})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", resp.StatusCode, raw)
	}
	ck1, _ := cookieDe(resp, "vale_0")
	hdr1 := map[string]string{"Origin": orig, "Cookie": ck1, "User-Agent": ua1}
	segredo, codigos := ativarMFAParaConta(t, st, hdr1, "frase-forte-nina-mfa")

	// Login 1 com confiar=true no Chrome/Windows.
	st.avancar(time.Minute)
	resp, mEnt1, raw := st.req("POST", "/api/entrar", map[string]any{"nome": "NinaMFA", "senha": "frase-forte-nina-mfa", "cookie": true}, map[string]string{"Origin": orig, "User-Agent": ua1})
	if resp.StatusCode != 200 || mEnt1["mfa"] != true {
		t.Fatalf("entrar1 mfa: %d %s", resp.StatusCode, raw)
	}
	resp, _, raw = st.req("POST", "/api/mfa/verificar", map[string]any{"desafio": mEnt1["desafio"], "codigo": st.codigoAgora(segredo), "confiar": true}, map[string]string{"Origin": orig, "User-Agent": ua1})
	if resp.StatusCode != 200 {
		t.Fatalf("verificar1: %d %s", resp.StatusCode, raw)
	}
	ckSess1, _ := cookieDe(resp, "vale_0")
	ckConf1, _ := cookieDe(resp, "vale_confianca_0")
	if ckConf1 == "" {
		t.Fatal("esperava cookie de navegador confiável 1")
	}

	// Login 2 com código de recuperação e confiar=true no Safari/macOS.
	st.avancar(time.Minute)
	resp, mEnt2, raw := st.req("POST", "/api/entrar", map[string]any{"nome": "NinaMFA", "senha": "frase-forte-nina-mfa", "cookie": true}, map[string]string{"Origin": orig, "User-Agent": ua2})
	if resp.StatusCode != 200 || mEnt2["mfa"] != true {
		t.Fatalf("entrar2 mfa: %d %s", resp.StatusCode, raw)
	}
	resp, _, raw = st.req("POST", "/api/mfa/verificar", map[string]any{"desafio": mEnt2["desafio"], "codigo": codigos[0], "recuperacao": true, "confiar": true}, map[string]string{"Origin": orig, "User-Agent": ua2})
	if resp.StatusCode != 200 {
		t.Fatalf("verificar2 rec: %d %s", resp.StatusCode, raw)
	}
	ckConf2, _ := cookieDe(resp, "vale_confianca_0")

	// Lista dispositivos a partir do Chrome/Windows (cookie de confiança 1 presente).
	hdrConf1 := map[string]string{"Origin": orig, "Cookie": ckSess1 + "; " + ckConf1, "User-Agent": ua1}
	resp, mDisp, raw := st.req("POST", "/api/conta/dispositivos", map[string]any{}, hdrConf1)
	if resp.StatusCode != 200 {
		t.Fatalf("POST dispositivos: %d %s", resp.StatusCode, raw)
	}
	confs := mDisp["confiaveis"].([]any)
	if len(confs) != 2 {
		t.Fatalf("esperava 2 navegadores confiáveis, veio %v", confs)
	}
	c0 := confs[0].(map[string]any)
	c1 := confs[1].(map[string]any)
	if c0["atual"] != true || c0["rotulo"] != "Chrome · Windows" {
		t.Fatalf("navegador confiável atual deveria ficar no topo: %v", c0)
	}

	// Revoga individualmente o Safari/macOS (c1).
	resp, mRev, raw := st.req("POST", "/api/conta/dispositivos/confiaveis/revogar", map[string]any{"id": c1["id"]}, hdrConf1)
	if resp.StatusCode != 200 || mRev["ok"] != true || mRev["eraAtual"] != false {
		t.Fatalf("revogar confiável c1: %d %s", resp.StatusCode, raw)
	}

	// Entrar no Safari com ckConf2 agora volta a pedir MFA; Chrome com ckConf1 ainda pula MFA.
	resp, mTry2, _ := st.req("POST", "/api/entrar", map[string]any{"nome": "NinaMFA", "senha": "frase-forte-nina-mfa", "cookie": true}, map[string]string{"Origin": orig, "Cookie": ckConf2, "User-Agent": ua2})
	if resp.StatusCode != 200 || mTry2["mfa"] != true {
		t.Fatalf("Safari revogado deveria exigir MFA: %d %v", resp.StatusCode, mTry2)
	}
	resp, mTry1, _ := st.req("POST", "/api/entrar", map[string]any{"nome": "NinaMFA", "senha": "frase-forte-nina-mfa", "cookie": true}, map[string]string{"Origin": orig, "Cookie": ckConf1, "User-Agent": ua1})
	if resp.StatusCode != 200 || mTry1["mfa"] == true {
		t.Fatalf("Chrome confiável ainda válido não deveria exigir MFA: %d %v", resp.StatusCode, mTry1)
	}
	ckSess1Novo, _ := cookieDe(resp, "vale_0")

	// Revoga o navegador confiável atual (c0) → resposta apaga o cookie de confiança.
	hdrConf1Novo := map[string]string{"Origin": orig, "Cookie": ckSess1Novo + "; " + ckConf1, "User-Agent": ua1}
	resp, mRevAtual, raw := st.req("POST", "/api/conta/dispositivos/confiaveis/revogar", map[string]any{"id": c0["id"]}, hdrConf1Novo)
	if resp.StatusCode != 200 || mRevAtual["eraAtual"] != true {
		t.Fatalf("revogar confiável atual: %d %s", resp.StatusCode, raw)
	}
	_, scConf := cookieDe(resp, "vale_confianca_0")
	if !strings.Contains(scConf, "Max-Age=0") {
		t.Fatalf("deveria limpar cookie de confiança atual: %q", scConf)
	}

	// Autoriza e desconecta um app OAuth para validar registro na trilha de segurança.
	st.avancar(time.Minute)
	resp, _, raw = st.req("POST", "/api/mfa/confirmar", map[string]any{"codigo": st.codigoAgora(segredo)}, hdrConf1Novo)
	if resp.StatusCode != 200 {
		t.Fatalf("step-up confirmar: %d %s", resp.StatusCode, raw)
	}
	regResp, err := st.srv.oauth.Registrar(map[string]any{
		"client_name":   "RoboDoVale",
		"redirect_uris": []any{"https://cliente.exemplo.com/cb"},
	})
	if err != nil {
		t.Fatalf("oauth registrar: %v", err)
	}
	cid := regResp["client_id"].(string)
	verifier := "verificador-pkce-super-seguro-de-teste-1234567890"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	authURL, err := st.srv.oauth.Autorizar(url.Values{
		"client_id":             {cid},
		"redirect_uri":          {"https://cliente.exemplo.com/cb"},
		"response_type":         {"code"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"scope":                 {"vale:ler"},
	})
	if err != nil {
		t.Fatalf("oauth autorizar: %v", err)
	}
	uAuth, _ := url.Parse(authURL)
	pid := uAuth.Query().Get("pedido")
	resp, mCons, raw := st.req("POST", "/api/oauth/consentir", map[string]any{"pedido": pid, "sim": true}, hdrConf1Novo)
	if resp.StatusCode != 200 {
		t.Fatalf("oauth consentir: %d %s", resp.StatusCode, raw)
	}
	uIr, _ := url.Parse(mCons["ir"].(string))
	code := uIr.Query().Get("code")
	if _, err := st.srv.oauth.Trocar(url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {cid},
		"code":          {code},
		"redirect_uri":  {"https://cliente.exemplo.com/cb"},
		"code_verifier": {verifier},
	}); err != nil {
		t.Fatalf("oauth trocar: %v", err)
	}
	resp, mApps, _ := st.req("POST", "/api/oauth/conectados", map[string]any{}, hdrConf1Novo)
	if resp.StatusCode != 200 {
		t.Fatalf("oauth conectados: %d", resp.StatusCode)
	}
	appID := int(mApps["aplicativos"].([]any)[0].(map[string]any)["id"].(float64))
	resp, _, raw = st.req("POST", "/api/oauth/desconectar", map[string]any{"id": appID}, hdrConf1Novo)
	if resp.StatusCode != 200 {
		t.Fatalf("oauth desconectar: %d %s", resp.StatusCode, raw)
	}

	// Conferir toda a trilha registrada.
	resp, mAtv, raw := st.req("POST", "/api/conta/seguranca/atividade", map[string]any{"limite": 30}, hdrConf1Novo)
	if resp.StatusCode != 200 {
		t.Fatalf("POST atividade: %d %s", resp.StatusCode, raw)
	}
	vistos := map[string]bool{}
	for _, ev := range mAtv["eventos"].([]any) {
		em := ev.(map[string]any)
		vistos[em["tipo"].(string)] = true
	}
	for _, esperado := range []string{
		jogo.EventoMFAAtivado,
		jogo.EventoDispositivoConfiavelNovo,
		jogo.EventoMFARecuperacaoUsado,
		jogo.EventoDispositivoConfiavelRevog,
		jogo.EventoOAuthAutorizado,
		jogo.EventoOAuthRevogado,
	} {
		if !vistos[esperado] {
			t.Errorf("evento %q ausente na trilha de segurança: %v", esperado, vistos)
		}
	}
}
