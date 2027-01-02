package bpp

import (
	"fmt"
	"math"
)

// Numerical functions at the B++ word boundary; arguments and outputs use 10^6
// fixed-point units except the exact integer numerator/denominator of log2_ratio.
func uplfNumeric(name string, args []int64) br {
	const scale = 1000000.0
	var count int
	switch name {
	case "uplf_sin_turn", "uplf_cos_turn", "uplf_exp_fixed":
		count = 1
	case "uplf_log2_ratio", "uplf_pow_fixed":
		count = 2
	case "uplf_pow_ratio":
		count = 3
	default:
		return br{}
	}
	if len(args) != count {
		return br{0, true, fmt.Errorf("%s requires %d arguments", name, count)}
	}
	x := float64(args[0]) / scale
	var y float64
	switch name {
	case "uplf_sin_turn":
		y = math.Sin(2 * math.Pi * x)
	case "uplf_cos_turn":
		y = math.Cos(2 * math.Pi * x)
	case "uplf_exp_fixed":
		y = math.Exp(x)
	case "uplf_pow_ratio":
		if x <= 0 || args[2] == 0 {
			return br{0, true, fmt.Errorf("invalid rational power")}
		}
		y = math.Pow(x, float64(args[1])/float64(args[2]))
	case "uplf_pow_fixed":
		if x <= 0 {
			return br{0, true, fmt.Errorf("nonpositive real power base")}
		}
		y = math.Pow(x, float64(args[1])/scale)
	case "uplf_log2_ratio":
		if args[0] <= 0 || args[1] <= 0 {
			return br{0, true, fmt.Errorf("nonpositive logarithm ratio")}
		}
		y = math.Log2(float64(args[0]) / float64(args[1]))
	}
	y = math.Round(y * scale)
	if math.IsNaN(y) || math.IsInf(y, 0) || y >= float64(math.MaxInt64) || y < float64(math.MinInt64) {
		return br{0, true, fmt.Errorf("%s outside fixed-point range", name)}
	}
	return br{int64(y), true, nil}
}
