// Tipos compartilhados do núcleo do jogo: personagem, jogador em memória, criaturas
// vivas, nós de recurso, efeitos, eventos, falas, balanços e o resultado padrão.
//
// Porte fiel de src/mundo.ts (interfaces), src/mercado.ts, src/contratos.ts,
// src/grupos.ts e src/ranking.ts. Os nomes JSON são os mesmos do TypeScript.

package jogo

// Resultado é a resposta padrão das ações: {ok, valor?, avisos?, erro?}.
type Resultado struct {
	Ok     bool     `json:"ok"`
	Valor  any      `json:"valor,omitempty"`
	Avisos []string `json:"avisos,omitempty"`
	Erro   string   `json:"erro,omitempty"`
}

// Falha devolve um Resultado negado com a mensagem de erro.
func Falha(msg string) Resultado { return Resultado{Ok: false, Erro: msg} }

// Modo é o modo de controle do personagem no ranking: 'h' humano, 'r' rotina, 'a' agente.
type Modo string

// XpPorModo é a experiência acumulada por modo de controle e por perícia.
type XpPorModo map[Modo]map[Pericia]int

// Balanco é o que aconteceu com o personagem num período (online, ausência ou história).
type Balanco struct {
	Desde  int64           `json:"desde"`
	Itens  map[string]int  `json:"itens"`
	XP     map[Pericia]int `json:"xp"`
	Ouro   int64           `json:"ouro"`
	Abates map[string]int  `json:"abates"`
	Mortes int             `json:"mortes"`
	Avisos []string        `json:"avisos,omitempty"`
	// Comidos é o que foi comido ou bebido, separado de Itens: lá só entra o que se ganhou.
	Comidos map[string]int `json:"comidos,omitempty"`
}

func (b *Balanco) comeu(item string, n int) {
	if b.Comidos == nil {
		b.Comidos = map[string]int{}
	}
	b.Comidos[item] += n
}

func novoBalanco(desde int64) *Balanco {
	return &Balanco{
		Desde:  desde,
		Itens:  map[string]int{},
		XP:     map[Pericia]int{},
		Abates: map[string]int{},
	}
}

func (b *Balanco) juntar(outro *Balanco) {
	if outro == nil {
		return
	}
	for k, v := range outro.Itens {
		b.Itens[k] += v
	}
	for k, v := range outro.XP {
		b.XP[k] += v
	}
	b.Ouro += outro.Ouro
	for k, v := range outro.Abates {
		b.Abates[k] += v
	}
	for k, v := range outro.Comidos {
		b.comeu(k, v)
	}
	b.Mortes += outro.Mortes
	b.Avisos = append(b.Avisos, outro.Avisos...)
}

// HistoriaDeVida é o acumulado de toda a vida do personagem (o TS chama de Historia;
// o nome foi alongado porque missoes.go já declara o tipo Historia para os capítulos).
type HistoriaDeVida struct {
	Balanco
	Contratos int `json:"contratos"`
	Missoes   int `json:"missoes,omitempty"`
}

// Contrato é um pedido de um quadro (missão ou trabalho avulso) aceito pelo personagem.
type Contrato struct {
	ID         int64   `json:"id"`
	Quadro     string  `json:"quadro"`
	Tamanho    int     `json:"tamanho"`
	Tipo       string  `json:"tipo"`
	Alvo       string  `json:"alvo"`
	Quantidade int     `json:"quantidade"`
	Feito      int     `json:"feito"`
	Ouro       int64   `json:"ouro"`
	XP         int     `json:"xp"`
	Pericia    Pericia `json:"pericia"`
	Aceito     bool    `json:"aceito,omitempty"`
	// Entregue é o que já saiu do personagem por entregas parciais. Contrato gravado antes disso não tem o campo: vale 0.
	Entregue int `json:"entregue,omitempty"`
}

