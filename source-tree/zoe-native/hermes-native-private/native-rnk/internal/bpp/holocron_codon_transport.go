package bpp

import (
	"fmt"
	"math"
	"math/cmplx"
)

// The three 4-state factors in deductions 7–9 and 20 are ordered on
// {2,3,5,7}³. X advances the prime label by one cyclic position. The
// exponential in the source is retained. Its reciprocal return uses -G,
// not a projection or an amplitude renormalization.
type SourceCodonResult struct {
	Raw        []ComplexValue `json:"source_generator"`
	Returned   []ComplexValue `json:"reciprocal_return"`
	RawNorm2   float64        `json:"source_norm_squared"`
	InputNorm2 float64        `json:"input_norm_squared"`
}

func (h *HolocronMath) CodonTransport(k int, input []complex128) (SourceCodonResult, error) {
	if h.codonGenerator != "G_k = -i (π k /11) (X1 + X2) + i π (k mod 2) L3 where L |b> = log_φ(b) |b>" ||
		len(h.codonPrimes) != 4 || h.codonPrimes[0] != 2 || h.codonPrimes[1] != 3 || h.codonPrimes[2] != 5 || h.codonPrimes[3] != 7 {
		return SourceCodonResult{}, fmt.Errorf("source codon generator or basis differs from compiled expression")
	}
	return sourceCodonTransport(k, input)
}

// Use X⁴=I to collect the actual power series into its four residue classes.
// The even powers pair cos with cosh; odd powers pair sin with sinh.
// Hence both circular and hyperbolic components retain their sign.
func cycleExponential(alpha float64) [4]complex128 {
	return [4]complex128{
		complex((math.Cos(alpha)+math.Cosh(alpha))/2, 0),
		complex(0, -(math.Sin(alpha)+math.Sinh(alpha))/2),
		complex((math.Cos(alpha)-math.Cosh(alpha))/2, 0),
		complex(0, -(math.Sin(alpha)-math.Sinh(alpha))/2),
	}
}

func applySourceCodon(k, direction int, input []complex128) []complex128 {
	c := cycleExponential(float64(direction) * math.Pi * float64(k) / 11)
	primes := [4]float64{2, 3, 5, 7}
	output := make([]complex128, 64)
	for a := 0; a < 4; a++ {
		for b := 0; b < 4; b++ {
			for d := 0; d < 4; d++ {
				z := input[16*a+4*b+d] * cmplx.Rect(1, float64(direction)*math.Pi*float64(k%2)*math.Log(primes[d])/math.Log(goldenRatio))
				for i := 0; i < 4; i++ {
					for j := 0; j < 4; j++ {
						output[16*((a+i)%4)+4*((b+j)%4)+d] += z * c[i] * c[j]
					}
				}
			}
		}
	}
	return output
}
func sourceCodonTransport(k int, input []complex128) (SourceCodonResult, error) {
	if k < 1 || k > 22 || len(input) != 64 {
		return SourceCodonResult{}, fmt.Errorf("codon transport requires k=1..22 and 64 amplitudes")
	}
	r := SourceCodonResult{Raw: make([]ComplexValue, 64), Returned: make([]ComplexValue, 64)}
	for _, z := range input {
		if !finite(real(z)) || !finite(imag(z)) {
			return SourceCodonResult{}, fmt.Errorf("nonfinite codon amplitude")
		}
		r.InputNorm2 += cmplx.Abs(z) * cmplx.Abs(z)
	}
	out := applySourceCodon(k, 1, input)
	back := applySourceCodon(k, -1, out)
	for i, z := range out {
		r.Raw[i] = cx(z)
		r.RawNorm2 += cmplx.Abs(z) * cmplx.Abs(z)
		r.Returned[i] = cx(back[i])
	}
	return r, nil
}
