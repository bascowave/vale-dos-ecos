// Feitos: conta o que cada personagem fez com as próprias mãos e grava as conquistas.
// Desligado por padrão (veja CONQUISTAS no servidor).
// Os contadores moram no personagem e são salvos com ele: uma queda desfaz os dois juntos.
// O desbloqueio mora em tabela própria e nunca é retirado.
// Nada aqui dá ouro, experiência ou item, nem muda os rankings antigos.
//
// Porte fiel de src/feitos.ts.
package jogo

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// FaseConquistas controla se conquistas estão desligadas (""), silenciosas ("contar") ou no ar ("mostrar").
type FaseConquistas string

const (
	FaseDesligada FaseConquistas = ""
	FaseContar    FaseConquistas = "contar"
	FaseMostrar   FaseConquistas = "mostrar"
)

// LerFase valida a variável de ambiente CONQUISTAS.
func LerFase(v string) (FaseConquistas, error) {
	switch v {
	case "", "0":
		return FaseDesligada, nil
	case "contar":
		return FaseContar, nil
	case "1":
		return FaseMostrar, nil
	default:
		return "", fmt.Errorf(`CONQUISTAS precisa ser 0, contar ou 1, e veio %q.`, v)
	}
}

// Contador guarda [manual, rotina, agente, misto].
type Contador [4]int

// DadosFeitos é o registro de progresso salvo dentro de DadosPersonagem.
type DadosFeitos struct {
	V          int                   `json:"v"`
	Desde      int64                 `json:"desde"`
	N          map[string]Contador   `json:"n"`
	Base       map[string]int        `json:"base"`
	Quadrantes string                `json:"quadrantes,omitempty"`
	Ritmo      map[string][2]float64 `json:"ritmo,omitempty"`
	Conferido  *int64                `json:"conferido,omitempty"`
	Destaque   []string              `json:"destaque,omitempty"`
	Titulo     string                `json:"titulo,omitempty"`

	invalido   bool
	temN       bool
	nInvalidos []string
}

func decodificarIntSeguro(raw json.RawMessage) (int, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return 0, false
	}
	num, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	s := num.String()
	if strings.ContainsAny(s, ".eE") {
		f, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) || f < 0 || f > 9007199254740991 {
			return 0, false
		}
		return int(f), true
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 || n > 9007199254740991 {
		return 0, false
	}
	return int(n), true
}

// UnmarshalJSON nunca falha a carga do personagem por causa de feitos corrompidos;
// marca os contadores ruins para IniciarFeitos limpar e avisar.
func (f *DadosFeitos) UnmarshalJSON(data []byte) error {
	f.N = map[string]Contador{}
	f.Base = map[string]int{}
	f.invalido = false
	f.temN = false
	f.nInvalidos = nil

	var bruto map[string]json.RawMessage
	if err := json.Unmarshal(data, &bruto); err != nil || bruto == nil {
		f.invalido = true
		return nil
	}
	if raw, ok := bruto["v"]; ok {
		var v int
		if err := json.Unmarshal(raw, &v); err == nil {
			f.V = v
		}
	}
	if raw, ok := bruto["desde"]; ok {
		_ = json.Unmarshal(raw, &f.Desde)
	}
	if raw, ok := bruto["base"]; ok {
		_ = json.Unmarshal(raw, &f.Base)
		if f.Base == nil {
			f.Base = map[string]int{}
		}
	}
	if raw, ok := bruto["quadrantes"]; ok {
		_ = json.Unmarshal(raw, &f.Quadrantes)
	}
	if raw, ok := bruto["ritmo"]; ok {
		_ = json.Unmarshal(raw, &f.Ritmo)
	}
	if raw, ok := bruto["conferido"]; ok && string(bytes.TrimSpace(raw)) != "null" {
		var c int64
		if err := json.Unmarshal(raw, &c); err == nil {
			f.Conferido = &c
		}
	}
	if raw, ok := bruto["destaque"]; ok {
		_ = json.Unmarshal(raw, &f.Destaque)
	}
	if raw, ok := bruto["titulo"]; ok {
		_ = json.Unmarshal(raw, &f.Titulo)
	}
	rawN, ok := bruto["n"]
	if !ok {
		return nil
	}
	var mapaN map[string]json.RawMessage
	if err := json.Unmarshal(rawN, &mapaN); err != nil || mapaN == nil {
		return nil
	}
	f.temN = true
	for k, rv := range mapaN {
		var arr []json.RawMessage
		if err := json.Unmarshal(rv, &arr); err != nil || len(arr) != 4 {
			f.nInvalidos = append(f.nInvalidos, k)
			continue
		}
		var c Contador
		valido := true
		for i := 0; i < 4; i++ {
			n, ok := decodificarIntSeguro(arr[i])
			if !ok {
				valido = false
				break
			}
			c[i] = n
		}
		if !valido {
			f.nInvalidos = append(f.nInvalidos, k)
			continue
		}
		f.N[k] = c
	}
	sort.Strings(f.nInvalidos)
	return nil
}

func clonarFeitos(src *DadosFeitos) *DadosFeitos {
	if src == nil {
		return nil
	}
	cp := *src
	if src.N != nil {
		cp.N = make(map[string]Contador, len(src.N))
		for k, v := range src.N {
			cp.N[k] = v
		}
	}
	if src.Base != nil {
		cp.Base = make(map[string]int, len(src.Base))
		for k, v := range src.Base {
			cp.Base[k] = v
		}
	}
	if src.Ritmo != nil {
		cp.Ritmo = make(map[string][2]float64, len(src.Ritmo))
		for k, v := range src.Ritmo {
			cp.Ritmo[k] = v
		}
	}
	if src.Conferido != nil {
		c := *src.Conferido
		cp.Conferido = &c
	}
	if src.Destaque != nil {
		cp.Destaque = append([]string(nil), src.Destaque...)
	}
	if src.nInvalidos != nil {
		cp.nInvalidos = append([]string(nil), src.nInvalidos...)
	}
	return &cp
}

// LinhaConquista representa uma conquista gravada na tabela conquistas.
type LinhaConquista struct {
	Conta   int64         `json:"conta"`
	ID      string        `json:"id"`
	Em      int64         `json:"em"`
	Modo    ModoConquista `json:"modo"`
	Modos   string        `json:"modos"`
	Origem  string        `json:"origem"` // "jogo" | "retroativa"
	VistoEm *int64        `json:"visto_em"`
}

const (
	MINIMO_CRIATURA   = 0.1
	MINIMO_CHEFE      = 0.05
	MASMORRAS_POR_DIA = 2
	MAX_DESTAQUE      = 3

	ladoQuadrante = 8
	pertoDoChefe  = 12
	tentarDeNovo  = int64(5000)
	pausaDoRitmo  = int64(5 * 60_000)
	ativoMsFeitos = int64(30 * 86_400_000)
)

var (
	modoIdx = map[string]int{"h": 0, "r": 1, "a": 2, "x": 3}
	daCasa  = CONFIANCA[len(CONFIANCA)-1].Pontos
	reHex   = regexp.MustCompile(`^[0-9a-f]+$`)
)

func totalContador(c Contador) int { return c[0] + c[1] + c[2] + c[3] }
func totalFloat5(p Parcelas) float64 {
	return p[0] + p[1] + p[2] + p[3] + p[4]
}
func totalFloat4(g [4]float64) float64 { return g[0] + g[1] + g[2] + g[3] }

// ===== resultado de eventos e masmorras =====================================

// ModosResultadoOcorrencia guarda as parcelas por modo de uma participação.
type ModosResultadoOcorrencia struct {
	H float64 `json:"h"`
	R float64 `json:"r"`
	A float64 `json:"a"`
}

// ResultadoOcorrencia é uma participação já encerrada.
type ResultadoOcorrencia struct {
	Ocorrencia string
	Modelo     string
	Categoria  string
	Conta      int64
	Em         int64
	Elegivel   bool
	Venceu     bool
	Modos      ModosResultadoOcorrencia
}

// FonteOcorrencias fornece o histórico de ocorrências encerradas de uma conta.
type FonteOcorrencias interface {
	De(conta int64) []ResultadoOcorrencia
}

type fonteBancoOcorrencias struct {
	db  *sql.DB
	pg  bool
	tem bool
}

// FonteDoBanco lê as tabelas ocorrencias e participacoes; sem elas devolve vazio.
func FonteDoBanco(db *sql.DB) FonteOcorrencias {
	return &fonteBancoOcorrencias{db: db, pg: ehDBPostgres(db)}
}