// EtapaQuadro é o progresso da missão do povoado dentro do quadro.
type EtapaQuadro struct {
	N     int `json:"n"`
	Feito int `json:"feito"`
	Regra int `json:"regra,omitempty"` // REGRA_DESAFIOS em quem aceitou o capítulo já com o desafio no fim
}

// Quadro é o conjunto de contratos de um povoado num ciclo.
type Quadro struct {
	Ciclo     int          `json:"ciclo"`
	Postos    int          `json:"postos"`
	Confianca int          `json:"confianca"`
	Missao    int          `json:"missao"`
	Etapa     *EtapaQuadro `json:"etapa"`
	Ordem     int          `json:"ordem,omitempty"` // ORDEM_CAPITULOS em quem já conta os capítulos na ordem atual
}

// Monte são itens no chão, à espera do dono. Só ele vê e pega.
type Monte struct {
	ID      int    `json:"id"`
	Item    string `json:"item"`
	N       int    `json:"n"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Ate     int64  `json:"ate"`
	Largado bool   `json:"largado,omitempty"`
}

// PrimeirosLista são as lições de quem acabou de chegar, na ordem em que a tela as sugere (veja jornada.go).
var PrimeirosLista = []string{"andar", "combate", "cura", "coletar", "fabricar", "contrato", "rotina", "equipar"}

// GastoAgente registra um gasto/retenção de ouro feito pelo agente na janela deslizante de 1 hora.
type GastoAgente struct {
	Em   int64 `json:"em"`
	Ouro int64 `json:"ouro"`
}

// DadosPersonagem é o que fica salvo no banco para cada personagem.
//
// Jogador.D aponta para a cópia viva deste struct (ponteiro, para que promoções de
// nível, dano e gravações enxerguem o mesmo estado sem cópias).
type DadosPersonagem struct {
	ID                     int64              `json:"id"`
	Nome                   string             `json:"nome"`
	X                      int                `json:"x"`
	Y                      int                `json:"y"`
	Vida                   float64            `json:"vida"`
	Ouro                   int64              `json:"ouro"`
	Aparencia              Aparencia          `json:"aparencia"`
	Criado                 int64              `json:"criado"`
	XP                     map[Pericia]int    `json:"xp"`
	Mochila                map[string]int     `json:"mochila"`
	Cofre                  map[string]int     `json:"cofre"`
	Equipado               map[Slot]string    `json:"equipado"`
	Contratos              []Contrato         `json:"contratos"`
	ProximoContrato        int64              `json:"proximoContrato"`
	ContratosCiclo         int                `json:"contratosCiclo,omitempty"`       // ciclo de contratos das cotas diárias abaixo
	ContratosHoje          int                `json:"contratosHoje,omitempty"`        // contratos concluídos no ciclo atual (máx. CONTRATOS_POR_DIA)
	ContratosGrandesHoje   int                `json:"contratosGrandesHoje,omitempty"` // contratos "Trabalho de fôlego" concluídos no ciclo atual
	Quadros                map[string]*Quadro `json:"quadros,omitempty"`
	Grimorio               map[string]Plano   `json:"grimorio"`
	Plano                  *EstadoPlano       `json:"plano"`
	Interrompido           *EstadoPlano       `json:"interrompido,omitempty"`
	UltimoPlano            *Plano             `json:"ultimoPlano,omitempty"` // último encerrado: dá para guardar no grimório mesmo depois de sair da memória
	EmGuarda               bool               `json:"emGuarda,omitempty"`    // parado pelo agente, ou com o plano terminado: os instintos seguem até alguém dar outra ordem
	Fuga                   bool               `json:"fuga,omitempty"`        // recuando para a vila
	Instintos              Instintos          `json:"instintos"`
	AgentePermitido        bool               `json:"agentePermitido"`
	AgenteMercadoBloqueado bool               `json:"agenteMercadoBloqueado,omitempty"` // true desliga o uso do mercado pelo agente no servidor
	AgenteTetoOuroHora     int64              `json:"agenteTetoOuroHora,omitempty"`     // 0 = sem limite; >0 = teto de gasto de ouro/hora do agente
	AgenteGastos           []GastoAgente      `json:"agenteGastos,omitempty"`           // janela de gastos do agente nos últimos 60 min
	Ausencia               *Balanco           `json:"ausencia"`
	UltimaPresenca       int64              `json:"ultimaPresenca"`
	Alforjes             int                `json:"alforjes,omitempty"`
	Frase                string             `json:"frase,omitempty"`
	Historia             *HistoriaDeVida    `json:"historia,omitempty"`
	Primeiros            *[]string          `json:"primeiros,omitempty"`
	Sessao               *Sessao            `json:"sessao,omitempty"` // ausente em ficha antiga: começa na próxima entrada
	XpModo               XpPorModo          `json:"xpModo,omitempty"`
	Chao                 []Monte            `json:"chao,omitempty"`
	ProximoMonte         int                `json:"proximoMonte,omitempty"`
	Fragmentos           int                `json:"fragmentos,omitempty"`
	Titulos              []string           `json:"titulos,omitempty"`
	Titulo               string             `json:"titulo,omitempty"`
	Feitos               *DadosFeitos       `json:"feitos,omitempty"`
	Folego               *Folego            `json:"folego,omitempty"`
	Curva                int                `json:"curva,omitempty"` // curva em que a experiência está contada (veja curva.go)
	Desgaste             map[string]float64 `json:"desgaste,omitempty"`
	Revanches            map[string]int     `json:"revanches,omitempty"`       // desafio id -> ciclo em que venceu a revanche
	RevanchesAtivas      map[string]bool    `json:"revanchesAtivas,omitempty"` // desafios marcados para enfrentar à mão
}

// Corpo é o que toda entidade do mundo tem em comum (o "corpo" do TS).
type Corpo struct {
	ID     string `json:"id"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Bloco  int    `json:"bloco"`
	Versao int    `json:"versao"`
	JSON   string `json:"json"`
	Classe string `json:"classe"`
	SalaID uint32 `json:"-"` // sala da masmorra; 0 é o vale. Salas diferentes não se veem
}

