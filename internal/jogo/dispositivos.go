// dispositivos.go — gestão de dispositivos conectados (sessões ativas e navegadores confiáveis)
// e trilha de eventos críticos de segurança visível para o dono da conta.

package jogo

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

const (
	// IntervaloToqueSessaoMs é o intervalo mínimo entre atualizações de sessoes.ultimo_uso no banco (5 min),
	// evitando escritas desnecessárias a cada requisição HTTP ou WebSocket.
	IntervaloToqueSessaoMs int64 = 5 * 60_000

	// MaxEventosSegurancaPorConta limita a retenção da trilha de segurança por conta.
	MaxEventosSegurancaPorConta = 100
	// LimitePadraoEventosSeguranca é o total padrão retornado na listagem de atividade.
	LimitePadraoEventosSeguranca = 20
	// LimiteMaxEventosSeguranca é o teto aceito na consulta de atividade.
	LimiteMaxEventosSeguranca = 50
)

// Tipos estáveis de eventos críticos registrados em eventos_seguranca.
const (
	EventoSenhaAlterada              = "senha_alterada"
	EventoMFAAtivado                 = "mfa_ativado"
	EventoMFADesativado              = "mfa_desativado"
	EventoMFACodigosRegenerados      = "mfa_codigos_regenerados"
	EventoMFARecuperacaoUsado        = "mfa_recuperacao_usado"
	EventoDispositivoConfiavelNovo   = "dispositivo_confiavel_novo"
	EventoDispositivoConfiavelRevog  = "dispositivo_confiavel_revogado"
	EventoDispositivosConfiaveisRevog = "dispositivos_confiaveis_revogados"
	EventoSessaoRevogada             = "sessao_revogada"
	EventoOutrasSessoesRevogadas     = "outras_sessoes_revogadas"
	EventoChaveEcoCriada             = "chave_eco_criada"
	EventoChaveEcoRevogada           = "chave_eco_revogada"
	EventoOAuthAutorizado            = "oauth_autorizado"
	EventoOAuthRevogado              = "oauth_revogado"
	EventoExclusaoAgendada           = "exclusao_agendada"
	EventoExclusaoCancelada          = "exclusao_cancelada"
	EventoSocialVinculado            = "social_vinculado"
	EventoSocialDesvinculado         = "social_desvinculado"
	EventoEmailVerificado            = "email_verificado"
	EventoSenhaRecuperada            = "senha_recuperada"
)

// SessaoAtiva representa uma sessão de login ativa para exibição na gestão de dispositivos.
// Nunca contém o token nem seu hash SHA-256.
type SessaoAtiva struct {
	ID        string `json:"id"`
	Rotulo    string `json:"rotulo"`
	CriadoEm  int64  `json:"criadoEm"`
	UltimoUso int64  `json:"ultimoUso"`
	ExpiraEm  int64  `json:"expiraEm"`
	Atual     bool   `json:"atual"`
	ComMFA    bool   `json:"comMfa"`
}

// DispositivoConfiavelInfo representa um navegador confiável salvo do autenticador (30 dias).
// Nunca contém o token nem seu hash SHA-256.
type DispositivoConfiavelInfo struct {
	ID        string `json:"id"`
	Rotulo    string `json:"rotulo"`
	CriadoEm  int64  `json:"criadoEm"`
	UltimoUso int64  `json:"ultimoUso"`
	ExpiraEm  int64  `json:"expiraEm"`
	Atual     bool   `json:"atual"`
}

// EventoSeguranca é uma entrada da trilha de segurança visível para o dono da conta.
type EventoSeguranca struct {
	ID       int64  `json:"id"`
	Tipo     string `json:"tipo"`
	Titulo   string `json:"titulo"`
	Detalhe  string `json:"detalhe"`
	CriadoEm int64  `json:"criadoEm"`
}

func novoIDPublico(prefixo string) (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("dispositivos: gerar id público: %w", err)
	}
	return prefixo + hex.EncodeToString(b[:]), nil
}

// idPublicoLegado deriva de forma determinística e irreversível (SHA-256 com separação de domínio)
// um identificador público para sessões/dispositivos gravados antes da Sprint 4.
func idPublicoLegado(prefixo, dominio, tokenHash string) string {
	return prefixo + Resumo("idpub:"+dominio+":"+tokenHash)[:24]
}