func (s *fonteBancoOcorrencias) De(conta int64) []ResultadoOcorrencia {
	if s.db == nil {
		return nil
	}
	if !s.tem {
		var n int
		qExiste := `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('ocorrencias', 'participacoes')`
		if s.pg {
			qExiste = `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name IN ('ocorrencias', 'participacoes')`
		}
		if err := s.db.QueryRow(qExiste).Scan(&n); err != nil || n != 2 {
			return nil
		}
		s.tem = true
	}
	q := `SELECT p.ocorrencia, p.conta, p.elegivel, p.modos, o.modelo, o.categoria, o.estado, COALESCE(o.fim, o.inicio) AS em
		FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia
		WHERE p.conta = ? AND o.estado IN ('concluida', 'fracassada')`
	if s.pg {
		q = traduzirQueryPG(q)
	}
	rows, err := s.db.Query(q, conta)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []ResultadoOcorrencia
	for rows.Next() {
		var r ResultadoOcorrencia
		var eleg int
		var modosRaw, estado string
		if err := rows.Scan(&r.Ocorrencia, &r.Conta, &eleg, &modosRaw, &r.Modelo, &r.Categoria, &estado, &r.Em); err != nil {
			continue
		}
		r.Elegivel = eleg != 0
		r.Venceu = estado == "concluida"
		_ = json.Unmarshal([]byte(modosRaw), &r.Modos)
		out = append(out, r)
	}
	return out
}

// ContarOcorrencias contabiliza participações elegíveis deduplicadas por ocorrência.
func ContarOcorrencias(l []ResultadoOcorrencia) map[string]Contador {
	ordenados := append([]ResultadoOcorrencia(nil), l...)
	sort.SliceStable(ordenados, func(i, j int) bool { return ordenados[i].Em < ordenados[j].Em })
	n := map[string]Contador{}
	vistas := map[string]bool{}
	porDia := map[string]int{}
	for _, o := range ordenados {
		if !o.Elegivel || vistas[o.Ocorrencia] {
			continue
		}
		vistas[o.Ocorrencia] = true
		p := []float64{o.Modos.H, o.Modos.R, o.Modos.A}
		tot := p[0] + p[1] + p[2]
		d := Dominante(p, tot)
		if d == "" {
			d = "x"
		}
		m := modoIdx[d]
		somar := func(k string) {
			c := n[k]
			c[m]++
			n[k] = c
		}
		if o.Categoria != "masmorra" {
			if o.Venceu {
				dia := fmt.Sprintf("ev:%s|%d", o.Modelo, InicioDoDia(o.Em))
				porDia[dia]++
				if porDia[dia] <= VITORIAS_INTEIRAS {
					somar("evento:" + o.Modelo)
				}
			}
			continue
		}
		somar("tentativa:" + o.Modelo)
		if !o.Venceu {
			continue
		}
		dia := fmt.Sprintf("ms:%s|%d", o.Modelo, InicioDoDia(o.Em))
		porDia[dia]++
		if porDia[dia] <= MASMORRAS_POR_DIA {
			somar("masmorra:" + o.Modelo)
		}
	}
	return n
}

// ===== leitura dos contadores ===============================================

func chavesComProva() []string {
	out := make([]string, 0, len(ordemPericias)+4)
	for _, k := range ordemPericias {
		out = append(out, "nivel:"+k)
	}
	out = append(out, "soma", "capitulo", "casa", "contrato")
	return out
}

func provado(d *DadosPersonagem, chave string) (int, bool) {
	if strings.HasPrefix(chave, "nivel:") {
		per := Pericia(strings.TrimPrefix(chave, "nivel:"))
		return NivelDoXp(d.XP[per]), true
	}
	switch chave {
	case "soma":
		return SomaDosNiveis(d.XP), true
	case "contrato":
		if d.Historia != nil {
			return d.Historia.Contratos, true
		}
		return 0, true
	case "capitulo":
		soma := 0
		for _, q := range d.Quadros {
			if q != nil {
				soma += q.Missao
			}
		}
		return soma, true
	case "casa":
		n := 0
		for _, q := range d.Quadros {
			if q != nil && q.Confianca >= daCasa {
				n++
			}
		}
		return n, true
	default:
		return 0, false
	}
}

// IniciarFeitos garante o registro de feitos válido no personagem.
func IniciarFeitos(d *DadosPersonagem, agora int64) *DadosFeitos {
	f := d.Feitos
	if f == nil || f.invalido || f.V != 1 || !f.temN {
		if f != nil {
			fmt.Fprintf(os.Stderr, "Conta %d: registro de feitos ilegível, recomeçado.\n", d.ID)
		}
		base := map[string]int{}
		for _, k := range chavesComProva() {
			v, _ := provado(d, k)
			base[k] = v
		}
		d.Feitos = &DadosFeitos{
			V:     1,
			Desde: agora,
			N:     map[string]Contador{},
			Base:  base,
			temN:  true,
		}
		return d.Feitos
	}
	for _, k := range f.nInvalidos {
		nome := k
		if r := []rune(nome); len(r) > 40 {
			nome = string(r[:40])
		}
		fmt.Fprintf(os.Stderr, "Conta %d: contador %s inválido, retirado.\n", d.ID, nome)
	}
	f.nInvalidos = nil
	if f.N == nil {
		f.N = map[string]Contador{}
	}
	if f.Base == nil {
		f.Base = map[string]int{}
	}
	return f
}

// ===== tipos de resposta e estado vivo ======================================

// InicioFeitos registra quando a contagem e a publicação começaram neste servidor.
type InicioFeitos struct {
	Desde     int64             `json:"desde"`
	Publicado *int64            `json:"publicado"`
	Regras    map[string]string `json:"regras"`
}

// ProgressoConquista traz a fração, valores de cada parte e parcelas por modo.
type ProgressoConquista struct {
	Fracao   float64
	Valores  []int
	Parcelas Parcelas
}

// DestaqueConquista é a insígnia exibida no perfil público.
type DestaqueConquista struct {
	ID       string    `json:"id"`
	Nome     string    `json:"nome"`
	Raridade *Raridade `json:"raridade"`
	Icone    string    `json:"icone"`
}

// FichaConquistas é o resumo público exibido no Perfil.
type FichaConquistas struct {
	Total    int                 `json:"total"`
	Pontos   int                 `json:"pontos"`
	Desde    int64               `json:"desde"`
	Destaque []DestaqueConquista `json:"destaque"`
	Titulo   *string             `json:"titulo"`
}

// EnfeiteConquistas representa mudanças opcionais de destaque e título.
type EnfeiteConquistas struct {
	TemDestaque bool
	Destaque    []string
	TemTitulo   bool
	Titulo      *string
}

// ParteCatalogoJSON é a descrição pública de uma parte no catálogo HTTP.
type ParteCatalogoJSON struct {
	Nome string `json:"nome"`
	Meta int    `json:"meta"`
}

// ConquistaCatalogoJSON é o item do catálogo em GET /api/conquistas.
type ConquistaCatalogoJSON struct {
	ID         string              `json:"id"`
	Familia    Familia             `json:"familia"`
	Cartao     string              `json:"cartao"`
	CartaoNome string              `json:"cartaoNome"`
	Icone      string              `json:"icone"`
	Raridade   *Raridade           `json:"raridade"`
	Edicao     int                 `json:"edicao"`
	Nome       string              `json:"nome"`
	Texto      string              `json:"texto"`
	Titulo     *string             `json:"titulo"`
	Aposentada bool                `json:"aposentada"`
	Partes     []ParteCatalogoJSON `json:"partes"`
}

// CatalogoConquistas é a resposta de GET /api/conquistas.
type CatalogoConquistas struct {
	Familias   FamiliasJSON            `json:"familias"`
	Raridades  RaridadesJSON           `json:"raridades"`
	Modos      ModosConquistaJSON      `json:"modos"`
	Desde      int64                   `json:"desde"`
	Total      int                     `json:"total"`
	Conquistas []ConquistaCatalogoJSON `json:"conquistas"`
}

// TemConquista descreve uma conquista já obtida na resposta pessoal.
type TemConquista struct {
	Em     int64         `json:"em"`
	Modo   ModoConquista `json:"modo"`
	Origem string        `json:"origem"`
	Nova   bool          `json:"nova"`
}