func (c *Corpo) GetCorpo() *Corpo { return c }

// Entidade é qualquer coisa que ocupa o mapa e aparece para os clientes.
type Entidade interface {
	GetCorpo() *Corpo
}

// Direcao é o rumo que o jogador está segurando (pode ser diagonal).
type Direcao struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Foco é o alvo que o jogador está mirando: atacar uma criatura, coletar um recurso ou pegar um monte.
type Foco struct {
	Tipo string `json:"tipo"`
	ID   string `json:"id"`
	Auto bool   `json:"auto,omitempty"` // revide automático, sem ordem direta
}

// Progresso é a tarefa demorada em andamento (coletar ou fabricar na bancada).
type Progresso struct {
	Tipo string `json:"tipo"`
	Item string `json:"item"`
	Fim  int64  `json:"fim"`
	Dur  int    `json:"dur"`
	Slot Slot   `json:"-"` // slot de ferramenta em uso na coleta (cancela se trocar equipamento)
}

// VenenoAtivo é o veneno que uma criatura passou no jogador.
type VenenoAtivo struct {
	Dano   int    `json:"dano"`
	Restam int    `json:"restam"`
	Em     int64  `json:"em"`
	De     string `json:"de"`
}

// AvisoCriatura é o grito de pancada que antecede o golpe em área de um chefe.
type AvisoCriatura struct {
	X     int   `json:"x"`
	Y     int   `json:"y"`
	Raio  int   `json:"raio"`
	Desde int64 `json:"desde"`
	Fim   int64 `json:"fim"`
}

// SalaMundo é o vale. Cada sala de masmorra recebe um número a partir de 1; trocar de sala pede um keyframe VEP-v2.
const SalaMundo uint32 = 0

