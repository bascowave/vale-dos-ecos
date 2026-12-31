package jogo

// Identidades sociais (Google OIDC, extensível para Apple), contas sem senha local
// e tokens de uso único para verificação de e-mail e recuperação de senha.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

// ArgonSemSenha marca contas criadas por login social que ainda não têm senha local.
// Não é um hash PHC válido (ConferirArgon sempre recusa em tempo constante) e evita NULL
// para que SenhasAntigas() não confunda contas sociais com contas legadas em scrypt.
const ArgonSemSenha = "!sem-senha!"

const (
	TipoRecuperarSenha = "recuperar_senha"
	TipoVerificarEmail = "verificar_email"
)

var (
	ErrIdentidadeJaVinculada   = errors.New("banco: identidade social já vinculada")
	ErrUltimoMetodoAcesso      = errors.New("banco: não é possível remover o único método de acesso")
	ErrEmailInvalido           = errors.New("banco: e-mail inválido")
	ErrEmailEmUso              = errors.New("banco: e-mail já em uso por outra conta")
	ErrTokenRecuperacaoInvalid = errors.New("banco: token de recuperação inválido ou vencido")
)

// IdentidadeSocial representa um provedor externo (ex.: Google) vinculado a uma conta.
type IdentidadeSocial struct {
	Provedor  string `json:"provedor"`
	Sujeito   string `json:"-"`
	Conta     int64  `json:"-"`
	Email     string `json:"email"`
	Criado    int64  `json:"criado"`
	UltimoUso int64  `json:"ultimoUso"`
}

// EstadoAcessoConta resume os métodos de entrada e recuperação ativos de uma conta.
type EstadoAcessoConta struct {
	TemSenha          bool               `json:"temSenha"`
	Email             string             `json:"email"`
	EmailVerificadoEm int64              `json:"emailVerificadoEm"`
	Identidades       []IdentidadeSocial `json:"identidades"`
}

// TokenRecuperacao descreve um token válido (ainda não usado e não vencido).
type TokenRecuperacao struct {
	Conta  int64
	Tipo   string
	Email  string
	Criado int64
	Expira int64
}

// ProvedorSocialValido informa se o identificador de provedor é aceito.
func ProvedorSocialValido(p string) bool {
	return p == "google" || p == "apple"
}

