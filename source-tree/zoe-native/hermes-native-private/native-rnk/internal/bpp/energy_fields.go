package bpp

import (
	"fmt"
	"math"
)

// RNKEnergyFields exposes the factors of the original canonical energy law.
// No branch-selection matrix is introduced. The only trainable intensity
// coefficients are the three existing lambda coefficients of the native drive.
type RNKEnergyFields struct {
	Basis        [][]float64   `json:"basis"`
	Factors      [][][]float64 `json:"factors"`
	Candidates   [][][]float64 `json:"candidates"`
	NativeEnergy [][]float64   `json:"native_energy"`
	Eps          float64       `json:"epsilon"`
	NativeLambda []float64     `json:"native_lambda"`
}

// NativeEnergyFields evaluates a single supplied prefix. No future target is read.
func NativeEnergyFields(p *Program, x [][]float64) (RNKEnergyFields, error) {
	out := RNKEnergyFields{}
	if len(x) == 0 || len(x) > 4096 {
		return out, fmt.Errorf("invalid prefix length")
	}
	vm := NewVM(p)
	r := vm.RNK
	vm.Vecs["ctx"] = make([]int64, len(x)+1)
	for i := range x {
		vm.Vecs["ctx"][i] = int64(i + 1)
	}
	n := r.Load()
	for i, row := range x {
		if len(row) != r.Dim {
			return out, fmt.Errorf("unexpected dimension")
		}
		for _, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
				return out, fmt.Errorf("invalid coordinate")
			}
		}
		copy(r.X[i], row)
	}
	r.invariants()
	out.Eps = r.Eps
	out.NativeLambda = []float64{r.L1, r.L2, r.L3}
	out.Basis = make([][]float64, n)
	out.Factors = make([][][]float64, n)
	out.Candidates = make([][][]float64, n)
	out.NativeEnergy = make([][]float64, n)
	for i := 0; i < n; i++ {
		mh, mt := linf(r.H[i]), linf(r.T[i])
		out.Basis[i] = []float64{mh, mh - mt, mh - 2*mt}
	}
	for t := 0; t < n; t++ {
		p := r.pAt(t)
		rg := 0.0
		if r.railp(p) {
			rg = 1
		}
		wg := r.wolfamp(int64(t) % r.ord(p))
		out.Factors[t] = make([][]float64, r.Fanout)
		out.Candidates[t] = make([][]float64, r.Fanout)
		out.NativeEnergy[t] = make([]float64, r.Fanout)
		for k := 0; k < r.Fanout; k++ {
			z := r.theta(p, t, k)
			f := make([]float64, n)
			for tau := 0; tau < r.Window; tau++ {
				idx := t - tau
				if idx < 0 {
					continue
				}
				src := idx + r.stride(k)
				if src >= n {
					src = n - 1
				}
				hm, tm := zact(z, r.H[src]), zact(z, r.T[src])
				f[idx] = rg * wg * math.Pow(linf(hm), float64(r.AExp)) * math.Pow(linf(tm), float64(r.BExp)) * r.Gate[src]
			}
			out.Factors[t][k] = f
			var check float64
			for j, val := range f {
				check += val * r.Intensity[j]
			}
			e := r.Energy(t, k, n)
			if math.Abs(check-e) > 1e-10*math.Max(1, e) {
				return out, fmt.Errorf("energy decomposition mismatch at %d,%d: %g %g", t, k, check, e)
			}
			out.NativeEnergy[t][k] = e
			_, c := r.candidate(t, k)
			for j := range c {
				c[j] *= r.diagCell(j)
			}
			out.Candidates[t][k] = c
		}
	}
	return out, nil
}

// NativeCymaticMatrix is the exact linear response of the source's cymatic
// recurrence across a prefix, including its phase and accumulated oscillator state.
// Matrix rows are input coordinates and columns are corresponding output coordinates.
func NativeCymaticMatrix(p *Program, n int) ([][]float64, error) {
	if n < 1 || n > 64 {
		return nil, fmt.Errorf("unsupported prefix length")
	}
	vm := NewVM(p)
	r := vm.RNK
	vm.Vecs["ctx"] = make([]int64, n+1)
	for i := 0; i < n; i++ {
		vm.Vecs["ctx"][i] = int64(i + 1)
	}
	r.Load()
	d := r.Dim
	m := mat(n*d, n*d)
	for j := 0; j < n*d; j++ {
		for i := range r.CymY {
			r.CymY[i] = 0
			r.CymPrev[i] = 0
		}
		for t := 0; t < n; t++ {
			v := make([]float64, d)
			if j/d == t {
				v[j%d] = 1
			}
			z := r.theta(r.pAt(t), t, r.Fanout-1)
			r.cymatic(t, z, v)
			copy(m[j][t*d:(t+1)*d], v)
		}
	}
	return m, nil
}
