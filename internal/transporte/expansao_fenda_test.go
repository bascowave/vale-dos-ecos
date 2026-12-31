package transporte

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
)

func TestTransporteFendaDoSinoTerrenoEArte(t *testing.T) {
	st := novoServidorTeste(t)

	// 1. /mapa.<ver>.bin empacota e preserva o terreno T.Fenda (14) no formato 4-bit.
	resp, body := st.req(http.MethodGet, "/mapa."+st.srv.versao+".bin", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/mapa status=%d", resp.StatusCode)
	}
	chao := st.srv.mundo.Mapa.Chao
	if len(body) != (len(chao)+1)/2 {
		t.Fatalf("/mapa tamanho=%d, want %d", len(body), (len(chao)+1)/2)
	}
	fendas := 0
	for i, want := range chao {
		b := body[i>>1]
		var got uint8
		if i&1 == 0 {
			got = b & 0x0f
		} else {
			got = (b >> 4) & 0x0f
		}
		if got != want {
			t.Fatalf("tile %d divergiu: got=%d want=%d", i, got, want)
		}
		if want == jogo.T.Fenda {
			fendas++
		}
	}
	if fendas < 500 {
		t.Fatalf("poucas casas T.Fenda no mapa binário: %d", fendas)
	}

	// 2. /dados.<ver>.json traz Fenda do Sino, Fundição Velha, itens/recursos/criaturas Tier 5 e Eco do Sino.
	resp, body = st.req(http.MethodGet, "/dados."+st.srv.versao+".json", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/dados status=%d", resp.StatusCode)
	}
	var dados struct {
		Itens     map[string]any `json:"itens"`
		Recursos  map[string]any `json:"recursos"`
		Criaturas map[string]any `json:"criaturas"`
		Receitas  map[string]any `json:"receitas"`
		Vilarejos map[string]any `json:"vilarejos"`
	}
	if err := json.Unmarshal(body, &dados); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"espada_eco", "cota_eco", "machado_eco", "picareta_eco", "vara_eco", "foice_eco", "peixe_eco_assado", "elixir_eco", "badalo_sino"} {
		if _, ok := dados.Itens[k]; !ok {
			t.Errorf("item %s ausente em /dados", k)
		}
	}
	for _, k := range []string{"arvore_sino", "ecolita", "cardume_eco", "flor_eco"} {
		if _, ok := dados.Recursos[k]; !ok {
			t.Errorf("recurso %s ausente em /dados", k)
		}
	}
	for _, k := range []string{"cao_cinza", "colosso_sino", "eco_sino"} {
		if _, ok := dados.Criaturas[k]; !ok {
			t.Errorf("criatura %s ausente em /dados", k)
		}
	}
	if _, ok := dados.Vilarejos["fundicao_velha"]; !ok {
		t.Error("vilarejo fundicao_velha ausente em /dados")
	}

	// 3. Folhas animadas das 3 novas criaturas são servidas como PNG válidos em PUBLICOS.
	pngSig := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	for _, rota := range []string{"/arte/cao_cinza.png", "/arte/colosso_sino.png", "/arte/eco_sino.png"} {
		r, b := st.req(http.MethodGet, rota, nil, nil)
		if r.StatusCode != http.StatusOK {
			t.Errorf("%s status=%d", rota, r.StatusCode)
			continue
		}
		if !bytes.HasPrefix(b, pngSig) {
			t.Errorf("%s não retornou PNG válido", rota)
		}
	}

	// 4. Catálogo VEP-v2 indexa as novas entidades e gera MundoHash consistente.
	cat := st.srv.rede.catalogo
	if cat == nil || cat.MundoHash == "" {
		t.Fatal("catálogo VEP-v2 ausente")
	}
	for _, k := range []string{"cao_cinza", "colosso_sino", "eco_sino"} {
		if cat.CriaturaIdx(k) == protocolo.SemIndice {
			t.Errorf("criatura %s ausente no catálogo VEP-v2", k)
		}
	}
	for _, k := range []string{"arvore_sino", "ecolita", "cardume_eco", "flor_eco"} {
		if cat.RecursoIdx(k) == protocolo.SemIndice {
			t.Errorf("recurso %s ausente no catálogo VEP-v2", k)
		}
	}
	for _, k := range []string{"espada_eco", "cota_eco", "elixir_eco", "badalo_sino"} {
		if cat.ItemIdx(k) == protocolo.SemIndice {
			t.Errorf("item %s ausente no catálogo VEP-v2", k)
		}
	}
}