// SanitizarRotuloDispositivo limpa caracteres de controle, quebras de linha e excesso de tamanho.
func SanitizarRotuloDispositivo(raw string) string {
	var sb strings.Builder
	sb.Grow(len(raw))
	espaco := false
	n := 0
	for _, r := range raw {
		if n >= 64 {
			break
		}
		if unicode.IsSpace(r) {
			if sb.Len() > 0 && !espaco {
				sb.WriteByte(' ')
				espaco = true
				n++
			}
			continue
		}
		if unicode.IsControl(r) || r == '<' || r == '>' {
			continue
		}
		sb.WriteRune(r)
		espaco = false
		n++
	}
	return strings.TrimSpace(sb.String())
}

// ResumirDispositivo transforma um cabeçalho User-Agent em um rótulo curto e legível
// no formato "Navegador · Sistema", sem guardar o User-Agent bruto nem dados sensíveis.
func ResumirDispositivo(ua string) string {
	u := strings.TrimSpace(ua)
	if u == "" {
		return "Navegador desconhecido"
	}
	low := strings.ToLower(u)

	// Clientes programáticos / linha de comando.
	switch {
	case strings.Contains(low, "curl/"), strings.Contains(low, "go-http-client"),
		strings.Contains(low, "python-requests"), strings.Contains(low, "httpx/"),
		strings.Contains(low, "node-fetch"), strings.Contains(low, "undici"),
		strings.Contains(low, "axios/"), strings.Contains(low, "wget/"):
		return "Cliente de API"
	}

	navegador := ""
	switch {
	case strings.Contains(low, "edg/") || strings.Contains(low, "edga/") || strings.Contains(low, "edgios/"):
		navegador = "Edge"
	case strings.Contains(low, "opr/") || strings.Contains(low, "opera"):
		navegador = "Opera"
	case strings.Contains(low, "samsungbrowser/"):
		navegador = "Samsung Internet"
	case strings.Contains(low, "vivaldi/"):
		navegador = "Vivaldi"
	case strings.Contains(low, "brave"):
		navegador = "Brave"
	case strings.Contains(low, "firefox/") || strings.Contains(low, "fxios/"):
		navegador = "Firefox"
	case strings.Contains(low, "crios/") || strings.Contains(low, "chrome/") || strings.Contains(low, "chromium/"):
		navegador = "Chrome"
	case strings.Contains(low, "safari/"):
		navegador = "Safari"
	}

	sistema := ""
	switch {
	case strings.Contains(low, "iphone"):
		sistema = "iPhone"
	case strings.Contains(low, "ipad"):
		sistema = "iPad"
	case strings.Contains(low, "android"):
		sistema = "Android"
	case strings.Contains(low, "cros"):
		sistema = "ChromeOS"
	case strings.Contains(low, "windows"):
		sistema = "Windows"
	case strings.Contains(low, "mac os x") || strings.Contains(low, "macintosh"):
		sistema = "macOS"
	case strings.Contains(low, "linux"):
		sistema = "Linux"
	}

	switch {
	case navegador != "" && sistema != "":
		return navegador + " · " + sistema
	case navegador != "":
		return navegador
	case sistema != "":
		return "Navegador · " + sistema
	default:
		return "Navegador desconhecido"
	}
}

// TituloEventoSeguranca traduz o código estável de um evento para português simples.
func TituloEventoSeguranca(tipo string) string {
	switch tipo {
	case EventoSenhaAlterada:
		return "Senha alterada"
	case EventoMFAAtivado:
		return "Verificação em duas etapas ativada"
	case EventoMFADesativado:
		return "Verificação em duas etapas desativada"
	case EventoMFACodigosRegenerados:
		return "Códigos de recuperação regenerados"
	case EventoMFARecuperacaoUsado:
		return "Entrada feita com código de recuperação"
	case EventoDispositivoConfiavelNovo:
		return "Navegador confiável adicionado"
	case EventoDispositivoConfiavelRevog:
		return "Navegador confiável removido"
	case EventoDispositivosConfiaveisRevog:
		return "Navegadores confiáveis revogados"
	case EventoSessaoRevogada:
		return "Aparelho desconectado"
	case EventoOutrasSessoesRevogadas:
		return "Outros aparelhos desconectados"
	case EventoChaveEcoCriada:
		return "Chave do agente gerada"
	case EventoChaveEcoRevogada:
		return "Chave do agente revogada"
	case EventoOAuthAutorizado:
		return "Aplicativo conectado"
	case EventoOAuthRevogado:
		return "Aplicativo desconectado"
	case EventoExclusaoAgendada:
		return "Exclusão de conta solicitada"
	case EventoExclusaoCancelada:
		return "Exclusão de conta cancelada"
	case EventoSocialVinculado:
		return "Conta externa vinculada"
	case EventoSocialDesvinculado:
		return "Conta externa desvinculada"
	case EventoEmailVerificado:
		return "E-mail de recuperação verificado"
	case EventoSenhaRecuperada:
		return "Senha redefinida por recuperação"
	default:
		return "Atividade de segurança"
	}
}

