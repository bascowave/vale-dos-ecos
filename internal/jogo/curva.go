package jogo

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sync/atomic"
)

// Curva de experiência. A de sempre é cúbica. A do fôlego é igual até o nível 10 e, dali em diante, cobra
// 50% a mais por nível. A ficha guarda a experiência total, então ela traz a marca da curva em que está
// (DadosPersonagem.Curva) e é convertida, sem mudar de nível nem a parte já andada, sempre que a do servidor
// é outra. Serve nos dois sentidos: desligar o fôlego devolve os números antigos.
const (
	CURVA_DE_SEMPRE = 0
	CURVA_DO_FOLEGO = 1

	NIVEL_DO_CUSTO = 10 // até aqui as duas curvas são iguais
)

var curva atomic.Int32

func xpDeSempre(n int) int {
	if n <= 1 {
		return 0
	}
	return int(math.Round(40 * math.Pow(float64(n-1), 3)))
}

// encarecer leva um total da curva de sempre para a do fôlego; baratear faz a volta exata.
func encarecer(xp int) int {
	if base := xpDeSempre(NIVEL_DO_CUSTO); xp > base {
		return base + (3*(xp-base)+1)/2
	}
	return xp
}

func baratear(xp int) int {
	if base := xpDeSempre(NIVEL_DO_CUSTO); xp > base {
		return base + (2*(xp-base)+1)/3
	}
	return xp
}

func xpDoNivelNaCurva(n, c int) int {
	if c == CURVA_DO_FOLEGO {
		return encarecer(xpDeSempre(n))
	}
	return xpDeSempre(n)
}

func nivelDoXpNaCurva(xp, c int) int {
	n := 1
	for n < NIVEL_MAXIMO && xp >= xpDoNivelNaCurva(n+1, c) {
		n++
	}
	return n
}

func somaDosNiveisNaCurva(xp map[Pericia]int, c int) int {
	s := 0
	for k := range PERICIAS {
		s += nivelDoXpNaCurva(xp[Pericia(k)], c)
	}
	return s
}

// XpDoNivel é a experiência total que cada nível pede, na curva em vigor.
func XpDoNivel(n int) int {
	return xpDoNivelNaCurva(n, int(curva.Load()))
}

// converterXP troca de curva a experiência total. A de cada modo acompanha na mesma proporção: assim a parte
// de cada um no total não muda, e uma conquista futura não aparece como "sem registro".
func converterXP(xp map[Pericia]int, modos XpPorModo, para int) {
	troca := encarecer
	if para == CURVA_DE_SEMPRE {
		troca = baratear
	}
	for k, v := range xp {
		novo := troca(v)
		xp[k] = novo
		if novo == v {
			continue
		}
		for _, m := range modos {
			if n, tem := m[k]; tem {
				m[k] = jsRound(float64(n) * float64(novo) / float64(v))
			}
		}
	}
}

// acertarCurva deixa a ficha na curva em vigor. Vale também para a ficha nova, que nasce sem experiência.
func acertarCurva(d *DadosPersonagem) {
	if c := int(curva.Load()); d.Curva != c {
		converterXP(d.XP, d.XpModo, c)
		d.Curva = c
	}
}

