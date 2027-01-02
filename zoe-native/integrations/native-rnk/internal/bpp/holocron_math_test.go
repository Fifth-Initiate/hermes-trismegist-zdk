package bpp

import (
	"math"
	"os"
	"testing"
)

func TestSourceMathOperations(t *testing.T) {
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	h, e := CompileHolocronMath(raw)
	if e != nil {
		t.Fatal(e)
	}
	a := map[string]float64{"p": 5, "q": 7, "x": .5, "f": .25, "y": .3, "k": 8, "emotion": 1, "scale": 1, "expression": .4, "understanding": .2, "z": .3, "current_phase": .2, "expected_phase": .4, "overlap_magnitude": 1, "emotion_forward": 1, "emotion_reverse": 1, "score": 1, "novelty": 1.2, "phase": math.Pi / 4, "cutoff": 24, "radius": .1, "samples": 128, "a": 1, "b": 1, "c": 0, "d": 1}
	for _, s := range []string{"transport", "down", "up", "x", "phi_x", "psi_y", "phi_y", "psi_x", "verification", "solution", "wp", "projection", "fiber", "orthogonal", "cyclic", "center", "z"} {
		a[s+"_real"] = .25
		a[s+"_imag"] = .5
	}
	a["alpha_real"] = 1
	a["alpha_imag"] = 0
	a["beta_real"] = 0
	a["beta_imag"] = 0
	cases := map[int][]string{1: {"dual_resonance", "cognitive_transport"}, 2: {"causal_transport", "holographic_mapping"}, 3: {"musical_step", "musical_logical_transport", "drift", "adaptive_damping", "diminished"}, 4: {"bidirectional"}, 5: {"harmonic", "oscillation"}, 6: {"ray_oscillation"}, 7: {"wolf_phase"}, 8: {"four_paths"}, 9: {"constructor"}, 10: {"coherence"}, 11: {"entropy", "modular_action"}, 12: {"geodesic"}, 13: {"ring_transport"}, 14: {"superposition"}, 15: {"binary_resonance"}, 16: {"torus_novelty"}, 17: {"projection", "fiber_novelty"}, 18: {"crystal_fluid", "monodromy"}, 19: {"theta_bridge", "constructor"}, 20: {"harmonic_transport", "phi_integral"}, 21: {"mirror", "prime_transport"}}
	for c, ops := range cases {
		for _, op := range ops {
			r, e := h.Eval(HolocronMathRequest{Case: c, Operation: op, StepSeries: "codon", Arguments: a, Vectors: map[string][]float64{"distribution": {.9, .1}}})
			if e != nil || r.Source == nil || len(r.Values) == 0 {
				t.Fatalf("AUC %d %s: %v %+v", c, op, e, r)
			}
		}
	}
	// Actual independent relation: opposite phase sign at a half-period offset.
	r1 := resonance(.5, 2)
	r2 := resonance(2.5, 2)
	if math.Abs(r1+r2) > 1e-14 || math.Abs(r1-1/math.Sqrt(2)) > 1e-14 {
		t.Fatal(r1, r2)
	}
	// The original musical and codon tables are not interchangeable.
	x, _ := h.step(5, "musical")
	y, _ := h.step(5, "codon")
	if x == y {
		t.Fatal("distinct source tables conflated")
	}
	// Uniform Shannon entropy is greater, not smaller, for these inputs.
	r, e := h.Eval(HolocronMathRequest{Case: 11, Operation: "entropy", Vectors: map[string][]float64{"distribution": {.9, .1}}})
	if e != nil || r.Values["difference"].(float64) >= 0 {
		t.Fatal(r, e)
	}
}
func TestNativeHolocronMath(t *testing.T) {
	p, e := Parse("dim 8; main(){return(0);}")
	if e != nil {
		t.Fatal(e)
	}
	v := NewVM(p)
	q := `{"case":3,"operation":"musical_step","arguments":{"k":13}}`
	r := v.builtin("holocron_math", []int64{int64(TokenWord(q))})
	if r.err != nil || !r.ok {
		t.Fatalf("native operation: %+v", r)
	}
	if TokenLiteral(r.v) == "" {
		t.Fatal("missing result")
	}
}