// ItemPessoalConquista é o estado de uma conquista para o próprio jogador.
type ItemPessoalConquista struct {
	Fracao  float64       `json:"fracao"`
	Valores []int         `json:"valores"`
	Modos   [5]int        `json:"modos"`
	Pct     float64       `json:"pct"`
	Tem     *TemConquista `json:"tem"`
}

// PessoalConquistas é a resposta enviada no WS {"t":"conquistas",...}.
type PessoalConquistas struct {
	Total       int                             `json:"total"`
	Disponiveis int                             `json:"disponiveis"`
	Pontos      int                             `json:"pontos"`
	Desde       int64                           `json:"desde"`
	Novas       int                             `json:"novas"`
	Destaque    []string                        `json:"destaque"`
	Titulo      *string                         `json:"titulo"`
	Itens       map[string]ItemPessoalConquista `json:"itens"`
}

// RespostaRankingConquistas é a resposta de GET /api/conquistas/ranking.
type RespostaRankingConquistas struct {
	Linhas []PosicaoConquistas `json:"linhas"`
	Total  int                 `json:"total"`
	Voce   *PosicaoConquistas  `json:"voce"`
	Desde  int64               `json:"desde"`
}

type pendenciaFeito struct {
	em    int64
	retro bool
}

type ultimoRitmo struct {
	chave string
	em    int64
}

type vivoFeitos struct {
	tem       map[string]LinhaConquista
	fracao    map[string]float64
	pendentes map[string]pendenciaFeito
	quadrante int
	ultimo    *ultimoRitmo
}

type lutaFeitos struct {
	golpes map[int64][4]float64
	desde  int64
	cairam map[int64]bool
}

type ausenteFeito struct {
	conta  int64
	chaves []string
	modo   int
}

type listaRankingFeitos struct {
	em      int64
	velha   bool
	todos   []Desbloqueio
	nomes   map[int64]string
	ativos  int
	porId   map[string]int
	prontas map[string][]PosicaoConquistas
}

// Feitos gerencia contadores, regras, gravação transacional e consultas de conquistas.
type Feitos struct {
	Fase   FaseConquistas
	Inicio InicioFeitos

	mundo       *Mundo
	banco       *Banco
	db          *sql.DB
	recursos    map[Requisito]bool
	fonte       FonteOcorrencias
	ocorrencias map[int64]map[string]Contador
	visiveis    []*Conquista
	porChave    map[string][]*Conquista
	suspensas   map[string]bool
	vivos       map[*Jogador]*vivoFeitos
	lutas       map[*CriaturaViva]*lutaFeitos
	chegaram    map[*Jogador]bool
	aGravar     map[*Jogador]bool
	ausentes    []ausenteFeito
	tentarEm    int64
	listaMu     sync.Mutex
	lista       *listaRankingFeitos
}

// NewFeitos cria a tabela conquistas (se ausente) e inicializa o catálogo ativo.
func NewFeitos(mundo *Mundo, banco *Banco, fase FaseConquistas) *Feitos {
	// Ligado a "contas", nunca a "personagens": salvar um personagem troca a linha dele e levaria o histórico junto.
	// No PostgreSQL a tabela já é criada no prepararPostgres com tipos BIGINT.
	if !banco.EhPostgres() {
		_, _ = banco.exec(`CREATE TABLE IF NOT EXISTS conquistas (
			conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
			id TEXT NOT NULL,
			em INTEGER NOT NULL,
			modo TEXT NOT NULL,
			modos TEXT NOT NULL,
			origem TEXT NOT NULL CHECK (origem IN ('jogo', 'retroativa')),
			visto_em INTEGER,
			PRIMARY KEY (conta, id)
		) WITHOUT ROWID`)
	}
	var salvo InicioFeitos
	temSalvo := banco.Ler("conquistas", &salvo)
	inicio := InicioFeitos{
		Desde:  mundo.Agora,
		Regras: map[string]string{},
	}
	if temSalvo {
		if salvo.Desde != 0 {
			inicio.Desde = salvo.Desde
		}
		if salvo.Publicado != nil {
			p := *salvo.Publicado
			inicio.Publicado = &p
		}
		if salvo.Regras != nil {
			inicio.Regras = salvo.Regras
		}
	}
	if inicio.Publicado == nil && fase == FaseMostrar {
		p := mundo.Agora
		inicio.Publicado = &p
	}
	f := &Feitos{
		Fase:        fase,
		Inicio:      inicio,
		mundo:       mundo,
		banco:       banco,
		db:          banco.DB,
		recursos:    map[Requisito]bool{},
		ocorrencias: map[int64]map[string]Contador{},
		suspensas:   map[string]bool{},
		vivos:       map[*Jogador]*vivoFeitos{},
		lutas:       map[*CriaturaViva]*lutaFeitos{},
		chegaram:    map[*Jogador]bool{},
		aGravar:     map[*Jogador]bool{},
	}
	f.recalcular()
	return f
}

// Mostra informa se as conquistas estão publicadas (CONQUISTAS=1).
func (f *Feitos) Mostra() bool { return f.Fase == FaseMostrar }

// LigarOcorrencias conecta a fonte de resultados de eventos/masmorras e ativa os requisitos.
func (f *Feitos) LigarOcorrencias(fonte FonteOcorrencias, recursos []Requisito) {
	f.fonte = fonte
	for _, r := range recursos {
		f.recursos[r] = true
	}
	f.ocorrencias = map[int64]map[string]Contador{}
	f.recalcular()
	for _, p := range f.mundo.Jogadores {
		f.chegaram[p] = true
	}
}

// AoConcluir invalida o cache de ocorrências da conta e agenda conferência no fim do tick.
func (f *Feitos) AoConcluir(conta int64) {
	delete(f.ocorrencias, conta)
	if p := f.mundo.Jogadores[conta]; p != nil {
		f.chegaram[p] = true
	}
}

func (f *Feitos) recalcular() {
	f.visiveis = f.visiveis[:0]
	for _, c := range CONQUISTAS {
		if c.Situacao == "ativa" && (c.Requer == "" || f.recursos[c.Requer]) {
			f.visiveis = append(f.visiveis, c)
		}
	}
	f.suspensas = map[string]bool{}
	if f.Mostra() {
		for _, c := range f.visiveis {
			antes, existe := f.Inicio.Regras[c.ID]
			sig := AssinaturaConquista(c)
			if !existe {
				f.Inicio.Regras[c.ID] = sig
			} else if antes != sig {
				f.suspensas[c.ID] = true
				fmt.Fprintf(os.Stderr, "Conquista %s: a meta mudou depois de publicada. Ninguém novo a recebe; aposente-a e crie outra com id novo.\n", c.ID)
			}
		}
	}
	f.porChave = map[string][]*Conquista{}
	for _, c := range f.visiveis {
		if f.suspensas[c.ID] {
			continue
		}
		vistas := map[string]bool{}
		for _, p := range c.Partes {
			for _, k := range p.Chaves {
				if vistas[k] {
					continue
				}
				vistas[k] = true
				f.porChave[k] = append(f.porChave[k], c)
			}
		}
	}
	_ = f.banco.Gravar("conquistas", f.Inicio)
}

// Foto captura o estado em memória antes de Mundo.Atomico e devolve função de rollback.
func (f *Feitos) Foto(contas []int64) func() {
	type snap struct {
		p      *Jogador
		v      *vivoFeitos
		chegou bool
		grava  bool
	}
	vistos := map[int64]bool{}
	snaps := make([]snap, 0, len(contas))
	for _, id := range contas {
		if vistos[id] {
			continue
		}
		vistos[id] = true
		p := f.mundo.Jogadores[id]
		if p == nil {
			continue
		}
		var vc *vivoFeitos
		if v := f.vivos[p]; v != nil {
			tem := make(map[string]LinhaConquista, len(v.tem))
			for k, val := range v.tem {
				tem[k] = val
			}
			frac := make(map[string]float64, len(v.fracao))
			for k, val := range v.fracao {
				frac[k] = val
			}
			pend := make(map[string]pendenciaFeito, len(v.pendentes))
			for k, val := range v.pendentes {
				pend[k] = val
			}
			var ult *ultimoRitmo
			if v.ultimo != nil {
				u := *v.ultimo
				ult = &u
			}
			vc = &vivoFeitos{tem: tem, fracao: frac, pendentes: pend, quadrante: v.quadrante, ultimo: ult}
		}
		snaps = append(snaps, snap{p: p, v: vc, chegou: f.chegaram[p], grava: f.aGravar[p]})
	}
	fora := len(f.ausentes)
	return func() {
		for _, s := range snaps {
			if s.v != nil {
				f.vivos[s.p] = s.v
			} else {
				delete(f.vivos, s.p)
			}
			if s.chegou {
				f.chegaram[s.p] = true
			} else {
				delete(f.chegaram, s.p)
			}
			if s.grava {
				f.aGravar[s.p] = true
			} else {
				delete(f.aGravar, s.p)
			}
			delete(f.ocorrencias, s.p.D.ID)
		}
		f.ausentes = f.ausentes[:fora]
	}
}