// UsarCurva escolhe a curva e converte de uma vez as fichas guardadas que estão na outra. Deve rodar antes
// de o mundo abrir: o ranking lê a experiência direto do banco. Devolve quantas fichas mudaram.
// Só mexe na experiência e na marca; a ficha ilegível fica como está, e Entrar já a deixa de fora.
// Atualiza também ranking_resumo atomicamente na mesma transação (compatível com SQLite e PostgreSQL 17).
func (b *Banco) UsarCurva(doFolego bool) (int, error) {
	para := CURVA_DE_SEMPRE
	if doFolego {
		para = CURVA_DO_FOLEGO
	}
	type fichaConvertida struct {
		id       int64
		texto    string
		salvo    int64
		nome     string
		soma     int
		compacto string
		okResumo bool
	}
	n := 0
	err := b.Transacao(func() error {
		ctx := context.Background()
		linhas, err := b.query(`SELECT id, dados, salvo FROM personagens`)
		if err != nil {
			return err
		}
		var novas []fichaConvertida
		for linhas.Next() {
			var id, salvo int64
			var dados string
			if err := linhas.Scan(&id, &dados, &salvo); err != nil {
				_ = linhas.Close()
				return err
			}
			if texto, ok := converterFicha(dados, para); ok {
				nome, soma, compacto, okResumo := extrairResumoRankingNaCurva(id, nil, []byte(texto), para)
				novas = append(novas, fichaConvertida{
					id: id, texto: texto, salvo: salvo,
					nome: nome, soma: soma, compacto: compacto, okResumo: okResumo,
				})
			}
		}
		if err := linhas.Err(); err != nil {
			_ = linhas.Close()
			return err
		}
		if err := linhas.Close(); err != nil {
			return err
		}
		if len(novas) > 0 {
			stmtP, err := b.prepare(ctx, `UPDATE personagens SET dados = ? WHERE id = ?`)
			if err != nil {
				return err
			}
			defer stmtP.Close()
			stmtR, err := b.prepare(ctx, `INSERT INTO ranking_resumo (conta, nome, soma_niveis, dados_ranking, salvo) VALUES (?, ?, ?, ?, ?)
				ON CONFLICT (conta) DO UPDATE SET nome = excluded.nome, soma_niveis = excluded.soma_niveis, dados_ranking = excluded.dados_ranking, salvo = excluded.salvo`)
			if err != nil {
				return err
			}
			defer stmtR.Close()
			for _, f := range novas {
				if _, err := stmtP.ExecContext(ctx, f.texto, f.id); err != nil {
					return err
				}
				if f.okResumo {
					if _, err := stmtR.ExecContext(ctx, f.id, f.nome, f.soma, f.compacto, f.salvo); err != nil {
						return err
					}
				}
			}
			n = len(novas)
		}
		// Atualiza soma_niveis em ranking_resumo caso o teto de nível tenha mudado (ex.: 40 -> 50)
		// para contas já na curva certa que acumularam XP além do teto anterior.
		type resumoDesatualizado struct {
			conta    int64
			soma     int
			compacto string
		}
		linhasR, err := b.query(`SELECT conta, soma_niveis, dados_ranking FROM ranking_resumo`)
		if err != nil {
			return err
		}
		var atualizar []resumoDesatualizado
		for linhasR.Next() {
			var conta int64
			var somaSalva int
			var raw string
			if err := linhasR.Scan(&conta, &somaSalva, &raw); err != nil {
				_ = linhasR.Close()
				return err
			}
			var r resumoRankingJSON
			if err := json.Unmarshal([]byte(raw), &r); err != nil || len(r.XP) == 0 {
				continue
			}
			somaNova := somaDosNiveisNaCurva(r.XP, para)
			if somaNova == somaSalva && r.SomaNiveis == somaNova {
				continue
			}
			r.SomaNiveis = somaNova
			buf, err := json.Marshal(r)
			if err != nil {
				continue
			}
			atualizar = append(atualizar, resumoDesatualizado{conta: conta, soma: somaNova, compacto: string(buf)})
		}
		if err := linhasR.Err(); err != nil {
			_ = linhasR.Close()
			return err
		}
		if err := linhasR.Close(); err != nil {
			return err
		}
		if len(atualizar) > 0 {
			stmtU, err := b.prepare(ctx, `UPDATE ranking_resumo SET soma_niveis = ?, dados_ranking = ? WHERE conta = ?`)
			if err != nil {
				return err
			}
			defer stmtU.Close()
			for _, u := range atualizar {
				if _, err := stmtU.ExecContext(ctx, u.soma, u.compacto, u.conta); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("banco: converter a experiência: %w", err)
	}
	curva.Store(int32(para))
	return n, nil
}

// converterFicha troca só os campos da experiência, para não perder nada que esta versão não conheça.
func converterFicha(dados string, para int) (string, bool) {
	var campos map[string]json.RawMessage
	var d struct {
		XP     map[Pericia]int `json:"xp"`
		XpModo XpPorModo       `json:"xpModo"`
		Curva  int             `json:"curva"`
	}
	if json.Unmarshal([]byte(dados), &campos) != nil || campos == nil || json.Unmarshal([]byte(dados), &d) != nil || d.Curva == para {
		return "", false
	}
	converterXP(d.XP, d.XpModo, para)
	por := func(nome string, v any) {
		if t, err := json.Marshal(v); err == nil {
			campos[nome] = t
		}
	}
	if d.XP != nil {
		por("xp", d.XP)
	}
	if d.XpModo != nil {
		por("xpModo", d.XpModo)
	}
	por("curva", para)
	texto, err := json.Marshal(campos)
	return string(texto), err == nil
}
