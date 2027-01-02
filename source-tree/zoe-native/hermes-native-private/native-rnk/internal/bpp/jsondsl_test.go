package bpp

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

func TestJSONDSLExecution(t *testing.T) {
	v := liveVM(t)
	src := `{"id":0,"id":1,"zero":U(1,2),"other":U(2,3),"null":null,"ref0":ref("id",0),"ref1":ref("id",1),"fifths":[fifth(),fifth(),octave(),phase()],"torus":torus(0,0.25),"logic":validity(127),"dipoles":[dipole(3,5),dipole(5,7),dipole(11,13)],"hvc":hvc(2,1,4)}`
	r, e := v.EvalJSONDSL(src)
	if e != nil {
		t.Fatal(e)
	}
	want := `{"id":0,"id":1,"zero":[1,0.000000],"other":[2,-0.375000],"null":null,"ref0":0,"ref1":1,"fifths":[1,2,-3,0.169925],"torus":[0.707107,0.000000,0.000000,0.707107],"logic":true,"dipoles":[3,1,2],"hvc":[275.016000,0.250000,0.333333]}`
	if string(r.Value) != want {
		t.Fatalf("%s", r.Value)
	}
	if v.Vars["phase_three"] != 2 || v.Vars["phase_two"] != -3 || v.Vars["object_x"] != 2000000 {
		t.Fatal("operations did not execute in B++ state")
	}
	if len(r.Geometry) == 0 || r.Geometry[0].Parent != -1 || r.Geometry[0].Depth != 0 {
		t.Fatal("missing root geometry")
	}
	for i, g := range r.Geometry {
		if g.Value < 0 || g.Value > 1000000 || g.Chroma <= 0 || g.Chroma > 1000000 {
			t.Fatalf("geometry %d: %+v", i, g)
		}
		if v.Vecs["json_hues"][i] != g.Hue {
			t.Fatal("geometry not in native state")
		}
	}
	liveEval(t, v, "json_hue(0)", 0)
	r, e = v.EvalJSONDSL(`phase()`)
	if e != nil || string(r.Value) != "0.169925" {
		t.Fatalf("persistent state %s %v", r.Value, e)
	}
}
func TestJSONDSLNontrivialZeroAndRollback(t *testing.T) {
	v := liveVM(t)
	r, e := v.EvalJSONDSL(`[U(1,2),T_W(1,0.5,2),carrier(1,0),apply_transport(1,0.5,2),null,0,false]`)
	if e != nil || string(r.Value) != `[[1,0.000000],null,1,null,null,0,false]` {
		t.Fatalf("%s %v", r.Value, e)
	}
	if v.Vars["object_present"] != 1 || v.Vars["object_inverse_defined"] != 0 || v.Vars["carrier_re"] != 1000000 {
		t.Fatal("zero, null or singular mutation")
	}
	for _, s := range []string{`[fifth(),R(null,2)]`, `[fifth(),R(1,0)]`, `[fifth(),R(0.0000001,2)]`, `[fifth(),undefined()]`, `{"x":0,"x":1,"y":ref("x")}`, `[fifth(),]`, `[fifth()] extra`, `{"a":1,}`, `{"a":01}`, `K(85)`, `[fifth(),R(true,2)]`} {
		old := v.Vars["phase_three"]
		if _, e = v.EvalJSONDSL(s); e == nil {
			t.Fatalf("accepted %q", s)
		}
		if v.Vars["phase_three"] != old {
			t.Fatalf("failed document mutated state %q", s)
		}
	}
}
func TestJSONDSLSourceAndOrder(t *testing.T) {
	v := liveVM(t)
	raw, e := os.ReadFile("../../source-drops/uplf-priority-zero/priority-zero.json")
	if e != nil {
		t.Fatal(e)
	}
	r, e := v.EvalJSONDSL(string(raw))
	if e != nil {
		t.Fatal(e)
	}
	if !json.Valid(r.Value) {
		t.Fatal("historic source did not round-trip as JSON")
	}
	// Compare lexical scalar sequence and member order with independently parsed
	// input and result, not a dictionary which would collapse intentional members.
	a, _, e := parseDSL(string(raw))
	if e != nil {
		t.Fatal(e)
	}
	b, _, e := parseDSL(string(r.Value))
	if e != nil {
		t.Fatal(e)
	}
	if len(a) != len(b) || len(a) < 1000 {
		t.Fatal("source node loss")
	}
	for i, n := range a {
		m := b[i]
		if n.kind != m.kind || n.parent != m.parent || strings.Join(n.keys, "\x00") != strings.Join(m.keys, "\x00") {
			t.Fatalf("node %d", i)
		}
		if n.kind == 'n' && n.text != m.text {
			t.Fatalf("numeric lexeme %d", i)
		}
	}
	t.Logf("historic document: %d ordered source nodes; embedded logic strings retained as strings", len(a)-1)
}
func TestJSONDSLDeepAndReference(t *testing.T) {
	v := liveVM(t)
	r, e := v.EvalJSONDSL(`{"outer":2,"inner":{"n":ref("outer"),"n":3,"x":ref("n",0),"y":ref("n",1)}}`)
	if e != nil || string(r.Value) != `{"outer":2,"inner":{"n":2,"n":3,"x":2,"y":3}}` {
		t.Fatalf("%s %v", r.Value, e)
	}
	// Explicit stack, no recursive parser/evaluator. The nested input must not
	// make recursive language evaluation an accidental prerequisite.
	s := strings.Repeat("[", 1000) + "0" + strings.Repeat("]", 1000)
	r, e = v.EvalJSONDSL(s)
	if e != nil || string(r.Value) != s {
		t.Fatalf("deep parse: %v", e)
	}
}