func rotuloPadrao(rotulo string) string {
	limpo := SanitizarRotuloDispositivo(rotulo)
	if limpo == "" {
		return "Navegador desconhecido"
	}
	return limpo
}

// garantirDispositivosESeguranca aplica migrações idempotentes das colunas de metadados em
// sessoes e mfa_dispositivos, cria eventos_seguranca/índices e preenche ids públicos legados.
func (b *Banco) garantirDispositivosESeguranca(ctx context.Context) error {
	migracoes := []struct {
		tabela string
		coluna string
		ddl    string
	}{
		{"sessoes", "id_publico", `ALTER TABLE sessoes ADD COLUMN id_publico TEXT NOT NULL DEFAULT ''`},
		{"sessoes", "rotulo", `ALTER TABLE sessoes ADD COLUMN rotulo TEXT NOT NULL DEFAULT ''`},
		{"sessoes", "criado", `ALTER TABLE sessoes ADD COLUMN criado BIGINT NOT NULL DEFAULT 0`},
		{"sessoes", "ultimo_uso", `ALTER TABLE sessoes ADD COLUMN ultimo_uso BIGINT NOT NULL DEFAULT 0`},
		{"mfa_dispositivos", "id_publico", `ALTER TABLE mfa_dispositivos ADD COLUMN id_publico TEXT NOT NULL DEFAULT ''`},
		{"mfa_dispositivos", "rotulo", `ALTER TABLE mfa_dispositivos ADD COLUMN rotulo TEXT NOT NULL DEFAULT ''`},
	}
	for _, m := range migracoes {
		tem, err := b.temColuna(ctx, m.tabela, m.coluna)
		if err != nil {
			return err
		}
		if !tem {
			if _, err := b.exec(m.ddl); err != nil {
				return fmt.Errorf("banco: migração de %s.%s: %w", m.tabela, m.coluna, err)
			}
		}
	}

	var ddls []string
	if b.pg {
		ddls = []string{
			`CREATE TABLE IF NOT EXISTS eventos_seguranca (
				id BIGSERIAL PRIMARY KEY,
				conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
				tipo TEXT NOT NULL,
				detalhe TEXT NOT NULL DEFAULT '',
				criado BIGINT NOT NULL
			)`,
			`CREATE INDEX IF NOT EXISTS idx_sessoes_conta_id_publico ON sessoes (conta, id_publico)`,
			`CREATE INDEX IF NOT EXISTS idx_mfa_dispositivos_conta_id_publico ON mfa_dispositivos (conta, id_publico)`,
			`CREATE INDEX IF NOT EXISTS idx_eventos_seguranca_conta ON eventos_seguranca (conta, criado DESC, id DESC)`,
		}
	} else {
		ddls = []string{
			`CREATE TABLE IF NOT EXISTS eventos_seguranca (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
				tipo TEXT NOT NULL,
				detalhe TEXT NOT NULL DEFAULT '',
				criado INTEGER NOT NULL
			)`,
			`CREATE INDEX IF NOT EXISTS idx_sessoes_conta_id_publico ON sessoes (conta, id_publico)`,
			`CREATE INDEX IF NOT EXISTS idx_mfa_dispositivos_conta_id_publico ON mfa_dispositivos (conta, id_publico)`,
			`CREATE INDEX IF NOT EXISTS idx_eventos_seguranca_conta ON eventos_seguranca (conta, criado DESC, id DESC)`,
		}
	}
	for _, stmt := range ddls {
		if _, err := b.DB.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("banco: esquema dispositivos/segurança: %w", err)
		}
	}

	// Preenche metadados em sessões e dispositivos criados antes da Sprint 4.
	return b.Transacao(func() error {
		type sessLegada struct {
			token     string
			expira    int64
			criado    int64
			ultimoUso int64
			mfaEm     sql.NullInt64
		}
		linhas, err := b.query(`SELECT token, expira, criado, ultimo_uso, mfa_em FROM sessoes WHERE id_publico = ''`)
		if err != nil {
			return fmt.Errorf("banco: backfill sessoes: %w", err)
		}
		var sessoes []sessLegada
		for linhas.Next() {
			var s sessLegada
			if err := linhas.Scan(&s.token, &s.expira, &s.criado, &s.ultimoUso, &s.mfaEm); err != nil {
				_ = linhas.Close()
				return err
			}
			sessoes = append(sessoes, s)
		}
		if err := linhas.Close(); err != nil {
			return err
		}
		if err := linhas.Err(); err != nil {
			return err
		}
		for _, s := range sessoes {
			idPub := idPublicoLegado("ses_", "sessao", s.token)
			criado := s.criado
			if criado <= 0 {
				criado = s.expira - DiasSessao*msPorDia
				if criado < 0 {
					criado = 0
				}
			}
			ultimo := s.ultimoUso
			if ultimo <= 0 {
				ultimo = criado
			}
			if s.mfaEm.Valid && s.mfaEm.Int64 > ultimo {
				ultimo = s.mfaEm.Int64
			}
			if _, err := b.exec(`UPDATE sessoes SET id_publico = ?, criado = ?, ultimo_uso = ? WHERE token = ? AND id_publico = ''`,
				idPub, criado, ultimo, s.token); err != nil {
				return fmt.Errorf("banco: atualizar backfill sessoes: %w", err)
			}
		}

		linhasDisp, err := b.query(`SELECT token FROM mfa_dispositivos WHERE id_publico = ''`)
		if err != nil {
			return fmt.Errorf("banco: backfill mfa_dispositivos: %w", err)
		}
		var tokensDisp []string
		for linhasDisp.Next() {
			var tok string
			if err := linhasDisp.Scan(&tok); err != nil {
				_ = linhasDisp.Close()
				return err
			}
			tokensDisp = append(tokensDisp, tok)
		}
		if err := linhasDisp.Close(); err != nil {
			return err
		}
		if err := linhasDisp.Err(); err != nil {
			return err
		}
		for _, tok := range tokensDisp {
			idPub := idPublicoLegado("dsp_", "disp", tok)
			if _, err := b.exec(`UPDATE mfa_dispositivos SET id_publico = ? WHERE token = ? AND id_publico = ''`,
				idPub, tok); err != nil {
				return fmt.Errorf("banco: atualizar backfill mfa_dispositivos: %w", err)
			}
		}
		return nil
	})
}

