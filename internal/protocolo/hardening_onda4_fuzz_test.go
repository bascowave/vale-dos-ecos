package protocolo

import (
	"testing"
)

// O4-14: regressão permanente do parser estrito C->S (rejeita OpTick S->C e FlagComp=true vindo do cliente).
func TestHardeningOnda4VEPv2ClienteEstrito(t *testing.T) {
	tickFrame, err := CodificarTick(&TickFrame{Epoch: 1, Seq: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodificarFrameCliente(tickFrame, MaxFrame); err == nil {
		t.Fatal("esperava rejeição de OpTick S->C vindo do cliente")
	}

	big := make([]byte, 2048)
	for i := range big {
		big[i] = 'a'
	}
	raw := append([]byte(`{"t":"`+string(big)), []byte(`"}`)...)
	compFrame, err := CodificarJSONCold(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodificarFrameCliente(compFrame, MaxFrame); err == nil {
		t.Fatal("esperava rejeição de FlagComp=true vindo do cliente")
	}
}

// FuzzDecodificarFrameCliente garante ausência de pânicos no parser C->S com entradas arbitrárias.
func FuzzDecodificarFrameCliente(f *testing.F) {
	f.Add(CodificarVisibility(true))
	f.Add(CodificarViewport(15, 10))
	f.Add(CodificarResync(ResyncMsg{Reason: 1, Epoch: 2, Seq: 5}))
	if b, err := CodificarJSONColdSemComp([]byte(`{"t":"ping"}`)); err == nil {
		f.Add(b)
	}
	f.Add([]byte{0x28, 0x07, 0xff, 0xff, 0xff, 0xff, 0xff})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > MaxFrame*2 {
			return
		}
		_, _ = DecodificarFrameCliente(data, MaxFrame)
	})
}
