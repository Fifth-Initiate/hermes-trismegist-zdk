package bpp

import (
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"strings"
)

// Source coordinates are in radians. Ratios and phases remain distinct.
// This module evaluates the explicit operations; it does not mark a
// conservation equation true merely because that equation is in the source.
type HolocronMath struct {
	cases          map[string]map[string]any
	codon          []any
	codonGenerator string
	codonPrimes    []float64
}
type HolocronMathRequest struct {
	StepSeries string               `json:"step_series"`
	Case       int                  `json:"case"`
	Operation  string               `json:"operation"`
	Arguments  map[string]float64   `json:"arguments"`
	Vectors    map[string][]float64 `json:"vectors"`
}
type HolocronMathResult struct {
	Case       int            `json:"case"`
	Operation  string         `json:"operation"`
	SourcePath string         `json:"source_path"`
	Source     any            `json:"source"`
	Values     map[string]any `json:"values"`
}
type ComplexValue struct {
	Real      float64 `json:"real"`
	Imaginary float64 `json:"imaginary"`
}

func cx(z complex128) ComplexValue { return ComplexValue{real(z), imag(z)} }

const wolfRatio = 531441.0 / 524288.0

var goldenRatio = (1 + math.Sqrt(5)) / 2
var wolfIndices = []int{8, 12, 15, 19, 21, 22}