// CriarSessaoDetalhada cria uma sessão de 30 dias com rótulo de dispositivo, identificador público opaco
// e marcação opcional de segundo fator.
func (b *Banco) CriarSessaoDetalhada(conta, mfaEm int64, rotulo string, agoraMs int64) (string, error) {
	return b.CriarSessaoTemporaria(conta, mfaEm, rotulo, agoraMs, DiasSessao*msPorDia)
}

// CriarSessaoTemporaria cria uma sessão com prazo explícito em ms (usada também para o modo temporário
// "Usar outro personagem" no consentimento OAuth) e varre entradas expiradas de sessoesToque.
func (b *Banco) CriarSessaoTemporaria(conta, mfaEm int64, rotulo string, agoraMs, ttlMs int64) (string, error) {
	if ttlMs <= 0 {
		ttlMs = DiasSessao * msPorDia
	}
	token, err := tokenAleatorio(32)
	if err != nil {
		return "", err
	}
	idPub, err := novoIDPublico("ses_")
	if err != nil {
		return "", err
	}
	wall := agora()
	now := agoraMs
	if now <= 0 {
		now = wall
	}
	expBase := now
	if wall > expBase {
		expBase = wall
	}
	expira := expBase + ttlMs
	limpeza := now
	if wall < limpeza {
		limpeza = wall
	}
	hash := resumo(token)
	rot := SanitizarRotuloDispositivo(rotulo)
	var mfaArg any
	var mfaGuardado int64
	if mfaEm > 0 {
		mfaArg = mfaEm
		mfaGuardado = mfaEm
	}
	versao := b.revogacoes.Load()
	travou := b.travaSQLite()
	if _, err := b.exec(`DELETE FROM sessoes WHERE expira < ?`, limpeza); err != nil {
		b.destravaSQLite(travou)
		return "", fmt.Errorf("banco: criar sessão: %w", err)
	}
	if _, err := b.exec(`INSERT INTO sessoes (token, conta, expira, mfa_em, id_publico, rotulo, criado, ultimo_uso) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		hash, conta, expira, mfaArg, idPub, rot, now, now); err != nil {
		b.destravaSQLite(travou)
		return "", fmt.Errorf("banco: criar sessão: %w", err)
	}
	b.destravaSQLite(travou)
	b.guardarNoCache(&b.sessoesCache, hash, sessaoCacheEntry{conta: conta, expiraEm: expira, mfaEm: mfaGuardado}, versao)
	if b.revogacoes.Load() == versao {
		b.sessoesToque.Store(hash, now)
	}
	b.VarrerSessoesToque(limpeza)
	return token, nil
}

// VarrerSessoesToque remove entradas antigas de sessoesToque (fora da janela de amortecimento)
// e entradas já expiradas de sessoesCache, impedindo crescimento ilimitado em memória.
func (b *Banco) VarrerSessoesToque(agoraMs int64) int {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	corteToque := agoraMs - 2*IntervaloToqueSessaoMs
	removidas := 0
	b.sessoesToque.Range(func(k, v any) bool {
		if ts, ok := v.(int64); !ok || ts < corteToque {
			b.sessoesToque.Delete(k)
			removidas++
		}
		return true
	})
	b.sessoesCache.Range(func(k, v any) bool {
		if e, ok := v.(sessaoCacheEntry); !ok || e.expiraEm <= agoraMs {
			b.sessoesCache.Delete(k)
			b.sessoesToque.Delete(k)
		}
		return true
	})
	return removidas
}

// TocarSessao atualiza sessoes.ultimo_uso com amortecimento de 5 minutos por sessão,
// sem interferir no cache de autenticação (sessoesCache).
func (b *Banco) TocarSessao(token string, agoraMs int64) {
	if token == "" {
		return
	}
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	hash := resumo(token)
	if prev, ok := b.sessoesToque.Load(hash); ok {
		if prevMs, ok2 := prev.(int64); ok2 && agoraMs-prevMs < IntervaloToqueSessaoMs {
			return
		}
	}
	b.sessoesToque.Store(hash, agoraMs)
	travou := b.travaSQLite()
	_, _ = b.exec(`UPDATE sessoes SET ultimo_uso = ? WHERE token = ? AND expira > ? AND ultimo_uso < ?`,
		agoraMs, hash, agoraMs, agoraMs)
	b.destravaSQLite(travou)
}

// ContarSessoesAtivas devolve o número de sessões não expiradas de uma conta.
func (b *Banco) ContarSessoesAtivas(conta, agoraMs int64) (int, error) {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	var n int
	err := b.comLeitura(func(db *sql.DB) error {
		return db.QueryRowContext(context.Background(), b.q(`SELECT COUNT(*) FROM sessoes WHERE conta = ? AND expira > ?`), conta, agoraMs).Scan(&n)
	})
	if err != nil {
		return 0, fmt.Errorf("dispositivos: contar sessões: %w", err)
	}
	return n, nil
}

// ListarSessoesAtivas retorna todas as sessões ativas da conta, com a sessão atual fixada no topo.
func (b *Banco) ListarSessoesAtivas(conta int64, tokenAtual string, agoraMs int64) ([]SessaoAtiva, error) {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	hashAtual := ""
	if tokenAtual != "" {
		hashAtual = resumo(tokenAtual)
	}

	type linha struct {
		token     string
		idPub     string
		rotulo    string
		criado    int64
		ultimoUso int64
		expira    int64
		mfaEm     sql.NullInt64
	}
	var brutas []linha
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), b.q(`
			SELECT token, id_publico, rotulo, criado, ultimo_uso, expira, mfa_em
			FROM sessoes
			WHERE conta = ? AND expira > ?
			ORDER BY ultimo_uso DESC, criado DESC`), conta, agoraMs)
		if err != nil {
			return err
		}
		defer linhas.Close()
		for linhas.Next() {
			var l linha
			if err := linhas.Scan(&l.token, &l.idPub, &l.rotulo, &l.criado, &l.ultimoUso, &l.expira, &l.mfaEm); err != nil {
				return err
			}
			brutas = append(brutas, l)
		}
		return linhas.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("dispositivos: listar sessões: %w", err)
	}

	out := make([]SessaoAtiva, 0, len(brutas))
	for _, l := range brutas {
		idPub := l.idPub
		if idPub == "" {
			novo := idPublicoLegado("ses_", "sessao", l.token)
			travou := b.travaSQLite()
			_, _ = b.exec(`UPDATE sessoes SET id_publico = ? WHERE token = ? AND id_publico = ''`, novo, l.token)
			b.destravaSQLite(travou)
			idPub = novo
		}
		criado := l.criado
		if criado <= 0 {
			criado = l.expira - DiasSessao*msPorDia
			if criado < 0 {
				criado = 0
			}
		}
		ultimo := l.ultimoUso
		if ultimo <= 0 {
			ultimo = criado
		}
		atual := hashAtual != "" && len(l.token) == len(hashAtual) && subtle.ConstantTimeCompare([]byte(l.token), []byte(hashAtual)) == 1
		out = append(out, SessaoAtiva{
			ID:        idPub,
			Rotulo:    rotuloPadrao(l.rotulo),
			CriadoEm:  criado,
			UltimoUso: ultimo,
			ExpiraEm:  l.expira,
			Atual:     atual,
			ComMFA:    l.mfaEm.Valid && l.mfaEm.Int64 > 0,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Atual != out[j].Atual {
			return out[i].Atual
		}
		if out[i].UltimoUso != out[j].UltimoUso {
			return out[i].UltimoUso > out[j].UltimoUso
		}
		return out[i].CriadoEm > out[j].CriadoEm
	})
	return out, nil
}

// RevogarSessaoPorID revoga uma sessão específica pertencente à conta usando seu id_publico,
// limpa o cache de sessão e devolve o hash do token para desconexão imediata de WebSockets.
func (b *Banco) RevogarSessaoPorID(conta int64, idPublico string) (tokenHash, rotulo string, removida bool, err error) {
	idPublico = strings.TrimSpace(idPublico)
	if conta <= 0 || idPublico == "" {
		return "", "", false, nil
	}
	travou := b.travaSQLite()
	qErr := b.queryRow(`SELECT token, rotulo FROM sessoes WHERE conta = ? AND id_publico = ?`, conta, idPublico).Scan(&tokenHash, &rotulo)
	if errors.Is(qErr, sql.ErrNoRows) {
		b.destravaSQLite(travou)
		return "", "", false, nil
	}
	if qErr != nil {
		b.destravaSQLite(travou)
		return "", "", false, fmt.Errorf("dispositivos: consultar sessão: %w", qErr)
	}
	b.evictSessao(tokenHash)
	res, err := b.exec(`DELETE FROM sessoes WHERE conta = ? AND token = ?`, conta, tokenHash)
	b.evictSessao(tokenHash)
	b.destravaSQLite(travou)
	if err != nil {
		return "", "", false, fmt.Errorf("dispositivos: revogar sessão: %w", err)
	}
	n, err := res.RowsAffected()
	return tokenHash, rotuloPadrao(rotulo), n > 0, err
}

// RevogarOutrasSessoes remove todas as sessões da conta exceto a sessão identificada por tokenAtual,
// preservando chaves de agente e aplicativos OAuth.
func (b *Banco) RevogarOutrasSessoes(conta int64, tokenAtual string) (int, error) {
	if conta <= 0 || tokenAtual == "" {
		return 0, nil
	}
	hashAtual := resumo(tokenAtual)
	evictOutras := func() {
		b.revogacoes.Add(1)
		b.sessoesCache.Range(func(k, v any) bool {
			if e, ok := v.(sessaoCacheEntry); ok && e.conta == conta {
				if ks, ok2 := k.(string); !ok2 || ks != hashAtual {
					b.sessoesCache.Delete(k)
					b.sessoesToque.Delete(k)
				}
			}
			return true
		})
	}
	evictOutras()
	travou := b.travaSQLite()
	res, err := b.exec(`DELETE FROM sessoes WHERE conta = ? AND token <> ?`, conta, hashAtual)
	evictOutras()
	b.destravaSQLite(travou)
	if err != nil {
		return 0, fmt.Errorf("dispositivos: revogar outras sessões: %w", err)
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// CriarDispositivoConfiavelComRotulo emite um token de navegador confiável válido por 30 dias
// com id_publico opaco e rótulo legível do navegador/sistema.
func (b *Banco) CriarDispositivoConfiavelComRotulo(conta int64, rotulo string, agoraMs int64) (string, int64, error) {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	token, err := tokenAleatorio(32)
	if err != nil {
		return "", 0, err
	}
	idPub, err := novoIDPublico("dsp_")
	if err != nil {
		return "", 0, err
	}
	expira := agoraMs + MFADiasDispositivo*msPorDia
	hash := resumo(token)
	rot := SanitizarRotuloDispositivo(rotulo)
	travou := b.travaSQLite()
	if _, err := b.exec(`DELETE FROM mfa_dispositivos WHERE expira <= ?`, agoraMs); err != nil {
		b.destravaSQLite(travou)
		return "", 0, fmt.Errorf("mfa: limpar dispositivos vencidos: %w", err)
	}
	if _, err := b.exec(`INSERT INTO mfa_dispositivos (token, conta, criado, expira, usado_em, id_publico, rotulo) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		hash, conta, agoraMs, expira, agoraMs, idPub, rot); err != nil {
		b.destravaSQLite(travou)
		return "", 0, fmt.Errorf("mfa: criar dispositivo confiável: %w", err)
	}
	b.destravaSQLite(travou)
	return token, expira, nil
}

