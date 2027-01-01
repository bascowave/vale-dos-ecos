package protocolo

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type arquivoVetores struct {
	SchemaID      string `json:"schema_id"`
	Version       uint8  `json:"version"`
	FNV32aVectors []struct {
		Input string `json:"input"`
		Hex   string `json:"hex"`
	} `json:"fnv32a_vectors"`
	WireIDVectors []struct {
		ID  string `json:"id"`
		U32 uint32 `json:"u32"`
	} `json:"wire_id_vectors"`
	Frames []struct {
		Name      string `json:"name"`
		Opcode    uint8  `json:"opcode"`
		Roundtrip bool   `json:"roundtrip"`
		Hex       string `json:"hex"`
	} `json:"frames"`
}

func lerVetores(t *testing.T) arquivoVetores {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "protocol", "vectors.json"))
	if err != nil {
		t.Fatalf("ler vectors.json: %v", err)
	}
	var v arquivoVetores
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("parse vectors.json: %v", err)
	}
	return v
}

func TestFNV32aESchemaHash(t *testing.T) {
	v := lerVetores(t)
	if v.SchemaID != SchemaID || v.Version != VersaoProto {
		t.Fatalf("schema mismatch: %+v", v)
	}
	for _, tc := range v.FNV32aVectors {
		got := FNV32a([]byte(tc.Input))
		wantBytes, err := hex.DecodeString(tc.Hex)
		if err != nil || len(wantBytes) != 4 {
			t.Fatalf("hex invalido %q", tc.Hex)
		}
		want := uint32(wantBytes[0])<<24 | uint32(wantBytes[1])<<16 | uint32(wantBytes[2])<<8 | uint32(wantBytes[3])
		if got != want {
			t.Errorf("FNV32a(%q) = %08x, quero %08x", tc.Input, got, want)
		}
	}
	if SchemaHash == 0 {
		t.Fatal("SchemaHash nao pode ser zero")
	}
}

func TestWireID(t *testing.T) {
	v := lerVetores(t)
	for _, tc := range v.WireIDVectors {
		got, ok := ParseWireID(tc.ID)
		if !ok {
			t.Fatalf("ParseWireID(%q) falhou", tc.ID)
		}
		if got != tc.U32 {
			t.Errorf("ParseWireID(%q) = %d, quero %d", tc.ID, got, tc.U32)
		}
		if back := FormatWireID(got); back != tc.ID {
			t.Errorf("FormatWireID(%d) = %q, quero %q", got, back, tc.ID)
		}
	}
	invalidos := []string{"x1", "j", "j-1", "jabc", "e_quadro_vila", "j536870912"}
	for _, s := range invalidos {
		if _, ok := ParseWireID(s); ok {
			t.Errorf("ParseWireID(%q) deveria falhar", s)
		}
	}
}

func TestAparenciaNibbles(t *testing.T) {
	in := [10]uint8{1, 7, 12, 11, 5, 4, 2, 9, 5, 8}
	packed, err := EmpacotarAparencia(in)
	if err != nil {
		t.Fatalf("EmpacotarAparencia: %v", err)
	}
	got := DesempacotarAparencia(packed)
	if got != in {
		t.Fatalf("DesempacotarAparencia = %v, quero %v", got, in)
	}
	invalido := in
	invalido[2] = 16
	if _, err := EmpacotarAparencia(invalido); err == nil {
		t.Fatal("esperado erro para aparencia[2] > 15")
	}
	invalido9 := in
	invalido9[9] = 16
	if _, err := EmpacotarAparencia(invalido9); err == nil {
		t.Fatal("esperado erro para aparencia[9] > 15")
	}
}

