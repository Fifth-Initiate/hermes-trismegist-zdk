package bpp

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestExactMonochordConstruction(t *testing.T) {
	m, e := CompileMonochord(readAUCFile("holocron/monochord_kernel.json"))
	if e != nil {
		t.Fatal(e)
	}
	for k, want := range map[int64]int64{4: 8, 5: 21, 6: 12, 8: 15, 10: 19, 0: 22} {
		if got := exactFifthCell(k); got != want {
			t.Fatal(k, got, want)
		}
	}
	if m.Cycle.RatString() != "531441/1048576" || m.Closure.RatString() != "531441/524288" {
		t.Fatal(m.Cycle, m.Closure)
	}
	for j := 0; j < 8; j++ {
		var a [8]complex128
		a[j] = 1
		v := a
		for i := 0; i < 8; i++ {
			v = m.OctatonicTransport(v)
		}
		expected := cmplx.Rect(1, 2*math.Pi*m.Kappa)
		for i, z := range v {
			if i == j {
				if cmplx.Abs(z-expected) > 1e-14 {
					t.Fatal(z, expected)
				}
			} else if z != 0 {
				t.Fatal(z)
			}
		}
	}
}