func TestSectionCrossesZero(t *testing.T) {
	v := liveVM(t)
	// The original scalar chart at x=1,p=2 is singular. A section with its
	// own coefficient is a present object, even though the evaluated amplitude is zero.
	liveEval(t, v, "section(real(1,1),2,unit,0)", 1)
	liveEval(t, v, "section_r", 0)
	liveEval(t, v, "section_re", 0)
	liveEval(t, v, "section_present", 1)
	liveEval(t, v, "section_step(real(1,2))", 1)
	if v.Vars["section_re"] == 0 || v.Vars["section_im"] == 0 {
		t.Fatal("section lost coefficient at origin zero")
	}
	liveEval(t, v, "section_step(unit)", 1)
	liveEval(t, v, "section_re", 0)
	liveEval(t, v, "section_im", 0)
	liveEval(t, v, "section_step(real(1,2))", 1)
	liveEval(t, v, "section_three", 36)
	liveEval(t, v, "section_two", -57)
	liveEval(t, v, "section_count", 3)
	wantPhase := 3 * math.Log2(531441.0/524288.0)
	wantR := 1 / math.Sqrt(2.0)
	wantRe := wantR * math.Cos(2*math.Pi*wantPhase)
	wantIm := wantR * math.Sin(2*math.Pi*wantPhase)
	for _, x := range []struct {
		k    string
		want float64
	}{{"section_re", wantRe}, {"section_im", wantIm}, {"section_energy", 0.5}} {
		if math.Abs(float64(v.Vars[x.k])/1e6-x.want) > 8e-6 {
			t.Fatalf("%s=%d want %g", x.k, v.Vars[x.k], x.want)
		}
	}
	// On the nonsingular chart the section transition agrees with the source T_W.
	liveEval(t, v, "section(real(1,2),2,unit,0)", 1)
	liveEval(t, v, "carrier(section_re,section_im)", 1)
	liveEval(t, v, "apply_transport(real(1,2),real(3,2),2)", 1)
	liveEval(t, v, "section_step(real(3,2))", 1)
	for _, k := range []string{"re", "im"} {
		if math.Abs(float64(v.Vars["section_"+k]-v.Vars["carrier_"+k])) > 3 {
			t.Fatalf("chart agreement %s", k)
		}
	}
	// A JSONDSL evaluation uses the same live section; the null is still distinct.
	r, e := v.EvalJSONDSL(`[section_step(1),null,section_step(0.5)]`)
	if e != nil || !json.Valid(r.Value) || v.Vars["section_count"] != 3 || v.Vars["section_re"] == 0 {
		t.Fatalf("section document %s %v", r.Value, e)
	}
}