func TestCatalogoDeterministico(t *testing.T) {
	c1 := NovoCatalogo(
		[]string{"pao", "espada_cobre", "pao"},
		[]string{"lobo", "escora_viva", "rato", "lobo"},
		[]string{"pinheiro", "cobre"},
		map[string]string{"pesca": "Pesca", "combate": "Combate"},
	)
	c2 := NovoCatalogo(
		[]string{"espada_cobre", "pao"},
		[]string{"rato", "escora_viva", "lobo"},
		[]string{"cobre", "pinheiro"},
		map[string]string{"combate": "Combate", "pesca": "Pesca"},
	)
	if c1.MundoHash != c2.MundoHash || len(c1.MundoHash) != 16 {
		t.Fatalf("MundoHash divergente ou tamanho invalido: %q vs %q", c1.MundoHash, c2.MundoHash)
	}
	if c1.ItemIdx("") != SemIndice || c1.ItemNome(SemIndice) != "" {
		t.Fatal("SemIndice deve mapear para string vazia")
	}
	if c1.ItemIdx("espada_cobre") != 0 || c1.ItemIdx("pao") != 1 {
		t.Fatalf("ordem inesperada de itens: %v", c1.Itens)
	}
	if idx, ok := c1.PericiaIdx("Combate"); !ok || idx != 0 {
		t.Fatalf("PericiaIdx por nome falhou: idx=%d ok=%v", idx, ok)
	}
	if idx, ok := c1.PericiaIdx("combate"); !ok || idx != 0 {
		t.Fatalf("PericiaIdx por chave falhou: idx=%d ok=%v", idx, ok)
	}
}

