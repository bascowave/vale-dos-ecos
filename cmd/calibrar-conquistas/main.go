// Compara as metas das conquistas com o ritmo medido na contagem silenciosa (CONQUISTAS=contar).
// Só leitura: rode numa cópia do banco, nunca no arquivo em uso.
// Uso: go run ./cmd/calibrar-conquistas copia-do-vale.db [amostra mínima em horas, padrão 2]
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	_ "modernc.org/sqlite"
)

type amostraRitmo struct {
	n     float64
	s     float64
	gente int
}

var alvoHoras = map[jogo.Raridade]float64{
	jogo.RaridadeComum: 1.5,
	jogo.RaridadeRara:  7.5,
	jogo.RaridadeEpica: 30,
}

func calibrar(arquivo string, minimo float64, out io.Writer) error {
	if arquivo == "" || !(minimo >= 0) {
		return fmt.Errorf("Uso: go run ./cmd/calibrar-conquistas copia-do-vale.db [amostra mínima em horas]")
	}
	abs, err := filepath.Abs(arquivo)
	if err != nil {
		return err
	}
	uri := "file:" + filepath.ToSlash(abs) + "?mode=ro&immutable=1"
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	lerMundo := func(chave string) ([]byte, bool) {
		var val string
		if err := db.QueryRow(`SELECT valor FROM mundo WHERE chave = ?`, chave).Scan(&val); err != nil {
			return nil, false
		}
		return []byte(val), true
	}

	moradores := map[int64]bool{}
	if raw, ok := lerMundo("moradores"); ok {
		var mp map[string]int64
		if json.Unmarshal(raw, &mp) == nil {
			for _, id := range mp {
				moradores[id] = true
			}
		}
	}

	ritmo := map[string]*amostraRitmo{}
	pessoas := 0
	rows, err := db.Query(`SELECT id, dados FROM personagens`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var dados string
		if err := rows.Scan(&id, &dados); err != nil {
			continue
		}
		var doc struct {
			Feitos *jogo.DadosFeitos `json:"feitos"`
		}
		if err := json.Unmarshal([]byte(dados), &doc); err != nil || doc.Feitos == nil || moradores[id] {
			continue
		}
		pessoas++
		for k, par := range doc.Feitos.Ritmo {
			r := ritmo[k]
			if r == nil {
				r = &amostraRitmo{}
				ritmo[k] = r
			}
			r.n += par[0]
			r.s += par[1]
			r.gente++
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	desdeTxt := ""
	if raw, ok := lerMundo("conquistas"); ok {
		var inicio jogo.InicioFeitos
		if json.Unmarshal(raw, &inicio) == nil && inicio.Desde != 0 {
			desdeTxt = ", desde " + time.UnixMilli(inicio.Desde).Format("02/01/2006")
		}
	}
	fmt.Fprintf(out, "%d personagem(ns) com contagem%s. Moradores ficam de fora.\n", pessoas, desdeTxt)
	fmt.Fprintln(out, "conquista | meta | horas no ritmo medido | esperado | amostra | leitura")

	sem := 0
	for _, c := range jogo.CONQUISTAS {
		if c.Requer != "" || c.Raridade == nil || len(c.Partes) != 1 || len(c.Partes[0].Chaves) == 0 {
			continue
		}
		primeira := c.Partes[0].Chaves[0]
		if !strings.HasPrefix(primeira, "coleta:") && !strings.HasPrefix(primeira, "abate:") && !strings.HasPrefix(primeira, "feito:") {
			continue
		}
		p := c.Partes[0]
		n, s := 0.0, 0.0
		maxGente := 0
		for _, k := range p.Chaves {
			if r := ritmo[k]; r != nil {
				n += r.n
				s += r.s
				if r.gente > maxGente {
					maxGente = r.gente
				}
			}
		}
		if n == 0 || s < minimo*3600 {
			sem++
			continue
		}
		horas := float64(p.Meta) * s / n / 3600
		esperado := alvoHoras[*c.Raridade]
		vezes := horas / esperado
		leitura := "dentro da faixa"
		if vezes > 1.5 {
			leitura = "puxada: considere baixar"
		} else if vezes < 0.67 {
			leitura = "folgada: considere subir"
		}
		amostra := fmt.Sprintf("%s em %s h de %d pessoa(s)", jogo.FormatarDecimalPTBR(n), jogo.FormatarDecimalPTBR(s/3600), maxGente)
		fmt.Fprintf(out, "%s | %d | %s | %s | %s | %s\n",
			c.ID, p.Meta, jogo.FormatarDecimalPTBR(horas), jogo.FormatarDecimalPTBR(esperado), amostra, leitura)
	}
	if sem > 0 {
		fmt.Fprintf(out, "%d conquista(s) ainda sem amostra de %s h.\n", sem, jogo.FormatarDecimalPTBR(minimo))
	}
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: go run ./cmd/calibrar-conquistas copia-do-vale.db [amostra mínima em horas]")
		os.Exit(1)
	}
	minimo := 2.0
	if len(os.Args) >= 3 {
		v, err := strconv.ParseFloat(os.Args[2], 64)
		if err != nil || !(v >= 0) {
			fmt.Fprintln(os.Stderr, "Uso: go run ./cmd/calibrar-conquistas copia-do-vale.db [amostra mínima em horas]")
			os.Exit(1)
		}
		minimo = v
	}
	if err := calibrar(os.Args[1], minimo, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