// Máscaras de sujeira de entidades públicas (alinhadas bit a bit com VEP-v2 SecDeltas).
const (
	MudPos       uint8 = 1 << 0 // x, y, dur
	MudVida      uint8 = 1 << 1 // vida
	MudMaxVidaLv uint8 = 1 << 2 // vidaMax, nivelCombate
	MudAcao      uint8 = 1 << 3 // acao (z), controle (c)
	MudCargas    uint8 = 1 << 4 // cargas de recurso
	MudLook      uint8 = 1 << 5 // LookVer alterado (aparencia/equip/nome/patente/controle/vidaMax)
)

// Máscaras de sujeira do estado pessoal "eu" (bits 0..8 batem 1:1 com VEP-v2 SecEuHot dirtyMask:u16).
const (
	EuVitals    uint32 = 1 << 0
	EuOuro      uint32 = 1 << 1
	EuXP        uint32 = 1 << 2
	EuInv       uint32 = 1 << 3
	EuDesgaste  uint32 = 1 << 4
	EuChao      uint32 = 1 << 5
	EuAlvo      uint32 = 1 << 6
	EuProgresso uint32 = 1 << 7
	EuFlags     uint32 = 1 << 8

	// Campos "frios" enviados via OpJSONCold (bits 16..27, preservando bits 9..15 para extensões hot).
	EuContratos     uint32 = 1 << 16
	EuQuadros       uint32 = 1 << 17
	EuCofre         uint32 = 1 << 18
	EuGrimorio      uint32 = 1 << 19
	EuInstintos     uint32 = 1 << 20
	EuPlano         uint32 = 1 << 21
	EuDicas         uint32 = 1 << 22
	EuPrimeiros     uint32 = 1 << 23
	EuAparencia     uint32 = 1 << 24
	EuEquipado      uint32 = 1 << 25
	EuFolego        uint32 = 1 << 26
	EuAgenteLimites uint32 = 1 << 27

	EuHotMask  uint32 = EuVitals | EuOuro | EuXP | EuInv | EuDesgaste | EuChao | EuAlvo | EuProgresso | EuFlags
	EuColdMask uint32 = EuContratos | EuQuadros | EuCofre | EuGrimorio | EuInstintos | EuPlano | EuDicas | EuPrimeiros | EuAparencia | EuEquipado | EuFolego | EuAgenteLimites
	EuTudoMask uint32 = EuHotMask | EuColdMask

	// euJornadaMask é o que pode mudar o próximo objetivo (veja jornada.go).
	euJornadaMask uint32 = EuVitals | EuOuro | EuXP | EuInv | EuContratos | EuQuadros | EuCofre | EuPrimeiros | EuEquipado

	euPersistMask uint32 = EuVitals | EuOuro | EuXP | EuInv | EuDesgaste | EuChao | EuContratos | EuQuadros | EuCofre | EuGrimorio | EuInstintos | EuPlano | EuPrimeiros | EuAparencia | EuEquipado | EuFolego | EuAgenteLimites
)

// Bits de flags pessoais em SecEuHot (bit8).
const (
	FlagCaido      uint8 = 1 << 0
	FlagVeneno     uint8 = 1 << 1
	FlagFuga       uint8 = 1 << 2
	FlagAssumido   uint8 = 1 << 3
	FlagAgente     uint8 = 1 << 4
	FlagAgenteVivo uint8 = 1 << 5
	FlagGuarda     uint8 = 1 << 6 // só o Mundo sabe: veja flagsDe
)

// MarcarDBSujo sinaliza que p.D teve alteração persistente e deve ser gravado no próximo SalvarTudo.
func MarcarDBSujo(p *Jogador) {
	if p != nil {
		p.DBSujo = true
	}
}

// MarcarEuSujo marca bits do estado pessoal "eu", mantendo p.Sujo para compatibilidade vale-v1
// e marcando DBSujo quando envolver campos persistidos em p.D.
func MarcarEuSujo(p *Jogador, bits uint32) {
	if p == nil {
		return
	}
	p.EuSujo |= bits
	p.Sujo = true
	if bits&euJornadaMask != 0 {
		p.jornadaVer++
	}
	if bits&euPersistMask != 0 {
		p.DBSujo = true
	}
}