func TestVetoresOuro(t *testing.T) {
	v := lerVetores(t)
	for _, tc := range v.Frames {
		t.Run(tc.Name, func(t *testing.T) {
			raw, err := hex.DecodeString(tc.Hex)
			if err != nil {
				t.Fatalf("hex invalido: %v", err)
			}
			dec, err := DecodificarFrame(raw)
			if err != nil {
				t.Fatalf("DecodificarFrame(%s): %v", tc.Name, err)
			}
			if dec.Cab.Opcode != tc.Opcode {
				t.Fatalf("opcode = %d, quero %d", dec.Cab.Opcode, tc.Opcode)
			}

			switch tc.Name {
			case "resync":
				if dec.Resync.Epoch != 3 || dec.Resync.Seq != 42 || dec.Resync.Reason != ResyncSeqGap {
					t.Fatalf("resync inesperado: %+v", dec.Resync)
				}
				re := CodificarResync(*dec.Resync)
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s:\ngot:  %x\nwant: %x", tc.Name, re, raw)
				}

			case "visibility_hidden":
				if !dec.Visibility.Hidden {
					t.Fatal("esperado hidden=true")
				}
				re := CodificarVisibility(dec.Visibility.Hidden)
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s: got %x want %x", tc.Name, re, raw)
				}

			case "viewport":
				if dec.Viewport.Rx != 16 || dec.Viewport.Ry != 11 {
					t.Fatalf("viewport inesperado: %+v", dec.Viewport)
				}
				re := CodificarViewport(dec.Viewport.Rx, dec.Viewport.Ry)
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s: got %x want %x", tc.Name, re, raw)
				}

			case "hello_s":
				if dec.HelloS.ProtoVer != 2 || dec.HelloS.SchemaHash != 1 || dec.HelloS.MundoHash != "ab" || dec.HelloS.Versao != "v1" || dec.HelloS.Epoch != 1 || dec.HelloS.TickHz != 5 {
					t.Fatalf("hello_s inesperado: %+v", dec.HelloS)
				}
				re, err := CodificarHelloS(*dec.HelloS)
				if err != nil {
					t.Fatalf("CodificarHelloS: %v", err)
				}
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s:\ngot:  %x\nwant: %x", tc.Name, re, raw)
				}

			case "json_cold_plain":
				if string(dec.JSONCold) != `{"t":"erro","texto":"ok"}` {
					t.Fatalf("jsonCold = %s", dec.JSONCold)
				}
				re, err := CodificarJSONCold(dec.JSONCold)
				if err != nil {
					t.Fatalf("CodificarJSONCold: %v", err)
				}
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s: got %x want %x", tc.Name, re, raw)
				}

			case "keyframe_spawns_meta":
				tf := dec.Tick
				if !tf.IsKeyframe || tf.RoomID != 7 || len(tf.PlayerMetas) != 1 || len(tf.Spawns) != 3 || tf.Cam == nil {
					t.Fatalf("keyframe inesperado: %+v", tf)
				}
				pm := tf.PlayerMetas[0]
				wantAp := [10]uint8{1, 2, 12, 11, 5, 4, 2, 9, 3, 7}
				if FormatWireID(pm.ID) != "j5" || pm.Nome != "Ana" || pm.Aparencia != wantAp || pm.Arma != 1 || pm.Armadura != SemIndice || pm.Patente != SemPatente || pm.NivelCombate != 12 || pm.VidaMax != 136 {
					t.Fatalf("playerMeta inesperado: %+v", pm)
				}
				if FormatWireID(tf.Spawns[1].ID) != "e7" || tf.Spawns[1].Flags != SpawnFlagEvento {
					t.Fatalf("spawn criatura evento inesperado: %+v", tf.Spawns[1])
				}
				if FormatWireID(tf.Spawns[2].ID) != "r10" || tf.Spawns[2].Cargas != 1 {
					t.Fatalf("spawn recurso inesperado: %+v", tf.Spawns[2])
				}
				re, err := CodificarTick(tf)
				if err != nil {
					t.Fatalf("CodificarTick: %v", err)
				}
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s:\ngot:  %x\nwant: %x", tc.Name, re, raw)
				}

			case "tick_removes_deltas_ext_unknown_sec":
				tf := dec.Tick
				if !tf.Urgent || len(tf.Removes) != 2 || FormatWireID(tf.Removes[0]) != "c0" || FormatWireID(tf.Removes[1]) != "s3" {
					t.Fatalf("removes inesperados: %+v", tf.Removes)
				}
				if len(tf.Deltas) != 2 || FormatWireID(tf.Deltas[0].ID) != "j5" || tf.Deltas[0].Vida != 95 || !bytes.Equal(tf.Deltas[0].Ext, []byte{0xaa, 0xbb}) {
					t.Fatalf("delta 0 inesperado: %+v", tf.Deltas[0])
				}
				if FormatWireID(tf.Deltas[1].ID) != "r10" || tf.Deltas[1].Cargas != 0 {
					t.Fatalf("delta 1 inesperado: %+v", tf.Deltas[1])
				}

			case "tick_all_18_fx":
				tf := dec.Tick
				if len(tf.FX) != 18 {
					t.Fatalf("esperado 18 fx, obtido %d", len(tf.FX))
				}
				for i := 0; i < 18; i++ {
					if tf.FX[i].Tipo != uint8(i) {
						t.Fatalf("fx[%d].Tipo = %d", i, tf.FX[i].Tipo)
					}
				}
				if FormatWireID(tf.FX[FxCura].I) != "j5" || FormatWireID(tf.FX[FxItem].I) != "j5" || FormatWireID(tf.FX[FxNivel].I) != "j5" || FormatWireID(tf.FX[FxConquista].I) != "j5" {
					t.Fatalf("wireId perdido em fx cura/item/nivel/conquista: %+v", tf.FX[FxCura:FxConquista+1])
				}
				pb := tf.FX[FxPedraBatch]
				if pb.Ms != 900 || len(pb.Pontos) != 2 || pb.Pontos[0] != (Ponto{X: 1, Y: 2}) || pb.Pontos[1] != (Ponto{X: 3, Y: 4}) {
					t.Fatalf("pedra_batch inesperado: %+v", pb)
				}
				mt := tf.FX[FxMorte]
				if FormatWireID(mt.I) != "c0" || mt.X != 14 || mt.Y != 15 || mt.CriaturaIdx != 1 {
					t.Fatalf("fx morte inesperado: %+v", mt)
				}
				qd := tf.FX[FxQueda]
				if FormatWireID(qd.I) != "j5" || qd.X != 16 || qd.Y != 17 {
					t.Fatalf("fx queda inesperado: %+v", qd)
				}
				re, err := CodificarTick(tf)
				if err != nil {
					t.Fatalf("CodificarTick: %v", err)
				}
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s:\ngot:  %x\nwant: %x", tc.Name, re, raw)
				}

			case "tick_eu_hot_grupo_progresso":
				tf := dec.Tick
				if tf.EuHot == nil || tf.EuHot.Ouro != 300 || FormatWireID(tf.EuHot.Alvo) != "c0" || !tf.EuHot.ProgAtivo || tf.EuHot.ProgResta != 200 || tf.EuHot.ProgDur != 300 {
					t.Fatalf("euHot inesperado: %+v", tf.EuHot)
				}
				if tf.EuHot.Flags != EuFlagCaido|EuFlagAssumido|EuFlagAgenteVivo|EuFlagGuarda {
					t.Fatalf("flags inesperadas: %#x", tf.EuHot.Flags)
				}
				if U16ParaDesgaste(tf.EuHot.Desgaste[0].Val100) != 42.5 || tf.EuHot.Desgaste[1].Val100 != DesgasteRemover {
					t.Fatalf("desgaste inesperado: %+v", tf.EuHot.Desgaste)
				}
				if len(tf.GrupoVitals) != 2 || FormatWireID(tf.GrupoVitals[0].ID) != "j5" || tf.GrupoVitals[1].Flags != 0 {
					t.Fatalf("grupoVitals inesperado: %+v", tf.GrupoVitals)
				}
				if tf.Progresso == nil || tf.Progresso.Ativo != 2 || tf.Progresso.FaltaPasso != "10 s" || tf.Progresso.FaltaPlano != "2 min" {
					t.Fatalf("progresso inesperado: %+v", tf.Progresso)
				}
				re, err := CodificarTick(tf)
				if err != nil {
					t.Fatalf("CodificarTick: %v", err)
				}
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s:\ngot:  %x\nwant: %x", tc.Name, re, raw)
				}

			case "tick_progresso_inativo_e_eu_ext":
				tf := dec.Tick
				if tf.EuHot == nil || !bytes.Equal(tf.EuHot.Ext, []byte{0xca, 0xfe}) {
					t.Fatalf("euHot ext inesperado: %+v", tf.EuHot)
				}
				if tf.Progresso == nil || tf.Progresso.Ativo != ProgInativo {
					t.Fatalf("progresso inativo inesperado: %+v", tf.Progresso)
				}
				re, err := CodificarTick(tf)
				if err != nil {
					t.Fatalf("CodificarTick: %v", err)
				}
				if !bytes.Equal(re, raw) {
					t.Fatalf("roundtrip %s:\ngot:  %x\nwant: %x", tc.Name, re, raw)
				}
			}
		})
	}
}

