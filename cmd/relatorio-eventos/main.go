// Como vão os eventos: participação, vitórias, prêmios e ouro, para decidir a próxima fase.
// Só lê; rode numa CÓPIA do banco.
// Uso: go run ./cmd/relatorio-eventos copia.db [dias=14]
package main

import (
	"database/sql"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	_ "modernc.org/sqlite"
)

const (
	diaMs       int64 = 86_400_000
	vezesJuntos       = 5
)

// ResumoModelo resume as ocorrências encerradas de um modelo.
type ResumoModelo struct {
	Modelo               string
	Total                int
	ComGente             int
	Vitorias             int
	Derrotas             int
	Canceladas           int
	Participacoes        int
	Elegiveis            int
	Quedas               int
	Recomendados         int
	RecomendadosVenceram int
	Minutos              float64
}

// LinhaOuroDia mostra o peso dos eventos no ouro criado num dia.
type LinhaOuroDia struct {
	Dia     int64
	Eventos int64
	Total   int64
}

// ParFrequente marca duas contas que apareceram juntas em muitos eventos pequenos.
type ParFrequente struct {
	A      string
	B      string
	Juntos int
}

// PortaoFase2 avalia os critérios mínimos de homologação.
type PortaoFase2 struct {
	Participacao  float64
	Vitorias      float64
	PiorDiaDeOuro float64
	Passa         bool
}

// RelatorioEventos reúne o relatório completo de eventos.
type RelatorioEventos struct {
	Modelos    []ResumoModelo
	Modos      map[string]int
	Pendentes  int
	Pagamentos int
	SemLinha   int
	Ouro       []LinhaOuroDia
	Pares      []ParFrequente
	Portao     PortaoFase2
}

type ocRow struct {
	id, modelo, estado string
	inicio, fim        int64
}

type paRow struct {
	ocorrencia, modo, nome     string
	conta                      int64
	nivel, mortes, elegivel    int
}

func uriSomenteLeitura(arquivo string) (string, error) {
	abs, err := filepath.Abs(arquivo)
	if err != nil {
		return "", err
	}
	return (&url.URL{Scheme: "file", Path: abs, RawQuery: "mode=ro&_pragma=query_only(1)"}).String(), nil
}

