package jogo

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var mapaWiki = NewMapa()
var dadosWiki = DadosDaWiki(mapaWiki)

func chavesOrdenadasT[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for key := range m {
		k = append(k, key)
	}
	sort.Strings(k)
	return k
}

func igualStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestWikiDescricoesCompletas(t *testing.T) {
	if !igualStrings(chavesOrdenadasT(BICHOS), chavesOrdenadasT(CRIATURAS)) {
		t.Error("BICHOS != CRIATURAS")
	}
	if !igualStrings(chavesOrdenadasT(NATUREZA), chavesOrdenadasT(RECURSOS)) {
		t.Error("NATUREZA != RECURSOS")
	}
	if !igualStrings(chavesOrdenadasT(COISAS), chavesOrdenadasT(ITENS)) {
		t.Error("COISAS != ITENS")
	}
	ids := make([]string, len(LUGARES))
	for i, l := range LUGARES {
		ids[i] = l.ID
	}
	sort.Strings(ids)
	if !igualStrings(chavesOrdenadasT(LENDAS), ids) {
		t.Error("LENDAS != LUGARES")
	}
	for _, e := range mapaWiki.Estruturas {
		if _, ok := SERVICOS[e.Tipo]; !ok {
			t.Errorf("estrutura sem serviço na wiki: %s", e.Tipo)
		}
	}
}

func TestWikiOndeEncontrar(t *testing.T) {
	for k := range CRIATURAS {
		if len(dadosWiki.OndeCriaturas[k]) == 0 {
			t.Errorf("criatura sem onde: %s", k)
		}
	}
	for k := range RECURSOS {
		if len(dadosWiki.OndeRecursos[k]) == 0 {
			t.Errorf("recurso sem onde: %s", k)
		}
	}
	total := 0
	for _, l := range dadosWiki.OndeCriaturas {
		total += len(l)
	}
	if total != len(mapaWiki.Criaturas) {
		t.Errorf("ondeCriaturas total %d != criaturas %d", total, len(mapaWiki.Criaturas))
	}
}

func TestWikiTodoItemTemOrigem(t *testing.T) {
	for k, i := range ITENS {
		ok := i.Loja != 0
		if !ok {
			_, ok = RECEITAS[k]
		}
		if !ok {
			for _, r := range RECURSOS {
				if r.Item == k {
					ok = true
					break
				}
			}
		}
		if !ok {
			for _, c := range CRIATURAS {
				for _, s := range c.Saque {
					if s.Item == k {
						ok = true
						break
					}
				}
				if ok {
					break
				}
			}
		}
		if !ok {
			t.Errorf("item sem origem: %s", k)
		}
	}
}

func TestWikiTodoItemTemDesenho(t *testing.T) {
	raw, err := os.ReadFile("../../web/pintura.js")
	if err != nil {
		t.Skip("web/pintura.js não encontrado:", err)
	}
	s := string(raw)
	parte := func(a, b string) string {
		i := strings.Index(s, a)
		if i < 0 {
			return ""
		}
		j := strings.Index(s[i+len(a):], b)
		if j < 0 {
			return ""
		}
		return s[i : i+len(a)+j]
	}
	tem := func(sec, k string) bool {
		return regexp.MustCompile(`\b` + regexp.QuoteMeta(k) + `: `).MatchString(sec)
	}
	icones := parte("const ICONES", "const cacheIcone")
	estruturas := parte("export const ESTRUTURA", "\n};")
	criaturas := parte("export const CRIATURA", "// ---------- estruturas")
	recursos := parte("export const RECURSO", "// ---------- casas")
	for k := range ITENS {
		if !tem(icones, k) {
			t.Errorf("item sem desenho: %s", k)
		}
	}
	for _, e := range mapaWiki.Estruturas {
		if e.Tipo == "fogueira" || e.Tipo == "encarregado" {
			continue
		}
		if !tem(estruturas, e.Tipo) {
			t.Errorf("estrutura sem desenho: %s", e.Tipo)
		}
	}
	for k := range CRIATURAS {
		if !tem(criaturas, k) {
			t.Errorf("criatura sem desenho: %s", k)
		}
	}
	for k := range RECURSOS {
		if !tem(recursos, k) {
			t.Errorf("recurso sem desenho: %s", k)
		}
	}
}