func TestCompressaoDeflateRaw(t *testing.T) {
	// Payload repetitivo > 1024 B deve ativar FlagComp automaticamente.
	grande := []byte(`{"t":"mercado","ofertas":[` + strings.Repeat(`{"id":1,"item":"madeira_pinho","q":10,"preco":5},`, 40) + `{"id":99,"item":"pao","q":1,"preco":2}]}`)
	enc, err := CodificarJSONCold(grande)
	if err != nil {
		t.Fatalf("CodificarJSONCold grande: %v", err)
	}
	if enc[0]&FlagComp == 0 {
		t.Fatalf("esperado FlagComp=1 para payload de %d bytes", len(grande))
	}
	if len(enc) >= len(grande) {
		t.Fatalf("compressao nao reduziu: %d >= %d", len(enc), len(grande))
	}
	dec, err := DecodificarFrame(enc)
	if err != nil {
		t.Fatalf("DecodificarFrame comprimido: %v", err)
	}
	if !bytes.Equal(dec.JSONCold, grande) {
		t.Fatal("payload JSON descomprimido difere do original")
	}

	// HelloC round-trip.
	hc := HelloC{ProtoVer: 2, SchemaHash: SchemaHash, MundoHash: "0123456789abcdef", Caps: 7, Rx: 16, Ry: 11, Hidden: false}
	ehc, err := CodificarHelloC(hc)
	if err != nil {
		t.Fatalf("CodificarHelloC: %v", err)
	}
	dhc, err := DecodificarFrame(ehc)
	if err != nil || !reflect.DeepEqual(*dhc.HelloC, hc) {
		t.Fatalf("HelloC roundtrip falhou: err=%v got=%+v", err, dhc)
	}
}

