package bpp

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

type VM struct {
	P      *Program
	Vars   map[string]int64
	Vecs   map[string][]int64
	Ret    bool
	R      int64
	Trace  []string
	RNK    *RNK
	AK     *AutoKernel
	frames []callFrame
}

type callFrame struct {
	locals map[string]struct{}
	old    map[string]int64
	had    map[string]bool
}

func NewVM(p *Program) *VM {
	vm := &VM{P: p, Vars: map[string]int64{}, Vecs: map[string][]int64{}}
	for n, g := range p.Globals {
		if g.IsVector {
			vm.Vecs[n] = append([]int64(nil), g.Values...)
		} else if len(g.Values) > 0 {
			vm.Vars[n] = g.Values[0]
		} else {
			vm.Vars[n] = 0
		}
	}
	vm.RNK = NewRNK(vm)
	vm.AK = NewAutoKernel(vm)
	installGeometryVectors(vm)
	return vm
}

func (v *VM) RunMain() error { _, err := v.call("main", nil); return err }

func (v *VM) call(name string, args []int64) (int64, error) {
	if v.P.StrictCalls {
		// Native UPLF functions take precedence. Do not silently dispatch into
		// the legacy heuristic RNK or its unrelated builtins.
		if v.P.Funcs[name] == nil {
			if b := uplfLiveNumeric(name, args); b.ok {
				return b.v, b.err
			}
			if b := uplfNumeric(name, args); b.ok {
				return b.v, b.err
			}
			if name == "print" || name == "printf" {
				if len(args) != 1 {
					return 0, fmt.Errorf("%s requires one argument", name)
				}
				fmt.Println(args[0])
				return 0, nil
			}
			return 0, fmt.Errorf("undefined native UPLF function %s", name)
		}
	} else if b := v.builtin(name, args); b.ok {
		return b.v, b.err
	}
	f := v.P.Funcs[name]
	if f == nil {
		return 0, fmt.Errorf("undefined function %s", name)
	}
	if v.P.StrictCalls && len(args) != len(f.Params) {
		return 0, fmt.Errorf("%s requires %d arguments, got %d", name, len(f.Params), len(args))
	}
	v.frames = append(v.frames, callFrame{
		locals: map[string]struct{}{},
		old:    map[string]int64{},
		had:    map[string]bool{},
	})
	for i, p := range f.Params {
		if i < len(args) {
			v.declareLocal(p, args[i])
		} else {
			v.declareLocal(p, 0)
		}
	}
	v.Ret = false
	v.R = 0
	err := v.exec(f.Body)
	r := v.R
	v.Ret = false
	v.popFrame()
	return r, err
}

func (v *VM) declareLocal(name string, value int64) {
	if len(v.frames) > 0 {
		fr := &v.frames[len(v.frames)-1]
		if _, exists := fr.locals[name]; !exists {
			fr.locals[name] = struct{}{}
			old, had := v.Vars[name]
			fr.had[name] = had
			if had {
				fr.old[name] = old
			}
		}
	}
	v.Vars[name] = value
}

func (v *VM) popFrame() {
	if len(v.frames) == 0 {
		return
	}
	last := len(v.frames) - 1
	fr := v.frames[last]
	for name := range fr.locals {
		if fr.had[name] {
			v.Vars[name] = fr.old[name]
		} else {
			delete(v.Vars, name)
		}
	}
	v.frames = v.frames[:last]
}

type br struct {
	v   int64
	ok  bool
	err error
}

