// mfa.go — rotas HTTP de autenticação em dois fatores (login em duas etapas,
// navegador confiável por 30 dias, step-up de 5 min em ações sensíveis e gestão de MFA).

package transporte

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

const maxTamCodigoMFA = 64

func adicionarCookies(w http.ResponseWriter, cookies ...string) {
	for _, sc := range cookies {
		if sc != "" {
			w.Header().Add("Set-Cookie", sc)
		}
	}
}

func (s *Servidor) agoraMs() int64 {
	if s.agoraFn != nil {
		return s.agoraFn()
	}
	return time.Now().UnixMilli()
}

func (s *Servidor) agoraTime() time.Time {
	return time.UnixMilli(s.agoraMs())
}

func (s *Servidor) responderErroConsultaMFA(w http.ResponseWriter) {
	erroJSON(w, http.StatusServiceUnavailable, "Não foi possível verificar a autenticação em duas etapas agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
}

// precisaStepUp diz se a conta tem MFA ativo e a sessão atual não tem confirmação recente (5 min).
func (s *Servidor) precisaStepUp(conta int64, token string) (bool, error) {
	ativo, err := s.banco.TemMFAAtivo(conta)
	if err != nil {
		return false, err
	}
	if !ativo {
		return false, nil
	}
	return !s.banco.SessaoMFARecente(token, s.agoraMs(), jogo.MFAJanelaStepUpMs), nil
}

// exigirStepUp responde 403 com mfaNecessario=true quando a ação sensível exige confirmação recente de MFA,
// ou 503 em caso de falha na consulta do estado de MFA (fail-closed).
// Devolve true se a ação pode seguir.
func (s *Servidor) exigirStepUp(w http.ResponseWriter, conta int64, token, msg string) bool {
	precisa, err := s.precisaStepUp(conta, token)
	if err != nil {
		s.responderErroConsultaMFA(w)
		return false
	}
	if !precisa {
		return true
	}
	responderJSON(w, http.StatusForbidden, map[string]any{
		"erro":          msg,
		"mfaNecessario": true,
	})
	return false
}

// verificarCodigoMFA valida um código TOTP ou de recuperação para a conta.
func (s *Servidor) verificarCodigoMFA(conta int64, codigo string, forcarRecuperacao bool) (bool, error) {
	if forcarRecuperacao {
		ok, err := s.banco.ConsumirCodigoRecuperacao(conta, codigo, s.agoraMs())
		if err != nil {
			return false, err
		}
		if !ok {
			return false, jogo.ErrMFACodigoInvalido
		}
		return true, nil
	}
	if _, ok := jogo.NormalizarCodigoTOTP(codigo); ok {
		valido, err := s.banco.VerificarTOTP(conta, codigo, s.cofreMFA, s.agoraTime())
		if err != nil {
			return false, err
		}
		if !valido {
			return false, jogo.ErrMFACodigoInvalido
		}
		return false, nil
	}
	if _, ok := jogo.NormalizarCodigoRecuperacao(codigo); ok {
		okRec, err := s.banco.ConsumirCodigoRecuperacao(conta, codigo, s.agoraMs())
		if err != nil {
			return false, err
		}
		if !okRec {
			return false, jogo.ErrMFACodigoInvalido
		}
		return true, nil
	}
	return false, jogo.ErrMFACodigoInvalido
}

func (s *Servidor) responderErroMFA(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, jogo.ErrMFASemCofre):
		erroJSON(w, http.StatusServiceUnavailable, "A verificação em duas etapas não está disponível neste servidor.")
	case errors.Is(err, jogo.ErrMFADesafioInvalido):
		erroJSON(w, http.StatusGone, "O prazo para confirmar acabou. Entre de novo com nome e senha.")
	case errors.Is(err, jogo.ErrMFAMuitasTentativas):
		erroJSON(w, http.StatusTooManyRequests, "Muitas tentativas no autenticador. Espere alguns minutos.", map[string]string{"retry-after": "600"})
	case errors.Is(err, jogo.ErrMFACodigoReutilizado):
		erroJSON(w, http.StatusUnauthorized, "Esse código já foi usado. Espere o próximo no aplicativo.")
	case errors.Is(err, jogo.ErrMFACodigoInvalido):
		erroJSON(w, http.StatusUnauthorized, "Código inválido. Confira e tente de novo.")
	case errors.Is(err, jogo.ErrMFAJaAtivo):
		erroJSON(w, http.StatusConflict, "A verificação em duas etapas já está ativa.")
	case errors.Is(err, jogo.ErrMFANaoAtivo):
		erroJSON(w, http.StatusBadRequest, "A verificação em duas etapas não está ativa.")
	case errors.Is(err, jogo.ErrMFACadastroPendenteAusente):
		erroJSON(w, http.StatusBadRequest, "Nenhum cadastro de autenticador em andamento. Comece de novo.")
	default:
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
	}
}