func TestNLPSourceNativeSyntax(t *testing.T) {
	v := liveVM(t)
	src, e := os.ReadFile("../../source-drops/uplf-nlp/__NLP__.json")
	if e != nil {
		t.Fatal(e)
	}
	r, e := v.EvalJSONDSL(string(src))
	if e != nil {
		t.Fatal(e)
	}
	var a, b any
	if e = json.Unmarshal(src, &a); e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(r.Value, &b); e != nil {
		t.Fatal(e)
	}
	aa, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	if string(aa) != string(bb) {
		t.Fatal("NLP source changed")
	}
	if v.Vars["nlp_count"] != int64(len(r.Geometry)+1) || v.Vars["nlp_order_count"] != int64(len(r.Geometry)) {
		t.Fatal("native parser did not retain syntax state")
	}
	r, e = v.EvalJSONDSL(`{"x":0,"x":{"q":[null,0,false]},"op":U(1,2)}`)
	if e != nil {
		t.Fatal(e)
	}
	if string(r.Value) != `{"x":0,"x":{"q":[null,0,false]},"op":[1,0.000000]}` {
		t.Fatal(string(r.Value))
	}
	for i, g := range r.Geometry {
		if v.Vecs["nlp_parent"][i+1]-1 != int64(g.Parent) || v.Vecs["nlp_depth"][i+1] != int64(g.Depth) {
			t.Fatal("geometry not derived from native syntax")
		}
	}
	before := v.Vars["nlp_count"]
	if _, e = v.EvalJSONDSL(`{"x":[0,]}`); e == nil {
		t.Fatal("accepted malformed syntax")
	}
	if v.Vars["nlp_count"] != before {
		t.Fatal("malformed syntax changed native state")
	}
	// Removing the native syntax operation must disable the active front end.
	delete(v.P.Funcs, "parse_iterative")
	if _, e = v.EvalJSONDSL(`0`); e == nil {
		t.Fatal("host syntax fallback")
	}
}

func TestNLPWordBoundaryAndNativeScope(t *testing.T) {
	v := liveVM(t)
	source := `{"\u03b1":0,"α":2,"inner":{"x":ref("α",0),"y":ref("\u03b1",1),"α":null,"z":ref("α")},"escaped":"a\"b\\c","emoji":"💚","numbers":[-0,1.2e-3,true,false,null]}`
	r, e := v.EvalJSONDSL(source)
	if e != nil {
		t.Fatal(e)
	}
	want := `{"α":0,"α":2,"inner":{"x":0,"y":2,"α":null,"z":null},"escaped":"a\"b\\c","emoji":"💚","numbers":[-0,1.2e-3,true,false,null]}`
	if string(r.Value) != want {
		t.Fatalf("%s", r.Value)
	}
	if v.Vecs["lex_kinds"][v.Vars["lex_count"]-1] != 0 {
		t.Fatal("missing typed EOS")
	}
	for i, g := range r.Geometry {
		id := i + 1
		if int64(g.Siblings) != v.Vecs["nlp_siblings"][id] || int64(g.Position) != v.Vecs["nlp_position"][id] || v.Vecs["nlp_complete"][id] != 1 {
			t.Fatal("native relation or completion missing")
		}
	}
	// Unicode source offsets are byte offsets, not scalar indices.
	found := false
	for _, g := range r.Geometry {
		if g.Offset == strings.Index(source, `"💚"`) {
			found = true
		}
	}
	if !found {
		t.Fatal("lost UTF-8 offset")
	}
	for _, src := range []string{`{"x":0,"x":2,"r":ref("x")}`, `{"r":ref("later"),"later":0}`, `{"x":0,"r":ref("x",1)}`, `"\q"`, `"unfinished`, `[1e]`, `[01]`, `[0,` + string(rune(0)) + `]`} {
		before := v.Vars["lex_count"]
		if _, e = v.EvalJSONDSL(src); e == nil {
			t.Fatalf("accepted %q", src)
		}
		if v.Vars["lex_count"] != before {
			t.Fatal("rollback lost token stream")
		}
	}
}

func TestNLPNoHostFallback(t *testing.T) {
	for _, name := range []string{"tokenize", "scan_str", "scan_num", "scan_id", "parse_iterative", "nlp_geometry", "nlp_resolve"} {
		v := liveVM(t)
		delete(v.P.Funcs, name)
		if _, e := v.EvalJSONDSL(`{"x":0,"y":ref("x")}`); e == nil {
			t.Fatalf("host fallback for %s", name)
		}
	}
}

func TestNLPContentRoleAndTypedOperator(t *testing.T) {
	v := liveVM(t)
	r, e := v.EvalJSONDSL(`{"quoted":"fifth()","fifth()":0,"nested":["fifth()",null,false,0],"executed":fifth(),"quotedAgain":"fifth()","zero":U(0,2),"zeroRef":ref("zero")}`)
	if e != nil {
		t.Fatal(e)
	}
	want := `{"quoted":"fifth()","fifth()":0,"nested":["fifth()",null,false,0],"executed":1,"quotedAgain":"fifth()","zero":[0,0.000000],"zeroRef":[0,0.000000]}`
	if string(r.Value) != want {
		t.Fatalf("%s", r.Value)
	}
	if v.Vars["phase_three"] != 1 || v.Vars["object_present"] != 1 || v.Vars["object_inverse_defined"] != 0 {
		t.Fatal("literal/execution or present zero collapsed")
	}
	for _, src := range []string{`[fifth(),R("0",2)]`, `[fifth(),R(null,2)]`, `[fifth(),R(false,2)]`, `[fifth(),R(0,2.5)]`, `[fifth(),R(0)]`, `[fifth(),ref("zero",false)]`, `[fifth(),undefined()]`} {
		before := v.Vars["phase_three"]
		if _, e = v.EvalJSONDSL(src); e == nil {
			t.Fatalf("accepted %q", src)
		}
		if v.Vars["phase_three"] != before {
			t.Fatal("invalid operator changed earlier state")
		}
	}
	for _, name := range []string{"nlp_operator", "nlp_argument", "nlp_action"} {
		v = liveVM(t)
		delete(v.P.Funcs, name)
		if _, e = v.EvalJSONDSL(`R(0,2)`); e == nil {
			t.Fatalf("host fallback for %s", name)
		}
	}
}

