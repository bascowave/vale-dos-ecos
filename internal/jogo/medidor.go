// Explica os ticks lentos: separa o que é do jogo (gravação, envio, simulação, limpeza de memória) do que é da máquina.
package jogo

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Maquina são contadores do Linux, acumulados desde sempre. Fora dele (ou sem acesso), ficam de fora.
type Maquina struct {
	Total   float64
	Roubado float64
	Barrado float64 // ms
}

func lerArquivo(arq string) string {
	b, err := os.ReadFile(arq)
	if err != nil {
		return ""
	}
	return string(b)
}

// Interpretar lê /proc/stat e o cpu.stat do contêiner (`cgroup`).
func Interpretar(stat, cgroup string) *Maquina {
	linhas := strings.Split(stat, "\n")
	var campos []string
	for _, l := range linhas {
		if strings.HasPrefix(l, "cpu ") || strings.HasPrefix(l, "cpu\t") {
			campos = strings.Fields(strings.TrimPrefix(strings.TrimPrefix(l, "cpu"), " "))
			break
		}
	}
	if len(campos) < 8 {
		return nil
	}
	n := make([]float64, 0, 8)
	for _, c := range campos {
		v, err := strconv.ParseFloat(c, 64)
		if err != nil {
			return nil
		}
		n = append(n, v)
	}
	var total float64
	for _, v := range n[:8] {
		total += v
	}
	barrado := 0.0
	for _, l := range strings.Split(cgroup, "\n") {
		if strings.HasPrefix(l, "throttled_usec ") {
			if v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimPrefix(l, "throttled_usec")), 64); err == nil {
				barrado = v / 1000
			}
			break
		}
	}
	return &Maquina{Total: total, Roubado: n[7], Barrado: barrado}
}

func maquinaAtual() *Maquina {
	return Interpretar(lerArquivo("/proc/stat"), lerArquivo("/sys/fs/cgroup/cpu.stat"))
}

// Causa de uma pausa: o contêiner bateu no limite de CPU, outro processo estava na vez, ou o relógio andou sem ninguém na frente.
type Causa string

const (
	CausaCongelada Causa = "congelada"
	CausaFila      Causa = "fila"
	CausaLimite    Causa = "limite"
)

// CausaDaPausa diz de onde veio uma pausa. Tudo em ms.
func CausaDaPausa(pausa, fila, barrado float64) Causa {
	if barrado >= pausa/2 {
		return CausaLimite
	}
	if fila >= pausa/2 {
		return CausaFila
	}
	return CausaCongelada
}

func filaDaCPU() (float64, bool) {
	s := lerArquivo("/proc/self/schedstat")
	campos := strings.Fields(s)
	if len(campos) < 2 {
		return 0, false
	}
	pronto, err1 := strconv.ParseFloat(campos[0], 64)
	espera, err2 := strconv.ParseFloat(campos[1], 64)
	if err1 != nil || err2 != nil || pronto == 0 {
		return 0, false
	}
	return espera / 1e6, true
}

func barradoAtual() float64 {
	cg := lerArquivo("/sys/fs/cgroup/cpu.stat")
	for _, l := range strings.Split(cg, "\n") {
		if strings.HasPrefix(l, "throttled_usec ") {
			if v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimPrefix(l, "throttled_usec")), 64); err == nil {
				return v / 1000
			}
			return 0
		}
	}
	return 0
}

const (
	SONDA_CADA = 500
	SONDA_DURA = 5
	PAUSA      = 10
	SONDA_ATE  = 15 * 60_000 // ms; ocupa cerca de 1% de um núcleo, só nos primeiros 15 min
)

// Sonda fica olhando o relógio, sem fazer mais nada: se ele salta, a culpa não é do jogo.
type Sonda struct {
	mu       sync.Mutex
	olhou    float64
	amostras int
	pausas   map[Causa][]float64
	avisar   func(string)
}

// NovaSonda cria a sonda; se o Linux não fornecer schedstat, ela fica inerte.
func NovaSonda(avisar func(string)) *Sonda {
	s := &Sonda{pausas: map[Causa][]float64{}, avisar: avisar}
	if _, ok := filaDaCPU(); !ok {
		return s
	}
	go func() {
		olhar := time.NewTicker(SONDA_CADA * time.Millisecond)
		contar := time.NewTicker(60 * time.Second)
		fim := time.Now().Add(SONDA_ATE * time.Millisecond)
		defer olhar.Stop()
		defer contar.Stop()
		for {
			select {
			case <-olhar.C:
				s.Olhar()
			case <-contar.C:
				avisar(s.Resumo())
				if !time.Now().Before(fim) {
					return
				}
			}
		}
	}()
	return s
}

