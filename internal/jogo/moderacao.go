package jogo

// Moderação: o que quem tem o cargo enxerga do vale inteiro. Só observa e guarda relatos; não pune ninguém.
// O cargo vem de MODERADORES, na partida do servidor: nada dentro do jogo o concede.

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
)

const (
	modFalas        = 2000      // falas do vale guardadas na memória
	modPrazoFalas   = msPorDia  // e por quanto tempo
	modCadaAmostra  = 60_000    // de quanto em quanto tempo os personagens são medidos
	modJanela       = 3_600_000 // os ganhos comparam a última hora
	modParado       = 10        // amostras iguais seguidas para dizer que o plano travou
	modFalhas       = 3         // planos que falharam em modJanelaFalhas
	modJanelaFalhas = 30 * 60_000
	modRepetidas    = 3 // mesma fala em modJanelaFala
	modJanelaFala   = 5 * 60_000
	modVezes        = 5    // quantas vezes a mediana é ganho fora do padrão
	modMinimo       = 1000 // abaixo disto por hora, nem compara
	modComparar     = 5    // com menos gente ganhando algo, a mediana não diz nada
	modErros        = 50
)

// Tipos e gravidades aceitos num relato.
var (
	TiposRelato      = []string{"bug", "conduta", "economia", "sugestao"}
	GravidadesRelato = []string{"baixa", "media", "alta"}
)

// FalaGuardada é uma fala pública numerada, para ler só o que veio depois da última lida.
type FalaGuardada struct {
	Seq    int64  `json:"seq"`
	T      int64  `json:"t"`
	De     string `json:"de"`
	ID     int64  `json:"id"`
	Agente bool   `json:"agente"`
	Texto  string `json:"texto"`
}

// ErroServidor é uma falha que o servidor isolou para o mundo não parar.
type ErroServidor struct {
	T     int64  `json:"t"`
	Onde  string `json:"onde"`
	Texto string `json:"texto"`
}

// Alerta é um motivo para olhar, não uma acusação.
type Alerta struct {
	Tipo      string `json:"tipo"`
	Gravidade string `json:"gravidade"`
	Jogador   string `json:"jogador,omitempty"`
	Texto     string `json:"texto"`
}

