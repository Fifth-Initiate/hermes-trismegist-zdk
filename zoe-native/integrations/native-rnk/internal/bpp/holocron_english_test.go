package bpp

import (
	"os"
	"testing"
)

func TestEnglishSourceTransport(t *testing.T) {
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	h, e := CompileHolocronTransport(raw)
	if e != nil {
		t.Fatal(e)
	}
	input := []string{"Water is in the vessel.", "the vessel is in the enclosure."}
	r, e := h.ReadAndTransport("prepositional", input)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Derived) != 1 || r.Derived[0].Text != "Water is in the enclosure." {
		t.Fatalf("unexpected result %+v", r)
	}
	for i, x := range r.Input {
		if x.Original != input[i] {
			t.Fatal("source changed")
		}
	}
	// The second occurrence of 'is in' is also a possible relation boundary.
	amb, e := h.ReadEnglish("prepositional", "The thing is in the box is in the room.")
	if e != nil || len(amb.Candidates) < 2 {
		t.Fatalf("ambiguity lost %+v %v", amb, e)
	}
	no, e := h.ReadAndTransport("prepositional", []string{"The error is present."})
	if e != nil || len(no.Derived) != 0 || no.Input[0].Original != "The error is present." {
		t.Fatalf("unlicensed transformation %+v %v", no, e)
	}
}
func TestAutomaticSourceForms(t *testing.T) {
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	h, e := CompileHolocronTransport(raw)
	if e != nil {
		t.Fatal(e)
	}
	r, e := h.ReadAndTransport("", []string{"The expression refers to the definition.", "the definition refers to the referent."})
	if e != nil || len(r.Derived) != 1 || r.Derived[0].Text != "The expression refers to the referent." {
		t.Fatalf("%+v %v", r, e)
	}
	// This source form occurs in two distinct families; no family is selected
	// by a fitted score. Both paths must entail the same result before emission.
	a, e := h.ReadEnglish("", "The signal shifts across the boundary.")
	if e != nil || len(a.Candidates) < 2 {
		t.Fatalf("missing source alternatives %+v %v", a, e)
	}
	// Cross-family alternatives may fail to yield a common consequence.
	b, e := h.ReadAndTransport("", []string{"The signal shifts across the boundary.", "the boundary shifts across the field."})
	if e != nil || len(b.Derived) != 0 {
		t.Fatalf("unlicensed cross-family transport %+v %v", b, e)
	}
}