// entrarComMFA conduz o segundo passo do login em /api/entrar para contas com MFA ativo.
// Navegador confiável (30 dias) pula o segundo fator apenas na entrada e cria sessão sem mfa_em.
func (s *Servidor) entrarComMFA(w http.ResponseWriter, req *http.Request, conta int64, querCookie bool, origem string) {
	s.entrarComMFAOpcoes(w, req, conta, querCookie, origem, false, false)
}

func (s *Servidor) entrarComMFAComEstado(w http.ResponseWriter, req *http.Request, conta int64, querCookie bool, origem string, incluirEstado bool) {
	s.entrarComMFAOpcoes(w, req, conta, querCookie, origem, incluirEstado, false)
}

func (s *Servidor) entrarComMFAOpcoes(w http.ResponseWriter, req *http.Request, conta int64, querCookie bool, origem string, incluirEstado bool, temporaria bool) {
	podeConfiar := querCookie && origem == "propria"
	now := s.agoraMs()

	if podeConfiar {
		if tokConf := s.cookies.LerConfianca(req); tokConf != "" {
			if okConf, err := s.banco.ValidarDispositivoConfiavel(conta, tokConf, now); err == nil && okConf {
				voltou, err := s.banco.CancelarExclusao(conta)
				if err != nil {
					erroJSON(w, http.StatusInternalServerError, "Erro interno.")
					return
				}
				if voltou {
					s.registrarSeguranca(conta, jogo.EventoExclusaoCancelada, s.rotuloDispositivo(req))
				}
				nomeDono, _ := s.banco.NomeDaConta(conta)
				setCookie, err := s.abrirSessaoComMFA(w, req, conta, 0)
				if err != nil {
					erroJSON(w, http.StatusInternalServerError, "Erro interno.")
					return
				}
				adicionarCookies(w, setCookie)
				resp := map[string]any{"nome": nomeDono, "voltou": voltou}
				if incluirEstado {
					resp["estado"] = "entrou"
				}
				responderJSON(w, http.StatusOK, resp)
				return
			}
		}
	}

	if s.cofreMFA == nil {
		s.responderErroMFA(w, jogo.ErrMFASemCofre)
		return
	}
	desafio, err := s.mfa.CriarDesafio(jogo.DesafioMFA{
		Conta:      conta,
		Finalidade: "login",
		Cookie:     podeConfiar,
		Temporaria: temporaria && !podeConfiar,
	})
	if err != nil {
		s.responderErroMFA(w, err)
		return
	}
	nomeDono, _ := s.banco.NomeDaConta(conta)
	resp := map[string]any{
		"mfa":              true,
		"nome":             nomeDono,
		"desafio":          desafio,
		"podeConfiar":      podeConfiar,
		"exclusaoPendente": s.banco.ExclusaoMarcada(conta),
	}
	if incluirEstado {
		resp["estado"] = "mfa"
	}
	responderJSON(w, http.StatusOK, resp)
}