// NormalizarEmail valida e normaliza um endereço de e-mail para minúsculas.
func NormalizarEmail(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 254 || strings.ContainsAny(s, " \t\r\n<>\"'") {
		return "", false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr == nil || addr.Name != "" || addr.Address != s {
		return "", false
	}
	partes := strings.Split(s, "@")
	if len(partes) != 2 || len(partes[0]) == 0 || len(partes[0]) > 64 || len(partes[1]) < 3 {
		return "", false
	}
	dom := strings.ToLower(partes[1])
	if !strings.Contains(dom, ".") || strings.HasPrefix(dom, ".") || strings.HasSuffix(dom, ".") || strings.Contains(dom, "..") {
		return "", false
	}
	return strings.ToLower(s), true
}

// garantirAcessoSocialEEmail migra colunas em contas e garante tabelas/índices sociais e de recuperação.
func (b *Banco) garantirAcessoSocialEEmail(ctx context.Context) error {
	temSenhaCol, err := b.temColuna(ctx, "contas", "tem_senha")
	if err != nil {
		return err
	}
	if !temSenhaCol {
		ddl := `ALTER TABLE contas ADD COLUMN tem_senha INTEGER NOT NULL DEFAULT 1`
		if b.pg {
			ddl = `ALTER TABLE contas ADD COLUMN tem_senha BOOLEAN NOT NULL DEFAULT TRUE`
		}
		if _, err := b.exec(ddl); err != nil {
			return fmt.Errorf("banco: migração de contas.tem_senha: %w", err)
		}
	}

	temEmailCol, err := b.temColuna(ctx, "contas", "email")
	if err != nil {
		return err
	}
	if !temEmailCol {
		if _, err := b.exec(`ALTER TABLE contas ADD COLUMN email TEXT`); err != nil {
			return fmt.Errorf("banco: migração de contas.email: %w", err)
		}
	}

	temEmailVerCol, err := b.temColuna(ctx, "contas", "email_verificado_em")
	if err != nil {
		return err
	}
	if !temEmailVerCol {
		ddl := `ALTER TABLE contas ADD COLUMN email_verificado_em INTEGER`
		if b.pg {
			ddl = `ALTER TABLE contas ADD COLUMN email_verificado_em BIGINT`
		}
		if _, err := b.exec(ddl); err != nil {
			return fmt.Errorf("banco: migração de contas.email_verificado_em: %w", err)
		}
	}

	idxEmail := `CREATE UNIQUE INDEX IF NOT EXISTS idx_contas_email ON contas (email) WHERE email IS NOT NULL AND email <> ''`
	if _, err := b.DB.ExecContext(ctx, idxEmail); err != nil {
		return fmt.Errorf("banco: índice contas.email: %w", err)
	}
	return nil
}

// ContaTemSenha informa se a conta possui senha local ativa (fail-closed: devolve erro em falha de banco).
func (b *Banco) ContaTemSenha(conta int64) (bool, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var tem bool
	err := b.queryRow(`SELECT tem_senha FROM contas WHERE id = ?`, conta).Scan(&tem)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return tem, nil
}

// EstadoAcesso devolve se a conta tem senha local, seu e-mail verificado e as identidades sociais vinculadas.
func (b *Banco) EstadoAcesso(conta int64) (EstadoAcessoConta, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)

	var est EstadoAcessoConta
	var email sql.NullString
	var verEm sql.NullInt64
	if err := b.queryRow(`SELECT tem_senha, email, email_verificado_em FROM contas WHERE id = ?`, conta).Scan(&est.TemSenha, &email, &verEm); err != nil {
		return est, err
	}
	if email.Valid && verEm.Valid {
		est.Email = email.String
		est.EmailVerificadoEm = verEm.Int64
	}
	linhas, err := b.query(`SELECT provedor, sujeito, conta, email, criado, ultimo_uso FROM identidades_sociais WHERE conta = ? ORDER BY criado ASC, provedor ASC`, conta)
	if err != nil {
		return est, err
	}
	defer linhas.Close()
	est.Identidades = []IdentidadeSocial{}
	for linhas.Next() {
		var id IdentidadeSocial
		if err := linhas.Scan(&id.Provedor, &id.Sujeito, &id.Conta, &id.Email, &id.Criado, &id.UltimoUso); err != nil {
			return est, err
		}
		est.Identidades = append(est.Identidades, id)
	}
	return est, linhas.Err()
}

// IdentidadesDaConta lista os provedores sociais vinculados a uma conta.
func (b *Banco) IdentidadesDaConta(conta int64) ([]IdentidadeSocial, error) {
	est, err := b.EstadoAcesso(conta)
	if err != nil {
		return nil, err
	}
	return est.Identidades, nil
}

