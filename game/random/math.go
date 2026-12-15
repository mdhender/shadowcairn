package random

import (
	"cmp"
	"math"
)

// Mathematical constants from mstd_math.
const (
	Pi             = 3.14159265358979
	RootOf2        = 1.4142135623731
	EulerNumber    = 2.71828182845905
	Epsilon        = 0.01
	VeryHighNumber = 100000.0
	Infinite       = -1
)

// Frac returns the post-decimal part of x using truncation toward zero,
// matching VBA's x - Fix(x).
func Frac(x float64) float64 {
	return x - math.Trunc(x)
}

// Round implements mstd_math.Round, rounding to exactness decimal places
// (default 0). Note: VBA's implementation checks Frac(n) >= 0.5, so negative
// numbers truncate toward zero as in Fix(n).
func Round(number float64, exactness ...float64) float64 {
	ex := 0.0
	if len(exactness) > 0 {
		ex = exactness[0]
	}
	scale := math.Pow(10, ex)
	scaled := number * scale
	if Frac(scaled) >= 0.5 {
		scaled = math.Trunc(scaled) + 1
	} else {
		scaled = math.Trunc(scaled)
	}
	return scaled / scale
}

// RoundToTwo implements mstd_math.Round_To_Two.
func RoundToTwo(number float64, exactness ...float64) float64 {
	ex := 0.0
	if len(exactness) > 0 {
		ex = exactness[0]
	}
	return Round(number*5, ex-1) / 5
}

// RoundToFive implements mstd_math.Round_To_Five.
func RoundToFive(number float64, exactness ...float64) float64 {
	ex := 0.0
	if len(exactness) > 0 {
		ex = exactness[0]
	}
	return Round(number*2, ex-1) / 2
}

// RandomRound implements mstd_math.Random_Round, rounding randomly up or down
// with probability equal to the fractional part.
func RandomRound(number, rnd float64, exactness ...float64) float64 {
	ex := 0.0
	if len(exactness) > 0 {
		ex = exactness[0]
	}
	scale := math.Pow(10, ex)
	scaled := number * scale
	fl := math.Floor(scaled)
	if rnd < scaled-fl {
		scaled = fl + 1
	} else {
		scaled = fl
	}
	return scaled / scale
}

// RandomInt implements mstd_math.Random_Integer, returning an integer in
// [lower, upper] inclusive for rnd in [0, 1).
func RandomInt(rnd float64, lower, upper int) int {
	return int(math.Floor(float64(upper-lower+1)*rnd + float64(lower)))
}

// RandomBool implements mstd_math.Random_Boolean: RandomInt(rnd, 0, 1) != 1.
func RandomBool(rnd float64) bool {
	return RandomInt(rnd, 0, 1) != 1
}

// RandomVariation implements mstd_math.Random_Variation, producing a
// multiplicative factor whose expected value is 1.
func RandomVariation(variation, rnd float64) float64 {
	switch {
	case variation >= 0 && variation <= 1:
		return 1 - variation + 2*variation*rnd
	case variation > 1:
		return (variation-1/variation)*math.Pow(rnd, variation) + 1/variation
	default:
		return 1
	}
}

// RandomSelect implements mstd_math.Random_Select for a non-empty slice of
// items using rnd in [0, 1). Returns the zero value and false if items is empty.
func RandomSelect[T any](rnd float64, items ...T) (T, bool) {
	var zero T
	if len(items) == 0 {
		return zero, false
	}
	idx := int(math.Floor(rnd * float64(len(items))))
	if idx < 0 {
		idx = 0
	} else if idx >= len(items) {
		idx = len(items) - 1
	}
	return items[idx], true
}

// Clamp implements mstd_math.Value_In_Bounds.
func Clamp[T cmp.Ordered](val, lower, upper T) T {
	if val < lower {
		return lower
	}
	if val > upper {
		return upper
	}
	return val
}

// Dist implements mstd_math.Dist (Euclidean distance).
func Dist(x1, y1, x2, y2 float64) float64 {
	dx := x1 - x2
	dy := y1 - y2
	return math.Sqrt(dx*dx + dy*dy)
}