// verificarMFALogin conclui a etapa 2 de /api/entrar em POST /api/mfa/verificar.
func (s *Servidor) verificarMFALogin(w http.ResponseWriter, req *http.Request, origem string) {
	if s.excedeu(req, "mfa", s.cfg.LimiteContas) {
		erroJSON(w, http.StatusTooManyRequests, "Muitas tentativas no autenticador. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, http.StatusRequestEntityTooLarge, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, http.StatusBadRequest, "JSON inválido.")
		}
		return
	}
	desafio, _ := j["desafio"].(string)
	codigo, _ := j["codigo"].(string)
	forcarRec, _ := j["recuperacao"].(bool)
	confiar, _ := j["confiar"].(bool)
	if desafio == "" || strings.TrimSpace(codigo) == "" || len(codigo) > maxTamCodigoMFA {
		erroJSON(w, http.StatusBadRequest, "Informe o código do autenticador.")
		return
	}

	var usouRec bool
	d, err := s.mfa.ExecutarDesafio(desafio, func(d jogo.DesafioMFA) error {
		if d.Finalidade != "login" {
			return jogo.ErrMFADesafioInvalido
		}
		rec, verr := s.verificarCodigoMFA(d.Conta, codigo, forcarRec)
		if verr != nil {
			return verr
		}
		usouRec = rec
		return nil
	})
	if err != nil {
		s.responderErroMFA(w, err)
		return
	}

	voltou, err := s.banco.CancelarExclusao(d.Conta)
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
		return
	}
	rotulo := s.rotuloDispositivo(req)
	if voltou {
		s.registrarSeguranca(d.Conta, jogo.EventoExclusaoCancelada, rotulo)
	}
	nomeDono, _ := s.banco.NomeDaConta(d.Conta)
	now := s.agoraMs()

	resp := map[string]any{"nome": nomeDono, "voltou": voltou}
	if usouRec {
		resp["usouRecuperacao"] = true
		detRec := rotulo
		if st, err := s.banco.StatusMFA(d.Conta, now); err == nil {
			resp["codigosRestantes"] = st.CodigosRestantes
			detRec = strconv.Itoa(st.CodigosRestantes) + " restantes · " + rotulo
		}
		s.registrarSeguranca(d.Conta, jogo.EventoMFARecuperacaoUsado, detRec)
	}

	if d.Cookie && origem == "propria" {
		setSess, err := s.abrirSessaoComMFA(w, req, d.Conta, now)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, "Erro interno.")
			return
		}
		var setConf string
		if confiar {
			if tokConf, _, err := s.banco.CriarDispositivoConfiavelComRotulo(d.Conta, rotulo, now); err == nil {
				setConf = s.cookies.EscreverConfianca(req, tokConf, jogo.MFADiasDispositivo*86_400)
				s.registrarSeguranca(d.Conta, jogo.EventoDispositivoConfiavelNovo, rotulo)
			}
		}
		adicionarCookies(w, setSess, setConf)
		responderJSON(w, http.StatusOK, resp)
		return
	}

	var token string
	if d.Temporaria {
		token, err = s.banco.CriarSessaoTemporaria(d.Conta, now, rotulo, now, ttlSessaoTemporariaMs)
	} else {
		token, err = s.banco.CriarSessaoDetalhada(d.Conta, now, rotulo, now)
	}
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
		return
	}
	resp["token"] = token
	responderJSON(w, http.StatusOK, resp)
}

// concluirExclusaoDesafio finaliza a exclusão de conta após o desafio MFA (útil no /excluir-conta público).
func (s *Servidor) concluirExclusaoDesafio(w http.ResponseWriter, req *http.Request, j map[string]any, origem string) {
	desafio, _ := j["desafio"].(string)
	codigo, _ := j["codigo"].(string)
	forcarRec, _ := j["recuperacao"].(bool)
	if desafio == "" || strings.TrimSpace(codigo) == "" || len(codigo) > maxTamCodigoMFA {
		erroJSON(w, http.StatusBadRequest, "Informe o código do autenticador.")
		return
	}
	d, err := s.mfa.ExecutarDesafio(desafio, func(d jogo.DesafioMFA) error {
		if d.Finalidade != "excluir" {
			return jogo.ErrMFADesafioInvalido
		}
		_, verr := s.verificarCodigoMFA(d.Conta, codigo, forcarRec)
		return verr
	})
	if err != nil {
		s.responderErroMFA(w, err)
		return
	}
	s.concluirExclusaoConta(w, req, d.Conta, origem)
}

