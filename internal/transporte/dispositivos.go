// dispositivos.go — rotas HTTP para gestão de dispositivos conectados (sessões ativas e
// navegadores confiáveis) e trilha de atividade recente de segurança da conta.

package transporte

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func (s *Servidor) rotuloDispositivo(req *http.Request) string {
	if req == nil {
		return "Navegador desconhecido"
	}
	return jogo.ResumirDispositivo(req.UserAgent())
}

func tituloAlertaEmailSeguranca(tipo string) (string, bool) {
	switch tipo {
	case jogo.EventoSenhaAlterada:
		return "Senha alterada", true
	case jogo.EventoSenhaRecuperada:
		return "Senha redefinida por recuperação", true
	case jogo.EventoMFAAtivado:
		return "Verificação em duas etapas ativada", true
	case jogo.EventoMFADesativado:
		return "Verificação em duas etapas desativada", true
	case jogo.EventoMFARecuperacaoUsado:
		return "Código de recuperação do autenticador usado", true
	case jogo.EventoChaveEcoCriada:
		return "Nova chave de agente gerada", true
	case jogo.EventoSocialVinculado:
		return "Conta social vinculada", true
	case jogo.EventoSocialDesvinculado:
		return "Conta social desvinculada", true
	case jogo.EventoExclusaoAgendada:
		return "Exclusão da conta agendada", true
	default:
		return "", false
	}
}

const (
	// Limites de alertas de segurança por e-mail por conta: protegem a cota diária do provedor
	// (ex.: 300/dia no plano gratuito da Brevo) contra rajadas sem bloquear avisos críticos distintos.
	limiteAlertaEmailTipoHora = 2
	limiteAlertaEmailContaDia = 10
)

func (s *Servidor) podeEnviarAlertaEmail(conta int64, tipo string) bool {
	chaveTipo := strconv.FormatInt(conta, 10) + "|" + tipo
	chaveDia := strconv.FormatInt(conta, 10)
	if s.alertaEmailHora != nil && !s.alertaEmailHora.Reservar(chaveTipo, limiteAlertaEmailTipoHora) {
		return false
	}
	if s.alertaEmailDia != nil && !s.alertaEmailDia.Reservar(chaveDia, limiteAlertaEmailContaDia) {
		if s.alertaEmailHora != nil {
			s.alertaEmailHora.Devolver(chaveTipo)
		}
		return false
	}
	return true
}

func (s *Servidor) registrarSeguranca(conta int64, tipo, detalhe string) {
	if s == nil || s.banco == nil || conta <= 0 {
		return
	}
	_ = s.banco.RegistrarEventoSeguranca(conta, tipo, detalhe, s.agoraMs())
	if s.email != nil {
		if titulo, critico := tituloAlertaEmailSeguranca(tipo); critico {
			if nome, dest, ok := s.banco.EmailVerificadoDaConta(conta); ok {
				if s.podeEnviarAlertaEmail(conta, tipo) {
					s.enfileirarEmail(MontarEmailAlertaSeguranca(nome, dest, titulo, detalhe), "alerta:"+tipo)
				}
			}
		}
	}
}

// apiDispositivosLeitura atende GET/POST /api/conta/dispositivos para qualquer conta (com ou sem MFA).
func (s *Servidor) apiDispositivosLeitura(w http.ResponseWriter, req *http.Request, token string, conta int64) {
	now := s.agoraMs()
	s.banco.TocarSessao(token, now)

	sessoes, err := s.banco.ListarSessoesAtivas(conta, token, now)
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, "Não foi possível carregar os aparelhos conectados.")
		return
	}
	tokConf := ""
	if len(req.Header.Values("Authorization")) == 0 {
		tokConf = s.cookies.LerConfianca(req)
	}
	confiaveis, err := s.banco.ListarDispositivosConfiaveis(conta, tokConf, now)
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, "Não foi possível carregar os navegadores confiáveis.")
		return
	}
	mfaAtivo, err := s.banco.TemMFAAtivo(conta)
	if err != nil {
		s.responderErroConsultaMFA(w)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"sessoes":         sessoes,
		"confiaveis":      confiaveis,
		"mfaAtivo":        mfaAtivo,
		"totalSessoes":    len(sessoes),
		"totalConfiaveis": len(confiaveis),
	})
}

// apiSegurancaAtividade atende GET/POST /api/conta/seguranca/atividade para o dono da conta.
func (s *Servidor) apiSegurancaAtividade(w http.ResponseWriter, req *http.Request, conta int64, limite int) {
	if limite <= 0 {
		if q := strings.TrimSpace(req.URL.Query().Get("limite")); q != "" {
			if n, err := strconv.Atoi(q); err == nil {
				limite = n
			}
		}
	}
	if limite <= 0 {
		limite = jogo.LimitePadraoEventosSeguranca
	}
	if limite > jogo.LimiteMaxEventosSeguranca {
		limite = jogo.LimiteMaxEventosSeguranca
	}
	eventos, err := s.banco.ListarEventosSeguranca(conta, limite)
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, "Não foi possível carregar a atividade recente.")
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"eventos": eventos,
	})
}