// ===== o que o mundo avisa ================================================

// Entrou marca o jogador para conferência no fim do tick.
func (f *Feitos) Entrou(p *Jogador) {
	if p.D.Feitos != nil {
		df := IniciarFeitos(p.D, f.mundo.Agora)
		lado := (f.mundo.Mapa.Lado + ladoQuadrante - 1) / ladoQuadrante
		if novo, mudou := remaparQuadrantes(df.Quadrantes, lado); mudou {
			df.Quadrantes = novo
			MarcarDBSujo(p)
		}
	}
	f.chegaram[p] = true
}

// Coletou contabiliza uma coleta direta da natureza (antes da mochila/chão).
func (f *Feitos) Coletou(p *Jogador, tipo string, unidades, x, y int) {
	df := f.dados(p)
	if df == nil {
		return
	}
	f.somar(p, df, "acao:"+tipo, 1, -1)
	f.somar(p, df, "coleta:"+tipo, unidades, -1)
	f.naRegiao(p, df, x, y)
}

// Fabricou contabiliza item fabricado na bancada.
func (f *Feitos) Fabricou(p *Jogador, item string) {
	if df := f.dados(p); df != nil {
		f.somar(p, df, "feito:"+item, 1, -1)
	}
}

// Contrato contabiliza entrega de contrato (e tamanho fôlego).
func (f *Feitos) Contrato(p *Jogador, tamanho int) {
	df := f.dados(p)
	if df == nil {
		return
	}
	f.somar(p, df, "contrato", 1, -1)
	if tamanho == 2 {
		f.somar(p, df, "contrato:folego", 1, -1)
	}
}

// Capitulo contabiliza conclusão de capítulo de história.
func (f *Feitos) Capitulo(p *Jogador) {
	if df := f.dados(p); df != nil {
		f.somar(p, df, "capitulo", 1, -1)
	}
}

// Confianca contabiliza a subida de um quadro até "Da casa".
func (f *Feitos) Confianca(p *Jogador, antes, depois int) {
	if antes >= daCasa || depois < daCasa {
		return
	}
	if df := f.dados(p); df != nil {
		f.somar(p, df, "casa", 1, -1)
	}
}

// Subiu confere conquistas de nível e soma após subida de nível.
func (f *Feitos) Subiu(p *Jogador, per Pericia) {
	if f.dados(p) == nil {
		return
	}
	f.conferir(p, "nivel:"+string(per))
	f.conferir(p, "soma")
}

// Permaneceu soma 1 s em cada lugar cujo raio contém o personagem de pé.
func (f *Feitos) Permaneceu(p *Jogador) {
	df := f.dados(p)
	if df == nil {
		return
	}
	for _, l := range LUGARES {
		if !contemString(LUGARES_1, l.ID) {
			continue
		}
		if math.Hypot(float64(l.X-p.X), float64(l.Y-p.Y)) <= float64(l.Raio) && totalContador(df.N["lugar:"+l.ID]) < SEGUNDOS_NO_LUGAR {
			f.somar(p, df, "lugar:"+l.ID, 1, -1)
		}
	}
}

// remaparQuadrantes converte um mapa de bits hexadecimal 20×20 (mapa 160×160, 100 nibbles)
// para a grade atual (ex.: 24×24 no mapa 192×192, 144 nibbles) sem deslocar nem perder quadrantes já visitados.
func remaparQuadrantes(h string, ladoNovo int) (string, bool) {
	const ladoAntigo = mapaLadoOriginal / ladoQuadrante
	const nHexAntigo = (ladoAntigo*ladoAntigo + 3) / 4
	if ladoNovo <= ladoAntigo || len(h) != nHexAntigo || !reHex.MatchString(h) {
		return h, false
	}
	nHexNovo := (ladoNovo*ladoNovo + 3) / 4
	nibbles := make([]byte, nHexNovo)
	for qOld := 0; qOld < ladoAntigo*ladoAntigo; qOld++ {
		dig, _ := strconv.ParseInt(h[qOld>>2:(qOld>>2)+1], 16, 64)
		if int(dig)&(1<<(qOld&3)) == 0 {
			continue
		}
		qx, qy := qOld%ladoAntigo, qOld/ladoAntigo
		qNew := qy*ladoNovo + qx
		nibbles[qNew>>2] |= 1 << (qNew & 3)
	}
	const hexChars = "0123456789abcdef"
	var b strings.Builder
	b.Grow(nHexNovo)
	for _, nib := range nibbles {
		b.WriteByte(hexChars[nib&0x0f])
	}
	return b.String(), true
}

// Pisou marca o quadrante 8x8 atual no mapa de bits hexadecimal do personagem.
func (f *Feitos) Pisou(p *Jogador) {
	lado := (f.mundo.Mapa.Lado + ladoQuadrante - 1) / ladoQuadrante
	q := (p.Y/ladoQuadrante)*lado + (p.X / ladoQuadrante)
	v := f.vivo(p)
	if v.quadrante == q {
		return
	}
	v.quadrante = q
	df := f.dados(p)
	if df == nil {
		return
	}
	nHex := (lado*lado + 3) / 4
	h := df.Quadrantes
	if novo, mudou := remaparQuadrantes(h, lado); mudou {
		h = novo
		df.Quadrantes = novo
		MarcarDBSujo(p)
	}
	if h == "" || !reHex.MatchString(h) || len(h) < nHex {
		var b strings.Builder
		b.Grow(nHex)
		for _, r := range h {
			if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
				b.WriteRune(r)
			} else {
				b.WriteByte('0')
			}
		}
		for b.Len() < nHex {
			b.WriteByte('0')
		}
		h = b.String()
	}
	i := q >> 2
	if i < 0 || i >= len(h) {
		return
	}
	bit := 1 << (q & 3)
	dig, _ := strconv.ParseInt(h[i:i+1], 16, 64)
	if int(dig)&bit != 0 {
		return
	}
	novo := strconv.FormatInt(dig|int64(bit), 16)
	df.Quadrantes = h[:i] + novo + h[i+1:]
	f.somar(p, df, "quadrante", 1, -1)
}

// Feriu registra o dano causado com o modo de controle atual.
func (f *Feitos) Feriu(p *Jogador, c *CriaturaViva, dano float64) {
	if c.Evento != "" || f.mundo.Moradores[p.D.ID] {
		return
	}
	l := f.luta(c)
	g, ok := l.golpes[p.D.ID]
	if !ok || math.Abs(c.Danos[p.D.ID]-dano) < 1e-9 {
		g = [4]float64{}
	}
	g[modoIdx[f.mundo.Controle(p)]] += dano
	l.golpes[p.D.ID] = g
}

// Caiu registra queda perto ou em luta contra chefe comum.
func (f *Feitos) Caiu(p *Jogador) {
	for _, c := range f.mundo.Criaturas {
		def, ok := CRIATURAS[c.Tipo]
		if !ok || !def.Chefe || c.LutaDesde == 0 || c.RenasceEm != 0 {
			continue
		}
		if _, temDano := c.Danos[p.D.ID]; temDano || c.Alvo == p || maxInt(absInt(c.X-p.X), absInt(c.Y-p.Y)) <= pertoDoChefe {
			f.luta(c).cairam[p.D.ID] = true
		}
	}
}

