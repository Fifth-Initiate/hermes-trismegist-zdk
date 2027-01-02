package bpp

import (
	"os"
	"testing"
)

func TestSourceRuleExecution(t *testing.T) {
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	h, e := CompileHolocronLogic(raw)
	if e != nil {
		t.Fatal(e)
	}
	if len(h.Rules) != 22 {
		t.Fatal("source rules missing")
	}
	cases := []struct {
		facts []HolocronStatement
		want  HolocronStatement
	}{
		{[]HolocronStatement{{"water", "in", []string{"the vessel"}}, {"the vessel", "in", []string{"the enclosure"}}}, HolocronStatement{"water", "in", []string{"the enclosure"}}},
		{[]HolocronStatement{{"the initial position", "between", []string{"left", "center"}}, {"center", "between", []string{"middle", "right"}}}, HolocronStatement{"the initial position", "between", []string{"left", "right"}}},
		{[]HolocronStatement{{"A", "as", []string{"B"}}}, HolocronStatement{"B", "as", []string{"A"}}},
	}
	for _, c := range cases {
		d, e := h.Closure(c.facts, 100)
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, x := range d {
			if statementKey(x.Statement) == statementKey(c.want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing consequence %+v", c.want)
		}
	}
	// Disjoint referents do not chain.
	d, e := h.Closure([]HolocronStatement{{"A", "in", []string{"B"}}, {"C", "in", []string{"D"}}}, 100)
	if e != nil || len(d) != 0 {
		t.Fatalf("invented connection: %v %v", d, e)
	}
}
func TestNativeHolocronApply(t *testing.T) {
	p, e := Parse("dim 8; main(){return(0);}")
	if e != nil {
		t.Fatal(e)
	}
	v := NewVM(p)
	in := int64(TokenWord(`[{"subject":"water","relation":"in","objects":["the vessel"]},{"subject":"the vessel","relation":"in","objects":["the enclosure"]}]`))
	r := v.builtin("holocron_apply", []int64{in})
	if r.err != nil || !r.ok {
		t.Fatalf("native execution: %+v", r)
	}
	if TokenLiteral(r.v) == "" {
		t.Fatal("no native result")
	}
}
