package random

import (
	"math"
)

const (
	// DefaultSeed is VBA's initial 24-bit LCG state (0x50000 = 327680).
	DefaultSeed uint32 = 0x50000

	lcgMultiplier uint64 = 0x43FD43FD // 1140671485
	lcgIncrement  uint64 = 0x00C39EC3 // 12820163
	lcgModulus    uint64 = 0x01000000 // 2^24 = 16777216
	lcgMask       uint64 = lcgModulus - 1

	maxAbsChaos = 0.999999
	minBellPeak = 0.001
	maxBellPeak = 0.999
)

// RNG implements Microsoft Visual Basic / VBA's 24-bit linear congruential
// generator (Rnd / Randomize / Random_Reset) along with the stateful random
// helpers from mstd_math.
type RNG struct {
	seed       uint32
	chaosLevel float32
}

// New returns a generator initialized to VBA's default unseeded state (0x50000).
func New() *RNG {
	return &RNG{seed: DefaultSeed}
}

// NewSeeded returns a generator reset to a deterministic seed, matching
// mstd_math.Random_Reset(seed).
func NewSeeded(seed float64) *RNG {
	r := New()
	r.Reset(seed)
	return r
}

// Seed returns the current 24-bit internal LCG state.
func (r *RNG) Seed() uint32 {
	return r.seed
}

// SetSeed sets the 24-bit internal LCG state directly.
func (r *RNG) SetSeed(seed uint32) {
	r.seed = seed & uint32(lcgMask)
}

// ChaosLevel returns the current plane chaos level used by Roll when no
// explicit chaos level is supplied.
func (r *RNG) ChaosLevel() float32 {
	return r.chaosLevel
}

// SetChaosLevel sets the plane chaos level (gn_Current_Chaos_Level).
func (r *RNG) SetChaosLevel(level float32) {
	r.chaosLevel = level
}

// Rnd advances the generator and returns a single-precision float in [0, 1),
// matching VBA's Rnd() with no argument (or a positive argument).
func (r *RNG) Rnd() float32 {
	return r.RndArg(1)
}

// Rnd64 advances the generator and returns the result promoted to float64,
// matching VBA's implicit Single-to-Double promotion in math expressions.
func (r *RNG) Rnd64() float64 {
	return float64(r.Rnd())
}

// RndArg implements VBA's Rnd(Number As Single) As Single:
//   - number < 0: reseeds deterministically from the IEEE-754 bits of number, then advances once.
//   - number == 0: returns the most recently generated value without advancing.
//   - number > 0: advances the 24-bit LCG and returns seed / 2^24.
func (r *RNG) RndArg(number float32) float32 {
	if number != 0 {
		seed := uint64(r.seed)
		if number < 0 {
			bits := uint64(math.Float32bits(number))
			seed = (bits + (bits >> 24)) & lcgMask
		}
		seed = (seed*lcgMultiplier + lcgIncrement) & lcgMask
		r.seed = uint32(seed)
	}
	return float32(r.seed) / float32(lcgModulus)
}

// Randomize implements VBA's Randomize(Number As Double), XORing the upper
// 32 bits of the IEEE-754 double into bits 8..23 of the 24-bit seed while
// preserving the low 8 bits.
func (r *RNG) Randomize(number float64) {
	hi := uint32(math.Float64bits(number) >> 32)
	mixed := ((hi & 0xFFFF) ^ (hi >> 16)) << 8
	r.seed = (r.seed & 0xFF) | (mixed & 0xFFFF00)
}

// Reset implements mstd_math.Random_Reset(seed): calls Rnd(-1) followed by
// Randomize(seed) to produce a repeatable sequence for a given seed.
func (r *RNG) Reset(seed float64) {
	r.RndArg(-1)
	r.Randomize(seed)
}

// Roll implements mstd_math.Random_Roll. If chaosLevel is omitted, the RNG's
// current chaos level is used.
func (r *RNG) Roll(chaosLevel ...float32) float64 {
	chaos := r.chaosLevel
	if len(chaosLevel) > 0 {
		chaos = chaosLevel[0]
	}

	switch {
	case chaos == 0:
		return r.Rnd64()
	case float64(chaos) < -maxAbsChaos:
		return 0.5
	case float64(chaos) > maxAbsChaos:
		v := r.Rnd64()
		switch {
		case v == 0.5:
			return 0.5
		case v < 0.5:
			return 0
		default:
			return 1
		}
	default:
		widened := r.Rnd64()*2 - 1
		absChaos := math.Abs(float64(chaos))
		exp := math.Pow(1-absChaos, sign(float64(chaos)))
		return sign(widened)*math.Pow(math.Abs(widened), exp)/2 + 0.5
	}
}

// Bell implements mstd_math.Bell_Rnd, returning a value in [0, 1] warped to a
// bell curve centered near peak. peakStrength defaults to 2 and must be >= 1;
// values < 1 fall back to a single Rnd() draw as in VBA.
func (r *RNG) Bell(peak float64, peakStrength ...float64) float64 {
	strength := 2.0
	if len(peakStrength) > 0 {
		strength = peakStrength[0]
	}
	if strength < 1 {
		return r.Rnd64()
	}

	peak = Clamp(peak, minBellPeak, maxBellPeak)
	invert := false
	if peak < 0.5 {
		invert = true
		peak = 1 - peak
	}

	var sum float64
	n := int(math.Floor(strength))
	for range n {
		sum += r.Rnd64()
	}
	if frac := Frac(strength); frac > 0 {
		sum += r.Rnd64() * frac
	}
	res := math.Pow(sum/strength, LogX(peak, 0.5))
	if invert {
		return 1 - res
	}
	return res
}

// SelectByWeights implements mstd_math.Random_Select_by_Weights, returning a
// 0-based index into weights (or -1 if weights is empty). If rnd is omitted,
// one draw is taken from r.Rnd64().
func (r *RNG) SelectByWeights(weights []float64, rnd ...float64) int {
	if len(weights) == 0 {
		return -1
	}
	norm := ArithNorm(weights)
	var choice float64
	if len(rnd) > 0 {
		choice = rnd[0]
	} else {
		choice = r.Rnd64()
	}

	var sum float64
	for i, w := range norm {
		sum += w
		if choice < sum {
			return i
		}
	}
	return len(norm) - 1
}

// BitSelect implements mstd_math.Bit_Select, finding the 1-based position-th bit
// in b matching want (or a random matching bit if position < 0). Returns the
// bit exponent (0..7) or -1 if no matching bit exists or position is out of range.
func (r *RNG) BitSelect(b byte, want bool, position int) int {
	amount := BitCount(b, want)
	if amount == 0 {
		return -1
	}
	if position >= 0 && position > amount {
		return -1
	}
	if position < 0 {
		position = RandomInt(r.Rnd64(), 1, amount)
	}

	exp := -1
	for range position {
		exp++
		for exp < 8 && (BitCheck(b, exp) != want) {
			exp++
		}
		if exp > 7 {
			exp = exp % 8
		}
	}
	return exp
}

func sign(x float64) float64 {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	default:
		return 0
	}
}
