package bpp

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func liveVM(t *testing.T) *VM {
	t.Helper()
	p, e := ParseUPLF("")
	if e != nil {
		t.Fatal(e)
	}
	return NewVM(p)
}
func liveEval(t *testing.T, v *VM, s string, w int64) {
	t.Helper()
	x, e := v.EvalUPLF(s)
	if e != nil || x != w {
		t.Fatalf("%s: got %d (%v), want %d", s, x, e, w)
	}
}
func TestLiveSourceTransport(t *testing.T) {
	v := liveVM(t)
	liveEval(t, v, "U(real(1,1),2)", 0)
	liveEval(t, v, "object_present", 1)
	liveEval(t, v, "object_inverse_defined", 0)
	liveEval(t, v, "U(real(2,1),3)", -375000)
	liveEval(t, v, "R(real(-2,1),3)", -375000)
	liveEval(t, v, "R(real(5,1),3)", 375000)
	liveEval(t, v, "kappa()", 19550)
	liveEval(t, v, "carrier(unit,0)", 1)
	liveEval(t, v, "apply_transport(real(2,1),real(1,1),3)", 1)
	liveEval(t, v, "carrier_re", -992465)
	liveEval(t, v, "carrier_im", -122528)
	liveEval(t, v, "apply_transport(real(1,1),real(2,1),2)", 0)
	liveEval(t, v, "carrier_re", -992465)
	liveEval(t, v, "paths(unit/2,1,unit,unit,unit,unit)", 1)
	if v.Vars["path_residual_real"] == 0 && v.Vars["path_residual_imag"] == 0 {
		t.Fatal("independent residual was erased")
	}
	liveEval(t, v, "paths(unit,1,unit,unit,unit,unit)", 0)
	liveEval(t, v, "path_defined", 0)
	if _, e := v.EvalUPLF("U(1,-1)"); e == nil {
		t.Fatal("invalid period accepted")
	}
	liveEval(t, v, "object_x", 2000000)
	if _, e := v.EvalUPLF("R(2)"); e == nil {
		t.Fatal("missing argument accepted")
	}
	liveEval(t, v, "prep(`Through`)", 4)
	liveEval(t, v, "prep(`through`)", 4)
	liveEval(t, v, "hvc(2,1,4)", 275016000)
	liveEval(t, v, "value", 250000)
	liveEval(t, v, "chroma", 333333)
	liveEval(t, v, "process(unit)", 0)
	liveEval(t, v, "input_present", 1)
	liveEval(t, v, "input_origin", 1000000)
	for k := int64(0); k < 22; k++ {
		if v.Vecs["transport_history"][k] != 0 {
			t.Fatal("integer root must remain zero")
		}
	}
}
func TestLiveModalProduct(t *testing.T) {
	v := liveVM(t)
	liveEval(t, v, "K(valuation[0],0)", 106)
	liveEval(t, v, "product_update(valuation[0])", 127)
	// Independent product of the source's world and event relations.
	for a := 0; a < 3; a++ {
		for w := 0; w < 7; w++ {
			u := (w + a + 1) % 7
			same := ((85 >> w) & 1) == ((85 >> u) & 1)
			keep := same
			if a == 2 {
				keep = !same
			}
			var want int64
			if keep {
				want = 1 << u
			}
			if v.Vecs["relations"][7*a+w] != want {
				t.Fatalf("agent %d world %d", a, w)
			}
		}
	}
	liveEval(t, v, "K(valuation[1],0)", 63)
	liveEval(t, v, "announce(valuation[0])", 85)
	liveEval(t, v, "diamond(127,0)", 64)
	liveEval(t, v, "product_update(127)", 85)
	liveEval(t, v, "diamond(127,2)", 0)
	liveEval(t, v, "reset_model()", 127)
	liveEval(t, v, "diamond(127,0)", 127)
}
func TestLiveHolocronDataAndCodon(t *testing.T) {
	raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	var src struct {
		Archive struct {
			Codon struct {
				Data struct {
					Steps []struct {
						Value float64 `json:"value"`
					} `json:"transport_steps_full"`
				} `json:"explicit_data"`
			} `json:"codon_qudit_canonical_realization"`
		} `json:"holocron_archive"`
	}
	if e = json.Unmarshal(raw, &src); e != nil {
		t.Fatal(e)
	}
	v := liveVM(t)
	if len(src.Archive.Codon.Data.Steps) != 22 {
		t.Fatal("source steps")
	}
	for k, s := range src.Archive.Codon.Data.Steps {
		if v.Vecs["steps"][k] != int64(math.Round(s.Value*1e6)) {
			t.Fatalf("step %d", k+1)
		}
	}
	liveEval(t, v, "codon(1)", 1)
	liveEval(t, v, "apply_X(3)", 2)
	liveEval(t, v, "apply_Z()", 349271)
	liveEval(t, v, "apply_X(3)", 3)
	liveEval(t, v, "apply_X(3)", 4)
	liveEval(t, v, "apply_X(3)", 1)
	liveEval(t, v, "codon(65)", 65)
	if _, e = v.EvalUPLF("apply_X(1)"); e == nil {
		t.Fatal("null action unspecified")
	}
	liveEval(t, v, "codon_basis", 65)
	for i := 0; i < 12; i++ {
		liveEval(t, v, "fifth()", int64(i+1))
	}
	for i := 0; i < 7; i++ {
		liveEval(t, v, "octave()", int64(-13-i))
	}
	liveEval(t, v, "phase_three", 12)
	liveEval(t, v, "phase_two", -19)
	liveEval(t, v, "phase()", 19550)
}
func TestLiveCallerProgram(t *testing.T) {
	p, e := ParseUPLF(`result 0; main(){ auto j; j=0; while(j<12){fifth();j=j+1;} j=0; while(j<7){octave();j=j+1;} result=phase(); return result; }`)
	if e != nil {
		t.Fatal(e)
	}
	v := NewVM(p)
	if e = v.RunMain(); e != nil {
		t.Fatal(e)
	}
	if v.Vars["result"] != 19550 {
		t.Fatal(v.Vars["result"])
	}
	liveEval(t, v, "torus(0,unit/4)", 1)
	liveEval(t, v, "torus_x", 707107)
	liveEval(t, v, "torus_y", 0)
	liveEval(t, v, "torus_z", 0)
	liveEval(t, v, "torus_w", 707107)
	liveEval(t, v, "tetractys(2)", 1000000)
	liveEval(t, v, "tetractys_area", 433012)
	if _, e = v.EvalUPLF("boot()"); e == nil {
		t.Fatal("legacy bootstrap silently used")
	}
}

