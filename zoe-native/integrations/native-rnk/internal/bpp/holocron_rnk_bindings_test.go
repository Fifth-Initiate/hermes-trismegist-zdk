package bpp

import (
	"os"
	"reflect"
	"testing"
)

func loadSourceAndConfig(t *testing.T) (*HolocronTransport, *Program) {
	t.Helper()
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	h, e := CompileHolocronTransport(raw)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile("../../examples/rnk_tokens.bpp")
	if e != nil {
		t.Fatal(e)
	}
	p, e := Parse(string(b))
	if e != nil {
		t.Fatal(e)
	}
	return h, p
}
func verifySpans(t *testing.T, text string, b EnglishBinding) {
	t.Helper()
	for _, s := range b.Spans {
		if text[s.Start:s.End] != s.Text {
			t.Fatal(s, text)
		}
	}
}
func TestSourceCoordinationWholeNativeField(t *testing.T) {
	h, p := loadSourceAndConfig(t)
	in := "Āda and Béa share common experiences."
	l := [3]float64{1, .5, .25}
	r, e := h.ReadAndTransportRNK(p, "emotional", []string{in}, l)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Transport.Derived) != 1 || r.Transport.Derived[0].Source.Rule != "ER5" {
		t.Fatal(r.Transport)
	}
	b := r.Transport.Input[0].Bindings[0]
	verifySpans(t, in, b)
	if len(b.Coordination) != 1 || b.Coordination[0].Position != "initial" || !reflect.DeepEqual(b.Coordination[0].Slots, []int{1, 2}) {
		t.Fatal(b)
	}
	d := r.Transport.Derived[0]
	if d.Text != "Nostalgia for Āda can extend to Nostalgia for Béa." {
		t.Fatal(d)
	}
	verifySpans(t, d.Text, d.Binding)
	native, e := RNKBytePrefix(p, []byte(in), l, len(in))
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(native, r.InputFields[0].Rows) {
		t.Fatal("native generator changed")
	}
	native, e = RNKBytePrefix(p, []byte(d.Text), l, len(d.Text))
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(native, r.DerivedFields[0].Rows) {
		t.Fatal("native conclusion generator changed")
	}
}
func TestBetweenCoordinatesAreNotInitialGroup(t *testing.T) {
	h, _ := loadSourceAndConfig(t)
	texts := []string{"the first is between the left and the center.", "the center is between the far and the right."}
	r, e := h.ReadAndTransport("prepositional", texts)
	if e != nil {
		t.Fatal(e)
	}
	for i, v := range r.Input {
		b := v.Bindings[0]
		verifySpans(t, texts[i], b)
		if !reflect.DeepEqual(b.Coordination[0].Slots, []int{2, 3}) || b.Coordination[0].Position != "after_literal" {
			t.Fatal(b)
		}
	}
	if len(r.Derived) != 1 || r.Derived[0].Text != "the first is between the left and the right." {
		t.Fatal(r)
	}
	b := r.Derived[0].Binding
	if !reflect.DeepEqual(b.Coordination[0].Slots, []int{2, 3}) {
		t.Fatal(b)
	}
}
func TestNativeProofsPersistAcrossConvergence(t *testing.T) {
	h, _ := loadSourceAndConfig(t)
	inputs := []string{"Ava is in room one.", "room one is in building.", "Ava is in room two.", "room two is in building."}
	r, e := h.ReadAndTransport("prepositional", inputs)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Derived) != 1 || len(r.Derived[0].Source.AdditionalProofs) != 1 {
		t.Fatal(r)
	}
	direct := r.Derived[0].Source.Premises[0].Referents[1]
	alternative := r.Derived[0].Source.AdditionalProofs[0].Premises[0].Referents[1]
	if direct == alternative || direct != "room one" || alternative != "room two" {
		t.Fatal(direct, alternative)
	}
	var state SourceEnglishState
	if d, e := state.Update(h, inputs[:2]); e != nil || len(d) != 1 {
		t.Fatal(d, e)
	}
	if d, e := state.Update(h, inputs[2:]); e != nil || len(d) != 0 {
		t.Fatal(d, e)
	}
	proof := state.Derivations["Ava is in building."].Source
	if len(proof.AdditionalProofs) != 1 {
		t.Fatal("new proof dropped from live state")
	}
}