// BuscarContaSocial localiza a conta associada a (provedor, sujeito).
func (b *Banco) BuscarContaSocial(provedor, sujeito string) (int64, bool, error) {
	if !ProvedorSocialValido(provedor) || sujeito == "" {
		return 0, false, nil
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var conta int64
	err := b.queryRow(`SELECT conta FROM identidades_sociais WHERE provedor = ? AND sujeito = ?`, provedor, sujeito).Scan(&conta)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return conta, true, nil
}

// AtualizarUsoSocial registra o último uso (e atualiza o e-mail exibido, se vier preenchido).
func (b *Banco) AtualizarUsoSocial(provedor, sujeito, email string) error {
	if !ProvedorSocialValido(provedor) || sujeito == "" {
		return nil
	}
	emailNorm := ""
	if norm, ok := NormalizarEmail(email); ok {
		emailNorm = norm
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	now := agora()
	if emailNorm != "" {
		_, err := b.exec(`UPDATE identidades_sociais SET ultimo_uso = ?, email = ? WHERE provedor = ? AND sujeito = ?`,
			now, emailNorm, provedor, sujeito)
		return err
	}
	_, err := b.exec(`UPDATE identidades_sociais SET ultimo_uso = ? WHERE provedor = ? AND sujeito = ?`,
		now, provedor, sujeito)
	return err
}

// CadastrarSocial cria uma nova conta sem senha local e vincula a identidade social na mesma transação.
// Devolve (0, false, nil) se o nome já existir, ou ErrIdentidadeJaVinculada se a identidade social já tiver conta.
func (b *Banco) CadastrarSocial(nome, provedor, sujeito, email string) (int64, bool, error) {
	if !ProvedorSocialValido(provedor) || sujeito == "" {
		return 0, false, errors.New("banco: identidade social inválida")
	}
	emailNorm := ""
	if norm, ok := NormalizarEmail(email); ok {
		emailNorm = norm
	}
	var id int64
	var criado bool
	err := b.Transacao(func() error {
		var existente int64
		qErr := b.queryRow(`SELECT conta FROM identidades_sociais WHERE provedor = ? AND sujeito = ?`, provedor, sujeito).Scan(&existente)
		if qErr == nil {
			return ErrIdentidadeJaVinculada
		}
		if !errors.Is(qErr, sql.ErrNoRows) {
			return qErr
		}
		now := agora()
		if b.pg {
			err := b.queryRow(`INSERT INTO contas (nome, senha, sal, argon, criado, tem_senha) VALUES (?, ?, '', ?, ?, FALSE) ON CONFLICT DO NOTHING RETURNING id`,
				nome, semScrypt(), ArgonSemSenha, now).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) || ehErroUnique(err) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("banco: criar conta social: %w", err)
			}
		} else {
			res, err := b.exec(`INSERT INTO contas (nome, senha, sal, argon, criado, tem_senha) VALUES (?, ?, '', ?, ?, 0) ON CONFLICT DO NOTHING`,
				nome, semScrypt(), ArgonSemSenha, now)
			if err != nil {
				if ehErroUnique(err) {
					return nil
				}
				return fmt.Errorf("banco: criar conta social: %w", err)
			}
			mudou, err := res.RowsAffected()
			if err != nil || mudou == 0 {
				return err
			}
			id, err = res.LastInsertId()
			if err != nil {
				return err
			}
		}
		if _, err := b.exec(`INSERT INTO identidades_sociais (provedor, sujeito, conta, email, criado, ultimo_uso) VALUES (?, ?, ?, ?, ?, ?)`,
			provedor, sujeito, id, emailNorm, now, now); err != nil {
			if ehErroUnique(err) {
				return ErrIdentidadeJaVinculada
			}
			return fmt.Errorf("banco: vincular identidade social no cadastro: %w", err)
		}
		criado = true
		return nil
	})
	if err != nil {
		return 0, false, err
	}
	return id, criado, nil
}