// Jogador é a entidade em memória de um personagem conectado (ou com rotina rodando).
type Jogador struct {
	Corpo
	D *DadosPersonagem `json:"d"`
	// Controle
	Pastagem    bool // reservado
	Rota        []int
	RotaPara    string
	RotaEm      int64
	Direcao     *Direcao
	Foco        *Foco
	OrdemEm     int64
	Progresso   *Progresso
	Agressor    *CriaturaViva
	Descansando bool
	Guardando   bool
	EsperaAte   int64
	Evitar      map[string]int64
	Veneno      *VenenoAtivo
	Conexoes    int
	AgenteEm    int64
	Assumido    bool
	SoltaEm     int64 // quando o controle volta ao Eco se o humano não reconectar; 0 = não está contando
	Relogio     int64 // última vez que o tempo do plano foi contado
	Eventos     []Evento
	Ouvintes    []*Ouvinte
	Balanco     *Balanco
	Sujo        bool
	DBSujo      bool
	LookVer     uint16
	Mudou       uint8
	EuSujo      uint32
	FalouEm     int64
	EscutaEm    Ponto // onde estava no último segundo, para saber se ficou parado
	AvisoChaoEm int64
	Recentes    []Plano
	leitura     bool // cópia de JogadorLeitura: não está no vale e nada dela fica guardado
	// Temporizadores
	Dur           int
	LivreEm       int64
	GolpeEm       int64
	ComerEm       int64
	CombateEm     int64
	FolegoLutaAte int64 // janela do ciclo do último golpe em criatura sujeita a fôlego (fecha kiting)
	RenasceEm     int64
	RegenEm       int64
	Alvo          int64 // reservado

	// Rastreamento leve para detectar transições automáticas (ex: expiração de AgenteEm)
	grupoID        int64
	ultimoControle string
	ultimoAlvo     string
	ultimaAcao     string
	ultimasFlags   uint8
	sessaoVer      uint64 // veja VersaoSessao
	jornadaVer     uint64 // sobe quando muda algo que o próximo objetivo leva em conta
	salvarTentarEm int64  // backoff de gravação síncrona na saída por podeSair
}

// GrupoID devolve o ID do grupo atual do jogador (0 = solo), sem consultar mapa.
func (p *Jogador) GrupoID() int64 {
	if p == nil {
		return 0
	}
	return p.grupoID
}

// FlagsBitmask empacota os 6 booleans pessoais no mesmo layout de SecEuHot (bit8).
func (p *Jogador) FlagsBitmask(agora int64) uint8 {
	var f uint8
	if p.RenasceEm > 0 {
		f |= FlagCaido
	}
	if p.Veneno != nil {
		f |= FlagVeneno
	}
	if p.D != nil && p.D.Fuga {
		f |= FlagFuga
	}
	if p.Assumido {
		f |= FlagAssumido
	}
	if p.D != nil && p.D.AgentePermitido {
		f |= FlagAgente
	}
	if p.AgenteEm > 0 && agora-p.AgenteEm < 60_000 {
		f |= FlagAgenteVivo
	}
	return f
}

// CriaturaViva é a criatura em memória. (conteudo.go já usa o nome Criatura para a
// definição da espécie em CRIATURAS; o TS chama as duas de Criatura.)
type CriaturaViva struct {
	Corpo
	Tipo       string            `json:"tipo"`
	Vida       float64           `json:"vida"`
	OrigemX    int               `json:"origemX"`
	OrigemY    int               `json:"origemY"`
	Alvo       *Jogador          `json:"alvo"`
	Dur        int               `json:"dur"`
	LivreEm    int64             `json:"livreEm"`
	GolpeEm    int64             `json:"golpeEm"`
	RenasceEm  int64             `json:"renasceEm"`
	Danos      map[int64]float64 `json:"danos"`
	Voltando   bool              `json:"voltando"`
	Aviso      *AvisoCriatura    `json:"aviso"`
	PancadaEm  int64             `json:"pancadaEm"`
	LutaDesde  int64             `json:"lutaDesde"`
	TrocaEm    int64             `json:"trocaEm"`
	Invocou    int               `json:"invocou"`
	Furioso    bool              `json:"furioso"`
	VidaMax    float64           `json:"vidaMax"`
	RecuperaEm int64             `json:"recuperaEm,omitempty"`
	Evento     string            `json:"evento,omitempty"`
	Meta       *Ponto            `json:"meta,omitempty"`
	Rota       []int             `json:"rota,omitempty"`
	Mudou      uint8             `json:"-"`
}