func TestBPPSourceNULDoesNotTerminateProgram(t *testing.T) {
	if _, e := Parse("main(){return 1;}\x00 broken suffix"); e == nil {
		t.Fatal("NUL silently truncated B++ source")
	}
	v := liveVM(t)
	liveEval(t, v, "0", 0)
	liveEval(t, v, "U(0,2)", 0)
	liveEval(t, v, "object_present", 1)
}

func TestNLPContextSurvivesEvaluation(t *testing.T) {
	v := liveVM(t)
	source := `{"literal":null,"singular":T_W(1,0.5,2),"present":U(1,2),"a":ref("literal"),"b":ref("singular"),"c":ref("b"),"inner":{"b":false,"d":ref("b")},"quoted":"T_W(1,0.5,2)"}`
	r, e := v.EvalJSONDSL(source)
	if e != nil {
		t.Fatal(e)
	}
	if r.Source != source {
		t.Fatal("source changed")
	}
	find := func(text string, occ int) int {
		t.Helper()
		for i, m := range r.Meaning {
			if source[m.Start:m.End] == text {
				if occ == 0 {
					return i
				}
				occ--
			}
		}
		t.Fatalf("missing %s", text)
		return -1
	}
	lit := find("null", 0)
	sing := find("T_W(1,0.5,2)", 0)
	present := find("U(1,2)", 0)
	a := find(`ref("literal")`, 0)
	b := find(`ref("singular")`, 0)
	c := find(`ref("b")`, 0)
	d := find(`ref("b")`, 1)
	f := find("false", 0)
	q := find(`"T_W(1,0.5,2)"`, 0)
	for _, x := range []struct {
		node, ref, origin int
		domain, op        string
	}{{lit, -1, lit, "literal-null", ""}, {sing, -1, sing, "undefined-operation", "T_W"}, {present, -1, present, "defined", "U"}, {a, lit, lit, "literal-null", "ref"}, {b, sing, sing, "undefined-operation", "ref"}, {c, b, sing, "undefined-operation", "ref"}, {d, f, f, "defined", "ref"}, {q, -1, q, "defined", ""}} {
		m := r.Meaning[x.node]
		if m.Reference != x.ref || m.Origin != x.origin || m.Domain != x.domain || m.Operator != x.op {
			t.Fatalf("node %d %+v want %+v", x.node, m, x)
		}
		if v.Vecs["nlp_origin"][x.node+1] != int64(x.origin+1) {
			t.Fatal("host invented origin")
		}
	}
	if string(r.Value) != `{"literal":null,"singular":null,"present":[1,0.000000],"a":null,"b":null,"c":null,"inner":{"b":false,"d":false},"quoted":"T_W(1,0.5,2)"}` {
		t.Fatal(string(r.Value))
	}
	for _, name := range []string{"nlp_bind", "nlp_finish"} {
		v = liveVM(t)
		delete(v.P.Funcs, name)
		if _, e = v.EvalJSONDSL(source); e == nil {
			t.Fatalf("host fallback %s", name)
		}
	}
}

func TestNLPUnicodeIdentity(t *testing.T) {
	v := liveVM(t)
	r, e := v.EvalJSONDSL(`{"\ud83d\udc9a":0,"x":ref("💚"),"�":1,"y":ref("�"),"escaped":"\\ud800"}`)
	if e != nil || string(r.Value) != `{"💚":0,"x":0,"�":1,"y":1,"escaped":"\\ud800"}` {
		t.Fatalf("%s %v", r.Value, e)
	}
	for _, src := range []string{`{"\ud800":1,"�":2}`, `"\udc00"`, `"\ud800\u0041"`, `[fifth(),"\ud800"]`} {
		before := v.Vars["phase_three"]
		if _, e = v.EvalJSONDSL(src); e == nil {
			t.Fatalf("collapsed malformed source %s", src)
		}
		if before != v.Vars["phase_three"] {
			t.Fatal("failed document changed phase")
		}
	}
}