// VincularIdentidadeSocial associa (provedor, sujeito) a uma conta existente.
// Se o mesmo (provedor, sujeito) já estiver ligado à própria conta, apenas atualiza ultimo_uso/email.
// Se pertencer a outra conta ou a conta já tiver outro vínculo no mesmo provedor, devolve ErrIdentidadeJaVinculada.
func (b *Banco) VincularIdentidadeSocial(conta int64, provedor, sujeito, email string) error {
	if !ProvedorSocialValido(provedor) || sujeito == "" {
		return errors.New("banco: identidade social inválida")
	}
	emailNorm := ""
	if norm, ok := NormalizarEmail(email); ok {
		emailNorm = norm
	}
	return b.Transacao(func() error {
		if b.pg {
			var existe int64
			_ = b.queryRow(`SELECT id FROM contas WHERE id = ? FOR UPDATE`, conta).Scan(&existe)
		}
		var dono int64
		err := b.queryRow(`SELECT conta FROM identidades_sociais WHERE provedor = ? AND sujeito = ?`, provedor, sujeito).Scan(&dono)
		if err == nil {
			if dono != conta {
				return ErrIdentidadeJaVinculada
			}
			now := agora()
			_, err = b.exec(`UPDATE identidades_sociais SET ultimo_uso = ?, email = ? WHERE provedor = ? AND sujeito = ?`,
				now, emailNorm, provedor, sujeito)
			return err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var outroSujeito string
		err = b.queryRow(`SELECT sujeito FROM identidades_sociais WHERE conta = ? AND provedor = ?`, conta, provedor).Scan(&outroSujeito)
		if err == nil {
			return ErrIdentidadeJaVinculada
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		now := agora()
		if _, err := b.exec(`INSERT INTO identidades_sociais (provedor, sujeito, conta, email, criado, ultimo_uso) VALUES (?, ?, ?, ?, ?, ?)`,
			provedor, sujeito, conta, emailNorm, now, now); err != nil {
			if ehErroUnique(err) {
				return ErrIdentidadeJaVinculada
			}
			return fmt.Errorf("banco: vincular identidade social: %w", err)
		}
		return nil
	})
}

// DesvincularIdentidadeSocial remove o provedor da conta, recusando (ErrUltimoMetodoAcesso)
// se a conta não tiver senha local nem outra identidade social.
func (b *Banco) DesvincularIdentidadeSocial(conta int64, provedor string) (bool, error) {
	if !ProvedorSocialValido(provedor) {
		return false, nil
	}
	var removeu bool
	err := b.Transacao(func() error {
		var temSenha bool
		qConta := `SELECT tem_senha FROM contas WHERE id = ?`
		if b.pg {
			qConta += ` FOR UPDATE`
		}
		if err := b.queryRow(qConta, conta).Scan(&temSenha); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil
			}
			return err
		}
		var existe int
		if err := b.queryRow(`SELECT COUNT(*) FROM identidades_sociais WHERE conta = ? AND provedor = ?`, conta, provedor).Scan(&existe); err != nil {
			return err
		}
		if existe == 0 {
			return nil
		}
		var totalSociais int
		if err := b.queryRow(`SELECT COUNT(*) FROM identidades_sociais WHERE conta = ?`, conta).Scan(&totalSociais); err != nil {
			return err
		}
		if !temSenha && totalSociais <= 1 {
			return ErrUltimoMetodoAcesso
		}
		res, err := b.exec(`DELETE FROM identidades_sociais WHERE conta = ? AND provedor = ?`, conta, provedor)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		removeu = n > 0
		return nil
	})
	return removeu, err
}

// EmailVerificadoDaConta devolve nome e e-mail verificado da conta (se existir) no pool de leitura.
func (b *Banco) EmailVerificadoDaConta(conta int64) (string, string, bool) {
	if conta <= 0 {
		return "", "", false
	}
	var nome string
	var email sql.NullString
	var ok bool
	_ = b.comLeitura(func(db *sql.DB) error {
		if err := db.QueryRowContext(context.Background(), b.q(`SELECT nome, email FROM contas WHERE id = ? AND email_verificado_em IS NOT NULL AND email IS NOT NULL`), conta).Scan(&nome, &email); err == nil && strings.TrimSpace(email.String) != "" {
			ok = true
		}
		return nil
	})
	if !ok {
		return "", "", false
	}
	return nome, strings.TrimSpace(email.String), true
}