// Abateu contabiliza abates e vitórias de chefes comuns antes da limpeza da luta.
func (f *Feitos) Abateu(c *CriaturaViva) {
	def, ok := CRIATURAS[c.Tipo]
	if !ok || c.Evento != "" {
		delete(f.lutas, c)
		return
	}
	l := f.luta(c)
	minimo := MINIMO_CRIATURA
	if def.Chefe {
		minimo = MINIMO_CHEFE
	}
	for conta, dano := range c.Danos {
		if dano/float64(def.Vida) < minimo-1e-9 || f.mundo.Moradores[conta] {
			continue
		}
		g := l.golpes[conta]
		d := Dominante(g[:], dano)
		if d == "" {
			d = "x"
		}
		modo := modoIdx[d]
		inteira := math.Abs(totalFloat4(g)-dano) < 1e-6
		var chaves []string
		if def.Chefe {
			chaves = append(chaves, "vitoria:"+c.Tipo)
			if inteira && !l.cairam[conta] {
				chaves = append(chaves, "de_pe:"+c.Tipo)
			}
		} else {
			chaves = append(chaves, "abate:"+c.Tipo)
		}
		if reg := regiaoEm(c.X, c.Y); reg != "" {
			chaves = append(chaves, "regiao:"+reg)
		}
		p := f.mundo.Jogadores[conta]
		var df *DadosFeitos
		if p != nil {
			df = f.dados(p)
		}
		if p != nil && df != nil {
			for _, k := range chaves {
				f.somar(p, df, k, 1, modo)
			}
		} else {
			f.ausentes = append(f.ausentes, ausenteFeito{conta: conta, chaves: chaves, modo: modo})
		}
	}
	delete(f.lutas, c)
}

func (f *Feitos) luta(c *CriaturaViva) *lutaFeitos {
	l := f.lutas[c]
	if l == nil {
		l = &lutaFeitos{golpes: map[int64][4]float64{}, desde: c.LutaDesde, cairam: map[int64]bool{}}
		f.lutas[c] = l
	}
	if c.LutaDesde != 0 && l.desde != c.LutaDesde {
		l.desde = c.LutaDesde
		l.cairam = map[int64]bool{}
	}
	return l
}

func regiaoEm(x, y int) string {
	for _, l := range LUGARES {
		if contemString(REGIOES_1, l.ID) && math.Hypot(float64(l.X-x), float64(l.Y-y)) <= float64(l.Raio) {
			return l.ID
		}
	}
	return ""
}

func (f *Feitos) naRegiao(p *Jogador, df *DadosFeitos, x, y int) {
	if reg := regiaoEm(x, y); reg != "" {
		f.somar(p, df, "regiao:"+reg, 1, -1)
	}
}

func contemString(lista []string, alvo string) bool {
	for _, s := range lista {
		if s == alvo {
			return true
		}
	}
	return false
}

// ===== contas =============================================================

func (f *Feitos) dados(p *Jogador) *DadosFeitos {
	if f.mundo.Moradores[p.D.ID] {
		return nil
	}
	if p.D.Feitos != nil && !p.D.Feitos.invalido && p.D.Feitos.V == 1 && p.D.Feitos.temN {
		return p.D.Feitos
	}
	MarcarDBSujo(p)
	return IniciarFeitos(p.D, f.mundo.Agora)
}

func (f *Feitos) vivo(p *Jogador) *vivoFeitos {
	v := f.vivos[p]
	if v == nil {
		tem := map[string]LinhaConquista{}
		if f.Mostra() {
			tem = f.gravadas(p.D.ID)
		}
		v = &vivoFeitos{
			tem:       tem,
			fracao:    map[string]float64{},
			pendentes: map[string]pendenciaFeito{},
			quadrante: -1,
		}
		// Guardar a cópia de leitura deixaria um registro na memória a cada consulta.
		if !p.leitura {
			f.vivos[p] = v
		}
	}
	return v
}

func (f *Feitos) somar(p *Jogador, df *DadosFeitos, chave string, q, modo int) {
	if modo < 0 {
		modo = modoIdx[f.mundo.Controle(p)]
	}
	c := df.N[chave]
	c[modo] += q
	df.N[chave] = c
	MarcarDBSujo(p)
	if f.Mostra() {
		f.conferir(p, chave)
	} else if strings.HasPrefix(chave, "coleta:") || strings.HasPrefix(chave, "abate:") || strings.HasPrefix(chave, "feito:") {
		f.medirRitmo(p, df, chave, q)
	}
}

func (f *Feitos) medirRitmo(p *Jogador, df *DadosFeitos, chave string, q int) {
	v := f.vivo(p)
	u := v.ultimo
	t := f.mundo.Agora
	v.ultimo = &ultimoRitmo{chave: chave, em: t}
	if u == nil || u.chave != chave || t-u.em > pausaDoRitmo {
		return
	}
	if df.Ritmo == nil {
		df.Ritmo = map[string][2]float64{}
	}
	r := df.Ritmo[chave]
	r[0] += float64(q)
	r[1] = math.Round((r[1]+float64(t-u.em)/1000)*100) / 100
	df.Ritmo[chave] = r
}

func (f *Feitos) deOcorrencias(conta int64) map[string]Contador {
	o, ok := f.ocorrencias[conta]
	if !ok {
		if len(f.ocorrencias) > 2000 {
			f.ocorrencias = map[int64]map[string]Contador{}
		}
		if f.fonte != nil {
			o = ContarOcorrencias(f.fonte.De(conta))
		} else {
			o = map[string]Contador{}
		}
		f.ocorrencias[conta] = o
	}
	return o
}

func chaveOcorrencia(chave string) bool {
	return strings.HasPrefix(chave, "evento:") || strings.HasPrefix(chave, "masmorra:") || strings.HasPrefix(chave, "tentativa:")
}

func (f *Feitos) parcelas(d *DadosPersonagem, chave string) Parcelas {
	if chaveOcorrencia(chave) {
		c := f.deOcorrencias(d.ID)[chave]
		return Parcelas{float64(c[0]), float64(c[1]), float64(c[2]), float64(c[3]), 0}
	}
	var c Contador
	if d.Feitos != nil {
		c = d.Feitos.N[chave]
	}
	valor, temProva := provado(d, chave)
	if !temProva {
		return Parcelas{float64(c[0]), float64(c[1]), float64(c[2]), float64(c[3]), 0}
	}
	if chave != "soma" && !strings.HasPrefix(chave, "nivel:") {
		sem := valor - totalContador(c)
		if sem < 0 {
			sem = 0
		}
		return Parcelas{float64(c[0]), float64(c[1]), float64(c[2]), float64(c[3]), float64(sem)}
	}
	var pers []Pericia
	if chave == "soma" {
		for _, k := range ordemPericias {
			pers = append(pers, Pericia(k))
		}
	} else {
		pers = []Pericia{Pericia(strings.TrimPrefix(chave, "nivel:"))}
	}
	xp := 0
	for _, k := range pers {
		xp += d.XP[k]
	}
	var m [3]float64
	for i, modo := range []Modo{"h", "r", "a"} {
		soma := 0
		if d.XpModo != nil && d.XpModo[modo] != nil {
			for _, k := range pers {
				soma += d.XpModo[modo][k]
			}
		}
		m[i] = float64(soma)
	}
	sem := float64(xp) - (m[0] + m[1] + m[2])
	if sem < 0 {
		sem = 0
	}
	return Parcelas{m[0], m[1], m[2], 0, sem}
}

func (f *Feitos) valor(d *DadosPersonagem, chave string) int {
	if v, ok := provado(d, chave); ok {
		return v
	}
	if chaveOcorrencia(chave) {
		return totalContador(f.deOcorrencias(d.ID)[chave])
	}
	if d.Feitos == nil {
		return 0
	}
	return totalContador(d.Feitos.N[chave])
}

func (f *Feitos) fracao(d *DadosPersonagem, c *Conquista) float64 {
	s := 0.0
	for _, p := range c.Partes {
		v := 0
		for _, k := range p.Chaves {
			v += f.valor(d, k)
		}
		if v >= p.Meta {
			s += 1
		} else {
			s += float64(v) / float64(p.Meta)
		}
	}
	if s == float64(len(c.Partes)) {
		return 1
	}
	return math.Min(s/float64(len(c.Partes)), 1-1e-12)
}

// Progresso devolve a fração concluída, os valores por parte e as parcelas por modo.
func (f *Feitos) Progresso(d *DadosPersonagem, c *Conquista) ProgressoConquista {
	valores := make([]int, len(c.Partes))
	var parcelas Parcelas
	for idx, p := range c.Partes {
		somaV := 0
		listaP := make([]Parcelas, len(p.Chaves))
		tot := 0.0
		for j, k := range p.Chaves {
			somaV += f.valor(d, k)
			pr := f.parcelas(d, k)
			listaP[j] = pr
			tot += totalFloat5(pr)
		}
		valores[idx] = somaV
		if tot > 0 {
			for i := 0; i < 5; i++ {
				sp := 0.0
				for _, pr := range listaP {
					sp += pr[i]
				}
				parcelas[i] += sp / tot / float64(len(c.Partes))
			}
		}
	}
	return ProgressoConquista{Fracao: f.fracao(d, c), Valores: valores, Parcelas: parcelas}
}