// VistoJogador é o resumo de um personagem que está no mundo.
type VistoJogador struct {
	Nome     string `json:"nome"`
	Controle string `json:"controle"` // h manual, r rotina, a agente, m morador
	Combate  int    `json:"combate"`
	Ouro     int64  `json:"ouro"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Lugar    string `json:"lugar"`
	Fazendo  string `json:"fazendo"`
	XPHora   int64  `json:"xpHora"`
	OuroHora int64  `json:"ouroHora"`
	Minutos  int64  `json:"minutos"` // quanto tempo de medição os ganhos cobrem
}

type amostraMod struct {
	t, xp, ouro int64
	x, y        int
	plano       string // vazio: sem rotina que devesse estar andando
}

type falhaPlano struct {
	t     int64
	texto string
}

// Moderacao guarda as medições. Tudo aqui se usa sob m.mu, menos o mapa de contas moderadoras, que Tem lê
// também do HTTP e do MCP e por isso tem a própria trava folha (nunca se chama nada com ela tomada).
type Moderacao struct {
	mundo    *Mundo
	contasMu sync.RWMutex // só protege contas; nunca adquirir outra trava com ela tomada
	contas   map[int64]bool
	falas    []FalaGuardada
	seq      int64
	amostras map[int64][]amostraMod
	falhas   map[int64][]falhaPlano
	erros    []ErroServidor
	proxima  int64
}

// NewModeracao dá o cargo às contas que já existem com esses nomes. Devolve também os nomes sem conta.
func NewModeracao(m *Mundo, nomes []string) (*Moderacao, []string) {
	md := &Moderacao{mundo: m, contas: map[int64]bool{}, amostras: map[int64][]amostraMod{}, falhas: map[int64][]falhaPlano{}, seq: m.Agora}
	var faltam []string
	for _, n := range nomes {
		if n = strings.TrimSpace(n); n == "" {
			continue
		}
		if id, ok := m.Banco.ContaPorNome(n); ok && !m.Banco.ExclusaoMarcada(id) {
			md.contasMu.Lock()
			md.contas[id] = true
			md.contasMu.Unlock()
		} else {
			faltam = append(faltam, n)
		}
	}
	m.AoFalar = append(m.AoFalar, md.ouvir)
	return md, faltam
}

// Tem diz se a conta é de moderador. É chamado também fora de m.mu (HTTP e MCP), e o mapa pode mudar quando uma
// conta é excluída; por isso usa a trava própria só dele.
func (md *Moderacao) Tem(conta int64) bool {
	if md == nil {
		return false
	}
	md.contasMu.RLock()
	defer md.contasMu.RUnlock()
	return md.contas[conta]
}

// removerConta limpa o estado em memória de uma conta excluída definitivamente (m.mu já tomado).
func (md *Moderacao) removerConta(conta int64) {
	if md == nil {
		return
	}
	md.contasMu.Lock()
	delete(md.contas, conta)
	md.contasMu.Unlock()
	delete(md.amostras, conta)
	delete(md.falhas, conta)
}

func (md *Moderacao) ouvir(f Fala) {
	if f.Grupo != nil {
		return // conversa de grupo é particular
	}
	md.seq++
	md.falas = append(md.falas, FalaGuardada{Seq: md.seq, T: f.T, De: f.De, ID: f.ID, Agente: f.Agente, Texto: f.Texto})
	corte := 0
	for corte < len(md.falas) && (len(md.falas)-corte > modFalas || md.mundo.Agora-md.falas[corte].T > modPrazoFalas) {
		corte++
	}
	md.falas = md.falas[corte:]
}

func (md *Moderacao) planoFalhou(p *Jogador, texto string) {
	if md == nil || md.mundo.Moradores[p.D.ID] {
		return
	}
	l := append(md.falhas[p.D.ID], falhaPlano{md.mundo.Agora, texto})
	if len(l) > 20 {
		l = l[len(l)-20:]
	}
	md.falhas[p.D.ID] = l
}

// RegistrarErro anota uma falha do servidor. Chamar sob m.mu.
func (md *Moderacao) RegistrarErro(onde, texto string) {
	if md == nil {
		return
	}
	md.erros = append(md.erros, ErroServidor{md.mundo.Agora, onde, texto})
	if len(md.erros) > modErros {
		md.erros = md.erros[1:]
	}
}

// Tick mede os personagens uma vez por minuto.
func (md *Moderacao) Tick() {
	if md == nil || md.mundo.Agora < md.proxima {
		return
	}
	m := md.mundo
	md.proxima = m.Agora + modCadaAmostra
	for id, p := range m.Jogadores {
		md.amostras[id] = append(md.amostras[id], medirMod(m, p))
	}
	for id, l := range md.amostras {
		i := 0
		for i < len(l) && m.Agora-l[i].t > modJanela {
			i++
		}
		if i == len(l) {
			delete(md.amostras, id)
		} else {
			md.amostras[id] = l[i:]
		}
	}
	for id, l := range md.falhas {
		if m.Agora-l[len(l)-1].t > modJanelaFalhas {
			delete(md.falhas, id)
		}
	}
}

func medirMod(m *Mundo, p *Jogador) amostraMod {
	a := amostraMod{t: m.Agora, ouro: p.D.Ouro, x: p.X, y: p.Y}
	for _, x := range p.D.XP {
		a.xp += int64(x)
	}
	e := p.D.Plano
	if e == nil || e.Situacao != "rodando" || p.EsperaAte > m.Agora || p.RenasceEm != 0 || p.Descansando || e.Indice < 0 || e.Indice >= len(e.Plano.Passos) {
		return a
	}
	switch e.Plano.Passos[e.Indice].Acao {
	case "esperar", "seguir", "reunir_grupo", "evento", "encomendar":
		return a // ficar parado faz parte destes
	}
	a.plano = fmt.Sprintf("%d/%d/%d/%d", e.Inicio, e.Volta, e.Indice, e.Feito)
	return a
}

// ganhos é quanto o personagem ganhou nas amostras da última hora e quantos minutos elas cobrem.
func (md *Moderacao) ganhos(p *Jogador) (xp, ouro, minutos int64) {
	l := md.amostras[p.D.ID]
	if len(l) == 0 {
		return 0, 0, 0
	}
	a := medirMod(md.mundo, p)
	return a.xp - l[0].xp, a.ouro - l[0].ouro, (a.t - l[0].t) / 60_000
}

// Jogadores resume quem está no mundo, em ordem de nome. Moradores ficam de fora.
func (md *Moderacao) Jogadores() []VistoJogador {
	r := []VistoJogador{}
	for id, p := range md.mundo.Jogadores {
		if !md.mundo.Moradores[id] {
			r = append(r, md.ver(p))
		}
	}
	sort.Slice(r, func(i, j int) bool { return r[i].Nome < r[j].Nome })
	return r
}

func (md *Moderacao) ver(p *Jogador) VistoJogador {
	m := md.mundo
	lugar := "campo aberto"
	if p.SalaID != 0 {
		lugar = "masmorra"
	} else if l := m.Mapa.LugarEm(p.X, p.Y); l != nil {
		lugar = l.Nome
	}
	xp, ouro, minutos := md.ganhos(p)
	return VistoJogador{Nome: p.D.Nome, Controle: m.Controle(p), Combate: m.Nivel(p, PericiaCombate), Ouro: p.D.Ouro, X: p.X, Y: p.Y,
		Lugar: lugar, Fazendo: ResumirPlano(p), XPHora: xp, OuroHora: ouro, Minutos: minutos}
}

// Jogador acha um personagem que está no mundo pelo nome, com as últimas linhas do diário dele.
func (md *Moderacao) Jogador(nome string) (*VistoJogador, []Evento) {
	for _, p := range md.mundo.Jogadores {
		if strings.EqualFold(p.D.Nome, strings.TrimSpace(nome)) {
			v := md.ver(p)
			ev := p.Eventos
			if len(ev) > 20 {
				ev = ev[len(ev)-20:]
			}
			return &v, append([]Evento{}, ev...)
		}
	}
	return nil, nil
}

// Falas devolve até limite falas do vale depois de desde. Com desde 0, as últimas.
func (md *Moderacao) Falas(desde int64, limite int) []FalaGuardada {
	i := 0
	if desde > 0 {
		i = sort.Search(len(md.falas), func(k int) bool { return md.falas[k].Seq > desde })
	} else if len(md.falas) > limite {
		i = len(md.falas) - limite
	}
	fim := min(i+limite, len(md.falas))
	return append([]FalaGuardada{}, md.falas[i:fim]...)
}

// FalasDe devolve as últimas falas públicas de uma conta.
func (md *Moderacao) FalasDe(conta int64, limite int) []FalaGuardada {
	r := []FalaGuardada{}
	for _, f := range md.falas {
		if f.ID == conta {
			r = append(r, f)
		}
	}
	return r[max(0, len(r)-limite):]
}

// Erros devolve as falhas do servidor desde a partida, até as últimas 50.
func (md *Moderacao) Erros() []ErroServidor { return append([]ErroServidor{}, md.erros...) }

func medianaMod(l []int64) int64 {
	sort.Slice(l, func(i, j int) bool { return l[i] < l[j] })
	return l[len(l)/2]
}

// Alertas procura o que foge do normal agora.
func (md *Moderacao) Alertas() []Alerta {
	m := md.mundo
	r := []Alerta{}
	ids := make([]int64, 0, len(m.Jogadores))
	var xps, ouros []int64
	for id, p := range m.Jogadores {
		ids = append(ids, id)
		xp, ouro, _ := md.ganhos(p)
		if xp > 0 {
			xps = append(xps, xp)
		}
		if ouro > 0 {
			ouros = append(ouros, ouro)
		}
	}
	sortIDs(ids)
	fora := func(v int64, todos []int64) (int64, bool) {
		if v < modMinimo || len(todos) < modComparar {
			return 0, false
		}
		med := medianaMod(todos)
		return med, v > med*modVezes
	}
	for _, id := range ids {
		p := m.Jogadores[id]
		nome := p.D.Nome
		if p.D.Ouro < 0 {
			r = append(r, Alerta{"economia", "alta", nome, fmt.Sprintf("Saldo de ouro negativo: %d.", p.D.Ouro)})
		}
		for _, lugar := range []map[string]int{p.D.Mochila, p.D.Cofre} {
			for item, n := range lugar {
				if n < 0 {
					r = append(r, Alerta{"economia", "alta", nome, fmt.Sprintf("Quantidade negativa de %s: %d.", item, n)})
				}
			}
		}
		if m.Moradores[id] {
			continue
		}
		xp, ouro, minutos := md.ganhos(p)
		if med, sim := fora(ouro, ouros); sim {
			r = append(r, Alerta{"economia", "media", nome, fmt.Sprintf("Ganhou %d de ouro em %d min; a mediana é %d. Pode ser uma venda grande.", ouro, minutos, med)})
		}
		if med, sim := fora(xp, xps); sim {
			r = append(r, Alerta{"economia", "media", nome, fmt.Sprintf("Ganhou %d de XP em %d min; a mediana é %d.", xp, minutos, med)})
		}
		if md.travado(id) {
			r = append(r, Alerta{"bug", "media", nome, fmt.Sprintf("Rotina ligada há mais de %d min sem sair do lugar nem render, em (%d,%d). %s", modParado-1, p.X, p.Y, ResumirPlano(p))})
		}
	}
	donos := make([]int64, 0, len(md.falhas))
	for id := range md.falhas {
		donos = append(donos, id)
	}
	sortIDs(donos)
	for _, id := range donos {
		n, ultima := 0, ""
		for _, f := range md.falhas[id] {
			if m.Agora-f.t <= modJanelaFalhas {
				n++
				ultima = f.texto
			}
		}
		if n >= modFalhas {
			nome, _ := m.Banco.NomeDaConta(id)
			r = append(r, Alerta{"bug", "baixa", nome, fmt.Sprintf("%d planos falharam em 30 min. O último: %s", n, ultima)})
		}
	}
	type chave struct {
		id    int64
		texto string
	}
	vezes := map[chave]int{}
	for _, f := range md.falas {
		if m.Agora-f.T > modJanelaFala || m.Moradores[f.ID] {
			continue
		}
		k := chave{f.ID, strings.Join(strings.Fields(strings.ToLower(f.Texto)), " ")}
		if vezes[k]++; vezes[k] == modRepetidas {
			r = append(r, Alerta{"conduta", "baixa", f.De, fmt.Sprintf("Repetiu a mesma fala %d vezes ou mais em 5 min: %q", modRepetidas, f.Texto)})
		}
	}
	return r
}

func (md *Moderacao) travado(id int64) bool {
	l := md.amostras[id]
	if len(l) < modParado {
		return false
	}
	l = l[len(l)-modParado:]
	for _, a := range l {
		if a.plano == "" || a.plano != l[0].plano || a.x != l[0].x || a.y != l[0].y || a.xp != l[0].xp || a.ouro != l[0].ouro {
			return false
		}
	}
	return true
}

// ===== relatos ===========================================================

// Relato é o que um moderador deixou escrito.
type Relato struct {
	ID        int64  `json:"id"`
	Autor     string `json:"autor"`
	Tipo      string `json:"tipo"`
	Gravidade string `json:"gravidade"`
	Jogador   string `json:"jogador,omitempty"`
	Texto     string `json:"texto"`
	Contexto  string `json:"contexto,omitempty"`
	Criado    int64  `json:"criado"`
	Resolvido int64  `json:"resolvido,omitempty"`
}

func naLista(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// Relatar valida e grava um relato, anexando o que o servidor sabe na hora. Chamar fora de m.mu.
func (md *Moderacao) Relatar(autor int64, tipo, gravidade, jogador, texto string) (int64, error) {
	texto = strings.TrimSpace(texto)
	if !naLista(TiposRelato, tipo) {
		return 0, fmt.Errorf("tipo deve ser um destes: %s.", strings.Join(TiposRelato, ", "))
	}
	if gravidade == "" {
		gravidade = "media"
	}
	if !naLista(GravidadesRelato, gravidade) {
		return 0, fmt.Errorf("gravidade deve ser uma destas: %s.", strings.Join(GravidadesRelato, ", "))
	}
	if n := utf8.RuneCountInString(texto); n < 5 || n > 2000 {
		return 0, fmt.Errorf("texto deve ter de 5 a 2000 caracteres.")
	}
	m := md.mundo
	var alvo any
	conta := autor
	if jogador = strings.TrimSpace(jogador); jogador != "" {
		id, ok := m.Banco.ContaPorNome(jogador)
		if !ok {
			return 0, fmt.Errorf("Não existe jogador chamado %s.", jogador)
		}
		alvo, conta = id, id
	}
	m.Travar()
	contexto := md.contexto(conta, alvo != nil)
	em := m.Agora
	m.Destravar()
	return m.Banco.gravarRelato(autor, alvo, tipo, gravidade, texto, contexto, em)
}

func (md *Moderacao) contexto(conta int64, comFalas bool) string {
	l := []string{}
	if p := md.mundo.Jogadores[conta]; p != nil {
		v := md.ver(p)
		l = append(l, fmt.Sprintf("%s em %s (%d,%d), combate %d, %d de ouro. %s", v.Nome, v.Lugar, v.X, v.Y, v.Combate, v.Ouro, v.Fazendo))
		ev := p.Eventos
		for _, e := range ev[max(0, len(ev)-8):] {
			l = append(l, "diário: "+e.Texto)
		}
	}
	if comFalas {
		for _, f := range md.FalasDe(conta, 10) {
			l = append(l, fmt.Sprintf("disse: %q", f.Texto))
		}
	}
	return strings.Join(l, "\n")
}

func (b *Banco) gravarRelato(autor int64, alvo any, tipo, gravidade, texto, contexto string, em int64) (int64, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	id, err := b.inserirRetornandoID(`INSERT INTO relatos (autor, jogador, tipo, gravidade, texto, contexto, criado) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		autor, alvo, tipo, gravidade, texto, contexto, em)
	if err != nil {
		return 0, fmt.Errorf("banco: gravar relato: %w", err)
	}
	return id, nil
}

