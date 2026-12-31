package jogo

import "math"

// GRUPO_CHEFE é o que cada chefe do mundo pede: quantas pessoas e em que nível de combate.
var GRUPO_CHEFE = map[string]struct{ Pessoas, Nivel int }{
	"guardiao": {3, 24},
	"soberano": {4, 36},
	"eco_sino": {4, 46},
}

// VistaChefe é o que a tela mostra de um chefe do mundo, de qualquer distância.
type VistaChefe struct {
	Tipo    string `json:"tipo"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Pessoas int    `json:"pessoas"`
	Nivel   int    `json:"nivel"`
	Vida    int    `json:"vida"`            // por cento, de 5 em 5: basta para a lista e evita mensagem a cada golpe
	Luta    bool   `json:"luta"`            // alguém está lutando com ele
	Volta   int64  `json:"volta,omitempty"` // quando renasce; zero se está de pé
}

// VistaChefes lista os chefes do mundo na ordem do mapa.
func (m *Mundo) VistaChefes() []VistaChefe {
	out := make([]VistaChefe, 0, len(m.chefes))
	for _, c := range m.chefes {
		g := GRUPO_CHEFE[c.Tipo]
		v := VistaChefe{Tipo: c.Tipo, X: c.OrigemX, Y: c.OrigemY, Pessoas: g.Pessoas, Nivel: g.Nivel}
		if c.RenasceEm != 0 {
			v.Volta = c.RenasceEm
		} else {
			v.Vida = int(math.Ceil(c.Vida/c.VidaMax*20)) * 5
			v.Luta = c.Alvo != nil
		}
		out = append(out, v)
	}
	return out
}