func TestNativeOctatonicRetainedState(t *testing.T) {
	v := liveVM(t)
	liveEval(t, v, "oct_reset()", 0)
	liveEval(t, v, "oct_set(0,unit,0)", 1)
	liveEval(t, v, "oct_set(3,0,0)", 1)
	for n := int64(1); n <= 8; n++ {
		liveEval(t, v, "oct_step()", n)
	}
	liveEval(t, v, "oct_read(0)", 1)
	liveEval(t, v, "oct_read_three", 12)
	liveEval(t, v, "oct_read_two", -20)
	liveEval(t, v, "oct_read_coeff_re", 1000000)
	liveEval(t, v, "oct_read_turn", 19550)
	liveEval(t, v, "oct_read(3)", 1)
	liveEval(t, v, "oct_read_present", 1)
	liveEval(t, v, "oct_read_coeff_re", 0)
	for n := int64(7); n >= 0; n-- {
		liveEval(t, v, "oct_return()", n)
	}
	liveEval(t, v, "oct_read(0)", 1)
	liveEval(t, v, "oct_read_three", 0)
	liveEval(t, v, "oct_read_two", 0)
	liveEval(t, v, "oct_read_re", 1000000)
	if _, e := v.EvalJSONDSL(`[oct_step(),oct_read(8)]`); e == nil {
		t.Fatal("invalid slot accepted")
	}
	liveEval(t, v, "oct_count", 0)
}
func TestNativeModuleTensorRetainsFactors(t *testing.T) {
	v := liveVM(t)
	r, e := v.EvalJSONDSL(`[module_transport(1,2,0.5,0.5,0.5),module_transport(1,2,0,0.5,0.5)]`)
	if e != nil {
		t.Fatal(e)
	}
	var out [][]float64
	if e = json.Unmarshal(r.Value, &out); e != nil {
		t.Fatal(e)
	}
	if len(out) != 2 || len(out[0]) != 8 || out[0][7] != 1 || out[1][7] != 0 || out[0][6] != 1 || out[1][6] != 1 {
		t.Fatal(out)
	}
	if out[0][1] == 0 || out[0][3] == 0 || out[0][4] == 0 {
		t.Fatal("nonzero factors erased")
	}
	if out[1][1] != 0 || out[1][3] != out[0][3] || out[1][4] != out[0][4] {
		t.Fatal("zero module changes unrelated factors")
	}
}
