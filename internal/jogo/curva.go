package jogo

import (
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

// XpDoNivel é a experiência total que cada nível pede, na curva em vigor.
func XpDoNivel(n int) int {
	if curva.Load() == CURVA_DO_FOLEGO {
		return encarecer(xpDeSempre(n))
	}
	return xpDeSempre(n)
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
func (b *Banco) UsarCurva(doFolego bool) (int, error) {
	para := CURVA_DE_SEMPRE
	if doFolego {
		para = CURVA_DO_FOLEGO
	}
	n := 0
	err := b.Transacao(func() error {
		linhas, err := b.query(`SELECT id, dados FROM personagens`)
		if err != nil {
			return err
		}
		defer linhas.Close()
		novas := map[int64]string{}
		for linhas.Next() {
			var id int64
			var dados string
			if err := linhas.Scan(&id, &dados); err != nil {
				return err
			}
			if texto, ok := converterFicha(dados, para); ok {
				novas[id] = texto
			}
		}
		if err := linhas.Err(); err != nil {
			return err
		}
		linhas.Close()
		for id, texto := range novas {
			if _, err := b.exec(`UPDATE personagens SET dados = ? WHERE id = ?`, texto, id); err != nil {
				return err
			}
		}
		n = len(novas)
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