// excluirContaAposSenha verifica step-up ou código MFA quando a conta tem MFA ativo antes de agendar a exclusão.
func (s *Servidor) excluirContaAposSenha(w http.ResponseWriter, req *http.Request, conta int64, j map[string]any, origem string) {
	ativo, err := s.banco.TemMFAAtivo(conta)
	if err != nil {
		s.responderErroConsultaMFA(w)
		return
	}
	if ativo {
		sessToken, daqui, temSessao := s.sessao(req)
		stepUpOK := temSessao && daqui == conta && s.banco.SessaoMFARecente(sessToken, s.agoraMs(), jogo.MFAJanelaStepUpMs)
		if !stepUpOK {
			codigo, _ := j["codigo"].(string)
			if strings.TrimSpace(codigo) != "" {
				if len(codigo) > maxTamCodigoMFA {
					erroJSON(w, http.StatusBadRequest, "Código inválido.")
					return
				}
				forcarRec, _ := j["recuperacao"].(bool)
				if verr := s.mfa.ExecutarValidacaoConta(conta, func() error {
					_, e := s.verificarCodigoMFA(conta, codigo, forcarRec)
					return e
				}); verr != nil {
					s.responderErroMFA(w, verr)
					return
				}
			} else {
				if s.cofreMFA == nil {
					s.responderErroMFA(w, jogo.ErrMFASemCofre)
					return
				}
				desafio, err := s.mfa.CriarDesafio(jogo.DesafioMFA{
					Conta:      conta,
					Finalidade: "excluir",
				})
				if err != nil {
					s.responderErroMFA(w, err)
					return
				}
				responderJSON(w, http.StatusForbidden, map[string]any{
					"erro":          "Confirme o código do autenticador para excluir a conta.",
					"mfaNecessario": true,
					"desafio":       desafio,
				})
				return
			}
		}
	}
	s.concluirExclusaoConta(w, req, conta, origem)
}

func (s *Servidor) concluirExclusaoConta(w http.ResponseWriter, req *http.Request, conta int64, origem string) {
	_, daqui, temSessao := s.sessao(req)
	em, err := s.rede.DesativarConta(conta, s.agoraMs()+jogo.PrazoExclusao)
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, "Não foi possível excluir a conta agora. Nada mudou; tente de novo.")
		return
	}
	s.registrarSeguranca(conta, jogo.EventoExclusaoAgendada, s.rotuloDispositivo(req))
	if temSessao && daqui == conta && origem == "propria" {
		var conf string
		if s.cookies.LerConfianca(req) != "" {
			conf = s.cookies.ApagarConfianca(req)
		}
		adicionarCookies(w, s.cookies.Apagar(req), conf)
	}
	responderJSON(w, http.StatusOK, map[string]any{"ok": true, "apagaEm": em})
}

