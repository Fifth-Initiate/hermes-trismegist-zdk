package bpp

import (
	"fmt"
	"math"
	"math/big"
)

// partitionInto uses the original RNK energy partition and explicit residual.
// Controls keep exactly the same candidates, energies and residual dimension.
// softmax-energy interprets the original energies as conventional logits.
// softmax-log-energy is the mathematically equivalent positive-energy control.
func partitionInto(out, energy []float64, eps float64, mode string) {
	if mode == "rnk" {
		sum := eps
		for _, e := range energy {
			sum += e
		}
		for k, e := range energy {
			out[k] = e / sum
		}
		out[len(energy)] = eps / sum
		return
	}
	score := func(e float64) float64 {
		if mode == "softmax-log-energy" {
			return math.Log(e)
		}
		return e
	}
	max := score(eps)
	for _, e := range energy {
		v := score(e)
		if v > max {
			max = v
		}
	}
	sum := 0.0
	for i, e := range energy {
		out[i] = math.Exp(score(e) - max)
		sum += out[i]
	}
	out[len(energy)] = math.Exp(score(eps) - max)
	sum += out[len(energy)]
	for i := range out {
		out[i] /= sum
	}
}

// exactPartitionInto evaluates the same native energy allocation on the exact
// represented energies and fixed-point epsilon. Float conversion is confined
// to the existing numeric carrier; the rational coordinates are retained.
func exactPartitionInto(out, energy []float64, eps *big.Rat) []string {
	sum := new(big.Rat).Set(eps)
	values := make([]*big.Rat, len(energy)+1)
	for i, e := range energy {
		values[i] = new(big.Rat).SetFloat64(e)
		if values[i] == nil || values[i].Sign() < 0 {
			panic("invalid native energy")
		}
		sum.Add(sum, values[i])
	}
	values[len(energy)] = new(big.Rat).Set(eps)
	raw := make([]string, len(values))
	for i, v := range values {
		q := new(big.Rat).Quo(v, sum)
		raw[i] = q.RatString()
		out[i], _ = q.Float64()
	}
	return raw
}

func (r *RNK) exactEpsilon() *big.Rat {
	if v, ok := r.vm.Vars["eps"]; ok && v > 0 {
		return big.NewRat(v, 1000000)
	}
	return big.NewRat(1, 1000000000)
}

type RNKModelResult struct {
	Output     [][]float64   `json:"output"`
	Energy     [][]float64   `json:"energy"`
	Alpha      [][]float64   `json:"alpha"`
	ExactAlpha [][]string    `json:"exact_alpha,omitempty"`
	Candidates [][][]float64 `json:"candidates"`
}

// RunRNKVectors feeds real numeric vectors into the existing RNK kernel
// instead of the original hash-based word embeddings. All carrier and phase
// operations remain in RNK; the comparator changes only the partition.
func RunRNKVectors(p *Program, x [][]float64, mode string) (RNKModelResult, error) {
	if mode != "rnk" && mode != "rnk-exact" && mode != "softmax-energy" && mode != "softmax-log-energy" {
		return RNKModelResult{}, fmt.Errorf("unknown partition %q", mode)
	}
	if len(x) == 0 || len(x) > 4096 {
		return RNKModelResult{}, fmt.Errorf("invalid sequence length")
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
			return RNKModelResult{}, fmt.Errorf("row %d: expected %d coordinates", i, r.Dim)
		}
		for _, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
				return RNKModelResult{}, fmt.Errorf("invalid coordinate")
			}
		}
		copy(r.X[i], row)
	}
	r.runPartition(n, mode)
	out := RNKModelResult{Output: r.Out, Energy: make([][]float64, n), Alpha: make([][]float64, n), Candidates: make([][][]float64, n)}
	if mode == "rnk-exact" {
		out.ExactAlpha = make([][]string, n)
	}
	for i, s := range r.Steps {
		out.Energy[i] = s.E
		out.Alpha[i] = s.A
		if mode == "rnk-exact" {
			out.ExactAlpha[i] = s.ExactA
		}
		out.Candidates[i] = make([][]float64, r.Fanout)
		for k := 0; k < r.Fanout; k++ {
			_, v := r.candidate(i, k)
			for j := range v {
				v[j] *= r.diagCell(j)
			}
			out.Candidates[i][k] = v
		}
	}
	return out, nil
}
