// Procura saldos e negócios fora do padrão. Só lê, e é para rodar numa CÓPIA do banco, longe do servidor do jogo.
// Uso: go run ./cmd/auditoria-saldos copia.db [--nomes]
// Um achado é um motivo para olhar, não uma acusação: sorte, chefe e venda feita com o jogo fechado também fogem da média.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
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

// Achado descreve um valor suspeito ou inválido encontrado na auditoria.
type Achado struct {
	Nivel string
	Conta int64
	Nome  string
	Texto string
}

// Relatorio resume a auditoria de uma cópia do banco.
type Relatorio struct {
	Contas   int
	Negocios int
	Desde    *int64
	Achados  []Achado
}

const (
	ouroInicial   int64 = 15
	folga         int64 = 1000
	vezesOPreco   int64 = 20
	negocioMinimo int64 = 2000
	vezesAMediana int64 = 20
	saldoMinimo   int64 = 20_000
	maxSafeInt    int64 = 9_007_199_254_740_991
)

func fmtNum(n int64) string {
	neg := n < 0
	var s string
	if neg {
		s = strconv.FormatUint(uint64(-n), 10)
	} else {
		s = strconv.FormatInt(n, 10)
	}
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	pre := len(s) % 3
	if pre == 0 {
		pre = 3
	}
	b.WriteString(s[:pre])
	for i := pre; i < len(s); i += 3 {
		b.WriteByte('.')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func inteiroSeguro(raw json.RawMessage) (int64, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, false
	}
	if strings.ContainsAny(s, "\"eE.") || s == "true" || s == "false" || s[0] == '{' || s[0] == '[' {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	if n > maxSafeInt || n < -maxSafeInt {
		return 0, false
	}
	return n, true
}

func numeroFinito(raw json.RawMessage) (float64, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" || strings.ContainsAny(s, "\"") || s == "true" || s == "false" || s[0] == '{' || s[0] == '[' {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f != f || f > 1e308 || f < -1e308 {
		return 0, false
	}
	return f, true
}

func uriSomenteLeitura(arquivo string) (string, error) {
	abs, err := filepath.Abs(arquivo)
	if err != nil {
		return "", err
	}
	u := url.URL{
		Scheme:   "file",
		Path:     abs,
		RawQuery: "mode=ro&_pragma=query_only(1)",
	}
	return u.String(), nil
}

type personagemAud struct {
	ID       int64                      `json:"id"`
	Nome     string                     `json:"nome"`
	Criado   float64                    `json:"criado"`
	Ouro     json.RawMessage            `json:"ouro"`
	Mochila  map[string]json.RawMessage `json:"mochila"`
	Cofre    map[string]json.RawMessage `json:"cofre"`
	Chao     []monteAud                 `json:"chao"`
	Historia *historiaAud               `json:"historia"`
}

type monteAud struct {
	Item string          `json:"item"`
	N    json.RawMessage `json:"n"`
}

type historiaAud struct {
	Desde float64         `json:"desde"`
	Ouro  json.RawMessage `json:"ouro"`
}

func temColuna(db *sql.DB, tabela, coluna string) bool {
	rows, err := db.Query("PRAGMA table_info(" + tabela + ")")
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var nome, tipo string
		var notNull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &nome, &tipo, &notNull, &dflt, &pk); err == nil && nome == coluna {
			return true
		}
	}
	return false
}

