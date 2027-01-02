package bpp

import (
	"os"
	"testing"
)

func TestAllSourceFamilies(t *testing.T) {
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	h, e := CompileHolocronTransport(raw)
	if e != nil {
		t.Fatal(e)
	}
	if len(h.Rules) != 110 {
		t.Fatalf("compiled %d", len(h.Rules))
	}
	count := map[string]int{}
	for _, r := range h.Rules {
		count[r.Family]++
	}
	for _, f := range []string{"prepositional", "semantic", "harmonic", "tensor", "emotional"} {
		if count[f] != 22 {
			t.Fatal(f, count[f])
		}
	}
	facts := []HolocronClause{{"semantic", "$1 refers to $2", []string{"the expression", "the definition"}}, {"semantic", "$1 refers to $2", []string{"the definition", "the referent"}}}
	d, e := h.Closure(facts, 100)
	if e != nil {
		t.Fatal(e)
	}
	if len(d) != 1 || d[0].Clause.Referents[1] != "the referent" {
		t.Fatalf("semantic transport %+v", d)
	}
	// The same literal word in a different domain cannot supply a premise.
	facts[1].Family = "tensor"
	if _, e = h.Closure(facts, 100); e == nil {
		t.Fatal("source form accepted in wrong domain")
	}
}
func TestEverySourceExpressionApplies(t *testing.T) {
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	h, e := CompileHolocronTransport(raw)
	if e != nil {
		t.Fatal(e)
	}
	bindings := map[string]string{"A": "source A", "B": "source B", "C": "source C", "D": "source D", "E": "source E"}
	makeClause := func(p HolocronPattern) HolocronClause {
		c := HolocronClause{Family: p.Family, Form: p.Form}
		for _, v := range p.Variables {
			c.Referents = append(c.Referents, bindings[v])
		}
		return c
	}
	for _, r := range h.Rules {
		facts := []HolocronClause{}
		for _, p := range r.Premises {
			facts = append(facts, makeClause(p))
		}
		d, e := h.Apply(r.Family, r.Name, facts, bindings)
		if e != nil || len(d) != 1 || clauseKey(d[0].Clause) != clauseKey(makeClause(r.Conclusion)) {
			t.Fatalf("%s: %v %v", r.Name, d, e)
		}
	}
}