// apiMFA trata as rotas autenticadas sob /api/mfa/*.
func (s *Servidor) apiMFA(w http.ResponseWriter, req *http.Request, rota, token string, conta int64, origem string) {
	switch rota {
	case "/api/mfa/status":
		now := s.agoraMs()
		st, err := s.banco.StatusMFA(conta, now)
		if err != nil {
			s.responderErroConsultaMFA(w)
			return
		}
		stepUpAtivo := false
		stepUpRestaSeg := 0
		if st.Ativo {
			if mfaEm, ok := s.banco.SessaoMFAEm(token); ok {
				restaMs := jogo.MFAJanelaStepUpMs - (now - mfaEm)
				if restaMs > 0 && mfaEm <= now+60_000 {
					stepUpAtivo = true
					stepUpRestaSeg = int((restaMs + 999) / 1000)
				}
			}
		}
		temSenha, errSenha := s.banco.ContaTemSenha(conta)
		if errSenha != nil {
			erroJSON(w, http.StatusInternalServerError, "Erro interno.")
			return
		}
		responderJSON(w, http.StatusOK, map[string]any{
			"disponivel":         s.cofreMFA != nil,
			"ativo":              st.Ativo,
			"pendente":           st.Pendente,
			"ativadoEm":          st.AtivadoEm,
			"codigosRestantes":   st.CodigosRestantes,
			"dispositivosAtivos": st.DispositivosAtivos,
			"sessoesAtivas":      st.SessoesAtivas,
			"stepUpAtivo":        stepUpAtivo,
			"stepUpRestaSeg":     stepUpRestaSeg,
			"temSenha":           temSenha,
		})

	case "/api/mfa/iniciar":
		s.iniciarCadastroMFA(w, req, conta)

	case "/api/mfa/ativar":
		s.ativarCadastroMFA(w, req, token, conta)

	case "/api/mfa/confirmar":
		s.confirmarStepUpMFA(w, req, token, conta)

	case "/api/mfa/codigos/regenerar":
		s.regenerarCodigosMFA(w, req, token, conta)

	case "/api/mfa/desativar":
		s.desativarMFA(w, req, token, conta, origem)

	case "/api/mfa/dispositivos/revogar":
		if s.excedeu(req, "dispositivos", s.cfg.LimiteContas) {
			erroJSON(w, http.StatusTooManyRequests, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
			return
		}
		removidos, err := s.banco.RevogarTodosDispositivosConfiaveis(conta)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, "Erro interno.")
			return
		}
		if removidos > 0 {
			s.registrarSeguranca(conta, jogo.EventoDispositivosConfiaveisRevog, s.rotuloDispositivo(req))
		}
		if len(req.Header.Values("Authorization")) == 0 && origem == "propria" && s.cookies.LerConfianca(req) != "" {
			adicionarCookies(w, s.cookies.ApagarConfianca(req))
		}
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "removidos": removidos})

	default:
		erroJSON(w, http.StatusNotFound, "Não existe.")
	}
}

func (s *Servidor) confirmarSenhaAtual(w http.ResponseWriter, req *http.Request, conta int64, senhaAtual string) (string, bool) {
	chaveConta := "senha|" + strconv.FormatInt(conta, 10)
	ipExcedeu := s.excedeu(req, "senha", s.cfg.LimiteContas)
	contaExcedeu := s.porNome.Excedeu(chaveConta, limiteSenhaConta)
	if ipExcedeu || contaExcedeu {
		erroJSON(w, http.StatusTooManyRequests, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return "", false
	}
	if senhaAtual == "" || utf8.RuneCountInString(senhaAtual) > 200 {
		erroJSON(w, http.StatusBadRequest, "Informe sua senha atual.")
		return "", false
	}
	nomeDono, okNome := s.banco.NomeDaConta(conta)
	if !okNome {
		erroJSON(w, http.StatusUnauthorized, "Entre de novo.")
		return "", false
	}
	idConf, okSenha, aerr := s.banco.ConferirSenha(nomeDono, senhaAtual)
	if errors.Is(aerr, jogo.ErrOcupado) {
		erroJSON(w, http.StatusServiceUnavailable, "Muita gente entrando agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
		return "", false
	}
	if aerr != nil {
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
		return "", false
	}
	if !okSenha || idConf != conta {
		erroJSON(w, http.StatusUnauthorized, "A senha atual não confere.")
		return "", false
	}
	s.porNome.Esquecer(chaveConta)
	s.porNome.Esquecer(chaveLoginNome(nomeDono))
	return nomeDono, true
}

func (s *Servidor) iniciarCadastroMFA(w http.ResponseWriter, req *http.Request, conta int64) {
	if s.cofreMFA == nil {
		s.responderErroMFA(w, jogo.ErrMFASemCofre)
		return
	}
	ativo, err := s.banco.TemMFAAtivo(conta)
	if err != nil {
		s.responderErroConsultaMFA(w)
		return
	}
	if ativo {
		s.responderErroMFA(w, jogo.ErrMFAJaAtivo)
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, http.StatusRequestEntityTooLarge, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, http.StatusBadRequest, "JSON inválido.")
		}
		return
	}
	temSenha, errSenha := s.banco.ContaTemSenha(conta)
	if errSenha != nil {
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
		return
	}
	var nomeDono string
	if temSenha {
		senhaAtual, _ := j["senhaAtual"].(string)
		var ok bool
		nomeDono, ok = s.confirmarSenhaAtual(w, req, conta, senhaAtual)
		if !ok {
			return
		}
	} else {
		var okNome bool
		nomeDono, okNome = s.banco.NomeDaConta(conta)
		if !okNome {
			erroJSON(w, http.StatusUnauthorized, "Entre de novo.")
			return
		}
	}
	cad, err := s.banco.IniciarCadastroMFAEm(conta, nomeDono, jogo.TOTPIssuerPadrao, s.cofreMFA, s.agoraMs())
	if err != nil {
		s.responderErroMFA(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"segredo":   cad.Segredo,
		"uri":       cad.URI,
		"qrDataUri": cad.QRDataURI,
	})
}