func (f *Feitos) conferir(p *Jogador, chave string) {
	if !f.Mostra() {
		return
	}
	v := f.vivo(p)
	for _, c := range f.porChave[chave] {
		if _, tem := v.tem[c.ID]; tem {
			continue
		}
		if _, pend := v.pendentes[c.ID]; pend {
			continue
		}
		fr := f.fracao(p.D, c)
		antes, tinhaAntes := v.fracao[c.ID]
		v.fracao[c.ID] = fr
		if fr >= 1 {
			v.pendentes[c.ID] = pendenciaFeito{em: f.mundo.Agora, retro: false}
			f.aGravar[p] = true
			continue
		}
		if tinhaAntes && c.Raridade != nil && *c.Raridade != RaridadeComum {
			for _, marco := range []float64{0.9, 0.5} {
				if antes < marco && fr >= marco {
					f.mundo.Evento(p, "conquista_progresso", fmt.Sprintf("%s: %d%% do caminho.", c.Nome, int(marco*100)))
					break
				}
			}
		}
	}
}

func (f *Feitos) conferirTudo(p *Jogador) {
	df := f.dados(p)
	if df == nil || !f.Mostra() {
		return
	}
	v := f.vivo(p)
	pub := *f.Inicio.Publicado
	primeira := df.Conferido == nil || *df.Conferido != pub
	for _, c := range f.visiveis {
		if f.suspensas[c.ID] {
			continue
		}
		if _, tem := v.tem[c.ID]; tem {
			continue
		}
		if _, pend := v.pendentes[c.ID]; pend {
			continue
		}
		q := f.fracao(p.D, c)
		v.fracao[c.ID] = q
		if q < 1 {
			continue
		}
		retro := true
		for _, s := range c.Partes {
			soma := 0
			for _, k := range s.Chaves {
				soma += df.Base[k]
			}
			if soma < s.Meta {
				retro = false
				break
			}
		}
		em := f.mundo.Agora
		if primeira {
			em = pub
		}
		v.pendentes[c.ID] = pendenciaFeito{em: em, retro: retro}
		f.aGravar[p] = true
	}
	if primeira {
		cp := pub
		df.Conferido = &cp
		MarcarDBSujo(p)
	}
}

// ===== gravação ===========================================================

func (f *Feitos) gravadas(conta int64) map[string]LinhaConquista {
	out := map[string]LinhaConquista{}
	rows, err := f.banco.query(`SELECT conta, id, em, modo, modos, origem, visto_em FROM conquistas WHERE conta = ?`, conta)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var l LinhaConquista
		var modo string
		var visto sql.NullInt64
		if err := rows.Scan(&l.Conta, &l.ID, &l.Em, &modo, &l.Modos, &l.Origem, &visto); err != nil {
			continue
		}
		l.Modo = ModoConquista(modo)
		if visto.Valid {
			v := visto.Int64
			l.VistoEm = &v
		}
		out[l.ID] = l
	}
	return out
}

// GravadasRapido lê as conquistas gravadas da conta no pool somente leitura (fora de m.mu).
func (f *Feitos) GravadasRapido(conta int64) map[string]LinhaConquista {
	out := map[string]LinhaConquista{}
	_ = f.banco.comLeitura(func(db *sql.DB) error {
		rows, err := db.Query(f.banco.q(`SELECT conta, id, em, modo, modos, origem, visto_em FROM conquistas WHERE conta = ?`), conta)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l LinhaConquista
			var modo string
			var visto sql.NullInt64
			if err := rows.Scan(&l.Conta, &l.ID, &l.Em, &modo, &l.Modos, &l.Origem, &visto); err != nil {
				continue
			}
			l.Modo = ModoConquista(modo)
			if visto.Valid {
				v := visto.Int64
				l.VistoEm = &v
			}
			out[l.ID] = l
		}
		return rows.Err()
	})
	return out
}

// Saiu libera o estado em memória de um jogador que saiu do mundo quando não há conquista pendente para gravar.
func (f *Feitos) Saiu(p *Jogador) {
	if f == nil || p == nil {
		return
	}
	delete(f.chegaram, p)
	if !f.aGravar[p] {
		delete(f.vivos, p)
	}
}

// reconciliarObsoletos migra pendências de instâncias antigas para a instância online atual
// do mesmo jogador e remove ponteiros obsoletos de aGravar e vivos, inclusive durante backoff.
func (f *Feitos) reconciliarObsoletos() {
	if len(f.aGravar) == 0 {
		return
	}
	for p := range f.aGravar {
		atual := f.mundo.Jogadores[p.D.ID]
		if atual == nil || atual == p {
			continue
		}
		if vp := f.vivos[p]; vp != nil && len(vp.pendentes) > 0 {
			va := f.vivo(atual)
			for id, pend := range vp.pendentes {
				if _, jaTem := va.tem[id]; jaTem {
					continue
				}
				if existente, jaPend := va.pendentes[id]; !jaPend || pend.em < existente.em || (pend.em == existente.em && !pend.retro && existente.retro) {
					va.pendentes[id] = pend
				}
			}
			f.aGravar[atual] = true
		}
		delete(f.aGravar, p)
		delete(f.vivos, p)
	}
}