// NoRecurso é um nó de recurso em memória (madeira, minério, erva...).
type NoRecurso struct {
	Corpo
	Tipo      string `json:"tipo"`
	Cargas    int    `json:"cargas"`
	RenasceEm int64  `json:"renasceEm"`
	Mudou     uint8  `json:"-"`
}

// Fala é uma mensagem do chat local ou do grupo.
type Fala struct {
	T      int64  `json:"t"`
	De     string `json:"de"`
	ID     int64  `json:"id"`
	Agente bool   `json:"agente"`
	Texto  string `json:"texto"`
	Grupo  *int64 `json:"grupo,omitempty"`
}

// Ouvinte é um ouvinte de eventos do diário. Ponteiro para que o transporte
// possa remover exatamente o ouvinte que registrou (funções não são comparáveis em Go).
type Ouvinte struct {
	F func(Evento)
}

// Evento é uma linha do diário do personagem (com número de sequência).
type Evento struct {
	Seq   int64  `json:"seq"`
	T     int64  `json:"t"`
	Tipo  string `json:"tipo"`
	Texto string `json:"texto"`
}

// Efeito é um efeito visual/sonoro enviado aos clientes.
type Efeito struct {
	X int            `json:"x"`
	Y int            `json:"y"`
	F map[string]any `json:"f"`

	SalaID uint32 `json:"-"`
}

// Perfil é o resumo público de um personagem (para o ranking e a ficha).
type PerfilHistoria struct {
	Desde     int64          `json:"desde"`
	Abates    map[string]int `json:"abates"`
	Mortes    int            `json:"mortes"`
	Contratos int            `json:"contratos"`
	Missoes   int            `json:"missoes"`
	Coletados int            `json:"coletados"`
}

type Perfil struct {
	ID         string           `json:"id"`
	Nome       string           `json:"nome"`
	Frase      string           `json:"frase"`
	Aparencia  Aparencia        `json:"aparencia"`
	Equipado   map[Slot]string  `json:"equipado"`
	Criado     int64            `json:"criado"`
	Niveis     map[Pericia]int  `json:"niveis"`
	Patente    *int             `json:"patente"`
	Titulo     string           `json:"titulo,omitempty"`
	Controle   *string          `json:"controle"`
	VidaMaxima int              `json:"vidaMaxima"`
	Ataque     int              `json:"ataque"`
	Defesa     int              `json:"defesa"`
	Historia   PerfilHistoria   `json:"historia"`
	Conquistas *FichaConquistas `json:"conquistas,omitempty"`
}

// Lancamento é um lançamento do mercado feito em nome de uma conta.
type Lancamento struct {
	Ouro      int64
	Item      string
	N         int
	NaMochila int
	Devolucao bool
	Aviso     string
	// Retem é o ouro que vai para uma encomenda (negativo quando volta ou é pago): não é gasto nem ganho.
	Retem int64
	// Vendeu diz o que saiu de um anúncio neste lançamento: os itens já tinham deixado o cofre.
	Vendeu   string
	Vendidos int
}

// Demanda é o quanto o povoado ainda quer de um item (histórico de preços).
type Demanda struct {
	Fator float64 `json:"fator"`
	Em    int64   `json:"em"`
}

// Personalizacao é o que o jogador pode mudar da própria aparência e frase.
type Personalizacao struct {
	Aparencia *Aparencia
	Frase     *string
}
