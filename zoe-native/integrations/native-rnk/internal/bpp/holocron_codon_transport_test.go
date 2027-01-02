package bpp

import (
	"math"
	"testing"
)

func TestSourceCodonTransportNorm(t *testing.T) {
	x := make([]complex128, 64)
	roots := [4]complex128{1, 1i, -1, -1i}
	for a := 0; a < 4; a++ {
		for b := 0; b < 4; b++ {
			x[16*a+4*b] = roots[(4-(a+b)%4)%4] / 4
		}
	}
	for k := 1; k <= 22; k++ {
		r, e := sourceCodonTransport(k, x)
		if e != nil {
			t.Fatal(e)
		}
		want := math.Exp(4 * math.Pi * float64(k) / 11)
		if math.Abs(r.RawNorm2/want-1) > 1e-11 {
			t.Fatal(r.RawNorm2, want)
		}
	}
}
