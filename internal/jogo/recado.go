// As etapas de escutar e de dizer: ficar parado num lugar até ouvir, e dizer a um chefe o que ele espera.
// Este repositório é público e a graça é descobrir o nome: aqui fica só o resumo dele, nunca o nome.
package jogo

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

const (
	ALCANCE_RECADO  = 3  // casas entre quem diz e quem ouve
	PALAVRAS_RECADO = 12 // mais do que isso é lista de palpites, não recado
)

// resumoDoNome é o SHA-256 do nome que falta no recado, em minúsculas e sem acento.
var resumoDoNome = "d11c29cbc951f3543b69200e99f6e516c883d33c3088a71ef06989ea17ca471a"

// palavrasDe separa o texto em palavras minúsculas, sem acento nem pontuação.
func palavrasDe(texto string) []string {
	limpo := strings.Map(func(r rune) rune {
		r = unicode.ToLower(r)
		if base, ok := semAcento[r]; ok {
			return base
		}
		return r
	}, texto)
	return strings.FieldsFunc(limpo, func(r rune) bool { return !unicode.IsLetter(r) })
}

// recadoCerto diz se o texto entrega o recado: o nome e a licença para descansar, em qualquer ordem.
func recadoCerto(texto string) bool {
	ps := palavrasDe(texto)
	if len(ps) > PALAVRAS_RECADO || slices.Contains(ps, "nao") || slices.Contains(ps, "nunca") {
		return false
	}
	nome, descanso := false, false
	for _, p := range ps {
		s := sha256.Sum256([]byte(p))
		nome = nome || hex.EncodeToString(s[:]) == resumoDoNome
		descanso = descanso || strings.HasPrefix(p, "descans")
	}
	return nome && descanso
}

// trazRecado devolve o quadro em que o personagem está para dizer algo a esse chefe, ou "".
func (c *Contratos) trazRecado(p *Jogador, chefe string) string {
	for _, id := range QUADROS {
		if e, _, ok := c.EtapaEmCurso(p, id); ok && e.Tipo == TipoDizer && e.Alvo == chefe {
			return id
		}
	}
	return ""
}

// entregouRecado diz se a história do recado já acabou para o personagem: para ele, o brejo se calou.
func (c *Contratos) entregouRecado(p *Jogador) bool {
	return c.Quadro(p, "pouso").Missao >= len(Historias["pouso"].Missoes)
}

// dizerRecado trata a fala de quem está nessa etapa. Devolve false quando é conversa comum, que segue para o chat.
func (c *Contratos) dizerRecado(p *Jogador, texto string) (Resultado, bool) {
	m := c.mundo
	if p.RenasceEm != 0 || p.SalaID != SalaMundo {
		return Resultado{}, false
	}
	for _, g := range m.chefes {
		id := c.trazRecado(p, g.Tipo)
		if id == "" {
			continue
		}
		if g.RenasceEm != 0 || g.Alvo != nil || g.Voltando || cheb(p.X, p.Y, g.X, g.Y) > ALCANCE_RECADO {
			// Longe dele, a frase não vai ao chat, para não contar o fim aos outros. Vale também para a errada: a recusa não confirma nada.
			if slices.ContainsFunc(palavrasDe(texto), func(s string) bool { return strings.HasPrefix(s, "descans") }) {
				return Falha(fmt.Sprintf("Um recado se entrega em mãos: chegue a até %d casas do %s, quando ele não estiver lutando.", ALCANCE_RECADO, CRIATURAS[g.Tipo].Nome)), true
			}
			return Resultado{}, false
		}
		if !recadoCerto(texto) {
			g.Alvo = p
			m.abrirLuta(g)
			m.Evento(p, "missao", fmt.Sprintf("%s não reconhece o recado e ergue a arma.", CRIATURAS[g.Tipo].Nome))
			return Resultado{Ok: true}, true
		}
		g.LivreEm = max64i(g.LivreEm, m.Agora+6000)
		m.dizer(g, "Então ele lembrou.")
		m.Evento(p, "missao", fmt.Sprintf("%s baixa a arma: “Então ele lembrou.”", CRIATURAS[g.Tipo].Nome))
		c.Registrar(p, TipoDizer, g.Tipo)
		return Resultado{Ok: true}, true
	}
	return Resultado{}, false
}

// escutar conta, uma vez por segundo, quem está parado onde a etapa pede. Quem anda recomeça.
func (c *Contratos) escutar(p *Jogador, lugar *Lugar) {
	aqui := Ponto{X: p.X, Y: p.Y}
	parado := p.EscutaEm == aqui && p.RenasceEm == 0 && lugar != nil
	p.EscutaEm = aqui
	for _, id := range QUADROS {
		e, feito, ok := c.EtapaEmCurso(p, id)
		if !ok || e.Tipo != TipoEscutar {
			continue
		}
		if !parado || lugar.ID != e.Alvo {
			if feito > 0 {
				p.D.Quadros[id].Etapa.Feito = 0
				MarcarEuSujo(p, EuQuadros)
			}
			continue
		}
		if n := len(e.Ouve); n > 0 && (feito+1)*n/e.Quantidade > feito*n/e.Quantidade {
			c.mundo.Evento(p, "missao", e.Ouve[(feito+1)*n/e.Quantidade-1])
		}
		p.D.Quadros[id].Etapa.Feito++
		MarcarEuSujo(p, EuQuadros)
		if feito+1 >= e.Quantidade {
			c.avancar(p, id)
		}
	}
}
