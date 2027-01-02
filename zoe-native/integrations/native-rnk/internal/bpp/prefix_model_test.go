package bpp

import (
	"math"
	"os"
	"testing"
)

func TestBytePrefixPreservesNativeRNK(t *testing.T) {
	s, e := os.ReadFile("../../examples/rnk_tokens.bpp")
	if e != nil {
		t.Fatal(e)
	}
	p, e := Parse(string(s))
	if e != nil {
		t.Fatal(e)
	}
	x := []byte("Testing prefix context.")
	lambda := [3]float64{1, .5, .25}
	vectors := make([][]float64, len(x))
	for i, b := range x {
		vectors[i] = make([]float64, 8)
		for j := 0; j < 8; j++ {
			v := -1 / math.Sqrt(8)
			if b&(1<<uint(7-j)) != 0 {
				v = -v
			}
			vectors[i][j] = v
		}
	}
	original, e := RunRNKVectors(p, vectors, "rnk")
	if e != nil {
		t.Fatal(e)
	}
	prefix, e := RNKBytePrefix(p, x, lambda, 8)
	if e != nil {
		t.Fatal(e)
	}
	for i, row := range prefix {
		for j, v := range row {
			if math.Abs(v-original.Output[len(x)-8+i][j]) > 1e-12 {
				t.Fatal("native output changed")
			}
		}
	}
}
func TestEarlierByteCanChangeLaterEnergyOutput(t *testing.T) {
	s, _ := os.ReadFile("../../examples/rnk_tokens.bpp")
	p, e := Parse(string(s))
	if e != nil {
		t.Fatal(e)
	}
	a := []byte("The machine remains active. The state is")
	b := append([]byte(nil), a...)
	b[4] = 'z'
	l := [3]float64{1, .5, .25}
	x, e := RNKBytePrefix(p, a, l, 8)
	if e != nil {
		t.Fatal(e)
	}
	y, e := RNKBytePrefix(p, b, l, 8)
	if e != nil {
		t.Fatal(e)
	}
	var dist float64
	for i, row := range x {
		for j, v := range row {
			d := v - y[i][j]
			dist += d * d
		}
	}
	if dist == 0 {
		t.Fatal("earlier difference is discarded")
	}
}
