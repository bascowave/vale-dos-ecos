package jogo

import "testing"

func TestVistaChefes(t *testing.T) {
	banco, err := Abrir(t.TempDir() + "/c.db")
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()
	m := NewMundo(banco, &OpcoesMundo{Agora: 1_000_000})
	vista := func(tipo string) VistaChefe {
		for _, v := range m.VistaChefes() {
			if v.Tipo == tipo {
				return v
			}
		}
		t.Fatalf("chefe %s fora da lista", tipo)
		return VistaChefe{}
	}
	if n := len(m.VistaChefes()); n != len(GRUPO_CHEFE) {
		t.Fatalf("%d chefes no mapa, %d com grupo definido", n, len(GRUPO_CHEFE))
	}
	if v := vista("guardiao"); v.Vida != 100 || v.Volta != 0 || v.Luta || v.Pessoas != 3 {
		t.Fatalf("de pé: %+v", v)
	}
	for _, c := range m.chefes {
		if c.Tipo == "guardiao" {
			c.Vida = 1
		}
	}
	if v := vista("guardiao"); v.Vida != 5 {
		t.Fatalf("quase morto não pode aparecer com 0%%: %+v", v)
	}
	for _, c := range m.chefes {
		if c.Tipo == "guardiao" {
			c.Vida, c.RenasceEm = 0, m.Agora+600_000
		}
	}
	if v := vista("guardiao"); v.Volta != m.Agora+600_000 || v.Vida != 0 {
		t.Fatalf("caído: %+v", v)
	}
	if v := vista("soberano"); v.Volta != 0 || v.Vida != 100 {
		t.Fatalf("o outro chefe não muda: %+v", v)
	}
}