func (v *VM) builtin(n string, args []int64) br {
	if result := uplfLiveNumeric(n, args); result.ok {
		return result
	}
	if result := uplfNumeric(n, args); result.ok {
		return result
	}
	switch n {
	case "holocron_apply":
		if len(args) != 1 {
			return br{0, true, fmt.Errorf("holocron_apply requires one statement token")}
		}
		v.AK.Boot()
		if v.AK.RuleLogicError != nil {
			return br{0, true, v.AK.RuleLogicError}
		}
		if v.AK.RuleLogic == nil {
			return br{0, true, fmt.Errorf("Holocron unavailable")}
		}
		var facts []HolocronStatement
		if e := json.Unmarshal([]byte(TokenLiteral(args[0])), &facts); e != nil {
			return br{0, true, e}
		}
		result, e := v.AK.RuleLogic.Closure(facts, 10000)
		if e != nil {
			return br{0, true, e}
		}
		raw, e := json.Marshal(result)
		if e != nil {
			return br{0, true, e}
		}
		return br{int64(TokenWord(string(raw))), true, nil}
	case "holocron_transport":
		if len(args) != 1 {
			return br{0, true, fmt.Errorf("holocron_transport requires one clause token")}
		}
		v.AK.Boot()
		if v.AK.ClauseTransportError != nil {
			return br{0, true, v.AK.ClauseTransportError}
		}
		if v.AK.ClauseTransport == nil {
			return br{0, true, fmt.Errorf("Holocron transport unavailable")}
		}
		var clauses []HolocronClause
		if e := json.Unmarshal([]byte(TokenLiteral(args[0])), &clauses); e != nil {
			return br{0, true, e}
		}
		result, e := v.AK.ClauseTransport.Closure(clauses, 10000)
		if e != nil {
			return br{0, true, e}
		}
		raw, e := json.Marshal(result)
		if e != nil {
			return br{0, true, e}
		}
		return br{int64(TokenWord(string(raw))), true, nil}
	case "holocron_rule":
		if len(args) != 1 {
			return br{0, true, fmt.Errorf("holocron_rule requires one operation token")}
		}
		v.AK.Boot()
		if v.AK.ClauseTransportError != nil {
			return br{0, true, v.AK.ClauseTransportError}
		}
		if v.AK.ClauseTransport == nil {
			return br{0, true, fmt.Errorf("Holocron transport unavailable")}
		}
		var q struct {
			Family   string            `json:"family"`
			Name     string            `json:"rule"`
			Clauses  []HolocronClause  `json:"clauses"`
			Bindings map[string]string `json:"bindings"`
		}
		if e := json.Unmarshal([]byte(TokenLiteral(args[0])), &q); e != nil {
			return br{0, true, e}
		}
		result, e := v.AK.ClauseTransport.Apply(q.Family, q.Name, q.Clauses, q.Bindings)
		if e != nil {
			return br{0, true, e}
		}
		raw, e := json.Marshal(result)
		if e != nil {
			return br{0, true, e}
		}
		return br{int64(TokenWord(string(raw))), true, nil}
	case "monochord_transport":
		if len(args) != 1 {
			return br{0, true, fmt.Errorf("monochord_transport requires eight amplitudes")}
		}
		v.AK.Boot()
		if v.AK.MonochordError != nil {
			return br{0, true, v.AK.MonochordError}
		}
		var q struct {
			Real      []float64 `json:"real"`
			Imaginary []float64 `json:"imaginary"`
		}
		if e := json.Unmarshal([]byte(TokenLiteral(args[0])), &q); e != nil {
			return br{0, true, e}
		}
		if len(q.Real) != 8 || len(q.Imaginary) != 8 {
			return br{0, true, fmt.Errorf("expected eight complex amplitudes")}
		}
		var a [8]complex128
		for j := range a {
			if !finite(q.Real[j]) || !finite(q.Imaginary[j]) {
				return br{0, true, fmt.Errorf("nonfinite amplitude")}
			}
			a[j] = complex(q.Real[j], q.Imaginary[j])
		}
		out := v.AK.Monochord.OctatonicTransport(a)
		values := make([]ComplexValue, 8)
		for j, z := range out {
			values[j] = cx(z)
		}
		raw, e := json.Marshal(map[string]any{"amplitudes": values, "closure": v.AK.Monochord.Closure.RatString(), "kappa": v.AK.Monochord.Kappa})
		if e != nil {
			return br{0, true, e}
		}
		return br{int64(TokenWord(string(raw))), true, nil}
	case "holocron_codon_transport":
		if len(args) != 1 {
			return br{0, true, fmt.Errorf("holocron_codon_transport requires one request token")}
		}
		v.AK.Boot()
		if v.AK.SourceMathError != nil || v.AK.SourceMath == nil {
			return br{0, true, fmt.Errorf("Holocron unavailable for codon transport")}
		}
		var q struct {
			K         int       `json:"k"`
			Real      []float64 `json:"real"`
			Imaginary []float64 `json:"imaginary"`
		}
		if e := json.Unmarshal([]byte(TokenLiteral(args[0])), &q); e != nil {
			return br{0, true, e}
		}
		if len(q.Real) != 64 || len(q.Imaginary) != 64 {
			return br{0, true, fmt.Errorf("expected 64 complex codon amplitudes")}
		}
		state := make([]complex128, 64)
		for i := range state {
			state[i] = complex(q.Real[i], q.Imaginary[i])
		}
		out, e := v.AK.SourceMath.CodonTransport(q.K, state)
		if e != nil {
			return br{0, true, e}
		}
		raw, e := json.Marshal(out)
		if e != nil {
			return br{0, true, e}
		}
		return br{int64(TokenWord(string(raw))), true, nil}
	case "holocron_math":
		if len(args) != 1 {
			return br{0, true, fmt.Errorf("holocron_math requires one request token")}
		}
		v.AK.Boot()
		if v.AK.SourceMathError != nil {
			return br{0, true, v.AK.SourceMathError}
		}
		if v.AK.SourceMath == nil {
			return br{0, true, fmt.Errorf("Holocron math unavailable")}
		}
		var q HolocronMathRequest
		if e := json.Unmarshal([]byte(TokenLiteral(args[0])), &q); e != nil {
			return br{0, true, e}
		}
		result, e := v.AK.SourceMath.Eval(q)
		if e != nil {
			return br{0, true, e}
		}
		raw, e := json.Marshal(result)
		if e != nil {
			return br{0, true, e}
		}
		return br{int64(TokenWord(string(raw))), true, nil}
	case "holocron_read":
		if len(args) != 1 {
			return br{0, true, fmt.Errorf("holocron_read requires one operation token")}
		}
		v.AK.Boot()
		if v.AK.ClauseTransportError != nil {
			return br{0, true, v.AK.ClauseTransportError}
		}
		if v.AK.ClauseTransport == nil {
			return br{0, true, fmt.Errorf("Holocron transport unavailable")}
		}
		var q struct {
			Family string   `json:"family"`
			Text   []string `json:"text"`
		}
		if e := json.Unmarshal([]byte(TokenLiteral(args[0])), &q); e != nil {
			return br{0, true, e}
		}
		result, e := v.AK.ClauseTransport.ReadAndTransport(q.Family, q.Text)
		if e != nil {
			return br{0, true, e}
		}
		raw, e := json.Marshal(result)
		if e != nil {
			return br{0, true, e}
		}
		return br{int64(TokenWord(string(raw))), true, nil}
	case "holocron_emit":
		if len(args) != 1 {
			return br{0, true, fmt.Errorf("holocron_emit requires one result token")}
		}
		fmt.Println(TokenLiteral(args[0]))
		return br{args[0], true, nil}
	case "printf", "print":
		if len(args) > 0 {
			fmt.Println(args[0])
		}
		return br{0, true, nil}
	case "dumpvars":
		keys := make([]string, 0, len(v.Vars))
		for k := range v.Vars {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s=%d\n", k, v.Vars[k])
		}
		return br{0, true, nil}
	case "loadctx":
		return br{int64(v.RNK.Load()), true, nil}
	case "rnk":
		nn := v.RNK.Load()
		v.RNK.Run(nn)
		return br{v.RNK.ChecksumAbs(), true, nil}
	case "rnkdump":
		v.RNK.Dump()
		return br{0, true, nil}
	case "emit":
		v.RNK.Emit()
		return br{0, true, nil}
	case "trace":
		v.RNK.TraceDump()
		return br{0, true, nil}
	case "speak":
		return br{0, true, v.AK.VoiceTokens(args)}
	case "rnkdiagnostics":
		v.RNK.Diagnostics()
		return br{0, true, nil}
	case "outword":
		if len(args) > 0 && int(args[0]) >= 0 && int(args[0]) < len(v.RNK.OutWords) {
			return br{v.RNK.OutWords[int(args[0])], true, nil}
		}
		return br{0, true, nil}
	case "checksum":
		return br{v.RNK.ChecksumAbs(), true, nil}
	case "partition_ok":
		return br{boolWord(v.RNK.PartitionOK()), true, nil}
	case "transport_ok":
		return br{boolWord(v.RNK.TransportOK()), true, nil}
	case "holonomy_ok":
		if len(args) > 0 {
			return br{boolWord(v.RNK.HolonomyOK(args[0])), true, nil}
		}
		return br{boolWord(v.RNK.HolonomyAllOK()), true, nil}
	case "energy_ok":
		return br{boolWord(v.RNK.EnergyNonnegative()), true, nil}
	case "partition_error":
		return br{int64(math.Round(v.RNK.PartitionMaxErr() * 1_000_000_000)), true, nil}
	case "transport_error":
		return br{int64(math.Round(v.RNK.TransportMaxErr() * 1_000_000_000)), true, nil}
	case "energy":
		if len(args) >= 2 {
			return br{int64(math.Round(v.RNK.Energy(int(args[0]), int(args[1]), v.RNK.N) * 1_000_000)), true, nil}
		}
		return br{0, true, nil}
	case "resonance":
		x := int64(500000)
		p := int64(2)
		if len(args) > 0 {
			x = args[0]
		}
		if len(args) > 1 {
			p = args[1]
		}
		return br{scaledAUCFloat(aucPrimeResonance(float64(x)/aucScalarScale, int(p))), true, nil}
	case "mirror":
		x := int64(500000)
		p := int64(2)
		if len(args) > 0 {
			x = args[0]
		}
		if len(args) > 1 {
			p = args[1]
		}
		return br{scaledAUCFloat(aucMirror(float64(x)/aucScalarScale, int(p))), true, nil}
	case "transport_step":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{scaledAUCFloat(aucTransportStep(v.AK.aucStep(int(step)))), true, nil}
	case "auc_prime":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(v.AK.aucStep(int(step)).Prime), true, nil}
	case "auc_total_cases":
		v.AK.Boot()
		return br{int64(len(v.AK.AUCUseCases)), true, nil}
	case "auc_case":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(v.AK.aucStep(int(step)).UseCase.ID), true, nil}
	case "auc_sections":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(len(v.AK.aucStep(int(step)).UseCase.HolocronSections)), true, nil}
	case "auc_paths":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(v.AK.aucStep(int(step)).UseCase.HolocronPathCount), true, nil}
	case "auc_terms":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(v.AK.aucStep(int(step)).UseCase.HolocronTermCount), true, nil}
	case "auc_strings":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(v.AK.aucStep(int(step)).UseCase.HolocronStringCount), true, nil}
	case "auc_numbers":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(v.AK.aucStep(int(step)).UseCase.HolocronNumberCount), true, nil}
	case "auc_leaves":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(v.AK.aucStep(int(step)).UseCase.HolocronLeafCount), true, nil}
	case "auc_entries":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(len(v.AK.aucStep(int(step)).UseCase.HolocronEntries)), true, nil}
	case "auc_logic_value":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{scaledAUCFloat(v.AK.aucStep(int(step)).Logic.Value), true, nil}
	case "auc_logic_residual":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{scaledAUCFloat(v.AK.aucStep(int(step)).Logic.Residual), true, nil}
	case "auc_logic_pass":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		if v.AK.aucStep(int(step)).Logic.Passed {
			return br{1, true, nil}
		}
		return br{0, true, nil}
	case "auc_logic_token":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(TokenWord(" " + v.AK.aucStep(int(step)).Logic.Handler)), true, nil}
	case "auc_logic_formula_token":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(TokenWord(" " + v.AK.aucStep(int(step)).Logic.Formula)), true, nil}
	case "auc_title_token":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(TokenWord(" " + v.AK.aucStep(int(step)).UseCase.Title)), true, nil}
	case "auc_section_token":
		step := int64(1)
		section := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		if len(args) > 1 && args[1] > 0 {
			section = args[1]
		}
		sections := v.AK.aucStep(int(step)).UseCase.HolocronSections
		if section >= 1 && section <= int64(len(sections)) {
			return br{int64(TokenWord(" " + sections[section-1])), true, nil}
		}
		return br{0, true, nil}
	case "auc_entry_path_token":
		step := int64(1)
		entry := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		if len(args) > 1 && args[1] > 0 {
			entry = args[1]
		}
		return br{int64(TokenWord(" " + v.AK.aucEntry(int(step), int(entry)).Path)), true, nil}
	case "auc_entry_value_token":
		step := int64(1)
		entry := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		if len(args) > 1 && args[1] > 0 {
			entry = args[1]
		}
		return br{int64(TokenWord(" " + v.AK.aucEntry(int(step), int(entry)).Value)), true, nil}
	case "prime_binding":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{scaledAUCFloat(v.AK.aucStep(int(step)).PrimeBinding), true, nil}
	case "phase_threshold":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{scaledAUCFloat(v.AK.aucStep(int(step)).PhaseThreshold), true, nil}
	case "binary_pattern_bits":
		step := int64(1)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		return br{int64(len(v.AK.aucStep(int(step)).BinaryPattern)), true, nil}
	case "final_cascade":
		v.AK.Boot()
		return br{scaledAUCFloat(v.AK.AUCHolocron.FinalCascade), true, nil}
	case "auc_unity_error":
		step := int64(1)
		x := int64(500000)
		if len(args) > 0 && args[0] > 0 {
			step = args[0]
		}
		if len(args) > 1 {
			x = args[1]
		}
		return br{scaledAUCFloat(aucScalarTransport(float64(x)/aucScalarScale, v.AK.aucStep(int(step))).UnityError), true, nil}
	case "pinch_ok":
		v.AK.Boot()
		return br{boolWord(v.AK.AUCPinch.Integrated), true, nil}
	case "pinch_energy":
		v.AK.Boot()
		return br{scaledAUCFloat(v.AK.AUCPinch.CriticalEnergy), true, nil}
	case "pinch_triad_product":
		v.AK.Boot()
		return br{scaledAUCFloat(v.AK.AUCPinch.TriadProduct), true, nil}
	case "pinch_gap_gate":
		v.AK.Boot()
		return br{scaledAUCFloat(v.AK.AUCPinch.GapTwoGate), true, nil}
	case "pinch_auc19":
		v.AK.Boot()
		return br{boolWord(v.AK.AUCPinch.AUC19Bridge), true, nil}
	case "pinch_wolf":
		v.AK.Boot()
		return br{scaledAUCFloat(v.AK.AUCPinch.WolfResidue), true, nil}
	case "pinch_step_ok":
		return br{boolWord(v.lastAutoStepPinch().Integrated), true, nil}
	case "pinch_step_energy":
		return br{scaledAUCFloat(v.lastAutoStepPinch().CriticalEnergy), true, nil}
	case "pinch_draw":
		idx := int64(0)
		if len(args) > 0 && args[0] > 0 {
			idx = args[0]
		}
		return br{scaledAUCFloat(v.lastAutoChoice(idx).Pinch), true, nil}
	case "pinch_word":
		idx := int64(0)
		if len(args) > 0 && args[0] > 0 {
			idx = args[0]
		}
		return br{v.lastAutoChoice(idx).Word, true, nil}
	case "geometry_ok":
		return br{boolWord(geometryOK()), true, nil}
	case "geometry_column":
		pMod := int64(0)
		qMod := int64(0)
		if len(args) > 0 {
			pMod = args[0]
		}
		if len(args) > 1 {
			qMod = args[1]
		}
		return br{geometryColumn(pMod, qMod), true, nil}
	case "geometry_column_for_p":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{geometryColumnForP(p), true, nil}
	case "geometry_column_start":
		column := int64(0)
		if len(args) > 0 {
			column = args[0]
		}
		return br{geometryColumnStart(column), true, nil}
	case "geometry_column_end":
		column := int64(0)
		if len(args) > 0 {
			column = args[0]
		}
		return br{geometryColumnEnd(column), true, nil}
	case "geometry_pair_q":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{geometryPairQ(p), true, nil}
	case "geometry_pair_ok":
		p := int64(0)
		q := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		if len(args) > 1 {
			q = args[1]
		}
		return br{boolWord(geometryPairOK(p, q)), true, nil}
	case "geometry_direct_p":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{geometryDirectP(n), true, nil}
	case "geometry_direct_q":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{geometryDirectQ(n), true, nil}
	case "geometry_direct_column":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{geometryDirectColumn(n), true, nil}
	case "geometry_direct_pocket":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{geometryDirectPocket(n), true, nil}
	case "geometry_direct_ok":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{boolWord(geometryDirectOK(n)), true, nil}
	case "geometry_metric_ok":
		column := int64(0)
		pMod := int64(0)
		qMod := int64(0)
		if len(args) > 0 {
			column = args[0]
		}
		if len(args) > 1 {
			pMod = args[1]
		}
		if len(args) > 2 {
			qMod = args[2]
		}
		return br{boolWord(geometryMetricOK(column, pMod, qMod)), true, nil}
	case "geometry_prefilter_prime_count":
		return br{geometryPrefilterPrimeCount(), true, nil}
	case "geometry_prefilter_p_blocker":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{geometryPrefilterPBlocker(p), true, nil}
	case "geometry_prefilter_q_blocker":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{geometryPrefilterQBlocker(p), true, nil}
	case "geometry_prefilter_clear":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{boolWord(geometryPrefilterClear(p)), true, nil}
	case "geometry_engine_tap_count":
		return br{geometryEngineTapCount(), true, nil}
	case "geometry_engine_prime_at":
		index := int64(0)
		if len(args) > 0 {
			index = args[0]
		}
		return br{geometryEnginePrimeAt(index), true, nil}
	case "geometry_engine_stride":
		return br{geometryEngineStride(), true, nil}
	case "geometry_engine_window_half":
		return br{geometryEngineWindowHalf(), true, nil}
	case "geometry_engine_window_width":
		return br{geometryEngineWindowWidth(), true, nil}
	case "geometry_engine_gap_steps":
		return br{geometryEngineGapSteps(), true, nil}
	case "geometry_engine_base_n":
		bits := int64(16)
		if len(args) > 0 {
			bits = args[0]
		}
		return br{geometryEngineBaseN(bits), true, nil}
	case "geometry_engine_n_for_window":
		bits := int64(16)
		window := int64(0)
		offset := int64(0)
		if len(args) > 0 {
			bits = args[0]
		}
		if len(args) > 1 {
			window = args[1]
		}
		if len(args) > 2 {
			offset = args[2]
		}
		return br{geometryEngineNForWindow(bits, window, offset), true, nil}
	case "geometry_engine_phase":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{geometryPhaseScaledForN(n), true, nil}
	case "geometry_engine_p_for_n":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{geometryEnginePForN(n), true, nil}
	case "geometry_engine_q_for_n":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{geometryEngineQForN(n), true, nil}
	case "geometry_engine_column_for_n":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{geometryEngineColumnForN(n), true, nil}
	case "geometry_engine_prefilter_p_blocker":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{geometryEnginePrefilterPBlocker(p), true, nil}
	case "geometry_engine_prefilter_q_blocker":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{geometryEnginePrefilterQBlocker(p), true, nil}
	case "geometry_engine_prefilter_clear":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{boolWord(geometryEnginePrefilterClear(p)), true, nil}
	case "geometry_mr_degree":
		n := int64(0)
		base := int64(2)
		if len(args) > 0 {
			n = args[0]
		}
		if len(args) > 1 {
			base = args[1]
		}
		return br{boolWord(geometryMillerRabinBaseOK(n, base)), true, nil}
	case "geometry_mr_vouch":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{boolWord(geometryMillerRabinVouched(n)), true, nil}
	case "geometry_twin_vouch":
		p := int64(0)
		if len(args) > 0 {
			p = args[0]
		}
		return br{boolWord(geometryTwinVouched(p)), true, nil}
	case "geometry_carrier_ok":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		return br{boolWord(geometryCarrierOK(n)), true, nil}
	case "geometry_coherence_nominate":
		center := int64(0)
		if len(args) > 0 {
			center = args[0]
		}
		return br{geometryCoherenceNominate(center), true, nil}
	case "codon_dim":
		return br{geometryCodonDim, true, nil}
	case "codon_null":
		return br{geometryCodonNull, true, nil}
	case "codon_rho":
		prime := int64(2)
		if len(args) > 0 {
			prime = args[0]
		}
		return br{geometryCodonRho(prime), true, nil}
	case "codon_prime":
		index := int64(0)
		if len(args) > 0 {
			index = args[0]
		}
		return br{geometryCodonPrime(index), true, nil}
	case "codon_index":
		b1 := int64(2)
		b2 := int64(2)
		b3 := int64(2)
		if len(args) > 0 {
			b1 = args[0]
		}
		if len(args) > 1 {
			b2 = args[1]
		}
		if len(args) > 2 {
			b3 = args[2]
		}
		return br{geometryCodonIndex(b1, b2, b3), true, nil}
	case "codon_x":
		prime := int64(2)
		if len(args) > 0 {
			prime = args[0]
		}
		return br{geometryCodonX(prime), true, nil}
	case "codon_xpow":
		prime := int64(2)
		power := int64(0)
		if len(args) > 0 {
			prime = args[0]
		}
		if len(args) > 1 {
			power = args[1]
		}
		return br{geometryCodonXPow(prime, power), true, nil}
	case "codon_wolf_step":
		step := int64(1)
		if len(args) > 0 {
			step = args[0]
		}
		return br{boolWord(geometryCodonWolfStep(step)), true, nil}
	case "codon_wolf_from_m":
		m := int64(0)
		if len(args) > 0 {
			m = args[0]
		}
		return br{geometryCodonWolfFromM(m), true, nil}
	case "codon_transport_step":
		step := int64(1)
		if len(args) > 0 {
			step = args[0]
		}
		return br{v.AK.codonTransportStepScaled(int(step)), true, nil}
	case "codon_spectrum":
		v.AK.Boot()
		return br{int64(v.AK.AUCHolocron.Codon.Spectrum), true, nil}
	case "codon_wolf_zero_modes":
		v.AK.Boot()
		return br{int64(v.AK.AUCHolocron.Codon.WolfZeroModes), true, nil}
	case "codon_tadpole":
		v.AK.Boot()
		return br{int64(v.AK.AUCHolocron.Codon.Tadpole), true, nil}
	case "codon_phase":
		index := int64(0)
		if len(args) > 0 {
			index = args[0]
		}
		v.AK.Boot()
		phases := v.AK.AUCHolocron.Codon.PhaseExponents
		if len(phases) > 0 {
			return br{scaledAUCFloat(geometryAtFloat(phases, index)), true, nil}
		}
		return br{geometryCodonPhaseScaled(index), true, nil}
	case "geometry_pocket":
		value := int64(0)
		if len(args) > 0 {
			value = args[0]
		}
		return br{geometryPocket(value), true, nil}
	case "geometry_pocket_for_k_column":
		k := int64(0)
		column := int64(0)
		if len(args) > 0 {
			k = args[0]
		}
		if len(args) > 1 {
			column = args[1]
		}
		return br{geometryPocketForKColumn(k, column), true, nil}
	case "geometry_modal_vertex":
		index := int64(0)
		if len(args) > 0 {
			index = args[0]
		}
		return br{geometryModalVertex(index), true, nil}
	case "geometry_modal_step":
		index := int64(0)
		if len(args) > 0 {
			index = args[0]
		}
		return br{geometryModalStep(index), true, nil}
	case "geometry_wolf_lock":
		index := int64(0)
		if len(args) > 0 {
			index = args[0]
		}
		return br{geometryWolfLockValue(index), true, nil}
	case "geometry_wolf_locked":
		value := int64(0)
		if len(args) > 0 {
			value = args[0]
		}
		return br{boolWord(geometryWolfLocked(value)), true, nil}
	case "geometry_step_n":
		return br{v.lastAutoStepGeometry(argIndex(args)).N, true, nil}
	case "geometry_step_p":
		return br{v.lastAutoStepGeometry(argIndex(args)).P, true, nil}
	case "geometry_step_q":
		return br{v.lastAutoStepGeometry(argIndex(args)).Q, true, nil}
	case "geometry_step_column":
		return br{v.lastAutoStepGeometry(argIndex(args)).Column, true, nil}
	case "geometry_step_pocket":
		return br{v.lastAutoStepGeometry(argIndex(args)).Pocket, true, nil}
	case "geometry_step_phase":
		return br{v.lastAutoStepGeometry(argIndex(args)).PhaseScaled, true, nil}
	case "geometry_step_modal":
		return br{v.lastAutoStepGeometry(argIndex(args)).ModalVertex, true, nil}
	case "geometry_step_codon":
		return br{v.lastAutoStepGeometry(argIndex(args)).Codon, true, nil}
	case "geometry_step_wolf":
		return br{boolWord(v.lastAutoStepGeometry(argIndex(args)).Wolf), true, nil}
	case "geometry_step_transport":
		return br{v.lastAutoStepGeometry(argIndex(args)).TransportScaled, true, nil}
	case "geometry_step_holonomy":
		return br{v.lastAutoStepGeometry(argIndex(args)).HolonomyScaled, true, nil}
	case "geometry_step_denominator":
		return br{v.lastAutoStepGeometry(argIndex(args)).Denominator, true, nil}
	case "geometry_step_engine_clear":
		return br{boolWord(v.lastAutoStepGeometry(argIndex(args)).EngineClear), true, nil}
	case "geometry_step_mr":
		return br{boolWord(v.lastAutoStepGeometry(argIndex(args)).MRVouched), true, nil}
	case "geometry_step_twin":
		return br{boolWord(v.lastAutoStepGeometry(argIndex(args)).TwinVouched), true, nil}
	case "geometry_step_voucher_depth":
		return br{v.lastAutoStepGeometry(argIndex(args)).VoucherDepth, true, nil}
	case "geometry_step_spectrum":
		return br{v.lastAutoStepGeometry(argIndex(args)).Spectrum, true, nil}
	case "ptc_rows":
		return br{geometryTorusRows, true, nil}
	case "ptc_cols":
		return br{geometryTorusCols, true, nil}
	case "ptc_cells":
		return br{geometryTorusCells, true, nil}
	case "ptc_flat_cutoff":
		return br{geometryPrimeTime.FlatCutoff, true, nil}
	case "ptc_r_cells":
		return br{geometryPrimeTime.RCells, true, nil}
	case "ptc_c_cells":
		return br{geometryPrimeTime.CCells, true, nil}
	case "ptc_oct_cells":
		return br{geometryPrimeTime.OctCells, true, nil}
	case "ptc_gamma_cells":
		return br{geometryPrimeTime.GammaCells, true, nil}
	case "ptc_edge_cells":
		return br{geometryPrimeTime.EdgeCells, true, nil}
	case "ptc_kernel_cells":
		return br{geometryPrimeTime.KernelCells, true, nil}
	case "ptc_prime_events":
		return br{geometryPrimeTime.PrimeEvents, true, nil}
	case "ptc_cell_prime":
		u, w := ptcArgs(args)
		return br{geometryPrimeTimeCellPrime(u, w), true, nil}
	case "ptc_cell_flat":
		u, w := ptcArgs(args)
		return br{geometryPrimeTimeCellFlat(u, w), true, nil}
	case "ptc_cell_twin":
		u, w := ptcArgs(args)
		return br{geometryPrimeTimeCellTwin(u, w), true, nil}
	case "ptc_rail":
		u, w := ptcArgs(args)
		return br{boolWord(geometryPrimeTimeRail(u, w)), true, nil}
	case "ptc_corridor":
		u, w := ptcArgs(args)
		return br{boolWord(geometryPrimeTimeCorridor(u, w)), true, nil}
	case "ptc_octatonic":
		u, w := ptcArgs(args)
		return br{boolWord(geometryPrimeTimeOctatonic(u, w)), true, nil}
	case "ptc_gamma":
		u, w := ptcArgs(args)
		return br{boolWord(geometryPrimeTimeGamma(u, w)), true, nil}
	case "ptc_edge":
		u, w := ptcArgs(args)
		return br{boolWord(geometryPrimeTimeEdge(u, w)), true, nil}
	case "ptc_kernel":
		u, w := ptcArgs(args)
		return br{boolWord(geometryPrimeTimeKernel(u, w)), true, nil}
	case "ptc_prime_coded":
		u, w := ptcArgs(args)
		return br{boolWord(geometryPrimeTimePrimeCoded(u, w)), true, nil}
	case "ptc_flow_u":
		u, _, step := ptcFlowArgs(args)
		return br{geometryPrimeTimeFlowU(u, step), true, nil}
	case "ptc_flow_v":
		_, w, step := ptcFlowArgs(args)
		return br{geometryPrimeTimeFlowVScaled(w, step), true, nil}
	case "ptc_recurrence_gap":
		u, w := ptcArgs(args)
		return br{geometryPrimeTimeRecurrenceGap(u, w), true, nil}
	case "ptc_ok":
		return br{boolWord(geometryPrimeTimeOK()), true, nil}
	case "ptc_voice":
		u, w, step := ptcFlowArgs(args)
		v.primeTimeVoice(u, w, step)
		return br{boolWord(geometryPrimeTimeOK()), true, nil}
	case "geometry_step_torus_u":
		return br{v.lastAutoStepGeometry(argIndex(args)).TorusU, true, nil}
	case "geometry_step_torus_v":
		return br{v.lastAutoStepGeometry(argIndex(args)).TorusV, true, nil}
	case "geometry_step_corridor":
		return br{boolWord(v.lastAutoStepGeometry(argIndex(args)).Corridor), true, nil}
	case "geometry_step_gamma":
		return br{boolWord(v.lastAutoStepGeometry(argIndex(args)).Gamma), true, nil}
	case "geometry_step_kernel":
		return br{boolWord(v.lastAutoStepGeometry(argIndex(args)).Kernel), true, nil}
	case "geometry_step_prime_coded":
		return br{boolWord(v.lastAutoStepGeometry(argIndex(args)).PrimeCoded), true, nil}
	case "geometry_step_recurrence_gap":
		return br{v.lastAutoStepGeometry(argIndex(args)).RecurrenceGap, true, nil}
	case "geometry_voice":
		v.geometryVoice()
		return br{boolWord(geometryOK()), true, nil}
	case "geometry_metric_voice":
		column := int64(0)
		pMod := int64(0)
		qMod := int64(0)
		steps := int64(0)
		prefilter := int64(0)
		if len(args) > 0 {
			column = args[0]
		}
		if len(args) > 1 {
			pMod = args[1]
		}
		if len(args) > 2 {
			qMod = args[2]
		}
		if len(args) > 3 {
			steps = args[3]
		}
		if len(args) > 4 {
			prefilter = args[4]
		}
		v.geometryMetricVoice(column, pMod, qMod, steps, prefilter)
		return br{boolWord(geometryMetricOK(column, pMod, qMod)), true, nil}
	case "geometry_carrier_voice":
		n := int64(0)
		if len(args) > 0 {
			n = args[0]
		}
		v.geometryCarrierVoice(n)
		return br{boolWord(geometryCarrierOK(n)), true, nil}
	case "wolf":
		return br{scaledAUCFloat(v.AK.Wolf), true, nil}
	case "boot", "autoboot", "boot_auc", "aucboot":
		return br{int64(v.AK.Boot()), true, nil}
	case "autostep":
		return br{v.AK.Step(), true, nil}
	case "autorun", "kernel":
		steps := int64(5)
		if len(args) > 0 && args[0] > 0 {
			steps = args[0]
		}
		return br{v.AK.Run(int(steps)), true, nil}
	case "autovoice", "kernelvoice":
		return br{0, true, v.AK.VoiceTokens(args)}
	case "autodiagnostics":
		v.AK.Diagnostics()
		return br{0, true, nil}
	case "autostate":
		v.AK.State()
		return br{0, true, nil}
	}
	return br{}
}