// apiDispositivosMutacao atende as ações POST sob /api/conta/dispositivos/* e /api/conta/seguranca/*.
func (s *Servidor) apiDispositivosMutacao(w http.ResponseWriter, req *http.Request, rota, token string, conta int64, origem string) {
	switch rota {
	case "/api/conta/dispositivos":
		s.apiDispositivosLeitura(w, req, token, conta)
		return

	case "/api/conta/seguranca/atividade":
		j, err := corpoReq(req)
		if err != nil {
			if errors.Is(err, errGrande) {
				erroJSON(w, http.StatusRequestEntityTooLarge, "Pedido grande demais.", map[string]string{"connection": "close"})
			} else {
				erroJSON(w, http.StatusBadRequest, "JSON inválido.")
			}
			return
		}
		limite, _ := inteiroDe(j["limite"])
		s.apiSegurancaAtividade(w, req, conta, limite)
		return

	case "/api/conta/dispositivos/sessoes/revogar":
		if s.excedeu(req, "dispositivos", s.cfg.LimiteContas) {
			erroJSON(w, http.StatusTooManyRequests, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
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
		idPub, _ := j["id"].(string)
		idPub = strings.TrimSpace(idPub)
		if idPub == "" || len(idPub) > 64 {
			erroJSON(w, http.StatusBadRequest, "Informe o aparelho que deseja desconectar.")
			return
		}
		hashRev, rotulo, removida, err := s.banco.RevogarSessaoPorID(conta, idPub)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, "Não foi possível desconectar esse aparelho.")
			return
		}
		if !removida {
			erroJSON(w, http.StatusNotFound, "Essa sessão já não está ativa.")
			return
		}
		s.rede.EncerrarSessaoPorHash(conta, hashRev)
		eraAtual := jogo.Iguais([]byte(hashRev), []byte(jogo.Resumo(token)))
		s.registrarSeguranca(conta, jogo.EventoSessaoRevogada, rotulo)
		if eraAtual && len(req.Header.Values("Authorization")) == 0 && origem == "propria" {
			adicionarCookies(w, s.cookies.Apagar(req))
		}
		responderJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"eraAtual": eraAtual,
		})
		return

	case "/api/conta/dispositivos/sessoes/revogar-outras":
		if s.excedeu(req, "dispositivos", s.cfg.LimiteContas) {
			erroJSON(w, http.StatusTooManyRequests, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
			return
		}
		removidas, err := s.banco.RevogarOutrasSessoes(conta, token)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, "Não foi possível encerrar as outras sessões.")
			return
		}
		s.rede.EncerrarSessoesDaConta(conta, token)
		if removidas > 0 {
			det := fmt.Sprintf("1 sessão encerrada · %s", s.rotuloDispositivo(req))
			if removidas > 1 {
				det = fmt.Sprintf("%d sessões encerradas · %s", removidas, s.rotuloDispositivo(req))
			}
			s.registrarSeguranca(conta, jogo.EventoOutrasSessoesRevogadas, det)
		}
		responderJSON(w, http.StatusOK, map[string]any{
			"ok":        true,
			"removidas": removidas,
		})
		return

	case "/api/conta/dispositivos/confiaveis/revogar":
		if s.excedeu(req, "dispositivos", s.cfg.LimiteContas) {
			erroJSON(w, http.StatusTooManyRequests, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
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
		idPub, _ := j["id"].(string)
		idPub = strings.TrimSpace(idPub)
		if idPub == "" || len(idPub) > 64 {
			erroJSON(w, http.StatusBadRequest, "Informe o navegador confiável que deseja remover.")
			return
		}
		hashRev, rotulo, removida, err := s.banco.RevogarDispositivoConfiavelPorID(conta, idPub)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, "Não foi possível remover esse navegador confiável.")
			return
		}
		if !removida {
			erroJSON(w, http.StatusNotFound, "Esse navegador confiável já foi removido.")
			return
		}
		s.registrarSeguranca(conta, jogo.EventoDispositivoConfiavelRevog, rotulo)
		eraAtual := false
		if len(req.Header.Values("Authorization")) == 0 && origem == "propria" {
			if tokConf := s.cookies.LerConfianca(req); tokConf != "" && jogo.Iguais([]byte(hashRev), []byte(jogo.Resumo(tokConf))) {
				eraAtual = true
				adicionarCookies(w, s.cookies.ApagarConfianca(req))
			}
		}
		responderJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"eraAtual": eraAtual,
		})
		return

	case "/api/conta/dispositivos/confiaveis/revogar-todos":
		if s.excedeu(req, "dispositivos", s.cfg.LimiteContas) {
			erroJSON(w, http.StatusTooManyRequests, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
			return
		}
		removidos, err := s.banco.RevogarTodosDispositivosConfiaveis(conta)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, "Não foi possível revogar os navegadores confiáveis.")
			return
		}
		if removidos > 0 {
			s.registrarSeguranca(conta, jogo.EventoDispositivosConfiaveisRevog, s.rotuloDispositivo(req))
		}
		if len(req.Header.Values("Authorization")) == 0 && origem == "propria" && s.cookies.LerConfianca(req) != "" {
			adicionarCookies(w, s.cookies.ApagarConfianca(req))
		}
		responderJSON(w, http.StatusOK, map[string]any{
			"ok":        true,
			"removidos": removidos,
		})
		return

	default:
		erroJSON(w, http.StatusNotFound, "Não existe.")
	}
}
