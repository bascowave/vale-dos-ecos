package transporte

// Rotas HTTP de e-mail opcional verificado e recuperação de senha por link de uso único.

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

const (
	prazoVerificarEmail int64 = 30 * 60_000 // 30 min
	prazoRecuperarSenha int64 = 15 * 60_000 // 15 min
	limiteEmailIP             = 10
	limiteEmailAlvo           = 5
)

const (
	msgVerificacaoNeutra = "Se esse endereço puder ser usado, enviamos um link de confirmação."
	msgRecuperacaoNeutra = "Se houver uma conta com e-mail verificado para esses dados, enviamos um link de recuperação."
)

func (s *Servidor) emailAtivo() bool {
	return s.email != nil && s.urlPublica != ""
}

// enfileirarVerificacaoCadastro cria e enfileira o link de confirmação de e-mail opcional
// informado durante /api/registrar, sem revelar se o endereço já está em uso por outra conta.
func (s *Servidor) enfileirarVerificacaoCadastro(req *http.Request, conta int64, nome, emailNorm string) {
	if emailNorm == "" || !s.emailAtivo() {
		return
	}
	if s.excedeu(req, "email_ver", limiteEmailIP) {
		return
	}
	if s.banco.EmailVerificadoEmUso(emailNorm, conta) {
		return
	}
	tok, err := s.banco.CriarTokenRecuperacao(conta, jogo.TipoVerificarEmail, emailNorm, prazoVerificarEmail)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao criar token de verificação no cadastro: %v\n", err)
		return
	}
	link := s.urlPublica + "/recuperar#verificar=" + tok
	s.enfileirarEmail(MontarEmailVerificacao(nome, emailNorm, link), "verificação")
}

func (s *Servidor) apiEmailIniciar(w http.ResponseWriter, req *http.Request, token string, conta int64) {
	if !s.exigirStepUp(w, conta, token, "Confirme o código do autenticador para definir ou alterar o e-mail de recuperação.") {
		return
	}
	if !s.emailAtivo() {
		erroJSON(w, 404, "A confirmação de e-mail não está ligada neste servidor.")
		return
	}
	chaveConta := "email_ver|" + strconv.FormatInt(conta, 10)
	if s.excedeu(req, "email_ver", limiteEmailIP) || s.porNome.Excedeu(chaveConta, limiteEmailAlvo) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	emailRaw, _ := j["email"].(string)
	emailNorm, okEmail := jogo.NormalizarEmail(emailRaw)
	if !okEmail {
		erroJSON(w, 400, "Informe um endereço de e-mail válido.")
		return
	}
	nomeDono, okNome := s.banco.NomeDaConta(conta)
	if !okNome {
		erroJSON(w, 401, "Entre de novo.")
		return
	}
	est, err := s.banco.EstadoAcesso(conta)
	if err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	if est.Email != "" && est.Email == emailNorm {
		erroJSON(w, 400, "Esse e-mail já está confirmado nesta conta.")
		return
	}
	if est.TemSenha {
		senhaAtual, _ := j["senhaAtual"].(string)
		if _, ok := s.confirmarSenhaAtual(w, req, conta, senhaAtual); !ok {
			return
		}
	}

	// Não vaza se o e-mail já pertence a outra conta (envio assíncrono evita oráculo de tempo).
	if s.banco.EmailVerificadoEmUso(emailNorm, conta) {
		responderJSON(w, 200, map[string]any{"ok": true, "mensagem": msgVerificacaoNeutra})
		return
	}
	tok, err := s.banco.CriarTokenRecuperacao(conta, jogo.TipoVerificarEmail, emailNorm, prazoVerificarEmail)
	if err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	link := s.urlPublica + "/recuperar#verificar=" + tok
	s.enfileirarEmail(MontarEmailVerificacao(nomeDono, emailNorm, link), "verificação")
	responderJSON(w, 200, map[string]any{"ok": true, "mensagem": msgVerificacaoNeutra})
}

func (s *Servidor) apiEmailConfirmar(w http.ResponseWriter, req *http.Request) {
	if s.excedeu(req, "email_conf", s.cfg.LimiteContas) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	tok, _ := j["token"].(string)
	tok = strings.TrimSpace(tok)
	if tok == "" || len(tok) > 128 {
		erroJSON(w, 400, "Link de confirmação inválido.")
		return
	}
	conta, email, err := s.banco.ConfirmarVerificacaoEmail(tok)
	if errors.Is(err, jogo.ErrTokenRecuperacaoInvalid) {
		erroJSON(w, 410, "Este link venceu ou já foi usado. Peça um novo em Perfil → Conta.")
		return
	}
	if errors.Is(err, jogo.ErrEmailEmUso) {
		erroJSON(w, 409, "Esse e-mail já está confirmado em outra conta.")
		return
	}
	if err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	s.registrarSeguranca(conta, jogo.EventoEmailVerificado, s.rotuloDispositivo(req))
	responderJSON(w, 200, map[string]any{"ok": true, "email": email})
}