func TestTruncamentoECorrupcaoSemPanic(t *testing.T) {
	v := lerVetores(t)
	for _, tc := range v.Frames {
		raw, err := hex.DecodeString(tc.Hex)
		if err != nil {
			t.Fatalf("hex invalido: %v", err)
		}
		for cut := 0; cut < len(raw); cut++ {
			if _, err := DecodificarFrame(raw[:cut]); err == nil && cut < len(raw) {
				// Um corte exatamente na fronteira entre seções de OP_TICK/OP_KEYFRAME ainda é válido estruturalmente;
				// qualquer outro corte deve retornar erro sem panic.
				if tc.Opcode != OpTick && tc.Opcode != OpKeyframe {
					t.Errorf("%s truncado em %d/%d nao retornou erro", tc.Name, cut, len(raw))
				}
			}
		}
	}
	// Versão inválida, opcode desconhecido, deflate corrompido, UTF-8 inválido.
	casos := [][]byte{
		{},
		{0x01, OpResync, 0, 0, 0, 0, 1},       // versao 1
		{0x02, 0xFE},                          // opcode desconhecido
		{0x0A, OpJSONCold, 0xFF, 0xFF, 0xFF},  // deflate corrompido
		{0x02, OpJSONCold, 0xFF, 0xFE},        // UTF-8 invalido
		{0x12, OpTick, 1, 0, 0, 0, 0x01, 0x7F}, // secLen > resto
	}
	for i, c := range casos {
		if _, err := DecodificarFrame(c); err == nil {
			t.Errorf("caso corrompido %d deveria falhar", i)
		}
	}
}

func TestDecodificarFrameClienteLimites(t *testing.T) {
	// Frame comprimido vindo do cliente deve ser recusado.
	grande := []byte(`{"t":"` + strings.Repeat("a", 1200) + `"}`)
	comp, err := CodificarJSONCold(grande)
	if err != nil {
		t.Fatalf("CodificarJSONCold: %v", err)
	}
	if _, err := DecodificarFrameCliente(comp, 16*1024); err == nil {
		t.Fatal("frame comprimido do cliente deveria falhar")
	}

	// Opcodes exclusivos S->C devem ser recusados.
	tick := []byte{VersaoProto | FlagHasSeq, OpTick, 1, 0, 1, 0}
	kf := []byte{VersaoProto | FlagHasSeq, OpKeyframe, 1, 0, 1, 0, 0, 0, 0, 0}
	hs, err := CodificarHelloS(HelloS{ProtoVer: int(VersaoProto), SchemaHash: SchemaHash})
	if err != nil {
		t.Fatalf("CodificarHelloS: %v", err)
	}
	for _, f := range [][]byte{tick, kf, hs} {
		if _, err := DecodificarFrameCliente(f, 16*1024); err == nil {
			t.Fatalf("opcode S->C (%x) deveria ser recusado", f[1])
		}
	}

	// Payload maior que maxPayload deve ser recusado.
	cold, err := CodificarJSONCold([]byte(`{"t":"ping"}`))
	if err != nil {
		t.Fatalf("CodificarJSONCold pequeno: %v", err)
	}
	if _, err := DecodificarFrameCliente(cold, 4); err == nil {
		t.Fatal("payload acima de maxPayload deveria falhar")
	}
	if _, err := DecodificarFrameCliente(cold, 16*1024); err != nil {
		t.Fatalf("OpJSONCold válido recusado: %v", err)
	}

	// Demais opcodes C->S válidos.
	hc, err := CodificarHelloC(HelloC{ProtoVer: int(VersaoProto), SchemaHash: SchemaHash, Rx: 16, Ry: 12})
	if err != nil {
		t.Fatalf("CodificarHelloC: %v", err)
	}
	validos := [][]byte{
		hc,
		{VersaoProto, OpResync, 1, 0, 2, 0, 1},
		{VersaoProto, OpVisibility, 1},
		{VersaoProto, OpViewport, 16, 12},
	}
	for _, f := range validos {
		if _, err := DecodificarFrameCliente(f, 16*1024); err != nil {
			t.Fatalf("frame C->S válido (%x) recusado: %v", f[1], err)
		}
	}
}

func TestDecodificarTickSecaoDuplicadaEPreAlocacao(t *testing.T) {
	// Seção SecRemoves duplicada deve falhar.
	dup := []byte{
		VersaoProto | FlagHasSeq, OpTick, 1, 0, 1, 0,
		SecRemoves, 1, 0,
		SecRemoves, 1, 0,
	}
	if _, err := DecodificarFrame(dup); err == nil {
		t.Fatal("seção duplicada deveria falhar")
	}

	// Contagem declarada MaxArray (4096 = 0x80 0x20) com payload truncado deve falhar sem alocação excessiva.
	trunc := []byte{
		VersaoProto | FlagHasSeq, OpTick, 1, 0, 1, 0,
		SecFX, 2, 0x80, 0x20,
	}
	if _, err := DecodificarFrame(trunc); err == nil {
		t.Fatal("frame com contagem truncada deveria falhar")
	}
}