func (s *Servidor) ativarCadastroMFA(w http.ResponseWriter, req *http.Request, token string, conta int64) {
	if s.cofreMFA == nil {
		s.responderErroMFA(w, jogo.ErrMFASemCofre)
		return
	}
	if s.excedeu(req, "mfa", s.cfg.LimiteContas) || s.mfa.ContaBloqueada(conta) {
		s.responderErroMFA(w, jogo.ErrMFAMuitasTentativas)
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, http.StatusRequestEntityTooLarge, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, http.StatusBadRequest, "JSON inválido.")
		}
		return
	}
	codigo, _ := j["codigo"].(string)
	if strings.TrimSpace(codigo) == "" || len(codigo) > maxTamCodigoMFA {
		erroJSON(w, http.StatusBadRequest, "Informe o código de 6 dígitos do aplicativo.")
		return
	}
	var codigos []string
	err = s.mfa.ExecutarValidacaoConta(conta, func() error {
		var cerr error
		codigos, cerr = s.banco.ConfirmarCadastroMFA(conta, codigo, s.cofreMFA, s.agoraTime())
		return cerr
	})
	if err != nil {
		s.responderErroMFA(w, err)
		return
	}
	now := s.agoraMs()
	_, _ = s.banco.MarcarSessaoMFA(token, now)
	// Revoga demais sessões pré-MFA para que um invasor com cookie antigo não permaneça autenticado.
	if _, errRev := s.banco.RevogarOutrasSessoes(conta, token); errRev == nil {
		s.rede.EncerrarSessoesDaConta(conta, token)
	}
	s.registrarSeguranca(conta, jogo.EventoMFAAtivado, s.rotuloDispositivo(req))
	responderJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"codigos":   codigos,
		"ativadoEm": now,
	})
}