func Auditar(arquivo string) (*Relatorio, error) {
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

	rows, err := db.Query(`SELECT dados FROM personagens`)
	if err != nil {
		return nil, err
	}
	var gente []personagemAud
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, err
		}
		var d personagemAud
		if err := json.Unmarshal([]byte(raw), &d); err != nil {
			rows.Close()
			return nil, err
		}
		gente = append(gente, d)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	nomes := make(map[int64]string, len(gente))
	var saldos []int64
	for _, d := range gente {
		nomes[d.ID] = d.Nome
		if f, ok := numeroFinito(d.Ouro); ok && f > 0 {
			if n, ok := inteiroSeguro(d.Ouro); ok {
				saldos = append(saldos, n)
			}
		}
	}
	sort.Slice(saldos, func(i, j int) bool { return saldos[i] < saldos[j] })
	var mediana int64
	if len(saldos) > 0 {
		mediana = saldos[len(saldos)>>1]
	}

	var achados []Achado
	achar := func(nivel string, conta int64, texto string) {
		nome := nomes[conta]
		if nome == "" {
			nome = "?"
		}
		achados = append(achados, Achado{Nivel: nivel, Conta: conta, Nome: nome, Texto: texto})
	}
	conferirItem := func(conta int64, onde, k string, raw json.RawMessage) {
		if _, existe := jogo.ITENS[k]; !existe {
			r := []rune(k)
			if len(r) > 40 {
				r = r[:40]
			}
			achar("invalido", conta, fmt.Sprintf("%s: item desconhecido %q", onde, string(r)))
			return
		}
		if n, ok := inteiroSeguro(raw); !ok || n <= 0 {
			achar("invalido", conta, fmt.Sprintf("%s: quantidade inválida de %s (%s)", onde, k, strings.TrimSpace(string(raw))))
		}
	}

	for _, d := range gente {
		ouro, ouroOk := inteiroSeguro(d.Ouro)
		if !ouroOk || ouro < 0 {
			achar("invalido", d.ID, fmt.Sprintf("saldo não é um número válido (%s)", strings.TrimSpace(string(d.Ouro))))
		} else {
			if ouro >= saldoMinimo && ouro > mediana*vezesAMediana {
				achar("alto", d.ID, fmt.Sprintf("saldo de %s; a mediana é %s", fmtNum(ouro), fmtNum(mediana)))
			}
			if d.Historia != nil {
				hOuro, hOk := numeroFinito(d.Historia.Ouro)
				if !hOk {
					achar("invalido", d.ID, "o total de ouro da história não é um número válido")
				} else if d.Historia.Desde-d.Criado < 60_000 {
					acima := float64(ouro-ouroInicial) - hOuro
					if acima > float64(folga) {
						achar("conferir", d.ID, fmt.Sprintf("saldo de %s, %s acima do que a história registra (vendas com o jogo fechado explicam parte)", fmtNum(ouro), fmtNum(int64(acima))))
					}
				}
			}
		}
		for k, raw := range d.Mochila {
			conferirItem(d.ID, "mochila", k, raw)
		}
		for k, raw := range d.Cofre {
			conferirItem(d.ID, "cofre", k, raw)
		}
		for _, m := range d.Chao {
			conferirItem(d.ID, "chão", m.Item, m.N)
		}
	}

	negRows, err := db.Query(`SELECT item, quantidade, preco, comprador, em FROM negocios ORDER BY em`)
	if err != nil {
		return nil, err
	}
	numNeg := 0
	var desde *int64
	for negRows.Next() {
		var item string
		var qtd, preco, comprador, em int64
		if err := negRows.Scan(&item, &qtd, &preco, &comprador, &em); err != nil {
			negRows.Close()
			return nil, err
		}
		if numNeg == 0 {
			v := em
			desde = &v
		}
		numNeg++
		base := int64(1)
		if it, ok := jogo.ITENS[item]; ok {
			base = int64(it.Preco)
		}
		total := qtd * preco
		if total >= negocioMinimo && preco > base*vezesOPreco {
			ts := time.UnixMilli(em).UTC().Format("2006-01-02T15:04:05.000Z")
			achar("alto", comprador, fmt.Sprintf("pagou %s por %d× %s (a mercadora avalia em %d) em %s", fmtNum(total), qtd, item, base, ts))
		}
	}
	if err := negRows.Err(); err != nil {
		negRows.Close()
		return nil, err
	}
	negRows.Close()

	// A tabela de negócios não guarda quem vendeu: compare a hora com os saldos altos. As ofertas abertas têm dono.
	qOfertas := `SELECT vendedor, item, quantidade, preco, 'venda' FROM ofertas`
	if temColuna(db, "ofertas", "lado") {
		qOfertas = `SELECT vendedor, item, quantidade, preco, COALESCE(lado, 'venda') FROM ofertas`
	}
	ofRows, err := db.Query(qOfertas)
	if err != nil {
		return nil, err
	}
	for ofRows.Next() {
		var vendedor, qtd, preco int64
		var item, lado string
		if err := ofRows.Scan(&vendedor, &item, &qtd, &preco, &lado); err != nil {
			ofRows.Close()
			return nil, err
		}
		base := int64(1)
		if it, ok := jogo.ITENS[item]; ok {
			base = int64(it.Preco)
		}
		if qtd*preco >= negocioMinimo && preco > base*vezesOPreco {
			tipo := "anúncio"
			if lado == "compra" {
				tipo = "encomenda"
			}
			achar("conferir", vendedor, fmt.Sprintf("%s aberto: %d× %s a %s cada", tipo, qtd, item, fmtNum(preco)))
		}
	}
	if err := ofRows.Err(); err != nil {
		ofRows.Close()
		return nil, err
	}
	ofRows.Close()

	ordem := map[string]int{"invalido": 0, "alto": 1, "conferir": 2}
	sort.SliceStable(achados, func(i, j int) bool {
		if ordem[achados[i].Nivel] != ordem[achados[j].Nivel] {
			return ordem[achados[i].Nivel] < ordem[achados[j].Nivel]
		}
		return achados[i].Conta < achados[j].Conta
	})
	return &Relatorio{Contas: len(gente), Negocios: numNeg, Desde: desde, Achados: achados}, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: go run ./cmd/auditoria-saldos copia.db [--nomes]")
		os.Exit(2)
	}
	arq := os.Args[1]
	if _, err := os.Stat(arq); err != nil {
		fmt.Fprintln(os.Stderr, "Uso: go run ./cmd/auditoria-saldos copia.db [--nomes]")
		os.Exit(2)
	}
	comNome := false
	for _, a := range os.Args[2:] {
		if a == "--nomes" {
			comNome = true
		}
	}
	r, err := Auditar(arq)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	desde := ""
	if r.Desde != nil {
		desde = " desde " + time.UnixMilli(*r.Desde).UTC().Format("2006-01-02T15:04:05.000Z")
	}
	resumo := "Nada fora do padrão."
	if len(r.Achados) > 0 {
		resumo = fmt.Sprintf("%d achado(s):", len(r.Achados))
	}
	fmt.Printf("%d personagens, %d negócios%s. %s\n", r.Contas, r.Negocios, desde, resumo)
	for _, a := range r.Achados {
		nome := ""
		if comNome {
			nome = " (" + a.Nome + ")"
		}
		fmt.Printf("[%s] conta %d%s: %s\n", a.Nivel, a.Conta, nome, a.Texto)
	}
}
