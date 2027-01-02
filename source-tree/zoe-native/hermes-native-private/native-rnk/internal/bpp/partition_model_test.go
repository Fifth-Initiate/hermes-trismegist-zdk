package bpp

import (
	"math"
	"testing"
)

func TestRNKPartitionControls(t *testing.T) {
	for _, e := range [][]float64{{0, 0, 0, 0}, {1, 0, 2, 3}, {1e-12, 1e3, 3, 0}, {3, 5, 7, 11}} {
		a, b, c := make([]float64, len(e)+1), make([]float64, len(e)+1), make([]float64, len(e)+1)
		partitionInto(a, e, 1e-6, "rnk")
		partitionInto(b, e, 1e-6, "softmax-log-energy")
		partitionInto(c, e, 1e-6, "softmax-energy")
		for k, v := range a {
			if math.Abs(v-b[k]) > 1e-14 {
				t.Fatalf("RNK/log-energy mismatch: %g %g", v, b[k])
			}
			if k < len(e) && e[k] == 0 && (v != 0 || b[k] != 0 || (e[1] < 100 && c[k] <= 0)) {
				t.Fatal("zero behavior mismatch")
			}
		}
		for _, s := range [][]float64{a, b, c} {
			sum := 0.0
			for _, v := range s {
				sum += v
			}
			if math.Abs(sum-1) > 1e-14 {
				t.Fatal(sum)
			}
		}
	}
}
func BenchmarkRNKPartitions(b *testing.B) {
	for _, n := range []int{4, 128, 1024} {
		for _, mode := range []string{"rnk", "softmax-energy", "softmax-log-energy"} {
			b.Run(fmtName(n, mode), func(b *testing.B) {
				e := make([]float64, n)
				a := make([]float64, n+1)
				for i := range e {
					e[i] = float64((i%17)+1) / 17
				}
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					partitionInto(a, e, 1e-6, mode)
				}
			})
		}
	}
}
func fmtName(n int, m string) string {
	switch n {
	case 4:
		return "4/" + m
	case 128:
		return "128/" + m
	default:
		return "1024/" + m
	}
}