func (v *VM) lastAutoStepPinch() AUCPinchCarrier {
	v.AK.Boot()
	if len(v.AK.Steps) == 0 {
		return v.AK.AUCPinch
	}
	return v.AK.Steps[len(v.AK.Steps)-1].Pinch
}

func (v *VM) lastAutoChoice(idx int64) DrawChoice {
	v.AK.Boot()
	if len(v.AK.Steps) == 0 {
		v.AK.Step()
	}
	if len(v.AK.Steps) == 0 {
		return DrawChoice{}
	}
	choices := v.AK.Steps[len(v.AK.Steps)-1].Best
	if len(choices) == 0 {
		return DrawChoice{}
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= int64(len(choices)) {
		idx = int64(len(choices) - 1)
	}
	return choices[idx]
}

func argIndex(args []int64) int64 {
	if len(args) > 0 && args[0] > 0 {
		return args[0]
	}
	return 0
}

func ptcArgs(args []int64) (int64, int64) {
	u := int64(5)
	w := int64(11)
	if len(args) > 0 {
		u = args[0]
	}
	if len(args) > 1 {
		w = args[1]
	}
	return u, w
}

func ptcFlowArgs(args []int64) (int64, int64, int64) {
	u, w := ptcArgs(args)
	step := int64(1)
	if len(args) > 2 {
		step = args[2]
	}
	return u, w, step
}

func (v *VM) lastAutoStepGeometry(idx int64) GeometryCarrierState {
	v.AK.Boot()
	if len(v.AK.Steps) == 0 {
		v.AK.Step()
	}
	if len(v.AK.Steps) == 0 {
		return GeometryCarrierState{}
	}
	geometry := v.AK.Steps[len(v.AK.Steps)-1].Geometry
	if len(geometry) == 0 {
		return GeometryCarrierState{}
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= int64(len(geometry)) {
		idx = int64(len(geometry) - 1)
	}
	return geometry[idx]
}

func boolWord(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func (v *VM) exec(s Stmt) error {
	if v.Ret {
		return nil
	}
	switch x := s.(type) {
	case Block:
		for _, s := range x {
			if err := v.exec(s); err != nil {
				return err
			}
			if v.Ret {
				return nil
			}
		}
		return nil
	case Return:
		r, err := v.eval(x.X)
		if err != nil {
			return err
		}
		v.Ret = true
		v.R = r
		return nil
	case ExprStmt:
		_, err := v.eval(x.X)
		return err
	case While:
		guard := 0
		for {
			c, err := v.eval(x.Cond)
			if err != nil {
				return err
			}
			if c == 0 {
				return nil
			}
			if err := v.exec(x.Body); err != nil {
				return err
			}
			if v.Ret {
				return nil
			}
			guard++
			if guard > 1000000 {
				return errors.New("loop guard tripped")
			}
		}
	case If:
		c, err := v.eval(x.Cond)
		if err != nil {
			return err
		}
		if c != 0 {
			return v.exec(x.Then)
		}
		return v.exec(x.Else)
	case Auto:
		for _, n := range x.Names {
			v.declareLocal(n, 0)
		}
		return nil
	case Extrn:
		return nil
	}
	return fmt.Errorf("bad stmt")
}

func (v *VM) eval(e Expr) (int64, error) {
	switch x := e.(type) {
	case Num:
		return x.V, nil
	case Name:
		if val, ok := v.Vars[x.S]; ok {
			return val, nil
		}
		if vec, ok := v.Vecs[x.S]; ok && len(vec) > 0 {
			return vec[0], nil
		}
		return 0, fmt.Errorf("undefined variable %s", x.S)
	case Binary:
		a, err := v.eval(x.L)
		if err != nil {
			return 0, err
		}
		b, err := v.eval(x.R)
		if err != nil {
			return 0, err
		}
		switch x.Op {
		case "+":
			return a + b, nil
		case "-":
			return a - b, nil
		case "*":
			return a * b, nil
		case "/":
			if b == 0 {
				return 0, fmt.Errorf("divide by zero")
			}
			return a / b, nil
		case "%":
			if b == 0 {
				return 0, fmt.Errorf("mod by zero")
			}
			return a % b, nil
		case "==":
			return boolWord(a == b), nil
		case "!=":
			return boolWord(a != b), nil
		case "<":
			return boolWord(a < b), nil
		case ">":
			return boolWord(a > b), nil
		case "<=":
			return boolWord(a <= b), nil
		case ">=":
			return boolWord(a >= b), nil
		}
	case Unary:
		a, err := v.eval(x.X)
		if err != nil {
			return 0, err
		}
		if x.Op == "-" {
			return -a, nil
		}
		if x.Op == "!" {
			return boolWord(a == 0), nil
		}
	case Assign:
		r, err := v.eval(x.R)
		if err != nil {
			return 0, err
		}
		return r, v.assign(x.L, r)
	case Call:
		var args []int64
		for _, a := range x.Args {
			r, err := v.eval(a)
			if err != nil {
				return 0, err
			}
			args = append(args, r)
		}
		return v.call(x.Fn, args)
	case Index:
		arr, ok := x.X.(Name)
		if !ok {
			return 0, fmt.Errorf("index base must be name")
		}
		i, err := v.eval(x.I)
		if err != nil {
			return 0, err
		}
		vv := v.Vecs[arr.S]
		if int(i) < 0 || int(i) >= len(vv) {
			return 0, fmt.Errorf("index out of range %s[%d]", arr.S, i)
		}
		return vv[i], nil
	case Post:
		old, err := v.eval(x.X)
		if err != nil {
			return 0, err
		}
		if x.Op == "++" {
			if err := v.assign(x.X, old+1); err != nil {
				return 0, err
			}
			return old, nil
		}
	}
	return 0, fmt.Errorf("bad expr")
}

func (v *VM) assign(e Expr, r int64) error {
	switch x := e.(type) {
	case Name:
		if _, ok := v.Vars[x.S]; !ok {
			return fmt.Errorf("undefined variable %s", x.S)
		}
		v.Vars[x.S] = r
		return nil
	case Index:
		arr, ok := x.X.(Name)
		if !ok {
			return fmt.Errorf("index base must be name")
		}
		i, err := v.eval(x.I)
		if err != nil {
			return err
		}
		vv, ok := v.Vecs[arr.S]
		if !ok {
			return fmt.Errorf("undefined vector %s", arr.S)
		}
		if int(i) < 0 || int(i) >= len(vv) {
			return fmt.Errorf("index out of range %s[%d]", arr.S, i)
		}
		vv[i] = r
		v.Vecs[arr.S] = vv
		return nil
	}
	return fmt.Errorf("bad assignment")
}

type RNKTrace struct {
	T       int
	InWord  int64
	OutWord int64
	P       int64
	Sector  int64
	Z       int
	Branch  int
	E       []float64
	A       []float64
	ExactA  []string
	Paths   [5]float64
}

// RNK is the B++ resonance-normalized kernel executed over token machine words.
type RNK struct {
	vm                     *VM
	Dim, Fanout, Window    int
	N                      int
	Radix                  int64
	Eps, L1, L2, L3        float64
	AExp, BExp             int
	X, H, T, Out           [][]float64
	Drive, Intensity, Gate []float64
	E, A                   []float64
	CymY, CymPrev          []float64
	InWords, OutWords      []int64
	Steps                  []RNKTrace
	LastPartitionErr       float64
	LastTransportErr       float64
	LastEnergySum          float64
}

func NewRNK(vm *VM) *RNK {
	return &RNK{vm: vm, Dim: 8, Fanout: 4, Window: 8, Radix: 2, Eps: 1e-9, L1: 1, L2: 0.5, L3: 0.25, AExp: 1, BExp: 1}
}

func (r *RNK) scalar(name string, def float64) float64 {
	if x, ok := r.vm.Vars[name]; ok {
		return float64(x) / 1_000_000.0
	}
	return def
}
func (r *RNK) intval(name string, def int) int {
	if x, ok := r.vm.Vars[name]; ok && x > 0 {
		return int(x)
	}
	return def
}
func (r *RNK) cfg() {
	r.Dim = r.intval("dim", r.Dim)
	if r.Dim < 2 {
		r.Dim = 2
	}
	if r.Dim%2 == 1 {
		r.Dim++
	}
	r.Fanout = r.intval("fanout", r.Fanout)
	if r.Fanout < 1 {
		r.Fanout = 1
	}
	r.Window = r.intval("window", r.Window)
	if r.Window < 1 {
		r.Window = 1
	}
	if x, ok := r.vm.Vars["radix"]; ok && x > 1 {
		r.Radix = x
	}
	r.Eps = r.scalar("eps", r.Eps)
	if r.Eps <= 0 {
		r.Eps = 1e-9
	}
	r.L1 = r.scalar("lambda1", r.L1)
	r.L2 = r.scalar("lambda2", r.L2)
	r.L3 = r.scalar("lambda3", r.L3)
	r.AExp = r.intval("aexp", r.AExp)
	r.BExp = r.intval("bexp", r.BExp)
}

func (r *RNK) Load() int {
	r.cfg()
	ctx := r.vm.Vecs["ctx"]
	n := 0
	for n < len(ctx) && ctx[n] != 0 {
		n++
	}
	r.N = n
	r.InWords = append([]int64(nil), ctx[:n]...)
	r.OutWords = make([]int64, n)
	r.Steps = nil
	r.X = mat(n, r.Dim)
	r.H = mat(n, r.Dim)
	r.T = mat(n, r.Dim)
	r.Out = mat(n, r.Dim)
	r.Drive = make([]float64, n)
	r.Intensity = make([]float64, n)
	r.Gate = make([]float64, n)
	channels := r.intval("channels", 4)
	if channels < 1 {
		channels = 1
	}
	r.CymY = make([]float64, channels)
	r.CymPrev = make([]float64, channels)
	for i := 0; i < n; i++ {
		r.X[i] = r.wordVec(uint64(ctx[i]))
	}
	return n
}
func mat(n, d int) [][]float64 {
	m := make([][]float64, n)
	for i := range m {
		m[i] = make([]float64, d)
	}
	return m
}

func (r *RNK) wordVec(w uint64) []float64 {
	out := make([]float64, r.Dim)
	x := w
	for i := 0; i < r.Dim; i++ {
		x += 0x9e3779b97f4a7c15 + uint64(i)*0x100000001b3
		z := x
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z ^= z >> 31
		out[i] = float64(int64(z%2000001)-1000000) / 1000000.0
	}
	return out
}
func fwht(v []float64) []float64 {
	a := append([]float64(nil), v...)
	for h := 1; h < len(a); h *= 2 {
		for i := 0; i < len(a); i += h * 2 {
			for j := i; j < i+h && j+h < len(a); j++ {
				x, y := a[j], a[j+h]
				a[j] = x + y
				a[j+h] = x - y
			}
		}
	}
	s := math.Sqrt(float64(len(a)))
	for i := range a {
		a[i] /= s
	}
	return a
}
func dot(a, b []float64) float64 {
	var s float64
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}
func linf(a []float64) float64 {
	var m float64
	for _, x := range a {
		if math.Abs(x) > m {
			m = math.Abs(x)
		}
	}
	return m
}
func addf(a, b []float64) []float64 {
	o := make([]float64, len(a))
	for i := range a {
		o[i] = a[i] + b[i]
	}
	return o
}
func subf(a, b []float64) []float64 {
	o := make([]float64, len(a))
	for i := range a {
		o[i] = a[i] - b[i]
	}
	return o
}
func mulf(a, b []float64) []float64 {
	o := make([]float64, len(a))
	for i := range a {
		o[i] = a[i] * b[i]
	}
	return o
}
func scalef(s float64, a []float64) []float64 {
	o := make([]float64, len(a))
	for i := range a {
		o[i] = s * a[i]
	}
	return o
}
func sign(x float64) float64 {
	if x < 0 {
		return -1
	}
	if x > 0 {
		return 1
	}
	return 0
}

func (r *RNK) invariants() {
	split := r.intval("splitp", r.Dim/2)
	if split <= 0 || split >= r.Dim {
		split = r.Dim / 2
	}
	for i := 0; i < r.N; i++ {
		z := fwht(r.X[i])
		var mh, mt float64
		for j := 0; j < r.Dim; j++ {
			if j < split {
				r.H[i][j] = z[j]
				if math.Abs(z[j]) > mh {
					mh = math.Abs(z[j])
				}
			} else {
				r.T[i][j] = z[j]
				if math.Abs(z[j]) > mt {
					mt = math.Abs(z[j])
				}
			}
		}
		u := r.L1*mh + r.L2*(mh-mt) + r.L3*(mh-2*mt)
		g := math.Tanh(u)
		r.Drive[i] = u
		r.Intensity[i] = g * g
		if dot(r.H[i], r.T[i]) >= 0 {
			r.Gate[i] = 1
		} else {
			r.Gate[i] = 0
		}
	}
}

func clean(v []int64) []int64 {
	out := []int64{}
	for _, x := range v {
		if x == 0 {
			break
		}
		out = append(out, x)
	}
	return out
}
func hasInt(v []int64, x int64) bool {
	for _, y := range clean(v) {
		if y == x {
			return true
		}
	}
	return false
}
func (r *RNK) railp(p int64) bool {
	if len(clean(r.vm.Vecs["torsion"])) > 0 {
		if hasInt(r.vm.Vecs["torsion"], p) {
			return true
		}
	} else if p == 2 || p == 3 || p == 5 || p == 7 || p == 11 {
		return true
	}
	if rr := clean(r.vm.Vecs["rail6"]); len(rr) > 0 {
		if !hasInt(rr, p%6) {
			return false
		}
	} else if !(p%6 == 1 || p%6 == 5) {
		return false
	}
	if rr := clean(r.vm.Vecs["rail12"]); len(rr) > 0 {
		if !hasInt(rr, p%12) {
			return false
		}
	} else {
		r12 := p % 12
		if !(r12 == 1 || r12 == 5 || r12 == 7 || r12 == 11) {
			return false
		}
	}
	if rr := clean(r.vm.Vecs["rail24"]); len(rr) > 0 {
		if !hasInt(rr, p%24) {
			return false
		}
	} else {
		r24 := p % 24
		if !(r24 == 1 || r24 == 5 || r24 == 7 || r24 == 11 || r24 == 13 || r24 == 17 || r24 == 19 || r24 == 23) {
			return false
		}
	}
	return true
}
func powmod64(a, n, p int64) int64 {
	if p <= 1 {
		return 0
	}
	r := int64(1)
	b := a % p
	for n > 0 {
		if n&1 == 1 {
			r = (r * b) % p
		}
		b = (b * b) % p
		n >>= 1
	}
	return r
}
func (r *RNK) ord(p int64) int64 {
	if p <= 1 || gcd64(r.Radix, p) != 1 {
		return 1
	}
	for n := int64(1); n < 10000; n++ {
		if powmod64(r.Radix, n, p) == 1 {
			return n
		}
	}
	return 1
}
func gcd64(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

type d4mat [4]int // [a b c d]
func matOfCode(code int) d4mat {
	rot := code & 3
	ref := (code >> 2) & 1
	mats := []d4mat{{1, 0, 0, 1}, {0, -1, 1, 0}, {-1, 0, 0, -1}, {0, 1, -1, 0}}
	m := mats[rot]
	if ref == 1 {
		m[1] = -m[1]
		m[3] = -m[3]
	}
	return m
}
func codeOfMat(m d4mat) int {
	for c := 0; c < 8; c++ {
		if matOfCode(c) == m {
			return c
		}
	}
	return 0
}
func mulMat(a, b d4mat) d4mat {
	return d4mat{a[0]*b[0] + a[1]*b[2], a[0]*b[1] + a[1]*b[3], a[2]*b[0] + a[3]*b[2], a[2]*b[1] + a[3]*b[3]}
}
func invMat(a d4mat) d4mat                 { return d4mat{a[0], a[2], a[1], a[3]} }
func openTheta(p int64, sector, k int) int { return int((p + int64(3*sector) + int64(2*k) + 1) & 7) }
func (r *RNK) theta(p int64, t, k int) int {
	L := int(r.ord(p))
	if L < 1 {
		L = 1
	}
	s := t % L
	if s < L-1 {
		return openTheta(p, s, k)
	}
	prod := d4mat{1, 0, 0, 1}
	for i := 0; i < L-1; i++ {
		prod = mulMat(matOfCode(openTheta(p, i, k)), prod)
	}
	return codeOfMat(invMat(prod))
}
func zact(code int, v []float64) []float64 {
	m := matOfCode(code)
	out := make([]float64, len(v))
	for i := 0; i < len(v); i += 2 {
		x := v[i]
		y := 0.0
		if i+1 < len(v) {
			y = v[i+1]
		}
		out[i] = float64(m[0])*x + float64(m[1])*y
		if i+1 < len(v) {
			out[i+1] = float64(m[2])*x + float64(m[3])*y
		}
	}
	return out
}
func rotpair(v []float64, ang float64) []float64 {
	out := make([]float64, len(v))
	c, s := math.Cos(ang), math.Sin(ang)
	for i := 0; i < len(v); i += 2 {
		x := v[i]
		y := 0.0
		if i+1 < len(v) {
			y = v[i+1]
		}
		out[i] = c*x - s*y
		if i+1 < len(v) {
			out[i+1] = s*x + c*y
		}
	}
	return out
}
func (r *RNK) phase(code int) float64 { return math.Pi * float64(code) / 4.0 }
func (r *RNK) stride(k int) int {
	s := r.vm.Vecs["stride"]
	if k < len(s) && s[k] > 0 {
		return int(s[k])
	}
	return 1 << k
}
func (r *RNK) pathGain(i int) float64 {
	g := r.vm.Vecs["pathgain"]
	if i < len(g) && g[i] != 0 {
		return float64(g[i]) / 1_000_000.0
	}
	return []float64{0.25, 0.20, 0.20, 0.20, 0.15}[i]
}
func (r *RNK) wolfamp(s int64) float64 {
	pts := clean(r.vm.Vecs["wolfpoint"])
	gains := r.vm.Vecs["wolfgain"]
	if len(pts) == 0 {
		pts = []int64{8, 12, 15, 19, 21, 22}
		gains = []int64{1013643, 1013643, 1013643, 1013643, 1013643, 1013643}
	}
	for i, p := range pts {
		if s == p {
			if i < len(gains) && gains[i] != 0 {
				return float64(gains[i]) / 1_000_000.0
			}
			return 1.013643
		}
	}
	return 1
}
func (r *RNK) phiPow(p int64) float64 {
	exp := float64(p + 1)
	if p&1 == 1 {
		return math.Pow(0.6180339887498948, exp)
	}
	return math.Pow(1.618033988749895, exp)
}

func vecAbsSum(v []float64) float64 {
	var s float64
	for _, x := range v {
		s += math.Abs(x)
	}
	return s
}

func (r *RNK) crossBand(a, b []float64) []float64 {
	out := make([]float64, len(a))
	split := r.intval("splitp", r.Dim/2)
	if split <= 0 || split >= r.Dim {
		split = r.Dim / 2
	}
	lo := split
	hi := r.Dim - split
	if lo < 1 {
		lo = 1
	}
	if hi < 1 {
		hi = 1
	}
	for i := 0; i < r.Dim; i++ {
		l := i % lo
		h := split + (i % hi)
		out[i] = a[l] * b[h]
	}
	return out
}

func (r *RNK) bandOrient(a, b []float64) float64 {
	x := r.crossBand(a, b)
	var s float64
	for _, v := range x {
		s += v
	}
	if s < 0 {
		return -1
	}
	if s > 0 {
		return 1
	}
	return 1
}

func (r *RNK) candidateDetailed(t, k int) (int, []float64, [5]float64) {
	p := r.pAt(t)
	z := r.theta(p, t, k)
	src := t + r.stride(k)
	if src >= r.N {
		src = r.N - 1
	}
	h := r.H[src]
	tt := r.T[src]
	zh := zact(z, h)
	zt := zact(z, tt)
	up := fwht(r.crossBand(zh, zt))
	down := fwht(subf(zt, zh))
	cyc := fwht(addf(zh, zt))
	orth := fwht(scalef(r.bandOrient(zh, zt), subf(zh, zt)))
	diag := fwht(scalef(r.phiPow(p), r.crossBand(zh, zt)))
	paths := [][]float64{up, down, cyc, orth, diag}
	var pm [5]float64
	out := make([]float64, r.Dim)
	for pi := 0; pi < 5; pi++ {
		pm[pi] = vecAbsSum(paths[pi])
		g := r.pathGain(pi)
		for i := 0; i < r.Dim; i++ {
			out[i] += g * paths[pi][i]
		}
	}
	return z, out, pm
}

func (r *RNK) candidate(t, k int) (int, []float64) {
	z, out, _ := r.candidateDetailed(t, k)
	return z, out
}
func (r *RNK) pAt(t int) int64 {
	pseq := r.vm.Vecs["pseq"]
	if t < len(pseq) && pseq[t] != 0 {
		return pseq[t]
	}
	return 3
}
func (r *RNK) Energy(t, k, n int) float64 {
	p := r.pAt(t)
	z := r.theta(p, t, k)
	rg := 0.0
	if r.railp(p) {
		rg = 1
	}
	wg := r.wolfamp(int64(t) % r.ord(p))
	var e float64
	for tau := 0; tau < r.Window; tau++ {
		idx := t - tau
		if idx >= 0 {
			src := idx + r.stride(k)
			if src >= n {
				src = n - 1
			}
			hm := zact(z, r.H[src])
			tm := zact(z, r.T[src])
			e += rg * wg * r.Intensity[idx] * math.Pow(linf(hm), float64(r.AExp)) * math.Pow(linf(tm), float64(r.BExp)) * r.Gate[src]
		}
	}
	return e
}
func (r *RNK) diagCell(i int) float64 {
	d := r.vm.Vecs["diag"]
	if i < len(d) && d[i] != 0 {
		return float64(d[i]) / 1_000_000.0
	}
	return 1
}
func (r *RNK) readout(c, i int) float64 {
	return r.wordVec(uint64(0xC0FFEE + uint64(c)*1315423911))[i%r.Dim]
}
func (r *RNK) cymatic(t, z int, v []float64) {
	p := r.pAt(t)
	rv := rotpair(v, r.phase(z))
	for c := range r.CymY {
		delta := 0.01 + 0.01*float64(c%5)
		kappa := 0.05
		omega := 2*math.Pi*float64(c+1)/float64(p) + r.phase(z)/8
		var drive float64
		for i := 0; i < r.Dim; i++ {
			drive += rv[i] * r.readout(c, i)
		}
		y := 2*math.Cos(omega)*r.CymY[c] - (1-delta)*r.CymPrev[c] + kappa*drive
		r.CymPrev[c] = r.CymY[c]
		r.CymY[c] = y
		for i := 0; i < r.Dim; i++ {
			v[i] += 0.001 * y * r.readout(c, i)
		}
	}
}
func norm2(v []float64) float64 {
	var s float64
	for _, x := range v {
		s += x * x
	}
	return math.Sqrt(s)
}

func (r *RNK) vocabWords() []int64 {
	seen := map[int64]bool{}
	var out []int64
	for _, w := range clean(r.vm.Vecs["ctx"]) {
		if w != 0 && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	for _, w := range TokenVocabulary() {
		if w != 0 && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

func (r *RNK) projectWord(v []float64) int64 {
	vocab := r.vocabWords()
	if len(vocab) == 0 {
		return 0
	}
	best := vocab[0]
	bestScore := math.Inf(-1)
	vn := norm2(v)
	if vn == 0 {
		vn = 1
	}
	for _, w := range vocab {
		wv := r.wordVec(uint64(w))
		score := dot(v, wv) / (vn * norm2(wv))
		if score > bestScore {
			bestScore = score
			best = w
		}
	}
	return best
}

func (r *RNK) Run(n int) { r.runPartition(n, "rnk") }

func (r *RNK) runPartition(n int, mode string) {
	r.runPartitionOutputs(n, mode, true)
}

// The lexical projection is optional for numeric byte readout. The native
// energy and cymatic recurrence are identical in both paths.
func (r *RNK) runPartitionOutputs(n int, mode string, project bool) {
	r.N = n
	r.invariants()
	r.E = make([]float64, r.Fanout)
	r.A = make([]float64, r.Fanout+1)
	r.Steps = nil
	for t := 0; t < n; t++ {
		sum := r.Eps
		energies := make([]float64, r.Fanout)
		for k := 0; k < r.Fanout; k++ {
			energies[k] = r.Energy(t, k, n)
			r.E[k] = energies[k]
			sum += energies[k]
		}
		r.LastEnergySum = sum
		raw := make([]float64, r.Dim)
		alphas := make([]float64, r.Fanout+1)
		var exactA []string
		if mode == "rnk-exact" {
			exactA = exactPartitionInto(alphas, energies, r.exactEpsilon())
		} else {
			partitionInto(alphas, energies, r.Eps, mode)
		}
		var z int
		bestK := 0
		bestA := math.Inf(-1)
		var bestPaths [5]float64
		for k := 0; k < r.Fanout; k++ {
			r.A[k] = alphas[k]
			var c []float64
			var paths [5]float64
			z, c, paths = r.candidateDetailed(t, k)
			if alphas[k] > bestA {
				bestA = alphas[k]
				bestK = k
				bestPaths = paths
			}
			for i := 0; i < r.Dim; i++ {
				raw[i] += alphas[k] * c[i]
			}
		}
		r.A[r.Fanout] = alphas[r.Fanout]
		for i := 0; i < r.Dim; i++ {
			r.Out[t][i] = r.diagCell(i) * raw[i]
		}
		r.cymatic(t, z, r.Out[t])
		if !project {
			continue
		}
		ow := r.projectWord(r.Out[t])
		r.OutWords[t] = ow
		p := r.pAt(t)
		r.Steps = append(r.Steps, RNKTrace{
			T:       t,
			InWord:  r.InWords[t],
			OutWord: ow,
			P:       p,
			Sector:  int64(t) % r.ord(p),
			Z:       z,
			Branch:  bestK,
			E:       append([]float64(nil), energies...),
			A:       append([]float64(nil), alphas...),
			ExactA:  exactA,
			Paths:   bestPaths,
		})
	}
}
func (r *RNK) ChecksumAbs() int64 {
	var s float64
	for _, row := range r.Out {
		for _, x := range row {
			s += math.Abs(x)
		}
	}
	return int64(math.Round(s * 1_000_000))
}
func (r *RNK) PartitionMaxErr() float64 {
	var maxerr float64
	for t := 0; t < r.N; t++ {
		sum := r.Eps
		es := make([]float64, r.Fanout)
		for k := 0; k < r.Fanout; k++ {
			es[k] = r.Energy(t, k, r.N)
			sum += es[k]
		}
		ps := r.Eps / sum
		for k := 0; k < r.Fanout; k++ {
			ps += es[k] / sum
		}
		if e := math.Abs(ps - 1); e > maxerr {
			maxerr = e
		}
	}
	r.LastPartitionErr = maxerr
	return maxerr
}
func (r *RNK) PartitionOK() bool { return r.PartitionMaxErr() < 1e-9 }
func (r *RNK) TransportMaxErr() float64 {
	var maxerr float64
	for _, row := range r.X {
		base := linf(row)
		for z := 0; z < 8; z++ {
			if e := math.Abs(linf(zact(z, row)) - base); e > maxerr {
				maxerr = e
			}
		}
	}
	r.LastTransportErr = maxerr
	return maxerr
}
func (r *RNK) TransportOK() bool { return r.TransportMaxErr() < 1e-12 }
func (r *RNK) HolonomyOK(p int64) bool {
	L := int(r.ord(p))
	for k := 0; k < r.Fanout; k++ {
		prod := d4mat{1, 0, 0, 1}
		for s := 0; s < L; s++ {
			prod = mulMat(matOfCode(r.theta(p, s, k)), prod)
		}
		if prod != (d4mat{1, 0, 0, 1}) {
			return false
		}
	}
	return true
}
func (r *RNK) HolonomyAllOK() bool {
	seen := map[int64]bool{}
	for _, p := range clean(r.vm.Vecs["pseq"]) {
		if p > 1 && !seen[p] {
			seen[p] = true
			if !r.HolonomyOK(p) {
				return false
			}
		}
	}
	return true
}
func (r *RNK) EnergyNonnegative() bool {
	for t := 0; t < r.N; t++ {
		for k := 0; k < r.Fanout; k++ {
			if r.Energy(t, k, r.N) < 0 {
				return false
			}
		}
	}
	return true
}
func formatVec(v []float64) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = fmt.Sprintf("%.6g", x)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func (r *RNK) Emit() {
	if len(r.OutWords) == 0 {
		r.Run(r.Load())
	}
	fmt.Printf("OUT[] ")
	for i, w := range r.OutWords {
		if i > 0 {
			fmt.Printf(", ")
		}
		fmt.Printf("`%s`", TokenLiteral(w))
	}
	fmt.Printf(", 0;\n")
}

func (r *RNK) TraceDump() {
	if len(r.Steps) == 0 {
		r.Run(r.Load())
	}
	for _, st := range r.Steps {
		fmt.Printf("T[%d] IN=`%s` word=%#x p=%d sector=%d z=%d branch=%d OUT=`%s` outword=%#x\n", st.T, TokenLiteral(st.InWord), uint64(st.InWord), st.P, st.Sector, st.Z, st.Branch, TokenLiteral(st.OutWord), uint64(st.OutWord))
		fmt.Printf("  E=%s\n", formatVec(st.E))
		fmt.Printf("  A=%s\n", formatVec(st.A))
		fmt.Printf("  PATH abs up=%.6g down=%.6g cyclic=%.6g orth=%.6g diag=%.6g\n", st.Paths[0], st.Paths[1], st.Paths[2], st.Paths[3], st.Paths[4])
	}
}

func maxIndex(v []float64) int {
	if len(v) == 0 {
		return 0
	}
	m := 0
	for i := 1; i < len(v); i++ {
		if v[i] > v[m] {
			m = i
		}
	}
	return m
}

func branchName(i int) string {
	switch i {
	case 0:
		return "up"
	case 1:
		return "down"
	case 2:
		return "cyclic"
	case 3:
		return "orth"
	case 4:
		return "diag"
	default:
		return fmt.Sprintf("branch%d", i)
	}
}

func zName(z int) string {
	rot := z & 3
	ref := (z >> 2) & 1
	r := []string{"R0", "R90", "R180", "R270"}[rot]
	if ref == 1 {
		return r + ".mirror"
	}
	return r
}

func phraseWords(words []int64) string {
	parts := make([]string, 0, len(words))
	for _, w := range words {
		if w == 0 {
			continue
		}
		parts = append(parts, "`"+TokenLiteral(w)+"`")
	}
	return strings.Join(parts, " ")
}

func (r *RNK) inputPhrase() string {
	return phraseWords(r.InWords)
}

func (r *RNK) outputPhrase() string {
	return phraseWords(r.OutWords)
}

func (r *RNK) Diagnostics() {
	if len(r.Steps) == 0 {
		r.Run(r.Load())
	}
	fmt.Printf("RNK_INPUT %s\n", r.inputPhrase())
	fmt.Printf("RNK_PROJECTED %s\n", r.outputPhrase())
	fmt.Printf("RNK_INVARIANTS L-infinity_error=%.12g partition_error=%.12g holonomy=%v\n", r.TransportMaxErr(), r.PartitionMaxErr(), r.HolonomyAllOK())
	for _, st := range r.Steps {
		b := maxIndex(st.A[:len(st.A)-1])
		p := maxIndex(st.Paths[:])
		fmt.Printf("RNK_STEP[%d] input=`%s` p=%d sector=%d phase=%s energy=%s path=%s projected=`%s`\n",
			st.T, TokenLiteral(st.InWord), st.P, st.Sector, zName(st.Z), branchName(b), branchName(p), TokenLiteral(st.OutWord))
	}
	counts := map[int64]int{}
	var best int64
	for _, w := range r.OutWords {
		counts[w]++
		if counts[w] > counts[best] {
			best = w
		}
	}
	fmt.Printf("RNK_ATTRACTOR token=`%s` count=%d total=%d\n", TokenLiteral(best), counts[best], len(r.OutWords))
}

func (r *RNK) Dump() {
	fmt.Printf("RNK n=%d dim=%d fanout=%d window=%d checksum_abs=%d\n", r.N, r.Dim, r.Fanout, r.Window, r.ChecksumAbs())
	fmt.Printf("RNK partition_ok=%v partition_maxerr=%.12g\n", r.PartitionOK(), r.PartitionMaxErr())
	fmt.Printf("RNK transport_ok=%v transport_maxerr=%.12g\n", r.TransportOK(), r.TransportMaxErr())
	fmt.Printf("RNK holonomy_ok=%v energy_nonnegative=%v energy_sum=%.12g\n", r.HolonomyAllOK(), r.EnergyNonnegative(), r.LastEnergySum)
	r.Emit()
	fmt.Printf("RNK cymatic_state=")
	for i, y := range r.CymY {
		if i > 0 {
			fmt.Printf(",")
		}
		fmt.Printf("%.6g", y)
	}
	fmt.Printf("\n")
}