// ListarDispositivosConfiaveis lista os navegadores confiáveis ativos da conta,
// destacando o navegador atual quando o cookie de confiança coincide.
func (b *Banco) ListarDispositivosConfiaveis(conta int64, tokenConfiancaAtual string, agoraMs int64) ([]DispositivoConfiavelInfo, error) {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	hashAtual := ""
	if tokenConfiancaAtual != "" {
		hashAtual = resumo(tokenConfiancaAtual)
	}

	type linha struct {
		token   string
		idPub   string
		rotulo  string
		criado  int64
		expira  int64
		usadoEm int64
	}
	var brutas []linha
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), b.q(`
			SELECT token, id_publico, rotulo, criado, expira, usado_em
			FROM mfa_dispositivos
			WHERE conta = ? AND expira > ?
			ORDER BY usado_em DESC, criado DESC`), conta, agoraMs)
		if err != nil {
			return err
		}
		defer linhas.Close()
		for linhas.Next() {
			var l linha
			if err := linhas.Scan(&l.token, &l.idPub, &l.rotulo, &l.criado, &l.expira, &l.usadoEm); err != nil {
				return err
			}
			brutas = append(brutas, l)
		}
		return linhas.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("dispositivos: listar confiáveis: %w", err)
	}

	out := make([]DispositivoConfiavelInfo, 0, len(brutas))
	for _, l := range brutas {
		idPub := l.idPub
		if idPub == "" {
			novo := idPublicoLegado("dsp_", "disp", l.token)
			travou := b.travaSQLite()
			_, _ = b.exec(`UPDATE mfa_dispositivos SET id_publico = ? WHERE token = ? AND id_publico = ''`, novo, l.token)
			b.destravaSQLite(travou)
			idPub = novo
		}
		atual := hashAtual != "" && len(l.token) == len(hashAtual) && subtle.ConstantTimeCompare([]byte(l.token), []byte(hashAtual)) == 1
		out = append(out, DispositivoConfiavelInfo{
			ID:        idPub,
			Rotulo:    rotuloPadrao(l.rotulo),
			CriadoEm:  l.criado,
			UltimoUso: l.usadoEm,
			ExpiraEm:  l.expira,
			Atual:     atual,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Atual != out[j].Atual {
			return out[i].Atual
		}
		if out[i].UltimoUso != out[j].UltimoUso {
			return out[i].UltimoUso > out[j].UltimoUso
		}
		return out[i].CriadoEm > out[j].CriadoEm
	})
	return out, nil
}