// ContaPorEmailVerificado busca a conta dona de um e-mail já verificado.
func (b *Banco) ContaPorEmailVerificado(email string) (int64, string, bool) {
	norm, ok := NormalizarEmail(email)
	if !ok {
		return 0, "", false
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var id int64
	var nome string
	err := b.queryRow(`SELECT id, nome FROM contas WHERE email = ? AND email_verificado_em IS NOT NULL`, norm).Scan(&id, &nome)
	if err != nil {
		return 0, "", false
	}
	return id, nome, true
}

// EmailVerificadoEmUso indica se o e-mail já está verificado em outra conta.
func (b *Banco) EmailVerificadoEmUso(email string, excetoConta int64) bool {
	norm, ok := NormalizarEmail(email)
	if !ok {
		return false
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var id int64
	err := b.queryRow(`SELECT id FROM contas WHERE email = ? AND email_verificado_em IS NOT NULL AND id <> ?`, norm, excetoConta).Scan(&id)
	return err == nil
}

// CriarTokenRecuperacao gera um token de uso único (32 bytes base64url) e salva só o SHA-256 no banco.
// Tokens anteriores ainda não usados do mesmo (conta, tipo) são invalidados.
func (b *Banco) CriarTokenRecuperacao(conta int64, tipo, email string, ttlMs int64) (string, error) {
	if tipo != TipoRecuperarSenha && tipo != TipoVerificarEmail {
		return "", errors.New("banco: tipo de token inválido")
	}
	norm, ok := NormalizarEmail(email)
	if !ok {
		return "", ErrEmailInvalido
	}
	if ttlMs <= 0 {
		ttlMs = 15 * 60_000
	}
	tok, err := tokenAleatorio(32)
	if err != nil {
		return "", err
	}
	now := agora()
	err = b.Transacao(func() error {
		if _, err := b.exec(`DELETE FROM tokens_recuperacao WHERE conta = ? AND tipo = ? AND usado_em IS NULL`, conta, tipo); err != nil {
			return err
		}
		_, err := b.exec(`INSERT INTO tokens_recuperacao (token, conta, tipo, email, criado, expira, usado_em) VALUES (?, ?, ?, ?, ?, ?, NULL)`,
			resumo(tok), conta, tipo, norm, now, now+ttlMs)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("banco: criar token de recuperação: %w", err)
	}
	return tok, nil
}

// ConsultarTokenRecuperacao verifica se o token está válido sem consumi-lo.
func (b *Banco) ConsultarTokenRecuperacao(token, tipo string) (*TokenRecuperacao, bool) {
	if token == "" {
		return nil, false
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var t TokenRecuperacao
	err := b.queryRow(`SELECT conta, tipo, email, criado, expira FROM tokens_recuperacao WHERE token = ? AND tipo = ? AND usado_em IS NULL AND expira > ?`,
		resumo(token), tipo, agora()).Scan(&t.Conta, &t.Tipo, &t.Email, &t.Criado, &t.Expira)
	if err != nil {
		return nil, false
	}
	return &t, true
}

// ConfirmarVerificacaoEmail consome atomicamente um token verificar_email e grava o e-mail verificado na conta.
func (b *Banco) ConfirmarVerificacaoEmail(token string) (int64, string, error) {
	if token == "" {
		return 0, "", ErrTokenRecuperacaoInvalid
	}
	var conta int64
	var email string
	hash := resumo(token)
	now := agora()
	err := b.Transacao(func() error {
		if err := b.queryRow(`SELECT conta, email FROM tokens_recuperacao WHERE token = ? AND tipo = ? AND usado_em IS NULL AND expira > ?`,
			hash, TipoVerificarEmail, now).Scan(&conta, &email); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrTokenRecuperacaoInvalid
			}
			return err
		}
		res, err := b.exec(`UPDATE tokens_recuperacao SET usado_em = ? WHERE token = ? AND tipo = ? AND usado_em IS NULL AND expira > ?`,
			now, hash, TipoVerificarEmail, now)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return ErrTokenRecuperacaoInvalid
		}
		if _, err := b.exec(`UPDATE contas SET email = ?, email_verificado_em = ? WHERE id = ?`, email, now, conta); err != nil {
			if ehErroUnique(err) {
				return ErrEmailEmUso
			}
			return err
		}
		_, err = b.exec(`DELETE FROM tokens_recuperacao WHERE conta = ? AND usado_em IS NULL`, conta)
		return err
	})
	if err != nil {
		return 0, "", err
	}
	return conta, email, nil
}

// RemoverEmailVerificado apaga o e-mail verificado da conta e cancela tokens de recuperação pendentes.
func (b *Banco) RemoverEmailVerificado(conta int64) error {
	return b.Transacao(func() error {
		if _, err := b.exec(`UPDATE contas SET email = NULL, email_verificado_em = NULL WHERE id = ?`, conta); err != nil {
			return err
		}
		_, err := b.exec(`DELETE FROM tokens_recuperacao WHERE conta = ? AND usado_em IS NULL`, conta)
		return err
	})
}

// RedefinirSenhaComToken troca a senha da conta usando um token recuperar_senha (passando por NaVez),
// consome o token atomicamente e invalida sessões, dispositivos confiáveis, chave eco_ e tokens OAuth da conta.
func (b *Banco) RedefinirSenhaComToken(token, novaSenha string) (int64, string, error) {
	if token == "" {
		return 0, "", ErrTokenRecuperacaoInvalid
	}
	hash := resumo(token)
	// Deduplica requisições concorrentes com o mesmo token antes de entrar na fila global Argon2id (NaVez).
	b.redefMu.Lock()
	if b.redefEmCurso == nil {
		b.redefEmCurso = map[string]struct{}{}
	}
	if _, emVoo := b.redefEmCurso[hash]; emVoo {
		b.redefMu.Unlock()
		return 0, "", ErrTokenRecuperacaoInvalid
	}
	b.redefEmCurso[hash] = struct{}{}
	b.redefMu.Unlock()
	defer func() {
		b.redefMu.Lock()
		delete(b.redefEmCurso, hash)
		b.redefMu.Unlock()
	}()

	// Checagem prévia rápida evita gastar Argon2id em tokens já inválidos.
	if _, ok := b.ConsultarTokenRecuperacao(token, TipoRecuperarSenha); !ok {
		return 0, "", ErrTokenRecuperacaoInvalid
	}
	s, err := NaVez(func() (senhasConta, error) {
		return b.gerarSenhas(novaSenha)
	})
	if err != nil {
		return 0, "", err
	}
	now := agora()
	var conta int64
	var nome string
	err = b.Transacao(func() error {
		if err := b.queryRow(`SELECT t.conta, c.nome FROM tokens_recuperacao t JOIN contas c ON c.id = t.conta WHERE t.token = ? AND t.tipo = ? AND t.usado_em IS NULL AND t.expira > ?`,
			hash, TipoRecuperarSenha, now).Scan(&conta, &nome); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrTokenRecuperacaoInvalid
			}
			return err
		}
		if b.pg {
			var existe int64
			_ = b.queryRow(`SELECT id FROM contas WHERE id = ? FOR UPDATE`, conta).Scan(&existe)
		}
		res, err := b.exec(`UPDATE tokens_recuperacao SET usado_em = ? WHERE token = ? AND tipo = ? AND usado_em IS NULL AND expira > ?`,
			now, hash, TipoRecuperarSenha, now)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return ErrTokenRecuperacaoInvalid
		}
		if _, err := b.exec(`UPDATE contas SET senha = ?, sal = ?, argon = ?, tem_senha = ? WHERE id = ?`,
			s.antiga, s.sal, s.argon, b.boolVal(true), conta); err != nil {
			return fmt.Errorf("banco: redefinir senha: %w", err)
		}
		if _, err := b.exec(`DELETE FROM sessoes WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("banco: redefinir senha: %w", err)
		}
		if _, err := b.exec(`DELETE FROM mfa_dispositivos WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("banco: redefinir senha: %w", err)
		}
		if _, err := b.exec(`DELETE FROM chaves WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("banco: redefinir senha: %w", err)
		}
		if _, err := b.exec(`DELETE FROM oauth_autorizacoes WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("banco: redefinir senha: %w", err)
		}
		if _, err := b.exec(`DELETE FROM tokens_recuperacao WHERE conta = ? AND usado_em IS NULL`, conta); err != nil {
			return fmt.Errorf("banco: redefinir senha: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, "", err
	}
	b.evictSessoesDaConta(conta)
	b.evictChaveDaConta(conta)
	b.evictOAuthDaConta(conta)
	return conta, nome, nil
}

// LimparTokensRecuperacao remove tokens vencidos e tokens já usados há mais de 1 hora.
func (b *Banco) LimparTokensRecuperacao(agoraMs int64) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	_, _ = b.exec(`DELETE FROM tokens_recuperacao WHERE expira < ? OR (usado_em IS NOT NULL AND usado_em < ?)`,
		agoraMs, agoraMs-3_600_000)
}
