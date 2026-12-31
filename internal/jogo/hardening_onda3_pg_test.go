package jogo

import (
	"testing"
)

// Valida no PostgreSQL 17 real os invariantes de persistência da Onda 3:
// - O3-8 (M13): filtro SQL de ofertas vencidas (vence > agora) e fail-closed em erro de banco.
// - O3-9 (K#6): persistência e recarga de AgenteMercadoBloqueado, AgenteTetoOuroHora e AgenteGastos.
func TestPostgresOnda3OfertasVencidasFailClosedELimitesAgente(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	agora := int64(1_800_000_000_000)
	m := NewMundo(b, &OpcoesMundo{Agora: agora, Sorte: CriarSorteio(13), Covil: true})

	idAna, ok, err := b.CriarConta("PgAnaO3", "frase boa pg onda tres")
	if err != nil || !ok {
		t.Fatalf("CriarConta PgAnaO3: %d %v %v", idAna, ok, err)
	}
	idBia, ok, err := b.CriarConta("PgBiaO3", "frase boa pg onda tres bia")
	if err != nil || !ok {
		t.Fatalf("CriarConta PgBiaO3: %d %v %v", idBia, ok, err)
	}

	ana := m.Entrar(idAna)
	bia := m.Entrar(idBia)
	liberarMercado(ana, bia)
	ana.D.Ouro, bia.D.Ouro = 4000, 4000
	ana.D.Mochila["pao"] = 10

	// 1. O3-8: oferta publicada aparece com agora atual, mas some após vence <= futuro em todas as 5 consultas.
	rAn := m.Mercado.Anunciar(ana, "pao", 4, 6)
	if !rAn.Ok {
		t.Fatalf("anunciar no PG17: %+v", rAn)
	}
	if ofs, err := b.Ofertas("pao", 10, agora); err != nil || len(ofs) != 1 {
		t.Fatalf("Ofertas atual no PG17: len=%d err=%v", len(ofs), err)
	}
	if contra, err := b.Contrapartes(LadoCompra, "pao", 7, idBia, agora); err != nil || len(contra) != 1 {
		t.Fatalf("Contrapartes atual no PG17: %+v err=%v", contra, err)
	}
	futuro := agora + PRAZO_ANUNCIO + 5_000
	if ofs, err := b.Ofertas("pao", 10, futuro); err != nil || len(ofs) != 0 {
		t.Fatalf("Ofertas vencidas vazaram no PG17: %+v err=%v", ofs, err)
	}
	if ofs, err := b.OfertasRapido("pao", 10, futuro); err != nil || len(ofs) != 0 {
		t.Fatalf("OfertasRapido vencidas vazaram no PG17: %+v err=%v", ofs, err)
	}
	if contra, err := b.Contrapartes(LadoCompra, "pao", 7, idBia, futuro); err != nil || len(contra) != 0 {
		t.Fatalf("Contrapartes vencidas vazaram no PG17: %+v err=%v", contra, err)
	}
	if mel, err := b.MelhoresPrecos(futuro); err != nil || len(mel) != 0 {
		t.Fatalf("MelhoresPrecos vencidas vazaram no PG17: %+v err=%v", mel, err)
	}
	if mel, err := b.MelhoresPrecosRapido(futuro); err != nil || len(mel) != 0 {
		t.Fatalf("MelhoresPrecosRapido vencidas vazaram no PG17: %+v err=%v", mel, err)
	}

	// 2. O3-9 (K#6): configurar teto/hora, gastar pelo agente no mercado e verificar persistência em PG17.
	teto := int64(40)
	mercadoOn := true
	if r := m.ConfigurarLimitesAgente(bia, &mercadoOn, &teto); !r.Ok {
		t.Fatalf("ConfigurarLimitesAgente: %+v", r)
	}
	idOf := *rAn.Valor.(Fechado).ID
	if r := m.Mercado.FecharComo(bia, idOf, 3, true); !r.Ok { // 3 × 6 = 18 <= 40
		t.Fatalf("FecharComo agente no PG17: %+v", r)
	}
	if r := m.Mercado.EncomendarComo(bia, "pao", 4, 6, true); r.Ok { // 18 + 24 = 42 > 40
		t.Fatalf("EncomendarComo acima do teto deveria falhar no PG17")
	}
	mercadoOff := false
	if r := m.ConfigurarLimitesAgente(bia, &mercadoOff, nil); !r.Ok {
		t.Fatalf("desligar mercado no PG17: %+v", r)
	}
	m.SalvarAgora()

	// Reabre novo Mundo no mesmo schema PG17 e confere restauração integral.
	m2 := NewMundo(b, &OpcoesMundo{Agora: agora + 30_000, Sorte: CriarSorteio(13), Covil: true})
	bia2 := m2.Entrar(idBia)
	if bia2.D.AgenteTetoOuroHora != 40 || !bia2.D.AgenteMercadoBloqueado || m2.AgenteGastoNaHora(bia2) != 18 {
		t.Fatalf("limites K#6 não persistiram no PG17: teto=%d bloq=%v gasto=%d",
			bia2.D.AgenteTetoOuroHora, bia2.D.AgenteMercadoBloqueado, m2.AgenteGastoNaHora(bia2))
	}

	// 3. Regressão pós-review #142: contas legadas com símbolos não-NFC (ex.: Angstrom U+212B, Ohm U+2126, NFD)
	// continuam conseguindo autenticar em PostgreSQL 17, e contas NFC aceitam entrada em NFD.
	for _, tc := range []struct {
		salvo string
		login string
	}{
		{"\u212bngstromPG", "\u212bngstromPG"}, // Angstrom legado
		{"\u2126megaPG", "\u2126megaPG"},       // Ohm legado
		{"Joa\u0303oLegPG", "Joa\u0303oLegPG"}, // NFD legado
		{"Jo\u00e3oNfcPG", "Joa\u0303oNfcPG"},  // NFC no banco, entrada NFD
	} {
		idLeg, okLeg, errLeg := b.CriarConta(tc.salvo, "senha forte legado pg17")
		if errLeg != nil || !okLeg {
			t.Fatalf("CriarConta(%q) no PG17: %d %v %v", tc.salvo, idLeg, okLeg, errLeg)
		}
		gotID, okConf, errConf := b.ConferirSenha(tc.login, "senha forte legado pg17")
		if errConf != nil || !okConf || gotID != idLeg {
			t.Fatalf("ConferirSenha(%q para salvo %q) no PG17 falhou: id=%d ok=%v err=%v", tc.login, tc.salvo, gotID, okConf, errConf)
		}
		if cid, okNome := b.ContaPorNome(tc.login); !okNome || cid != idLeg {
			t.Fatalf("ContaPorNome(%q para salvo %q) no PG17 falhou: id=%d ok=%v", tc.login, tc.salvo, cid, okNome)
		}
	}

	// 4. O3-8: fail-closed em erro real de pool PG fechado.
	mmFail := m2.Masmorra
	_ = b.Fechar()
	if _, err := b.VitoriasDesde(idAna, string(ModeloLoboAlfa), 0); err == nil {
		t.Fatal("VitoriasDesde deveria retornar erro com pool PG fechado")
	}
	if _, err := b.MasmorrasVencidasDesde(idAna, 0); err == nil {
		t.Fatal("MasmorrasVencidasDesde deveria retornar erro com pool PG fechado")
	}
	if got := mmFail.Restam(idAna); got != 0 {
		t.Fatalf("Masmorra.Restam no PG fechado deveria retornar 0 (fail-closed), veio %d", got)
	}
}
