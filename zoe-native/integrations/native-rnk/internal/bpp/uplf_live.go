package bpp

import (
	_ "embed"
	"fmt"
	"math"
	"math/big"
)

//go:embed uplf_live.bpp
var uplfLive string

// ParseUPLF links the actual B++ library with a caller's program. No generated
// record image, fixed demonstration, or externally evaluated source text.
func ParseUPLF(source string) (*Program, error) {
	lib, err := Parse(uplfLive)
	if err != nil {
		return nil, err
	}
	caller, err := Parse(source)
	if err != nil {
		return nil, err
	}
	for name, f := range caller.Funcs {
		if _, ok := lib.Funcs[name]; ok {
			return nil, fmt.Errorf("UPLF function already defined: %s", name)
		}
		lib.Funcs[name] = f
	}
	for name, g := range caller.Globals {
		if _, ok := lib.Globals[name]; ok {
			return nil, fmt.Errorf("UPLF global already defined: %s", name)
		}
		lib.Globals[name] = g
	}
	lib.StrictCalls = true
	return lib, nil
}

// EvalUPLF evaluates a caller expression on the same VM and preserves its state.
// This is the ordinary B++ expression grammar, not a second evaluator.
func (v *VM) EvalUPLF(expression string) (int64, error) {
	p, err := Parse("uplf_expression(){return (" + expression + ");}")
	if err != nil {
		return 0, err
	}
	if len(p.Funcs) != 1 || len(p.Globals) != 0 || p.Funcs["uplf_expression"] == nil {
		return 0, fmt.Errorf("one expression required")
	}
	f := p.Funcs["uplf_expression"]
	body, ok := f.Body.(Block)
	if !ok || len(body) != 1 {
		return 0, fmt.Errorf("one expression required")
	}
	r, ok := body[0].(Return)
	if !ok {
		return 0, fmt.Errorf("one expression required")
	}
	// An invalid expression must not leave a partially mutated machine.
	vars := make(map[string]int64, len(v.Vars))
	for k, x := range v.Vars {
		vars[k] = x
	}
	vecs := make(map[string][]int64, len(v.Vecs))
	for k, x := range v.Vecs {
		vecs[k] = append([]int64(nil), x...)
	}
	value, err := v.eval(r.X)
	if err != nil {
		v.Vars = vars
		v.Vecs = vecs
	}
	return value, err
}

// These are numerical word primitives, not UPLF policy or transport logic.
func uplfLiveNumeric(name string, a []int64) br {
	count := 0
	switch name {
	case "uplf_domain_error":
		return br{0, true, fmt.Errorf("UPLF operator outside its domain")}
	case "uplf_checked_mul", "uplf_checked_div", "uplf_checked_ratio", "uplf_checked_integer_mul", "uplf_checked_add", "uplf_checked_sub", "uplf_resonance_exact", "uplf_resonance_nonzero", "uplf_lift_phase":
		count = 2
	case "uplf_resonance_ratio":
		count = 3
	default:
		return br{}
	}
	fail := func(s string) br { return br{0, true, fmt.Errorf("%s: %s", name, s)} }
	if len(a) != count {
		return fail("wrong argument count")
	}
	const scale int64 = 1000000
	switch name {
	case "uplf_checked_mul", "uplf_checked_div", "uplf_checked_ratio", "uplf_checked_integer_mul", "uplf_checked_add", "uplf_checked_sub":
		x := big.NewInt(a[0])
		y := big.NewInt(a[1])
		s := big.NewInt(scale)
		switch name {
		case "uplf_checked_mul":
			x.Mul(x, y)
			x.Quo(x, s)
		case "uplf_checked_div", "uplf_checked_ratio":
			if y.Sign() == 0 {
				return fail("zero denominator")
			}
			x.Mul(x, s)
			x.Quo(x, y)
		case "uplf_checked_integer_mul":
			x.Mul(x, y)
		case "uplf_checked_add":
			x.Add(x, y)
		case "uplf_checked_sub":
			x.Sub(x, y)
		}
		if !x.IsInt64() {
			return fail("word overflow")
		}
		return br{x.Int64(), true, nil}
	}
	// Use integer reduction before trigonometry. R has period 2p; its exact
	// zero locus is 2x ≡ 0 mod p. A tiny nonzero R never becomes an absent input.
	evaluate := func(x, p int64) (float64, bool, error) {
		if p <= 0 || p > math.MaxInt64/(2*scale) {
			return 0, false, fmt.Errorf("period out of range")
		}
		modulus := p * scale
		q := x % (2 * modulus)
		if q < 0 {
			q += 2 * modulus
		}
		if (q%modulus)*2%modulus == 0 {
			return 0, false, nil
		}
		u := q % modulus
		rem := (2 * u) % modulus
		if rem > modulus-rem {
			rem = modulus - rem
		}
		sin := math.Sin(math.Pi * float64(rem) / float64(modulus))
		cos := math.Sin(math.Pi * float64(modulus-2*u) / (2 * float64(modulus)))
		if q >= modulus {
			cos = -cos
		}
		return sin * sin * cos, true, nil
	}
	fixed := func(x float64) br {
		y := math.Round(x * float64(scale))
		if math.IsNaN(y) || math.IsInf(y, 0) || y >= float64(math.MaxInt64) || y < float64(math.MinInt64) {
			return fail("numeric overflow")
		}
		return br{int64(y), true, nil}
	}
	switch name {
	case "uplf_resonance_exact", "uplf_resonance_nonzero":
		x, ok, e := evaluate(a[0], a[1])
		if e != nil {
			return br{0, true, e}
		}
		if name == "uplf_resonance_nonzero" {
			return br{boolWord(ok), true, nil}
		}
		return fixed(x)
	case "uplf_resonance_ratio":
		x, ok, e := evaluate(a[0], a[2])
		if e != nil {
			return br{0, true, e}
		}
		if !ok {
			return fail("singular source")
		}
		y, _, e := evaluate(a[1], a[2])
		if e != nil {
			return br{0, true, e}
		}
		return fixed(y / x)
	case "uplf_lift_phase":
		// Exact exponents remain B++ state. Only the display phase is rounded.
		if a[0] > 1000000000 || a[0] < -1000000000 {
			return fail("display precision limit")
		}
		x := math.Mod(float64(a[0])*math.Log2(3), 1)
		return fixed(x)
	}
	return br{}
}
