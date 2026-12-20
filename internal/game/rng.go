package game

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
)

// RNG wraps math/rand/v2 with deterministic seeding, optional scripted test rolls,
// and Go 1.27 generic methods for type-safe sampling.
type RNG struct {
	src   *rand.Rand
	rolls []float64 // optional preset rolls consumed by Float64() in deterministic tests
}

// NewRNG constructs a deterministic PCG-backed RNG from a 64-bit seed.
func NewRNG(seed int64) *RNG {
	s1 := uint64(seed) ^ 0x9e3779b97f4a7c15
	s2 := uint64(seed)*6364136223846793005 + 1442695040888963407
	return &RNG{
		src: rand.New(rand.NewPCG(s1, s2)),
	}
}

// NewFixedRNG constructs an RNG whose Float64 calls consume preset rolls in order
// (falling back to 0.5 once exhausted), matching deterministic test helpers.
func NewFixedRNG(rolls ...float64) *RNG {
	copied := make([]float64, len(rolls))
	copy(copied, rolls)
	return &RNG{
		src:   rand.New(rand.NewPCG(1, 1)),
		rolls: copied,
	}
}

// Float64 returns a pseudo-random float64 in [0.0, 1.0).
func (r *RNG) Float64() float64 {
	if len(r.rolls) > 0 {
		v := r.rolls[0]
		r.rolls = r.rolls[1:]
		return v
	}
	return r.src.Float64()
}

// Uniform returns a float64 uniformly distributed in [lo, hi].
func (r *RNG) Uniform(lo, hi float64) float64 {
	return lo + r.src.Float64()*(hi-lo)
}

// Range returns a random integer in the inclusive range [lo, hi] using Go 1.27
// generic methods and math/rand/v2's generic (*Rand).N method.
func (r *RNG) Range[Int ~int | ~int64 | ~uint64](lo, hi Int) Int {
	if hi <= lo {
		return lo
	}
	return lo + r.src.N(hi-lo+1)
}

// Pick returns a uniformly chosen element from a non-empty slice using a Go 1.27 generic method.
func (r *RNG) Pick[T any](items []T) T {
	if len(items) == 0 {
		var zero T
		return zero
	}
	return items[r.src.N(len(items))]
}

// WeightedPick selects an item proportional to its positive weight using a Go 1.27 generic method.
func (r *RNG) WeightedPick[T any](items []T, weights []float64) T {
	if len(items) == 0 {
		var zero T
		return zero
	}
	total := 0.0
	for i := range items {
		w := 0.0
		if i < len(weights) && weights[i] > 0 {
			w = weights[i]
		}
		total += w
	}
	if total <= 0 {
		return items[0]
	}
	target := r.src.Float64() * total
	acc := 0.0
	for i, item := range items {
		if i < len(weights) && weights[i] > 0 {
			acc += weights[i]
		}
		if target < acc {
			return item
		}
	}
	return items[len(items)-1]
}

// Clamp constrains val to the closed interval [lo, hi].
func Clamp[T cmp.Ordered](val, lo, hi T) T {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

// RoundTo rounds val to the given number of decimal places and normalizes -0.0 to 0.0.
func RoundTo(val float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	r := math.Round(val*pow) / pow
	if r == 0 {
		return 0
	}
	return r
}

// FormatComma formats an integer with thousands separators (e.g. 12500 -> "12,500").
func FormatComma(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// FormatTitle replaces underscores with spaces for display (e.g. "conquer_border" -> "conquer border").
func FormatObjective(obj string) string {
	return strings.ReplaceAll(obj, "_", " ")
}

// FormatSign formats an integer with an explicit + or - sign.
func FormatSign(v int) string {
	return fmt.Sprintf("%+d", v)
}
