package bpp

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/cmplx"
)

// The original monochord kernel is in speaking-length coordinates. Its
// reciprocal is frequency, not a second independently fitted scalar.
// See the original monochord manuscript §§2–8 and Holocron deductions 6,
// 10, 26, 30–31. The following operations use the same rational objects.
type Monochord struct {
	Octave, Fifth, Tone, Fourth, Limma, Pair, Cycle, Closure *big.Rat
	Intervals                                                [8]*big.Rat
	WolfCells                                                [6]int64
	Kappa                                                    float64
}

func ratMul(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
func ratDiv(a, b *big.Rat) *big.Rat { return new(big.Rat).Quo(a, b) }
func ratFloat(a *big.Rat) float64   { v, _ := a.Float64(); return v }

func CompileMonochord(raw []byte) (*Monochord, error) {
	var source struct {
		Ratios   map[string]string `json:"ratios"`
		Integers map[string]int64  `json:"integers"`
	}
	if e := json.Unmarshal(raw, &source); e != nil {
		return nil, e
	}
	// The two primordial measured ratios are exact rational source data.
	o, ok := new(big.Rat).SetString(source.Ratios["octave_o"])
	if !ok || o.Cmp(big.NewRat(1, 2)) != 0 {
		return nil, fmt.Errorf("source octave does not identify midpoint reciprocity")
	}
	q, ok := new(big.Rat).SetString(source.Ratios["fifth_q"])
	if !ok || q.Cmp(big.NewRat(2, 3)) != 0 {
		return nil, fmt.Errorf("source fifth does not identify 2/3 length")
	}
	// q²=4/9 lies below the half-length fundamental domain. Unique dyadic
	// rescaling gives t=8/9. Complement p=o/q and p=t²·λ determine λ.
	t := ratMul(q, q)
	for t.Cmp(o) < 0 {
		t = ratDiv(t, o)
	}
	for t.Cmp(big.NewRat(1, 1)) >= 0 {
		t = ratMul(t, o)
	}
	p := ratDiv(o, q)
	l := ratDiv(p, ratMul(t, t))
	eta := ratMul(t, l)
	m := &Monochord{Octave: o, Fifth: q, Tone: t, Fourth: p, Limma: l, Pair: eta, Cycle: big.NewRat(1, 1)}
	for k := 0; k < 8; k++ {
		if k%2 == 0 {
			m.Intervals[k] = t
		} else {
			m.Intervals[k] = l
		}
		m.Cycle = ratMul(m.Cycle, m.Intervals[k])
	}
	m.Closure = ratDiv(m.Cycle, o)
	m.Kappa = math.Log2(ratFloat(m.Closure))
	for k, n := range []int64{4, 6, 8, 10, 5, 0} {
		m.WolfCells[k] = exactFifthCell(n)
	}
	// A source declaration is not a proof; compare every explicitly stated
	// derived length ratio to the rational construction above.
	derived := map[string]*big.Rat{"whole_tone_t": t, "fourth_p": p, "limma_lambda": l, "pair_eta": eta}
	for k, want := range derived {
		got, ok := new(big.Rat).SetString(source.Ratios[k])
		if !ok || got.Cmp(want) != 0 {
			return nil, fmt.Errorf("source ratio %s is inconsistent with monochord geometry", k)
		}
	}
	if m.Closure.Num().Cmp(big.NewInt(source.Integers["3^12"])) != 0 ||
		m.Closure.Denom().Cmp(big.NewInt(source.Integers["2^19"])) != 0 ||
		new(big.Int).Sub(m.Closure.Num(), m.Closure.Denom()).Cmp(big.NewInt(source.Integers["excess_3^12_minus_2^19"])) != 0 {
		return nil, fmt.Errorf("source closure integer mismatch")
	}
	return m, nil
}

// For the Eulerian fifth cell, let a/b=(3/2)^m in the one-octave
// frequency domain [1,2). Then k=ceil(22 log_2(a/b)) iff
// 2^(k-1) b^22 < a^22 <= 2^k b^22.
// This comparison locates the cell directly on the 22-part geometry,
// without a floating-point floor or approximation.
func exactFifthCell(m int64) int64 {
	if m == 0 {
		return 22
	}
	if m < 0 || m > 4096 {
		return 0
	}
	a := new(big.Int).Exp(big.NewInt(3), big.NewInt(m), nil)
	b := new(big.Int).Lsh(big.NewInt(1), uint(m))
	for a.Cmp(new(big.Int).Lsh(new(big.Int).Set(b), 1)) >= 0 {
		b.Lsh(b, 1)
	}
	aa := new(big.Int).Exp(a, big.NewInt(22), nil)
	bb := new(big.Int).Exp(b, big.NewInt(22), nil)
	for k := int64(1); k <= 22; k++ {
		if aa.Cmp(new(big.Int).Lsh(new(big.Int).Set(bb), uint(k))) <= 0 {
			return k
		}
	}
	return 22
}

// On the eight ordered interval positions the geometric motion is a cyclic
// permutation, carrying each amplitude to the next position, with the phase
// of that exact speaking-length ratio. Thus S^8=exp(2πiκ) I since the
// eight ratios multiply to oW and log₂(o)=-1. This is a construction from
// the monochord, not an alteration of the distinct codon generator G_k.
func (m *Monochord) OctatonicTransport(a [8]complex128) [8]complex128 {
	var out [8]complex128
	for j, r := range m.Intervals {
		out[(j+1)%8] = a[j] * cmplx.Rect(1, 2*math.Pi*math.Log2(ratFloat(r)))
	}
	return out
}

// PhaseAt retains the signed speaking-length phase. At each octave return
// the integral winding is removed, leaving exactly one comma per cycle.
func (m *Monochord) PhaseAt(position int) float64 {
	j := position % 8
	q := position / 8
	product := big.NewRat(1, 1)
	for i := 0; i < j; i++ {
		product = ratMul(product, m.Intervals[i])
	}
	return 2 * math.Pi * (float64(q)*m.Kappa + math.Log2(ratFloat(product)))
}
