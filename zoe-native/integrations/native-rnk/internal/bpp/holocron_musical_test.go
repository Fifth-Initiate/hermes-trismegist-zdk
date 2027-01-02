package bpp

import (
	"math"
	"os"
	"testing"
)

func TestAUC3SourceTransport(t *testing.T) {
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	h, e := CompileHolocronMath(raw)
	if e != nil {
		t.Fatal(e)
	}
	eval := func(op string, a map[string]float64, v map[string][]float64) HolocronMathResult {
		r, e := h.Eval(HolocronMathRequest{Case: 3, Operation: op, Arguments: a, Vectors: v})
		if e != nil || r.Source == nil {
			t.Fatalf("%s: %v", op, e)
		}
		return r
	}
	r := eval("foundational_transport", map[string]float64{"f": 0.5, "x": 0.5, "p": 2}, nil)
	z := r.Values["transport"].(ComplexValue)
	if math.Abs(math.Hypot(z.Real, z.Imaginary)-1) > 1e-14 {
		t.Fatal(z)
	}
	r = eval("context_restore", map[string]float64{"k": 13, "memory_phase": 0}, nil)
	z = r.Values["transport"].(ComplexValue)
	first, _ := h.step(1, "musical")
	if math.Abs(z.Real-first*math.Pow(goldenRatio, 1.0/12)) > 1e-14 || z.Imaginary != 0 {
		t.Fatal(z)
	}
	r = eval("phase_extension", map[string]float64{"k": 22, "p_ext": 1}, nil)
	if math.Abs(r.Values["phase_radians"].(float64)-2*math.Pi*goldenRatio) > 1e-14 {
		t.Fatal(r)
	}
	r = eval("wolf_point", map[string]float64{"k": 15}, nil)
	if r.Values["ratio_source"] != "(3/2)² Compound fifth" {
		t.Fatal(r)
	}
	r = eval("diminished_persistence", map[string]float64{"k": 8, "x": 1}, map[string][]float64{"n_real": {0.6, 0.8}, "n_imag": {0, 0}})
	if math.Abs(r.Values["norm"].(float64)-r.Values["diminished_norm"].(float64)) > 1e-14 {
		t.Fatal(r)
	}
	for _, q := range []HolocronMathRequest{
		{Case: 3, Operation: "musical_logical_transport", Arguments: map[string]float64{"k": 23, "x": 0.5, "p": 2}},
		{Case: 3, Operation: "phase_extension", Arguments: map[string]float64{"k": 13}},
		{Case: 3, Operation: "foundational_transport", Arguments: map[string]float64{"f": 0.5, "x": 0, "p": 2}},
	} {
		if _, e := h.Eval(q); e == nil {
			t.Fatalf("accepted invalid operation %+v", q)
		}
	}
}