// Relatorio analisa uma cópia do banco em modo somente leitura.
func Relatorio(arquivo string, dias int, agoraMs int64) (*RelatorioEventos, error) {
	if dias <= 0 {
		dias = 14
	}
	uri, err := uriSomenteLeitura(arquivo)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA query_only = ON`); err != nil {
		return nil, err
	}
	desde := agoraMs - int64(dias)*diaMs

	ocRows, err := db.Query(`SELECT id, modelo, inicio, fim, estado FROM ocorrencias WHERE fim IS NOT NULL AND inicio >= ? ORDER BY inicio`, desde)
	if err != nil {
		return nil, err
	}
	var ocs []ocRow
	for ocRows.Next() {
		var r ocRow
		if err := ocRows.Scan(&r.id, &r.modelo, &r.inicio, &r.fim, &r.estado); err != nil {
			ocRows.Close()
			return nil, err
		}
		ocs = append(ocs, r)
	}
	ocRows.Close()
	if err := ocRows.Err(); err != nil {
		return nil, err
	}

	paRows, err := db.Query(`SELECT p.ocorrencia, p.conta, p.nivel, p.modo, p.mortes, p.elegivel, c.nome
		FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia JOIN contas c ON c.id = p.conta
		WHERE o.fim IS NOT NULL AND o.estado <> 'cancelada' AND (p.modos <> '{}' OR o.categoria = 'masmorra') AND o.inicio >= ?`, desde)
	if err != nil {
		return nil, err
	}
	porOc := map[string][]paRow{}
	modos := map[string]int{}
	for paRows.Next() {
		var p paRow
		if err := paRows.Scan(&p.ocorrencia, &p.conta, &p.nivel, &p.modo, &p.mortes, &p.elegivel, &p.nome); err != nil {
			paRows.Close()
			return nil, err
		}
		porOc[p.ocorrencia] = append(porOc[p.ocorrencia], p)
		modos[p.modo]++
	}
	paRows.Close()
	if err := paRows.Err(); err != nil {
		return nil, err
	}

	porModelo := map[string][]ocRow{}
	for _, o := range ocs {
		porModelo[o.modelo] = append(porModelo[o.modelo], o)
	}
	nomesMod := make([]string, 0, len(porModelo))
	for k := range porModelo {
		nomesMod = append(nomesMod, k)
	}
	sort.Strings(nomesMod)
	modelos := make([]ResumoModelo, 0, len(nomesMod))
	totalOcs, totalComGente, totalRec, totalRecV := 0, 0, 0, 0
	for _, mid := range nomesMod {
		l := porModelo[mid]
		def, temDef := jogo.MODELOS[jogo.ModeloId(mid)]
		rm := ResumoModelo{Modelo: mid, Total: len(l)}
		var somaMin float64
		for _, o := range l {
			switch o.estado {
			case "concluida":
				rm.Vitorias++
			case "fracassada":
				rm.Derrotas++
			case "cancelada":
				rm.Canceladas++
			}
			ps := porOc[o.id]
			if len(ps) > 0 {
				rm.ComGente++
				somaMin += float64(o.fim-o.inicio) / 60_000
			}
			for _, p := range ps {
				rm.Participacoes++
				if p.elegivel != 0 {
					rm.Elegiveis++
				}
				rm.Quedas += p.mortes
				if temDef && p.nivel >= def.Recomendado[0] && p.nivel <= def.Recomendado[1] {
					rm.Recomendados++
					if o.estado == "concluida" {
						rm.RecomendadosVenceram++
					}
				}
			}
		}
		if rm.ComGente > 0 {
			rm.Minutos = somaMin / float64(rm.ComGente)
		}
		totalOcs += rm.Total
		totalComGente += rm.ComGente
		totalRec += rm.Recomendados
		totalRecV += rm.RecomendadosVenceram
		modelos = append(modelos, rm)
	}

	paresMap := map[string]*ParFrequente{}
	for _, ps := range porOc {
		if len(ps) > 3 {
			continue
		}
		for _, a := range ps {
			for _, b := range ps {
				if a.conta < b.conta {
					k := fmt.Sprintf("%d|%d", a.conta, b.conta)
					pf := paresMap[k]
					if pf == nil {
						pf = &ParFrequente{A: a.nome, B: b.nome}
						paresMap[k] = pf
					}
					pf.Juntos++
				}
			}
		}
	}
	pares := []ParFrequente{}
	for _, pf := range paresMap {
		if pf.Juntos >= vezesJuntos {
			pares = append(pares, *pf)
		}
	}
	sort.Slice(pares, func(i, j int) bool { return pares[i].Juntos > pares[j].Juntos })

	ouroRows, err := db.Query(`SELECT dia, SUM(CASE WHEN origem = 'eventos' THEN criado ELSE 0 END), SUM(criado)
		FROM economia WHERE morador = 0 GROUP BY dia ORDER BY dia DESC LIMIT ?`, dias)
	if err != nil {
		return nil, err
	}
	var ouro []LinhaOuroDia
	for ouroRows.Next() {
		var l LinhaOuroDia
		if err := ouroRows.Scan(&l.Dia, &l.Eventos, &l.Total); err != nil {
			ouroRows.Close()
			return nil, err
		}
		ouro = append(ouro, l)
	}
	ouroRows.Close()
	for i, j := 0, len(ouro)-1; i < j; i, j = i+1, j-1 {
		ouro[i], ouro[j] = ouro[j], ouro[i]
	}

	contar := func(q string, args ...any) int {
		var n int
		_ = db.QueryRow(q, args...).Scan(&n)
		return n
	}
	pendentes := contar(`SELECT COUNT(*) FROM recompensas WHERE entregue_em IS NULL`)
	pagamentos := contar(`SELECT COUNT(*) FROM recompensas WHERE pago_em >= ?`, desde)
	semLinha := contar(`SELECT COUNT(*) FROM recompensas r JOIN ocorrencias o ON o.id = r.origem LEFT JOIN participacoes p ON p.ocorrencia = r.origem AND p.conta = r.conta WHERE p.conta IS NULL OR p.elegivel = 0`)

	denPart := float64(totalOcs)
	if denPart == 0 {
		denPart = 1
	}
	denVit := float64(totalRec)
	if denVit == 0 {
		denVit = 1
	}
	participacao := float64(totalComGente) / denPart
	vitorias := float64(totalRecV) / denVit
	pior := 0.0
	for _, o := range ouro {
		if o.Total > 0 {
			pior = math.Max(pior, float64(o.Eventos)/float64(o.Total))
		}
	}
	return &RelatorioEventos{
		Modelos:    modelos,
		Modos:      modos,
		Pendentes:  pendentes,
		Pagamentos: pagamentos,
		SemLinha:   semLinha,
		Ouro:       ouro,
		Pares:      pares,
		Portao: PortaoFase2{
			Participacao:  participacao,
			Vitorias:      vitorias,
			PiorDiaDeOuro: pior,
			Passa:         participacao >= 0.6 && vitorias >= 0.7 && semLinha == 0 && pior < 0.05,
		},
	}, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: go run ./cmd/relatorio-eventos copia.db [dias]")
		os.Exit(1)
	}
	arquivo := os.Args[1]
	if _, err := os.Stat(arquivo); err != nil {
		fmt.Fprintln(os.Stderr, "Uso: go run ./cmd/relatorio-eventos copia.db [dias]")
		os.Exit(1)
	}
	dias := 14
	if len(os.Args) >= 3 {
		if n, err := strconv.Atoi(os.Args[2]); err == nil && n > 0 {
			dias = n
		}
	}
	r, err := Relatorio(arquivo, dias, time.Now().UnixMilli())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pct := func(n float64) string { return strings.ReplaceAll(fmt.Sprintf("%.1f%%", n*100), ".", ",") }
	sim := func(b bool) string {
		if b {
			return "ok"
		}
		return "FORA"
	}
	for _, m := range r.Modelos {
		fmt.Printf("%s: %d encerrados, %d com participante; %d vitórias, %d derrotas, %d cancelados; %d participações (%d com prêmio), %d quedas, %.1f min em média desde a abertura.\n",
			m.Modelo, m.Total, m.ComGente, m.Vitorias, m.Derrotas, m.Canceladas, m.Participacoes, m.Elegiveis, m.Quedas, m.Minutos)
	}
	modKeys := make([]string, 0, len(r.Modos))
	for k := range r.Modos {
		modKeys = append(modKeys, k)
	}
	sort.Strings(modKeys)
	modTxt := "nenhuma"
	if len(modKeys) > 0 {
		partes := make([]string, len(modKeys))
		for i, k := range modKeys {
			partes[i] = fmt.Sprintf("%s %d", k, r.Modos[k])
		}
		modTxt = strings.Join(partes, ", ")
	}
	fmt.Printf("Participações por modo: %s. Prêmios pagos: %d; ainda na caixa: %d.\n", modTxt, r.Pagamentos, r.Pendentes)
	for _, o := range r.Ouro {
		f := 0.0
		if o.Total > 0 {
			f = float64(o.Eventos) / float64(o.Total)
		}
		fmt.Printf("  %s: eventos %d de %d de ouro criado (%s)\n", time.UnixMilli(o.Dia).UTC().Format("2006-01-02"), o.Eventos, o.Total, pct(f))
	}
	if len(r.Pares) > 0 {
		fmt.Println("Pares a conferir:")
		for _, p := range r.Pares {
			fmt.Printf("  %s e %s: %d eventos com até 3 pessoas\n", p.A, p.B, p.Juntos)
		}
	}
	pt := r.Portao
	status := "NÃO PASSA"
	if pt.Passa {
		status = "PASSA"
	}
	fmt.Printf("Portão da Fase 2: com participante %s (mín. 60%%) %s; vitórias no nível recomendado %s (mín. 70%%) %s; prêmio sem participação elegível %d %s; pior dia de ouro %s (máx. 5%%) %s. %s\n",
		pct(pt.Participacao), sim(pt.Participacao >= 0.6),
		pct(pt.Vitorias), sim(pt.Vitorias >= 0.7),
		r.SemLinha, sim(r.SemLinha == 0),
		pct(pt.PiorDiaDeOuro), sim(pt.PiorDiaDeOuro < 0.05), status)
}