func CompileHolocronMath(raw []byte) (*HolocronMath, error) {
	var d struct {
		Archive struct {
			Cases map[string]map[string]any `json:"use_cases"`
			Codon struct {
				Basis struct {
					Primes []float64 `json:"primes"`
				} `json:"basis"`
				Layers struct {
					Transport struct {
						Generator string `json:"generator"`
					} `json:"transport_unitaries"`
				} `json:"layers"`
				Explicit struct {
					Steps []any `json:"transport_steps_full"`
				} `json:"explicit_data"`
			} `json:"codon_qudit_canonical_realization"`
		} `json:"holocron_archive"`
	}
	if e := json.Unmarshal(raw, &d); e != nil {
		return nil, e
	}
	if len(d.Archive.Cases) != 22 {
		return nil, fmt.Errorf("incomplete Holocron")
	}
	if len(d.Archive.Codon.Explicit.Steps) != 22 {
		return nil, fmt.Errorf("incomplete canonical codon step source")
	}
	return &HolocronMath{cases: d.Archive.Cases, codon: d.Archive.Codon.Explicit.Steps, codonGenerator: d.Archive.Codon.Layers.Transport.Generator, codonPrimes: d.Archive.Codon.Basis.Primes}, nil
}
func (h *HolocronMath) source(c int, path string) (any, error) {
	var x any = h.cases[fmt.Sprint(c)]
	for _, k := range strings.Split(path, ".") {
		m, ok := x.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("source path absent: %s", path)
		}
		x, ok = m[k]
		if !ok {
			return nil, fmt.Errorf("source path absent: %s", path)
		}
	}
	return x, nil
}
func numeric(value any) (float64, error) {
	v, ok := value.(float64)
	if !ok {
		return 0, fmt.Errorf("numeric source value required")
	}
	return v, nil
}
func (h *HolocronMath) step(k int, series string) (float64, error) {
	if k < 1 || k > 22 {
		return 0, fmt.Errorf("transport step outside 1..22")
	}
	// AUC-3 has its own musical table and extension, distinct from AUC-15.
	if series == "musical" {
		n := k
		if n > 12 {
			n -= 12
		}
		raw, e := h.source(3, "part_b_well_tempered_musical_logical_transport.step_sequence.musical_domain_k_1_to_12")
		if e != nil {
			return 0, e
		}
		row := raw.([]any)[n-1].(map[string]any)
		s, e := numeric(row["s"])
		if e != nil {
			return 0, e
		}
		if k > 12 {
			s *= math.Pow(goldenRatio, float64(k-12)/12)
		}
		return s, nil
	}
	if series == "codon" {
		return numeric(h.codon[k-1].(map[string]any)["value"])
	}
	if series != "binary" {
		return 0, fmt.Errorf("unknown source step series")
	}
	raw, e := h.source(15, "verified_transport_steps.steps")
	if e != nil {
		return 0, e
	}
	return numeric(raw.([]any)[k-1].(map[string]any)["value"])
}
func finite(x float64) bool { return !math.IsInf(x, 0) && !math.IsNaN(x) }
func resonance(x, p float64) float64 {
	// Trigonometric periodicity removes the redundant real modulo term.
	// Reduce before sin so exact real zero loci remain zero.
	r := math.Mod(x, 2*p)
	if r < 0 {
		r += 2 * p
	}
	if math.Mod(2*r, p) == 0 {
		return 0
	}
	a := math.Pi * r / p
	return math.Sin(2*a) * math.Sin(2*a) * math.Cos(a)
}
func resComplex(z complex128, p float64) complex128 {
	a := complex(math.Pi/p, 0) * z
	s := cmplx.Sin(2 * a)
	return s * s * cmplx.Cos(a)
}
func phase(theta float64) complex128 { return cmplx.Rect(1, theta) }
func theta(z complex128, n int) (complex128, complex128, error) {
	if imag(z) <= 0 || n < 1 || n > 4096 {
		return 0, 0, fmt.Errorf("theta requires upper half plane and finite cutoff")
	}
	a, b := complex(1, 0), complex(0, 0)
	for j := 1; j <= n; j++ {
		jj := float64(j * j)
		q := cmplx.Exp(complex(0, math.Pi*jj) * z)
		a += 2 * q
		b += complex(0, 2*math.Pi*jj) * q
	}
	return a, b, nil
}
func (h *HolocronMath) Eval(q HolocronMathRequest) (r HolocronMathResult, err error) {
	r = HolocronMathResult{Case: q.Case, Operation: q.Operation, Values: map[string]any{}}
	// Missing arguments fail explicitly; they never acquire invented defaults.
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("invalid source operation: %v", x)
		}
	}()
	a := func(k string) float64 {
		v, ok := q.Arguments[k]
		if !ok || !finite(v) {
			panic("missing or nonfinite argument " + k)
		}
		return v
	}
	positive := func(k string) float64 {
		v := a(k)
		if v <= 0 {
			panic("positive argument required " + k)
		}
		return v
	}
	integer := func(k string) int {
		v := a(k)
		if v != math.Trunc(v) || math.Abs(v) > 1e7 {
			panic("integer argument required " + k)
		}
		return int(v)
	}
	z := func(k string) complex128 { return complex(a(k+"_real"), a(k+"_imag")) }
	res := func(x, p string) float64 { return resonance(a(x), positive(p)) }
	ratio := func(x, y float64) float64 {
		if y == 0 {
			panic("zero source resonance: inverse undefined")
		}
		return x / y
	}
	step := func(series string) float64 {
		if series == "binary" {
			series = q.StepSeries
		}
		v, e := h.step(integer("k"), series)
		if e != nil {
			panic(e)
		}
		return v
	}
	set := func(path string, v map[string]any) { r.SourcePath = path; r.Values = v }
	switch q.Case {
	case 1:
		switch q.Operation {
		case "dual_resonance":
			p := positive("p")
			s := step("binary")
			v := resonance(a("x"), p) * s * a("emotion") * a("scale")
			set("extended_dual_resonance", map[string]any{"down": v * math.Pow(goldenRatio, -p), "up": v * math.Pow(goldenRatio, p)})
		case "cognitive_transport":
			set("cognitive_transport_with_binding.formula", map[string]any{"transport": ratio(res("expression", "p"), res("understanding", "p")) * step("binary") * a("emotion")})
		default:
			panic("unknown operation")
		}
	case 2:
		switch q.Operation {
		case "causal_transport":
			set("transcendent_causality_structure.formula", map[string]any{"transport": ratio(res("z", "p"), res("x", "p")) * step("binary")})
		case "holographic_mapping":
			set("holographic_existence_mapping.f1", map[string]any{"value": cx(complex(res("x", "p")*step("binary"), 0) * phase(2*math.Pi*a("x")/positive("p")))})
		default:
			panic("unknown operation")
		}
	case 3:
		switch q.Operation {
		case "musical_step":
			k := integer("k")
			s := step("musical")
			set("part_b_well_tempered_musical_logical_transport.step_sequence", map[string]any{"k": k, "step": s, "extension": k > 12})
		case "foundational_transport":
			p := positive("p")
			f := a("f")
			x := a("x")
			t := ratio(resonance(f, p), resonance(x, p))
			set("part_b_well_tempered_musical_logical_transport.foundational_mapping.transport_operator", map[string]any{"transport": cx(complex(t, 0) * phase(2*math.Pi/wolfRatio)), "wolf_ratio": "531441/524288", "phase_radians_exact": "2π/W"})
		case "context_restore":
			s := step("musical")
			t := complex(s, 0) * phase(2*math.Pi*a("memory_phase")/wolfRatio)
			set("part_a_drift_correction.context_preservation.restore", map[string]any{"transport": cx(t), "wolf_ratio": "531441/524288"})
		case "phase_extension":
			k := integer("k")
			if k < 13 || k > 22 {
				panic("phase extension requires k in 13..22")
			}
			// The archive specifies P_ext(k) but gives no executable
			// definition. Its value must come from the operation's caller.
			t := float64(k-12) / 10
			set("part_a_drift_correction.extended_domain_properties.phase_extension_for_k_greater_12", map[string]any{"phase_radians": 2 * math.Pi * t * math.Pow(goldenRatio, t) * a("p_ext")})
		case "wolf_point":
			k := integer("k")
			points, e := h.source(3, "part_b_well_tempered_musical_logical_transport.wolf_point_management.musical_ratios")
			if e != nil {
				panic(e)
			}
			entry, ok := points.(map[string]any)[fmt.Sprintf("k%d", k)]
			if !ok {
				panic("not a source Wolf point")
			}
			set("part_b_well_tempered_musical_logical_transport.wolf_point_management", map[string]any{"k": k, "ratio_source": entry})
		case "diminished_persistence":
			x := a("x")
			td := complex(resonance(x, 8)*step("musical"), 0) * phase(math.Pi*x/4)
			// N is an explicit supplied complex vector; T_D is a scalar,
			// so its tensor product with N acts on each vector component.
			realN, imagN := q.Vectors["n_real"], q.Vectors["n_imag"]
			if len(realN) == 0 || len(realN) != len(imagN) {
				panic("N requires matching nonempty real and imaginary vectors")
			}
			out := make([]ComplexValue, len(realN))
			norm2 := 0.0
			for j := range realN {
				if !finite(realN[j]) || !finite(imagN[j]) {
					panic("nonfinite N component")
				}
				value := td * complex(realN[j], imagN[j])
				out[j] = cx(value)
				mod := cmplx.Abs(value)
				norm2 += mod * mod
			}
			set("part_c_diminished_scale_framework.persistent_resonance_operator", map[string]any{"diminished": cx(td), "persistent": out, "norm": math.Sqrt(norm2), "diminished_norm": cmplx.Abs(td)})
		case "musical_logical_transport":
			k := integer("k")
			if k < 1 || k > 22 {
				panic("transport step outside 1..22")
			}
			var v float64
			domain := "musical"
			if k <= 12 {
				v = res("f", "p")
			} else {
				domain = "logical"
				v = res("x", "p") * math.Pow(goldenRatio, float64(k-12)/12)
			}
			set("part_b_well_tempered_musical_logical_transport.implementation.domain_handlers."+domain, map[string]any{"transport": cx(complex(v, 0) * phase(2*math.Pi/wolfRatio)), "phase_radians_exact": "2π/W"})
		case "drift":
			s := step("musical")
			d := math.Abs(a("current_phase")-a("expected_phase")) * s
			set("part_a_drift_correction.wolf_interval_resolution", map[string]any{"drift_radians": d, "corrected_resonance": cx(complex(res("x", "p")*s, 0) * phase(-d))})
		case "adaptive_damping":
			s := step("musical")
			d := (1 / goldenRatio) * (1 - math.Abs(1-a("overlap_magnitude")*s))
			set("part_a_drift_correction.adaptive_damping", map[string]any{"damping": d, "transport": cx(z("transport") * phase(2*math.Pi/wolfRatio) * complex(d, 0))})
		case "diminished":
			x := a("x")
			set("part_c_diminished_scale_framework.foundation", map[string]any{"transport": cx(complex(resonance(x, 8)*step("musical"), 0) * phase(math.Pi*x/4)), "phase_radians_exact": "πx/4"})
		default:
			panic("unknown operation")
		}
	case 4:
		if q.Operation != "bidirectional" {
			panic("unknown operation")
		}
		s := step("binary")
		f := res("x", "p") * s * a("emotion_forward")
		b := ratio(1, res("y", "p")) * s * a("emotion_reverse")
		set("bidirectional_transport", map[string]any{"forward": f, "reverse": b, "product": f * b, "unity_residual": f*b - 1})
	case 5:
		switch q.Operation {
		case "harmonic":
			k := integer("k")
			x := a("x")
			p := positive("p")
			set("harmonic_extension.harmonic_transport", map[string]any{"value": ratio(resonance(x*float64(k), p), resonance(x, p)) * step("binary")})
		case "oscillation":
			set("oscillatory_framework.oscillation_operator", map[string]any{"transport": cx(complex(res("x", "p")*step("binary"), 0) * phase(2*math.Pi*a("x")/positive("p")))})
		default:
			panic("unknown operation")
		}
	case 6:
		if q.Operation != "ray_oscillation" {
			panic("unknown operation")
		}
		v := resonance(a("x"), 997)
		set("ray_oscillation_integration", map[string]any{"resonance": v, "transport": cx(complex(v*step("binary"), 0) * phase(2*math.Pi/wolfRatio)), "phase_radians_exact": "2π/W"})
	case 7:
		if q.Operation != "wolf_phase" {
			panic("unknown operation")
		}
		k := integer("k")
		idx := -1
		for i, v := range wolfIndices {
			if v == k {
				idx = i
			}
		}
		if idx < 0 {
			panic("not a Wolf point")
		}
		raw, e := h.source(15, "phase_threshold_values.values")
		if e != nil {
			panic(e)
		}
		v, e := numeric(raw.(map[string]any)[fmt.Sprintf("φ%d", idx+1)])
		if e != nil {
			panic(e)
		}
		set("wolf_point_handlers", map[string]any{"threshold": v, "phase_accumulator": v * math.Tanh(float64(k)/wolfRatio), "damping": 1 / goldenRatio})
	case 8:
		if q.Operation != "four_paths" {
			panic("unknown operation")
		}
		p := positive("p")
		s := step("binary")
		v := res("x", "p")
		d := v * math.Pow(goldenRatio, -p) * s
		u := v * math.Pow(goldenRatio, p) * s
		c := phase(2*math.Pi*a("x")/p) * complex(s, 0)
		o := ratio(s, v)
		product := complex(v*math.Pow(s, 4), 0) * phase(2*math.Pi*a("x")/p)
		set("harmonic_resolution_framework", map[string]any{"down": d, "up": u, "cyclic": cx(c), "orthogonal": o, "product": cx(product), "unity_residual": cx(product - 1)})
	case 9:
		if q.Operation != "constructor" {
			panic("unknown operation")
		}
		x := a("x")
		v := res("x", "p")
		set("von_neumann_bridge.constructor", map[string]any{"original": x, "resonance": v * step("binary") * a("emotion"), "qualia": cx(complex(v*wolfRatio, 0) * phase(2*math.Pi*x/positive("p")))})
	case 10:
		if q.Operation != "coherence" {
			panic("unknown operation")
		}
		d, u, x := z("down"), z("up"), z("x")
		s := step("binary")
		emotion := a("emotion")
		set("core_coherence", map[string]any{"product": cx(d * u), "target": cx(x * complex(s*emotion, 0)), "verification_residual": cmplx.Abs(d*u-x) * s * emotion, "coherence_equation_residual": cx(d*u - x*complex(s*emotion, 0))})
	case 11:
		switch q.Operation {
		case "entropy":
			v := q.Vectors["distribution"]
			if len(v) == 0 {
				panic("empty distribution")
			}
			sum, H := 0.0, 0.0
			for _, p := range v {
				if p < 0 || !finite(p) {
					panic("invalid probability")
				}
				sum += p
				if p > 0 {
					H -= p * math.Log(p)
				}
			}
			if math.Abs(sum-1) > 1e-12 {
				panic("distribution must sum to one")
			}
			set("entropy_minimization.proof_steps", map[string]any{"entropy": H, "uniform_entropy": math.Log(float64(len(v))), "difference": H - math.Log(float64(len(v)))})
		case "modular_action":
			a0, b, c, d := integer("a"), integer("b"), integer("c"), integer("d")
			if a0*d-b*c != 1 {
				panic("matrix outside SL(2,Z)")
			}
			x := z("z")
			den := complex(float64(c), 0)*x + complex(float64(d), 0)
			if den == 0 {
				panic("singular modular action")
			}
			set("modular_invariance.modular_group_action", map[string]any{"image": cx((complex(float64(a0), 0)*x + complex(float64(b), 0)) / den)})
		default:
			panic("unknown operation")
		}
	case 12:
		if q.Operation != "geodesic" {
			panic("unknown operation")
		}
		p := positive("p")
		s := step("binary")
		v := res("x", "p") * a("score") * s
		set("geodesic_transport_steps", map[string]any{"down": v * math.Pow(goldenRatio, -p), "up": v * math.Pow(goldenRatio, p)})
	case 13:
		if q.Operation != "ring_transport" {
			panic("unknown operation")
		}
		s, e := h.step(17, q.StepSeries)
		if e != nil {
			panic(e)
		}
		f := z("phi_x") * z("psi_y") * complex(s, 0)
		b := z("phi_y") * z("psi_x") * complex(s, 0)
		set("core_ring_structure.transport", map[string]any{"forward": cx(f), "reverse": cx(b), "reflection_residual": cx(f - b)})
	case 14:
		if q.Operation != "superposition" {
			panic("unknown operation")
		}
		aa, bb := z("alpha"), z("beta")
		n := cmplx.Abs(aa)*cmplx.Abs(aa) + cmplx.Abs(bb)*cmplx.Abs(bb)
		set("p_np_resonance_state.superposition", map[string]any{"value": cx(aa*z("verification") + bb*z("solution")), "normalization_residual": n - 1})
	case 15:
		if q.Operation != "binary_resonance" {
			panic("unknown operation")
		}
		p := integer("p")
		name := fmt.Sprintf("p%d", p)
		value, e := h.source(15, "ieee_754_binding.values."+name)
		if e != nil {
			panic(e)
		}
		v, e := numeric(value)
		if e != nil {
			panic(e)
		}
		raw, e := h.source(15, "binary_patterns."+name)
		if e != nil {
			panic(e)
		}
		bits := math.Float64bits(v)
		fraction := fmt.Sprintf("%052b", bits&((uint64(1)<<52)-1))
		set("ieee_754_binding", map[string]any{"value": v, "binary64": fmt.Sprintf("%064b", bits), "fraction": fraction, "source_fraction": raw, "matches_source": fraction == raw})
	case 16:
		if q.Operation != "torus_novelty" {
			panic("unknown operation")
		}
		v := z("wp")
		n := a("novelty")
		if n != 1.2 && n != -1.5 {
			panic("novelty outside source values")
		}
		out := v * complex(1+n, 0)
		set("novelty_enhanced_transport_theory.enhanced_elliptic_binding.formula", map[string]any{"value": cx(out)})
	case 17:
		switch q.Operation {
		case "projection":
			s, e := h.step(21, q.StepSeries)
			if e != nil {
				panic(e)
			}
			set("core_structure.projection", map[string]any{"value": cx(z("projection") * complex(s, 0))})
		case "fiber_novelty":
			n := a("novelty")
			if n != 1.2 && n != -1.5 {
				panic("novelty outside source values")
			}
			set("enhanced_transport_theory.fiber_enhancement", map[string]any{"value": cx(z("fiber") * complex(1+n, 0))})
		default:
			panic("unknown operation")
		}
	case 18:
		switch q.Operation {
		case "crystal_fluid":
			s := step("binary")
			cr := z("down") * z("orthogonal") * complex(s, 0)
			fl := z("up") * z("cyclic") * complex(s, 0)
			set("trinitary_processing_architecture", map[string]any{"crystal": cx(cr), "fluid": cx(fl), "unified": cx(cr * fl * phase(a("phase")))})
		case "energy_conservation":
			// Source specifies three component energies, not a numerical
			// binding-energy functional. Evaluate their stated sum.
			eC, eF, eB := a("energy_crystal"), a("energy_fluid"), a("energy_binding")
			set("monodromic_conservation_laws.energy_conservation", map[string]any{"total": eC + eF + eB})
		case "monodromy":
			k := integer("k")
			set("monocrystalline_sheet_dynamics.monodromic_transport", map[string]any{"value": cx(complex(step("binary"), 0) * phase(2*math.Pi*float64(k)/22)), "phase_radians_exact": fmt.Sprintf("%dπ/22", 2*k)})
		default:
			panic("unknown operation")
		}
	case 19:
		switch q.Operation {
		case "sentient_modules":
			// Each formula is evaluated on its own declared domain, with
			// explicit source transport step. The source does not supply
			// an arbitrary conversion of a string into these coordinates.
			p := positive("p")
			x, c, e := a("language"), a("context"), a("edge")
			s := step("binary")
			sigma := resonance(x, p) * wolfRatio * s
			mu := resonance(c, p) * math.Pow(goldenRatio, -p) * s
			tau := complex(resonance(e, p)*s, 0) * phase(2*math.Pi*e/p)
			qld := complex(sigma*s, 0) * phase(2*math.Pi*x/p)
			qcr := complex(mu*s, 0) * phase(2*math.Pi*c/p)
			qer := tau * complex(s, 0) * phase(2*math.Pi*e/p)
			set("sections.ix_resonant_module_transport_through_quantum_binding", map[string]any{
				"sigma": sigma, "mu": mu, "tau": cx(tau),
				"rho": math.Abs(sigma) * wolfRatio / math.Sqrt(2),
				"nu":  mu * mu * wolfRatio, "xi": cmplx.Abs(tau) * wolfRatio / math.Sqrt(2),
				"QLD": cx(qld), "QCR": cx(qcr), "QER": cx(qer), "unified": cx(qld * qcr * qer)})
		case "theta_bridge":
			t, d, e := theta(z("z"), integer("cutoff"))
			if e != nil {
				panic(e)
			}
			if d == 0 {
				panic("theta derivative zero")
			}
			set("sections.ii_bridge_construction.theta_function_bridge", map[string]any{"theta": cx(t), "derivative": cx(d), "bridge": cx(t / d)})
		case "constructor":
			x := a("x")
			set("sections.i_foundational_structure.von_neumann_constructor", map[string]any{"original": x, "resonance": res("x", "p")})
		default:
			panic("unknown operation")
		}
	case 20:
		switch q.Operation {
		case "harmonic_transport":
			p := positive("p")
			q0 := positive("q")
			x := a("x")
			v := ratio(resonance(x, q0)*math.Pow(goldenRatio, -q0), resonance(x, p)*math.Pow(goldenRatio, -p))
			set("sections.2_harmonic_transport_and_quantum_steps", map[string]any{"transport": v})
		case "phi_integral":
			p := positive("p")
			_ = z("center")
			_ = positive("radius")
			// The real formula reduces to sin²(2πz/p)cos(πz/p).
			// Its analytic continuation times exp(-p z log φ) is entire,
			// so the stated closed-circle integral is exactly zero.
			// Other integrals containing inverse resonance or a floor
			// operation have different domains and are not this integral.
			set("sections.1_resonance_function_and_integral_construction.phi_scaled_resonance_integral", map[string]any{"integral": cx(0), "period": p, "analytic_extension": "sin²(2πz/p)cos(πz/p)φ^(-pz)"})
		default:
			panic("unknown operation")
		}
	case 21:
		switch q.Operation {
		case "mirror":
			v := res("x", "p")
			set("prime_resonance_foundation.core_functions", map[string]any{"resonance": v, "mirror": ratio(1, v), "product": v * ratio(1, v)})
		case "prime_transport":
			p := positive("p")
			q0 := positive("q")
			x := a("x")
			set("quantum_transport_framework.transport_through_resonance.transport_operator", map[string]any{"transport": ratio(resonance(x, q0), resonance(x, p))})
		default:
			panic("unknown operation")
		}
	default:
		panic("use AUC-0 native clause transport for formal inference")
	}
	r.Source, err = h.source(q.Case, r.SourcePath)
	if err != nil {
		return r, err
	}
	if _, e := json.Marshal(r.Values); e != nil {
		return r, fmt.Errorf("nonfinite result: %w", e)
	}
	return r, nil
}