// RevogarDispositivoConfiavelPorID remove um navegador confiável específico da conta por id_publico.
func (b *Banco) RevogarDispositivoConfiavelPorID(conta int64, idPublico string) (tokenHash, rotulo string, removida bool, err error) {
	idPublico = strings.TrimSpace(idPublico)
	if conta <= 0 || idPublico == "" {
		return "", "", false, nil
	}
	travou := b.travaSQLite()
	qErr := b.queryRow(`SELECT token, rotulo FROM mfa_dispositivos WHERE conta = ? AND id_publico = ?`, conta, idPublico).Scan(&tokenHash, &rotulo)
	if errors.Is(qErr, sql.ErrNoRows) {
		b.destravaSQLite(travou)
		return "", "", false, nil
	}
	if qErr != nil {
		b.destravaSQLite(travou)
		return "", "", false, fmt.Errorf("dispositivos: consultar confiável: %w", qErr)
	}
	res, err := b.exec(`DELETE FROM mfa_dispositivos WHERE conta = ? AND token = ?`, conta, tokenHash)
	b.destravaSQLite(travou)
	if err != nil {
		return "", "", false, fmt.Errorf("dispositivos: revogar confiável: %w", err)
	}
	n, err := res.RowsAffected()
	return tokenHash, rotuloPadrao(rotulo), n > 0, err
}