func (s *Servidor) apiEmailRemover(w http.ResponseWriter, req *http.Request, token string, conta int64) {
	if !s.exigirStepUp(w, conta, token, "Confirme o código do autenticador para remover o e-mail de recuperação.") {
		return
	}
	if s.excedeu(req, "email_rem", limiteEmailIP) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	temSenha, errSenha := s.banco.ContaTemSenha(conta)
	if errSenha != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	if temSenha {
		senhaAtual, _ := j["senhaAtual"].(string)
		if _, ok := s.confirmarSenhaAtual(w, req, conta, senhaAtual); !ok {
			return
		}
	}
	if err := s.banco.RemoverEmailVerificado(conta); err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	responderJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Servidor) apiRecuperarPedir(w http.ResponseWriter, req *http.Request) {
	if !s.emailAtivo() {
		erroJSON(w, 404, "A recuperação por e-mail não está ligada neste servidor.")
		return
	}
	if s.excedeu(req, "rec_pedir", limiteEmailIP) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	ident, _ := j["identificador"].(string)
	ident = strings.TrimSpace(ident)
	if ident == "" || len(ident) > 254 {
		erroJSON(w, 400, "Informe o nome do personagem ou o e-mail verificado.")
		return
	}

	// Resposta neutra sempre igual para nunca revelar se a conta ou o e-mail existem.
	responderNeutro := func() {
		responderJSON(w, 200, map[string]any{"ok": true, "mensagem": msgRecuperacaoNeutra})
	}

	var conta int64
	var nome, emailDest string
	if strings.Contains(ident, "@") {
		if id, n, ok := s.banco.ContaPorEmailVerificado(ident); ok {
			conta = id
			nome = n
			emailDest, _ = jogo.NormalizarEmail(ident)
		}
	} else {
		if id, ok := s.banco.ContaPorNome(ident); ok {
			if est, err := s.banco.EstadoAcesso(id); err == nil && est.Email != "" && est.EmailVerificadoEm > 0 {
				conta = id
				nome, _ = s.banco.NomeDaConta(id)
				emailDest = est.Email
			}
		}
	}
	if conta == 0 || emailDest == "" {
		responderNeutro()
		return
	}
	chaveAlvo := "rec_alvo|" + strconv.FormatInt(conta, 10)
	if s.porNome.Excedeu(chaveAlvo, limiteEmailAlvo) {
		responderNeutro()
		return
	}
	tok, err := s.banco.CriarTokenRecuperacao(conta, jogo.TipoRecuperarSenha, emailDest, prazoRecuperarSenha)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao criar token de recuperação: %v\n", err)
		responderNeutro()
		return
	}
	link := s.urlPublica + "/recuperar#redefinir=" + tok
	s.enfileirarEmail(MontarEmailRecuperacao(nome, emailDest, link), "recuperação")
	responderNeutro()
}

func (s *Servidor) apiRecuperarRedefinir(w http.ResponseWriter, req *http.Request, origem string) {
	if s.excedeu(req, "rec_redef", s.cfg.LimiteContas) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	tok, _ := j["token"].(string)
	tok = strings.TrimSpace(tok)
	novaSenha, okNova := j["novaSenha"].(string)
	if tok == "" || len(tok) > 128 || !okNova || novaSenha == "" || utf8.RuneCountInString(novaSenha) > 200 {
		erroJSON(w, 400, "Informe o link de recuperação e a nova senha.")
		return
	}

	// Consulta antes de consumir para não queimar o link se a nova senha for fraca ou vazada.
	info, okTok := s.banco.ConsultarTokenRecuperacao(tok, jogo.TipoRecuperarSenha)
	if !okTok {
		erroJSON(w, 410, "Este link venceu ou já foi usado. Peça um novo link de recuperação.")
		return
	}
	nomeDono, _ := s.banco.NomeDaConta(info.Conta)
	if ruim := SenhaRuim(novaSenha, nomeDono); ruim != "" {
		erroJSON(w, 400, ruim)
		return
	}
	if vazada := s.verificarSenhaVazada(req.Context(), novaSenha); vazada != "" {
		erroJSON(w, 400, vazada)
		return
	}

	conta, nome, err := s.banco.RedefinirSenhaComToken(tok, novaSenha)
	if errors.Is(err, jogo.ErrOcupado) {
		erroJSON(w, 503, "Muita gente entrando agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
		return
	}
	if errors.Is(err, jogo.ErrTokenRecuperacaoInvalid) {
		erroJSON(w, 410, "Este link venceu ou já foi usado. Peça um novo link de recuperação.")
		return
	}
	if err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}

	// Expulsa imediatamente todas as abas WebSocket da conta, invalida desafios MFA/códigos OAuth pendentes
	// e dispensa agentes ativos (RedefinirSenhaComToken já revogou sessões, dispositivos, chaves eco_ e OAuth).
	s.rede.EncerrarSessoesDaConta(conta, "")
	s.mfa.RevogarDesafiosDaConta(conta)
	if s.oauth != nil {
		s.oauth.RevogarPendentesDaConta(conta)
	}
	s.mundo.Travar()
	if p := s.mundo.Jogadores[conta]; p != nil {
		s.mundo.DispensarAgente(p)
	}
	s.mundo.Destravar()
	s.mcp.AcordarConta(conta)
	s.porNome.Esquecer(chaveLoginNome(nome))
	s.porNome.Esquecer("senha|" + strconv.FormatInt(conta, 10))
	s.registrarSeguranca(conta, jogo.EventoSenhaRecuperada, s.rotuloDispositivo(req))
	if origem == "propria" && s.cookies.LerConfianca(req) != "" {
		adicionarCookies(w, s.cookies.ApagarConfianca(req))
	}
	responderJSON(w, 200, map[string]any{"ok": true, "nome": nome})
}