// LogX implements mstd_math.LogX (logarithm of x to base).
func LogX(x, base float64) float64 {
	return math.Log(x) / math.Log(base)
}

// SharpJumpProbability implements mstd_math.Sharp_Jump_Probability_Curve.
func SharpJumpProbability(x, evenX, highX, highProb float64) float64 {
	if evenX == highX {
		return 0
	}
	return (math.Atan((x-evenX)/(highX-evenX)*math.Tan(highProb*Pi+Pi/2)) + Pi/2) / Pi
}

// ModifyProbability implements mstd_math.Modify_Probability.
func ModifyProbability(prob, exponent float64) float64 {
	p := 2*prob - 1
	res := math.Pow(math.Abs(p), exponent) * sign(p)
	return res/2 + 0.5
}

// SingleElevation implements mstd_math.Single_Elevation_Func.
func SingleElevation(x, highVal, highPos float32) float32 {
	if x < 0 {
		return 0
	}
	b := float32(math.Pow(EulerNumber, 1/float64(highPos)))
	c := highVal * float32(math.Pow(float64(b), float64(highPos))) / highPos
	return c * x * float32(math.Pow(float64(b), float64(-x)))
}

// FracMod implements mstd_math.FracMod.
func FracMod(d1, d2 float64) float64 {
	absD2 := math.Abs(d2)
	res := Frac(d1/absD2) * absD2
	if res < 0 {
		res = d2 + math.Abs(res)
	}
	return res
}

// SinToRnd implements mstd_math.SinToRnd.
func SinToRnd(d float64) float64 {
	return math.Sin(d)/2 + 0.5
}

// SafeDiv implements mstd_math.Save_Division.
func SafeDiv(a, b, onZero float64) float64 {
	if b == 0 {
		return onZero
	}
	return a / b
}

// ArithNorm implements mstd_math.Arith_Norm_Vector, returning a new slice whose
// elements sum to 1 (equal parts if all weights are 0).
func ArithNorm(weights []float64) []float64 {
	out := make([]float64, len(weights))
	if len(weights) == 0 {
		return out
	}
	var sum float64
	for _, w := range weights {
		sum += math.Abs(w)
	}
	if sum == 0 {
		eq := 1.0 / float64(len(weights))
		for i := range out {
			out[i] = eq
		}
		return out
	}
	if sum == 1 {
		copy(out, weights)
		return out
	}
	for i, w := range weights {
		out[i] = math.Abs(w) / sum
	}
	return out
}

// BitCheck implements mstd_math.Bit_Check.
func BitCheck(b byte, exp int) bool {
	if exp < 0 || exp > 7 {
		return false
	}
	return (b & (1 << uint(exp))) != 0
}

// BitCount implements mstd_math.Bit_Count.
func BitCount(b byte, want bool) int {
	count := 0
	for i := range 8 {
		if BitCheck(b, i) == want {
			count++
		}
	}
	return count
}

// DrawLine implements mstd_math.Draw_Line_Algorithm (Bresenham's algorithm).
func DrawLine(x1, y1, x2, y2 int) [][2]int {
	deltax := absInt(x2 - x1)
	deltay := absInt(y2 - y1)
	x, y := x1, y1

	xinc1, xinc2 := 1, 1
	if x2 < x1 {
		xinc1, xinc2 = -1, -1
	}
	yinc1, yinc2 := 1, 1
	if y2 < y1 {
		yinc1, yinc2 = -1, -1
	}

	var den, num, numadd, numpixels int
	if deltax >= deltay {
		xinc1 = 0
		yinc2 = 0
		den = deltax
		num = deltax / 2
		numadd = deltay
		numpixels = deltax
	} else {
		xinc2 = 0
		yinc1 = 0
		den = deltay
		num = deltay / 2
		numadd = deltax
		numpixels = deltay
	}

	pts := make([][2]int, numpixels+1)
	for cur := 0; cur <= numpixels; cur++ {
		pts[cur] = [2]int{x, y}
		num += numadd
		if num >= den {
			num -= den
			x += xinc1
			y += yinc1
		}
		x += xinc2
		y += yinc2
	}
	return pts
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