// Olhar faz uma amostra curta do relógio.
func (s *Sonda) Olhar() {
	fila, _ := filaDaCPU()
	limite := barradoAtual()
	inicio := float64(time.Now().UnixNano()) / 1e6
	antes, agora := inicio, inicio
	s.mu.Lock()
	s.amostras++
	s.mu.Unlock()
	for agora-inicio < SONDA_DURA {
		agora = float64(time.Now().UnixNano()) / 1e6
		if agora-antes >= PAUSA {
			f, _ := filaDaCPU()
			c := CausaDaPausa(agora-antes, f-fila, barradoAtual()-limite)
			s.mu.Lock()
			s.pausas[c] = append(s.pausas[c], agora-antes)
			s.olhou += agora - inicio
			s.mu.Unlock()
			return
		}
		antes = agora
	}
	s.mu.Lock()
	s.olhou += agora - inicio
	s.mu.Unlock()
}

// Resumo do acumulado desde o início.
func (s *Sonda) Resumo() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	parte := func(nome string, l []float64) string {
		if len(l) == 0 {
			return fmt.Sprintf("%s %d", nome, len(l))
		}
		soma, maior := 0.0, 0.0
		for _, v := range l {
			soma += v
			if v > maior {
				maior = v
			}
		}
		return fmt.Sprintf("%s %d (média %.0f ms, maior %.0f)", nome, len(l), soma/float64(len(l)), maior)
	}
	return fmt.Sprintf("Sonda de pausas: %d amostras, %.1f s observados; %s, %s, %s",
		s.amostras, s.olhou/1000, parte("máquina congelada", s.pausas[CausaCongelada]),
		parte("fila da CPU", s.pausas[CausaFila]), parte("limite do contêiner", s.pausas[CausaLimite]))
}

// AmostraTick é o que o Medidor recebe por tick. Os instantes vêm de um relógio monotônico em ms.
type AmostraTick struct {
	Inicio   float64
	Simulado float64
	Fim      float64
	Gravacao float64
	CPU      float64
}

// Medidor avisa só ticks lentos, um a cada 10 s, com as partes somando o total.
type Medidor struct {
	antes   *Maquina
	limpeza []struct{ de, ate float64 }
	lentos  int
	avisoEm float64
	limite  float64
	avisar  func(string)
	fila    chan string
	mu      sync.Mutex
}

// NewMedidor cria o medidor; limite em ms.
func NewMedidor(limite float64, avisar func(string)) *Medidor {
	if avisar == nil {
		avisar = func(t string) { fmt.Fprintln(os.Stderr, t) }
	}
	m := &Medidor{limite: limite, avisar: avisar, avisoEm: -1e300, antes: maquinaAtual(), fila: make(chan string, 16)}
	go func() {
		for texto := range m.fila {
			time.Sleep(100 * time.Millisecond)
			m.avisar(texto)
		}
	}()
	if os.Getenv("SONDA") == "1" {
		NovaSonda(avisar)
	}
	return m
}

// Tick registra um tick; `Inicio`, `Simulado` e `Fim` em ms monotônicos.
func (m *Medidor) Tick(t AmostraTick) {
	ms := t.Fim - t.Inicio
	if ms <= m.limite {
		return
	}
	m.mu.Lock()
	m.lentos++
	if t.Fim-m.avisoEm < 10_000 {
		m.mu.Unlock()
		return
	}
	m.avisoEm = t.Fim
	lentos := m.lentos
	m.lentos = 0
	m.mu.Unlock()
	{
		f := func(n float64) string {
			if n < 0 {
				n = 0
			}
			return fmt.Sprintf("%.0f", n)
		}
		envio := t.Fim - t.Simulado
		memoria := 0.0
		m.mu.Lock()
		for _, g := range m.limpeza {
			ini := g.de
			if t.Inicio > ini {
				ini = t.Inicio
			}
			fim := g.ate
			if t.Fim < fim {
				fim = t.Fim
			}
			if fim-ini > 0 {
				memoria += fim - ini
			}
		}
		m.mu.Unlock()
		atual := maquinaAtual()
		a := m.antes
		m.antes = atual
		fora := ""
		if atual != nil && a != nil {
			carga := 0.0
			if b, err := os.ReadFile("/proc/loadavg"); err == nil {
				if c, err := strconv.ParseFloat(strings.Fields(string(b))[0], 64); err == nil {
					carga = c
				}
			}
			fora = fmt.Sprintf("; máquina desde o último aviso: %.1f%% roubado, %s ms barrado pelo limite, carga %.1f em %d núcleo(s)",
				100*(atual.Roubado-a.Roubado)/max64(1, atual.Total-a.Total), f(atual.Barrado-a.Barrado), carga, runtime.NumCPU())
		}
		m.fila <- fmt.Sprintf("Tick lento: %s ms (gravação %s, envio %s, simulação %s; CPU %s, memória %s); %d desde o último aviso%s",
			f(ms), f(t.Gravacao), f(envio), f(ms-envio-t.Gravacao), f(t.CPU), f(memoria), lentos, fora)
	}
}

func max64(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