// RevogarTodosDispositivosConfiaveis remove todos os navegadores confiáveis da conta e devolve quantos foram apagados.
func (b *Banco) RevogarTodosDispositivosConfiaveis(conta int64) (int, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	res, err := b.exec(`DELETE FROM mfa_dispositivos WHERE conta = ?`, conta)
	if err != nil {
		return 0, fmt.Errorf("dispositivos: revogar todos confiáveis: %w", err)
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// ===== Trilha de eventos críticos de segurança ==============================

func sanitizarDetalheSeguranca(raw string) string {
	var sb strings.Builder
	sb.Grow(len(raw))
	espaco := false
	n := 0
	for _, r := range raw {
		if n >= 120 {
			break
		}
		if unicode.IsSpace(r) {
			if sb.Len() > 0 && !espaco {
				sb.WriteByte(' ')
				espaco = true
				n++
			}
			continue
		}
		if unicode.IsControl(r) || r == '<' || r == '>' {
			continue
		}
		sb.WriteRune(r)
		espaco = false
		n++
	}
	return strings.TrimSpace(sb.String())
}

// RegistrarEventoSeguranca grava um evento crítico na trilha da conta (sem segredos nem tokens)
// e mantém apenas os MaxEventosSegurancaPorConta registros mais recentes.
func (b *Banco) RegistrarEventoSeguranca(conta int64, tipo, detalhe string, agoraMs int64) error {
	if conta <= 0 || strings.TrimSpace(tipo) == "" {
		return nil
	}
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	det := sanitizarDetalheSeguranca(detalhe)
	return b.Transacao(func() error {
		if _, err := b.exec(`INSERT INTO eventos_seguranca (conta, tipo, detalhe, criado) VALUES (?, ?, ?, ?)`,
			conta, tipo, det, agoraMs); err != nil {
			return fmt.Errorf("segurança: registrar evento: %w", err)
		}
		if _, err := b.exec(`DELETE FROM eventos_seguranca
			WHERE conta = ?
			  AND id NOT IN (
				SELECT id FROM eventos_seguranca
				WHERE conta = ?
				ORDER BY criado DESC, id DESC
				LIMIT ?
			  )`, conta, conta, MaxEventosSegurancaPorConta); err != nil {
			return fmt.Errorf("segurança: podar eventos antigos: %w", err)
		}
		return nil
	})
}

// ListarEventosSeguranca devolve os eventos críticos mais recentes da conta em ordem decrescente.
func (b *Banco) ListarEventosSeguranca(conta int64, limite int) ([]EventoSeguranca, error) {
	if conta <= 0 {
		return []EventoSeguranca{}, nil
	}
	if limite <= 0 {
		limite = LimitePadraoEventosSeguranca
	}
	if limite > LimiteMaxEventosSeguranca {
		limite = LimiteMaxEventosSeguranca
	}
	out := make([]EventoSeguranca, 0, limite)
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), b.q(`
			SELECT id, tipo, detalhe, criado
			FROM eventos_seguranca
			WHERE conta = ?
			ORDER BY criado DESC, id DESC
			LIMIT ?`), conta, limite)
		if err != nil {
			return err
		}
		defer linhas.Close()
		for linhas.Next() {
			var ev EventoSeguranca
			if err := linhas.Scan(&ev.ID, &ev.Tipo, &ev.Detalhe, &ev.CriadoEm); err != nil {
				return err
			}
			ev.Titulo = TituloEventoSeguranca(ev.Tipo)
			out = append(out, ev)
		}
		return linhas.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("segurança: listar eventos: %w", err)
	}
	return out, nil
}
