// Command ref prints reference values from the Go game for the retro port's tests to match.
// Build it for a 32-bit target (GOARCH=386) so that Exp, Log and Pow are Go's portable code.
//
//	ref basics                                dice, math and number formatting
//	ref sim <nation> <doctrine> <seed> <years>  the world as JSON at the start and after each year,
//	                                            with every realm (the player's too) left to itself
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"

	"kalyria/internal/game"
)

func bits(f float64) string { return fmt.Sprintf("%016x", math.Float64bits(f)) }

func basics() {
	seeds := []int64{1, 42, 2026, -5, 123456789012, 7919 * 31}
	for _, seed := range seeds {
		s1 := uint64(seed) ^ 0x9e3779b97f4a7c15
		s2 := uint64(seed)*6364136223846793005 + 1442695040888963407
		raw := rand.New(rand.NewPCG(s1, s2))
		fmt.Printf("seed %d u64", seed)
		for range 4 {
			fmt.Printf(" %016x", raw.Uint64())
		}
		fmt.Println()

		r := game.NewRNG(seed)
		fmt.Printf("seed %d f64", seed)
		for range 4 {
			fmt.Printf(" %s", bits(r.Float64()))
		}
		fmt.Println()
		fmt.Printf("seed %d intn", seed)
		for _, n := range []int{1, 2, 3, 7, 10, 100, 1000, 65536, 1000000, 999900} {
			for range 3 {
				fmt.Printf(" %d", r.Range(0, n-1))
			}
		}
		fmt.Println()
		fmt.Printf("seed %d mix %d %s %d %s\n", seed, r.Range(3, 9), bits(r.Uniform(1.5, 9.25)), r.Range(-20, 20), bits(r.Uniform(-1, 1)))
		items := []int{10, 20, 30, 40, 50}
		weights := []float64{0.5, 0, 2.5, 1, 0.25}
		fmt.Printf("seed %d pick", seed)
		for range 6 {
			fmt.Printf(" %d %d", r.Pick(items), r.WeightedPick(items, weights))
		}
		fmt.Println()
	}

	xs := []float64{0.0123, 0.5, 0.9, 1.0, 1.2, 10, 37.5, 85.3 / 85.0, 66.0 / 85.0, 123.456, 2500, 0.9999999, 4096}
	ys := []float64{0.65, 0.35, 0.75, 0.45, 0.6, 0.70, 1.24, 3.0, 2.0, -1.5, 0.5, 0.82, 0.9, 1.0, 0.0, 17}
	for _, x := range xs {
		fmt.Printf("pow %s", bits(x))
		for _, y := range ys {
			fmt.Printf(" %s", bits(math.Pow(x, y)))
		}
		fmt.Println()
		fmt.Printf("explog %s %s %s %s\n", bits(x), bits(math.Log(x)), bits(math.Exp(x/7)), bits(math.Exp(-x/3)))
	}
	vals := []float64{0, 0.5, 1.5, 2.5, -0.5, -1.5, 2.675, 1.005, 123.455, 123.445, -0.004, 0.004, 1e-9, 77.77777, 99999.995, 0.15, 0.25, 0.35, -2.5}
	for _, v := range vals {
		fmt.Printf("round %s %s %s %s %s %s\n", bits(v), bits(math.Round(v)), bits(game.RoundTo(v, 0)), bits(game.RoundTo(v, 1)), bits(game.RoundTo(v, 2)), bits(game.RoundTo(v, 3)))
		fmt.Printf("minmax %s %s %s %s\n", bits(math.Max(v, 0)), bits(math.Min(v, 0)), bits(math.Max(0, v)), bits(math.Floor(v)))
	}
	shown := []float64{0, 1, -1, 0.5, 12.5, 3.0, 100, 1e5, 1e6, 123456.7, 1234567.0, 1e20, 1e21, 1e22, 0.0001, 0.00001, 1.0 / 3.0, 2.0 / 3.0, 0.1, 66.66, 1e-7, 123456789.125, -42.75, 2.5e-300, 1.5, 2.5, 6.5, -6.5, 0.25, 0.75, -0.25, 0.125, 0.375, 7.625, 99.5, 0.05, 1234.5, 0.03125, -0.5, 17.25, 3.35}
	for _, v := range shown {
		fmt.Printf("show %s [%v] [%.1f] [%.2f] [%.0f] [%5.1f] [%+.1f]\n", bits(v), v, v, v, v, v, v)
	}
	for _, n := range []int{0, 7, 999, 1000, 12500, -12500, 1234567, -1, 100000, 2147483647} {
		fmt.Printf("comma %d %s\n", n, game.FormatComma(n))
	}
}

// sim prints the world before the first year and after each year. Each world is one JSON
// document on its own line, preceded by a line "== year N".
func sim(args []string) {
	if len(args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: ref sim <nation> <doctrine> <seed> <years>")
		os.Exit(2)
	}
	seed, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	years, err := strconv.Atoi(args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	doctrine := args[1]
	if doctrine == "-" {
		doctrine = ""
	}
	w, err := game.CreateNewWorld(args[0], doctrine, seed, 50)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dump := func() {
		b, err := json.Marshal(w)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("== year %d\n%s\n", w.Year, b)
	}
	dump()
	for i := 0; i < years && !w.GameOver; i++ {
		game.SimulateYear(w, game.SimulateOptions{})
		dump()
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: ref basics | ref sim <nation> <doctrine> <seed> <years>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "basics":
		basics()
	case "sim":
		sim(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "ref: unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}