// Relatos devolve os últimos 100, abertos ou já resolvidos, do mais novo ao mais antigo.
func (b *Banco) Relatos(resolvidos bool) ([]Relato, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	filtro := "IS NULL"
	if resolvidos {
		filtro = "IS NOT NULL"
	}
	linhas, err := b.query(`SELECT r.id, a.nome, r.tipo, r.gravidade, COALESCE(j.nome, ''), r.texto, r.contexto, r.criado, COALESCE(r.resolvido, 0)
		FROM relatos r JOIN contas a ON a.id = r.autor LEFT JOIN contas j ON j.id = r.jogador
		WHERE r.resolvido ` + filtro + ` ORDER BY r.id DESC LIMIT 100`)
	if err != nil {
		return nil, fmt.Errorf("banco: relatos: %w", err)
	}
	defer linhas.Close()
	l := []Relato{}
	for linhas.Next() {
		var r Relato
		if err := linhas.Scan(&r.ID, &r.Autor, &r.Tipo, &r.Gravidade, &r.Jogador, &r.Texto, &r.Contexto, &r.Criado, &r.Resolvido); err != nil {
			return nil, err
		}
		l = append(l, r)
	}
	return l, linhas.Err()
}

// ResolverRelato fecha um relato aberto e diz se ele existia.
func (b *Banco) ResolverRelato(id, em int64) (bool, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	r, err := b.exec(`UPDATE relatos SET resolvido = ? WHERE id = ? AND resolvido IS NULL`, em, id)
	if err != nil {
		return false, fmt.Errorf("banco: resolver relato: %w", err)
	}
	n, err := r.RowsAffected()
	return n > 0, err
}