func (s *Servidor) confirmarStepUpMFA(w http.ResponseWriter, req *http.Request, token string, conta int64) {
	if s.excedeu(req, "mfa", s.cfg.LimiteContas) || s.mfa.ContaBloqueada(conta) {
		s.responderErroMFA(w, jogo.ErrMFAMuitasTentativas)
		return
	}
	ativo, err := s.banco.TemMFAAtivo(conta)
	if err != nil {
		s.responderErroConsultaMFA(w)
		return
	}
	if !ativo {
		s.responderErroMFA(w, jogo.ErrMFANaoAtivo)
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, http.StatusRequestEntityTooLarge, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, http.StatusBadRequest, "JSON inválido.")
		}
		return
	}
	codigo, _ := j["codigo"].(string)
	forcarRec, _ := j["recuperacao"].(bool)
	if strings.TrimSpace(codigo) == "" || len(codigo) > maxTamCodigoMFA {
		erroJSON(w, http.StatusBadRequest, "Informe o código do autenticador.")
		return
	}
	var usouRec bool
	err = s.mfa.ExecutarValidacaoConta(conta, func() error {
		var verr error
		usouRec, verr = s.verificarCodigoMFA(conta, codigo, forcarRec)
		return verr
	})
	if err != nil {
		s.responderErroMFA(w, err)
		return
	}
	now := s.agoraMs()
	if _, err := s.banco.MarcarSessaoMFA(token, now); err != nil {
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
		return
	}
	resp := map[string]any{
		"ok":           true,
		"mfaEm":        now,
		"validoPorSeg": int(jogo.MFAJanelaStepUpMs / 1000),
	}
	if usouRec {
		resp["usouRecuperacao"] = true
		detRec := s.rotuloDispositivo(req)
		if st, err := s.banco.StatusMFA(conta, now); err == nil {
			resp["codigosRestantes"] = st.CodigosRestantes
			detRec = strconv.Itoa(st.CodigosRestantes) + " restantes · " + detRec
		}
		s.registrarSeguranca(conta, jogo.EventoMFARecuperacaoUsado, detRec)
	}
	responderJSON(w, http.StatusOK, resp)
}

func (s *Servidor) regenerarCodigosMFA(w http.ResponseWriter, req *http.Request, token string, conta int64) {
	ativo, err := s.banco.TemMFAAtivo(conta)
	if err != nil {
		s.responderErroConsultaMFA(w)
		return
	}
	if !ativo {
		s.responderErroMFA(w, jogo.ErrMFANaoAtivo)
		return
	}
	if !s.exigirStepUp(w, conta, token, "Confirme o código do autenticador para gerar novos códigos de recuperação.") {
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, http.StatusRequestEntityTooLarge, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, http.StatusBadRequest, "JSON inválido.")
		}
		return
	}
	temSenha, errSenha := s.banco.ContaTemSenha(conta)
	if errSenha != nil {
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
		return
	}
	if temSenha {
		senhaAtual, _ := j["senhaAtual"].(string)
		if _, ok := s.confirmarSenhaAtual(w, req, conta, senhaAtual); !ok {
			return
		}
	}
	codigos, err := s.banco.RegenerarCodigosRecuperacao(conta, s.agoraMs())
	if err != nil {
		s.responderErroMFA(w, err)
		return
	}
	s.registrarSeguranca(conta, jogo.EventoMFACodigosRegenerados, s.rotuloDispositivo(req))
	responderJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"codigos": codigos,
	})
}

func (s *Servidor) desativarMFA(w http.ResponseWriter, req *http.Request, token string, conta int64, origem string) {
	ativo, err := s.banco.TemMFAAtivo(conta)
	if err != nil {
		s.responderErroConsultaMFA(w)
		return
	}
	if !ativo {
		s.responderErroMFA(w, jogo.ErrMFANaoAtivo)
		return
	}
	if !s.exigirStepUp(w, conta, token, "Confirme o código do autenticador para desativar a verificação em duas etapas.") {
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, http.StatusRequestEntityTooLarge, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, http.StatusBadRequest, "JSON inválido.")
		}
		return
	}
	temSenha, errSenha := s.banco.ContaTemSenha(conta)
	if errSenha != nil {
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
		return
	}
	if temSenha {
		senhaAtual, _ := j["senhaAtual"].(string)
		if _, ok := s.confirmarSenhaAtual(w, req, conta, senhaAtual); !ok {
			return
		}
	}
	if err := s.banco.DesativarMFA(conta); err != nil {
		erroJSON(w, http.StatusInternalServerError, "Erro interno.")
		return
	}
	s.registrarSeguranca(conta, jogo.EventoMFADesativado, s.rotuloDispositivo(req))
	if len(req.Header.Values("Authorization")) == 0 && origem == "propria" && s.cookies.LerConfianca(req) != "" {
		adicionarCookies(w, s.cookies.ApagarConfianca(req))
	}
	responderJSON(w, http.StatusOK, map[string]any{"ok": true})
}
