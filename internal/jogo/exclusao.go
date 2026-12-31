package jogo

// Exclusão de conta pedida pelo dono: a conta fica desativada por PrazoExclusao e só então some.
// Entrar de novo com a senha dentro do prazo desfaz o pedido.

import (
	"context"
	"database/sql"
	"fmt"
	"os"
)

// PrazoExclusao é quanto tempo, em ms, o dono tem para desistir de excluir a conta.
const PrazoExclusao = 7 * msPorDia

// garantirExclusao cria a coluna contas.apagar_em em bancos de antes da exclusão de conta.
func (b *Banco) garantirExclusao(ctx context.Context) error {
	tem, err := b.temColuna(ctx, "contas", "apagar_em")
	if err != nil || tem {
		return err
	}
	if _, err := b.exec(`ALTER TABLE contas ADD COLUMN apagar_em BIGINT`); err != nil {
		return fmt.Errorf("banco: migração de contas.apagar_em: %w", err)
	}
	return nil
}

// AgendarExclusao desativa a conta e corta todo acesso a ela: sessões, chave do agente e aplicativos.
// Devolve quando ela será apagada; pedir de novo não adia o prazo que já corre.
func (b *Banco) AgendarExclusao(conta, em int64) (int64, error) {
	b.evictSessoesDaConta(conta)
	b.evictChaveDaConta(conta)
	b.evictOAuthDaConta(conta)
	err := b.Transacao(func() error {
		if _, err := b.exec(`UPDATE contas SET apagar_em = COALESCE(apagar_em, ?) WHERE id = ?`, em, conta); err != nil {
			return err
		}
		if err := b.queryRow(`SELECT apagar_em FROM contas WHERE id = ?`, conta).Scan(&em); err != nil {
			return err
		}
		for _, q := range []string{
			`DELETE FROM sessoes WHERE conta = ?`,
			`DELETE FROM mfa_dispositivos WHERE conta = ?`,
			`DELETE FROM chaves WHERE conta = ?`,
			`DELETE FROM oauth_autorizacoes WHERE conta = ?`,
			`DELETE FROM tokens_recuperacao WHERE conta = ? AND usado_em IS NULL`,
		} {
			if _, err := b.exec(q, conta); err != nil {
				return err
			}
		}
		return nil
	})
	b.evictSessoesDaConta(conta)
	b.evictChaveDaConta(conta)
	b.evictOAuthDaConta(conta)
	if err != nil {
		return 0, fmt.Errorf("banco: agendar exclusão: %w", err)
	}
	return em, nil
}

// CancelarExclusao reativa a conta e diz se havia uma exclusão marcada.
func (b *Banco) CancelarExclusao(conta int64) (bool, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	r, err := b.exec(`UPDATE contas SET apagar_em = NULL WHERE id = ? AND apagar_em IS NOT NULL`, conta)
	if err != nil {
		return false, fmt.Errorf("banco: cancelar exclusão: %w", err)
	}
	n, err := r.RowsAffected()
	return n > 0, err
}

// ExclusaoMarcada diz se a conta está desativada, à espera de ser apagada.
func (b *Banco) ExclusaoMarcada(conta int64) bool {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var em sql.NullInt64
	return b.queryRow(`SELECT apagar_em FROM contas WHERE id = ?`, conta).Scan(&em) == nil && em.Valid
}

// ExclusaoMarcadaRapido verifica no pool somente leitura se a conta está marcada para exclusão (fora de m.mu).
func (b *Banco) ExclusaoMarcadaRapido(conta int64) bool {
	var marcada bool
	_ = b.comLeitura(func(db *sql.DB) error {
		var em sql.NullInt64
		if db.QueryRow(b.q(`SELECT apagar_em FROM contas WHERE id = ?`), conta).Scan(&em) == nil && em.Valid {
			marcada = true
		}
		return nil
	})
	return marcada
}

// exclusoesVencidas devolve as contas cujo prazo para desistir acabou.
func (b *Banco) exclusoesVencidas(agora int64) ([]int64, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	linhas, err := b.query(`SELECT id FROM contas WHERE apagar_em <= ? ORDER BY id`, agora)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var ids []int64
	for linhas.Next() {
		var id int64
		if err := linhas.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, linhas.Err()
}

// apagarVencida apaga a conta e tudo dela, se o prazo acabou e ninguém voltou a entrar nesse meio-tempo.
func (b *Banco) apagarVencida(conta, agora int64) (bool, error) {
	apagou := false
	err := b.Transacao(func() error {
		r, err := b.exec(`DELETE FROM contas WHERE id = ? AND apagar_em <= ?`, conta, agora)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		if err != nil || n == 0 {
			return err
		}
		apagou = true
		// negocios não tem chave estrangeira: a compra fica no histórico de preços, sem dizer de quem foi.
		_, err = b.exec(`UPDATE negocios SET comprador = 0 WHERE comprador = ?`, conta)
		return err
	})
	if err != nil {
		return false, fmt.Errorf("banco: apagar conta %d: %w", conta, err)
	}
	b.evictSessoesDaConta(conta)
	b.evictChaveDaConta(conta)
	b.evictOAuthDaConta(conta)
	return apagou, nil
}

// Desativar tira do vale o personagem de uma conta com exclusão marcada: o plano para, o que estava no
// mercado volta para ele e o grupo segue sem ele. Tudo fica guardado, para o caso de o dono desistir.
// Chamar sob m.mu, depois de Banco.AgendarExclusao.
func (m *Mundo) Desativar(conta int64) {
	if ofertas, err := m.Banco.OfertasDe(conta); err == nil {
		for _, o := range ofertas {
			m.isolar(fmt.Sprintf("oferta%d", o.ID), func() {
				_ = m.Mercado.atomico([]int64{conta}, func() error { return m.Mercado.devolver(o, "") })
			})
		}
		m.Mercado.invalidarResumo()
	}
	if gr := m.Grupos.DoPersonagem[conta]; gr != nil {
		m.Grupos.remover(gr, conta)
	}
	delete(m.Grupos.Convites, conta)
	if p := m.Jogadores[conta]; p != nil {
		p.D.Interrompido = nil // senão, ao parar o plano atual, o interrompido voltaria
		m.Retirar(conta)
	}
}

// ApagarContasVencidas apaga de vez as contas cujo prazo acabou. Chamar sob m.mu.
func (m *Mundo) ApagarContasVencidas(agora int64) int {
	ids, err := m.Banco.exclusoesVencidas(agora)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Exclusão de contas: %v\n", err)
		return 0
	}
	n := 0
	for _, id := range ids {
		apagou, err := m.Banco.apagarVencida(id, agora)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Exclusão de contas: %v\n", err)
			continue
		}
		if apagou {
			delete(m.Premios.pendentes, id)
			if m.Moderacao != nil {
				m.Moderacao.removerConta(id)
			}
			n++
		}
	}
	return n
}