// Fechar processa conferências de entrada e grava conquistas pendentes no fim do tick.
func (f *Feitos) Fechar() {
	f.reconciliarObsoletos()
	for p := range f.chegaram {
		if f.mundo.Jogadores[p.D.ID] == p {
			f.conferirTudo(p)
		}
	}
	f.chegaram = map[*Jogador]bool{}
	if (len(f.aGravar) == 0 && len(f.ausentes) == 0) || f.mundo.Agora < f.tentarEm {
		return
	}
	// Voltou antes da gravação: conta nele.
	for i := len(f.ausentes) - 1; i >= 0; i-- {
		a := f.ausentes[i]
		p := f.mundo.Jogadores[a.conta]
		var df *DadosFeitos
		if p != nil {
			df = f.dados(p)
		}
		if p != nil && df != nil {
			f.ausentes = append(f.ausentes[:i], f.ausentes[i+1:]...)
			for _, k := range a.chaves {
				f.somar(p, df, k, 1, a.modo)
			}
		}
	}
	novas := map[*Jogador][]LinhaConquista{}
	totalNovas := 0
	err := f.banco.Transacao(func() error {
		for p := range f.aGravar {
			agora := f.mundo.Jogadores[p.D.ID]
			if agora != nil && agora != p {
				continue
			}
			var l []LinhaConquista
			v := f.vivos[p]
			if v == nil {
				novas[p] = nil
				continue
			}
			ids := make([]string, 0, len(v.pendentes))
			for id := range v.pendentes {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				q := v.pendentes[id]
				linha, ok, err := f.inserir(p.D, id, q.em, q.retro)
				if err != nil {
					return err
				}
				if ok {
					l = append(l, linha)
				}
			}
			novas[p] = l
			if agora != nil {
				if err := f.banco.Salvar(p.D.ID, p.D); err != nil {
					return err
				}
			}
		}
		fora := map[int64][]ausenteFeito{}
		for _, a := range f.ausentes {
			fora[a.conta] = append(fora[a.conta], a)
		}
		for conta, lista := range fora {
			d, err := f.banco.CarregarPersonagem(conta)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Conquistas: feitos de quem saiu não foram contados: %v\n", err)
			}
			if d == nil {
				continue
			}
			df := IniciarFeitos(d, f.mundo.Agora)
			chavesUnicas := map[string]bool{}
			for _, a := range lista {
				for _, k := range a.chaves {
					c := df.N[k]
					c[a.modo]++
					df.N[k] = c
					chavesUnicas[k] = true
				}
			}
			if f.Mostra() && f.Inicio.Publicado != nil && df.Conferido != nil && *df.Conferido == *f.Inicio.Publicado {
				tem := f.gravadas(conta)
				candidatas := map[string]*Conquista{}
				for k := range chavesUnicas {
					for _, c := range f.porChave[k] {
						candidatas[c.ID] = c
					}
				}
				for id := range candidatas {
					if _, ja := tem[id]; ja {
						continue
					}
					if _, ok, err := f.inserir(d, id, f.mundo.Agora, false); err != nil {
						return err
					} else if ok {
						totalNovas++
					}
				}
			}
			if err := f.banco.Salvar(d.ID, d); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		f.tentarEm = f.mundo.Agora + tentarDeNovo
		fmt.Fprintf(os.Stderr, "Conquistas: a gravação falhou; tentando de novo em instantes. %v\n", err)
		return
	}
	f.tentarEm = 0
	f.aGravar = map[*Jogador]bool{}
	f.ausentes = nil
	for p, l := range novas {
		if v := f.vivos[p]; v != nil {
			v.pendentes = map[string]pendenciaFeito{}
			for _, q := range l {
				v.tem[q.ID] = q
			}
		}
		totalNovas += len(l)
		if len(l) > 0 {
			listaC := make([]*Conquista, len(l))
			for i, q := range l {
				listaC[i] = POR_ID[q.ID]
			}
			f.anunciar(p, listaC)
		}
		if f.mundo.Jogadores[p.D.ID] != p {
			delete(f.vivos, p)
		}
	}
	if totalNovas > 0 {
		f.listaMu.Lock()
		if f.lista != nil {
			f.lista.velha = true
		}
		f.listaMu.Unlock()
	}
}

func (f *Feitos) inserir(d *DadosPersonagem, id string, em int64, retro bool) (LinhaConquista, bool, error) {
	c := POR_ID[id]
	q := f.Progresso(d, c)
	if q.Fracao < 1 {
		return LinhaConquista{}, false, nil
	}
	modo := ModoDas(q.Parcelas)
	origem := "jogo"
	if retro {
		modo = ModoConqS
		origem = "retroativa"
	}
	var arred [5]float64
	for i, v := range q.Parcelas {
		arred[i] = math.Round(v*1000) / 1000
	}
	modosBytes, _ := json.Marshal(arred)
	l := LinhaConquista{
		Conta:  d.ID,
		ID:     id,
		Em:     em,
		Modo:   modo,
		Modos:  string(modosBytes),
		Origem: origem,
	}
	res, err := f.banco.exec(`INSERT INTO conquistas (conta, id, em, modo, modos, origem) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (conta, id) DO NOTHING`,
		l.Conta, l.ID, l.Em, string(l.Modo), l.Modos, l.Origem)
	if err != nil {
		return LinhaConquista{}, false, err
	}
	changed, _ := res.RowsAffected()
	if changed == 0 {
		return LinhaConquista{}, false, nil
	}
	return l, true, nil
}

func (f *Feitos) anunciar(p *Jogador, l []*Conquista) {
	o := append([]*Conquista(nil), l...)
	sort.SliceStable(o, func(i, j int) bool { return PontosDeConquista(o[i]) > PontosDeConquista(o[j]) })
	c := o[0]
	var texto string
	if len(o) == 1 {
		rot := "Marca"
		if c.Raridade != nil {
			rot = "Conquista " + strings.ToLower(RARIDADES[*c.Raridade].Nome)
		}
		texto = fmt.Sprintf("%s: %s.", rot, c.Nome)
	} else {
		nomes := make([]string, 0, 3)
		for i := 0; i < len(o) && i < 3; i++ {
			nomes = append(nomes, o[i].Nome)
		}
		extra := ""
		if len(o) > 3 {
			extra = fmt.Sprintf(" e mais %d", len(o)-3)
		}
		texto = fmt.Sprintf("%d conquistas novas: %s%s.", len(o), strings.Join(nomes, ", "), extra)
	}
	f.mundo.Evento(p, "conquista", texto)
	if f.mundo.Jogadores[p.D.ID] == p {
		for _, q := range o {
			if q.Raridade != nil && *q.Raridade == RaridadeEpica {
				f.mundo.Efeitos = append(f.mundo.Efeitos, Efeito{X: p.X, Y: p.Y, SalaID: p.SalaID, F: map[string]any{"k": "conquista", "i": p.ID}})
				break
			}
		}
	}
}

// ===== leitura para tela, perfil, ranking e MCP ===========================

func (f *Feitos) daPessoa(tem map[string]LinhaConquista) []*Conquista {
	vistos := make(map[string]bool, len(f.visiveis))
	out := make([]*Conquista, 0, len(f.visiveis))
	for _, c := range f.visiveis {
		vistos[c.ID] = true
		out = append(out, c)
	}
	for _, c := range CONQUISTAS {
		if !vistos[c.ID] {
			if _, ok := tem[c.ID]; ok {
				out = append(out, c)
			}
		}
	}
	return out
}

// Catalogo devolve o catálogo visível para GET /api/conquistas.
func (f *Feitos) Catalogo() CatalogoConquistas {
	vis := make(map[string]bool, len(f.visiveis))
	total := 0
	for _, c := range f.visiveis {
		vis[c.ID] = true
		if c.Raridade != nil {
			total++
		}
	}
	lista := make([]ConquistaCatalogoJSON, 0, len(f.visiveis))
	for _, c := range CONQUISTAS {
		if !vis[c.ID] && c.Situacao != "aposentada" {
			continue
		}
		partes := make([]ParteCatalogoJSON, len(c.Partes))
		for i, p := range c.Partes {
			nome := ""
			if len(c.Partes) > 1 && len(p.Chaves) > 0 {
				nome = RotuloConquista(p.Chaves[0])
			}
			partes[i] = ParteCatalogoJSON{Nome: nome, Meta: p.Meta}
		}
		lista = append(lista, ConquistaCatalogoJSON{
			ID: c.ID, Familia: c.Familia, Cartao: c.Cartao, CartaoNome: c.CartaoNome,
			Icone: c.Icone, Raridade: c.Raridade, Edicao: c.Edicao, Nome: c.Nome,
			Texto: c.Texto, Titulo: c.Titulo, Aposentada: c.Situacao == "aposentada", Partes: partes,
		})
	}
	return CatalogoConquistas{
		Familias: FamiliasJSON{
			Coleta: FAMILIAS[FamiliaColeta], Caca: FAMILIAS[FamiliaCaca], Chefes: FAMILIAS[FamiliaChefes],
			Oficio: FAMILIAS[FamiliaOficio], Pericias: FAMILIAS[FamiliaPericias], Contratos: FAMILIAS[FamiliaContratos],
			Exploracao: FAMILIAS[FamiliaExploracao], Colecoes: FAMILIAS[FamiliaColecoes],
			Eventos: FAMILIAS[FamiliaEventos], Masmorras: FAMILIAS[FamiliaMasmorras],
		},
		Raridades: RaridadesJSON{
			Comum: RARIDADES[RaridadeComum], Rara: RARIDADES[RaridadeRara], Epica: RARIDADES[RaridadeEpica],
		},
		Modos: ModosConquistaJSON{
			H: MODOS_CONQUISTA[ModoConqH], R: MODOS_CONQUISTA[ModoConqR], A: MODOS_CONQUISTA[ModoConqA],
			X: MODOS_CONQUISTA[ModoConqX], S: MODOS_CONQUISTA[ModoConqS],
		},
		Desde: f.Inicio.Desde, Total: total, Conquistas: lista,
	}
}

// Pessoal monta o progresso completo do personagem para o painel e MCP.
func (f *Feitos) Pessoal(p *Jogador) PessoalConquistas {
	v := f.vivo(p)
	d := p.D
	df := f.dados(p)
	l := f.daPessoa(v.tem)
	raras := f.contagem()
	total, disponiveis, pontos := 0, 0, 0
	for _, c := range l {
		if c.Raridade == nil {
			continue
		}
		disponiveis++
		if _, ok := v.tem[c.ID]; ok {
			total++
			pontos += PontosDeConquista(c)
		}
	}
	novas := 0
	for _, q := range v.tem {
		if q.VistoEm == nil {
			novas++
		}
	}
	destaque := []string{}
	if df != nil {
		for _, id := range df.Destaque {
			if _, ok := v.tem[id]; ok {
				destaque = append(destaque, id)
			}
		}
	}
	var titulo *string
	if df != nil && df.Titulo != "" {
		if _, ok := v.tem[df.Titulo]; ok {
			t := df.Titulo
			titulo = &t
		}
	}
	desde := f.Inicio.Desde
	if df != nil && df.Desde != 0 {
		desde = df.Desde
	}
	itens := make(map[string]ItemPessoalConquista, len(l))
	for _, c := range l {
		q := f.Progresso(d, c)
		pct := 0.0
		if raras.ativos > 0 {
			pct = math.Round(1000*float64(raras.porId[c.ID])/float64(raras.ativos)) / 10
		}
		var modos [5]int
		for i, x := range q.Parcelas {
			modos[i] = jsRound(x * 100)
		}
		var tem *TemConquista
		fr := math.Floor(q.Fracao*1000) / 1000
		if lt, ok := v.tem[c.ID]; ok {
			fr = 1
			tem = &TemConquista{Em: lt.Em, Modo: lt.Modo, Origem: lt.Origem, Nova: lt.VistoEm == nil}
		}
		itens[c.ID] = ItemPessoalConquista{Fracao: fr, Valores: q.Valores, Modos: modos, Pct: pct, Tem: tem}
	}
	return PessoalConquistas{
		Total: total, Disponiveis: disponiveis, Pontos: pontos, Desde: desde,
		Novas: novas, Destaque: destaque, Titulo: titulo, Itens: itens,
	}
}

// MarcarVistas marca todas as conquistas do personagem como vistas em memória e no banco.
func (f *Feitos) MarcarVistas(p *Jogador) {
	agora := f.MarcarVistasEmMemoria(p)
	f.GravarVistasBanco(p.D.ID, agora)
}

// MarcarVistasEmMemoria marca conquistas como vistas apenas em memória (sob m.mu, sem SQL).
func (f *Feitos) MarcarVistasEmMemoria(p *Jogador) int64 {
	agora := f.mundo.Agora
	v := f.vivo(p)
	for id, l := range v.tem {
		if l.VistoEm == nil {
			t := agora
			l.VistoEm = &t
			v.tem[id] = l
		}
	}
	return agora
}

// GravarVistasBanco persiste visto_em no banco fora de m.mu.
func (f *Feitos) GravarVistasBanco(conta int64, agora int64) {
	travou := f.banco.travaSQLite()
	defer f.banco.destravaSQLite(travou)
	_, _ = f.banco.exec(`UPDATE conquistas SET visto_em = ? WHERE conta = ? AND visto_em IS NULL`, agora, conta)
}

// Enfeitar escolhe insígnias em destaque e/ou título épico dentre as obtidas.
func (f *Feitos) Enfeitar(p *Jogador, m EnfeiteConquistas) Resultado {
	df := f.dados(p)
	tem := f.vivo(p).tem
	if df == nil || !f.Mostra() {
		return Falha("Conquistas estão desligadas neste servidor.")
	}
	if m.TemDestaque {
		if len(m.Destaque) > MAX_DESTAQUE {
			return Falha(fmt.Sprintf("Escolha até %d insígnias suas para o destaque.", MAX_DESTAQUE))
		}
		vistos := map[string]bool{}
		for _, id := range m.Destaque {
			if vistos[id] {
				return Falha(fmt.Sprintf("Escolha até %d insígnias suas para o destaque.", MAX_DESTAQUE))
			}
			if _, ok := tem[id]; !ok {
				return Falha(fmt.Sprintf("Escolha até %d insígnias suas para o destaque.", MAX_DESTAQUE))
			}
			vistos[id] = true
		}
	}
	if m.TemTitulo && m.Titulo != nil && *m.Titulo != "" {
		c := POR_ID[*m.Titulo]
		if _, ok := tem[*m.Titulo]; !ok || c == nil || c.Titulo == nil {
			return Falha("Você ainda não tem esse título.")
		}
	}
	if m.TemDestaque {
		df.Destaque = append([]string(nil), m.Destaque...)
	}
	if m.TemTitulo {
		if m.Titulo == nil {
			df.Titulo = ""
		} else if *m.Titulo != "" {
			df.Titulo = *m.Titulo
		}
	}
	MarcarDBSujo(p)
	return Resultado{Ok: true}
}

// Ficha devolve o resumo público de conquistas exibido no perfil.
func (f *Feitos) Ficha(conta int64, d *DadosPersonagem) *FichaConquistas {
	ehMorador := f.mundo.Moradores[conta]
	if !f.Mostra() || ehMorador {
		return nil
	}
	var tem map[string]LinhaConquista
	if p := f.mundo.Jogadores[conta]; p != nil {
		tem = f.vivo(p).tem
	} else {
		tem = f.gravadas(conta)
	}
	return f.FichaCom(conta, d, tem, ehMorador)
}

// FichaCom monta o resumo público de conquistas a partir de `tem` já carregado (zero SQL; seguro fora de m.mu).
func (f *Feitos) FichaCom(conta int64, d *DadosPersonagem, tem map[string]LinhaConquista, ehMorador bool) *FichaConquistas {
	if !f.Mostra() || ehMorador {
		return nil
	}
	total, pontos := 0, 0
	for id := range tem {
		if c := POR_ID[id]; c != nil && c.Raridade != nil {
			total++
			pontos += PontosDeConquista(c)
		}
	}
	desde := f.Inicio.Desde
	destaque := []DestaqueConquista{}
	var titulo *string
	if d.Feitos != nil {
		if d.Feitos.Desde != 0 {
			desde = d.Feitos.Desde
		}
		for _, id := range d.Feitos.Destaque {
			c := POR_ID[id]
			if _, ok := tem[id]; ok && c != nil {
				destaque = append(destaque, DestaqueConquista{ID: id, Nome: c.Nome, Raridade: c.Raridade, Icone: c.Icone})
			}
		}
		if d.Feitos.Titulo != "" {
			if c := POR_ID[d.Feitos.Titulo]; c != nil && c.Titulo != nil {
				if _, ok := tem[d.Feitos.Titulo]; ok {
					t := *c.Titulo
					titulo = &t
				}
			}
		}
	}
	return &FichaConquistas{Total: total, Pontos: pontos, Desde: desde, Destaque: destaque, Titulo: titulo}
}

func (f *Feitos) contagem() *listaRankingFeitos {
	return f.contagemCom(f.mundo.Agora, f.mundo.Moradores)
}

func (f *Feitos) contagemCom(t int64, fora map[int64]bool) *listaRankingFeitos {
	f.listaMu.Lock()
	if f.lista != nil {
		validade := int64(30_000)
		if f.lista.velha {
			validade = 5000
		}
		if t-f.lista.em < validade {
			c := f.lista
			f.listaMu.Unlock()
			return c
		}
	}
	f.listaMu.Unlock()

	todos, nomes, ativos, porId, _ := f.banco.ContagemFeitos(t-ativoMsFeitos, fora)
	nova := &listaRankingFeitos{
		em: t, velha: false, todos: todos, nomes: nomes, ativos: ativos,
		porId: porId, prontas: map[string][]PosicaoConquistas{},
	}
	f.listaMu.Lock()
	f.lista = nova
	f.listaMu.Unlock()
	return nova
}

// AtualizarContagem aquece o cache de contagem/ranking de conquistas sem segurar m.mu.
func (f *Feitos) AtualizarContagem(agora int64, moradores map[int64]bool) {
	_ = f.contagemCom(agora, moradores)
}

// Ranking classifica os jogadores conforme os filtros (cacheado por 30 s, ou 5 s após desbloqueio).
func (f *Feitos) Ranking(fl FiltroRankingConquistas, conta *int64) RespostaRankingConquistas {
	return f.RankingSemTrava(f.mundo.Agora, f.mundo.Moradores, fl, conta)
}

// RankingSemTrava classifica os jogadores usando o pool RO (ContagemFeitos) sem exigir m.mu durante o I/O.
func (f *Feitos) RankingSemTrava(agora int64, moradores map[int64]bool, fl FiltroRankingConquistas, conta *int64) RespostaRankingConquistas {
	c := f.contagemCom(agora, moradores)
	chave := fmt.Sprintf("%s,%s,%s,%s", fl.Ordem, fl.Modo, fl.Familia, fl.Raridade)
	f.listaMu.Lock()
	l, ok := c.prontas[chave]
	f.listaMu.Unlock()
	if !ok {
		l = ClassificarConquistas(c.todos, c.nomes, fl)
		f.listaMu.Lock()
		c.prontas[chave] = l
		f.listaMu.Unlock()
	}
	limite := 20
	if len(l) < limite {
		limite = len(l)
	}
	linhas := make([]PosicaoConquistas, limite)
	copy(linhas, l[:limite])
	var voce *PosicaoConquistas
	if conta != nil {
		for i := range l {
			if l[i].Conta == *conta {
				p := l[i]
				voce = &p
				break
			}
		}
	}
	return RespostaRankingConquistas{Linhas: linhas, Total: len(l), Voce: voce, Desde: f.Inicio.Desde}
}
