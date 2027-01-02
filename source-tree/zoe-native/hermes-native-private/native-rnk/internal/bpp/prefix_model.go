package bpp

import (
	"fmt"
	"math"
)

// RNKBytePrefix uses each byte of the prefix in the original energy and
// oscillator recurrence. No token is discarded to fit the lexical readout.
// A fixed-width readout observes the final output rows, which now contain
// the accumulated native recurrence, not a restarted eight-byte calculation.
func RNKBytePrefix(p *Program, x []byte, lambda [3]float64, readout int) ([][]float64, error) {
	if len(x) == 0 || len(x) > 65536 || readout < 1 || readout > len(x) {
		return nil, fmt.Errorf("invalid prefix/readout length")
	}
	for _, v := range lambda {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
			return nil, fmt.Errorf("invalid native coefficient")
		}
	}
	vm := NewVM(p)
	r := vm.RNK
	vm.Vecs["ctx"] = make([]int64, len(x)+1)
	for i := range x {
		vm.Vecs["ctx"][i] = int64(i + 1)
	}
	n := r.Load()
	if r.Dim != 8 {
		return nil, fmt.Errorf("byte embedding requires eight coordinates")
	}
	r.L1, r.L2, r.L3 = lambda[0], lambda[1], lambda[2]
	amplitude := 1 / math.Sqrt(8)
	for i, b := range x {
		for j := 0; j < 8; j++ {
			r.X[i][j] = -amplitude
			if b&(1<<uint(7-j)) != 0 {
				r.X[i][j] = amplitude
			}
		}
	}
	r.runPartitionOutputs(n, "rnk", false)
	out := r.Out[n-readout:]
	for _, row := range out {
		for _, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, fmt.Errorf("nonfinite output")
			}
		}
	}
	return out, nil
}
