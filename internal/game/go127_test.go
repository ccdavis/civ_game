package game

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestGo127GenericMethodsAndTypeInference(t *testing.T) {
	rng := NewRNG(127)

	// Go 1.27 generic method RNG.Range with multiple integer types (backed by math/rand/v2.(*Rand).N)
	for range 50 {
		vInt := rng.Range(3, 6)
		if vInt < 3 || vInt > 6 {
			t.Fatalf("Range(int) out of bounds: %d", vInt)
		}
		v64 := rng.Range[int64](10, 20)
		if v64 < 10 || v64 > 20 {
			t.Fatalf("Range(int64) out of bounds: %d", v64)
		}
		vU64 := rng.Range(uint64(100), uint64(105))
		if vU64 < 100 || vU64 > 105 {
			t.Fatalf("Range(uint64) out of bounds: %d", vU64)
		}
	}

	// Go 1.27 generic methods RNG.Pick and RNG.WeightedPick
	picked := rng.Pick([]string{"athenian", "spartan", "roman"})
	if picked != "athenian" && picked != "spartan" && picked != "roman" {
		t.Fatalf("unexpected Pick result: %q", picked)
	}
	wPicked := rng.WeightedPick([]int{1, 2, 3}, []float64{0.0, 1.0, 0.0})
	if wPicked != 2 {
		t.Fatalf("expected WeightedPick 2, got %d", wPicked)
	}

	// Go 1.27 generalized function type inference in composite literals & assignments
	type clampers struct {
		clampInt   func(int, int, int) int
		clampFloat func(float64, float64, float64) float64
	}
	c := clampers{
		clampInt:   Clamp,
		clampFloat: Clamp,
	}
	if c.clampInt(150, -100, 100) != 100 || c.clampFloat(-5.0, 0.0, 100.0) != 0.0 {
		t.Fatalf("generalized function type inference Clamp failed")
	}

	// Go 1.27 promoted field selectors in struct literals
	g := General{Name: "Testos", Competence: 9, Loyalty: 80.0, Trait: "Tactician"}
	if g.Name != "Testos" || g.Competence != 9 || g.Loyalty != 80.0 || g.Trait != "Tactician" {
		t.Fatalf("promoted field selector literal mismatch: %+v", g)
	}
}

func TestJSONv2DeterministicSaveOutput(t *testing.T) {
	w := mustNewWorld(t, "orestia", "roman", 127, 50)
	SimulateYear(w, SimulateOptions{})

	dir := t.TempDir()
	p1 := filepath.Join(dir, "s1.json")
	p2 := filepath.Join(dir, "s2.json")
	if _, err := SaveWorld(w, p1); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveWorld(w, p2); err != nil {
		t.Fatal(err)
	}
	b1, err := os.ReadFile(p1)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := os.ReadFile(p2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b1, b2) {
		t.Fatalf("encoding/json/v2 Deterministic(true) save files differed")
	}
	// Verify embedded NationIdentity / Officer fields are serialized flat (matching legacy Python JSON schema)
	for _, key := range []string{`"short_name":`, `"attractiveness":`, `"competence":`, `"loyalty":`} {
		if !bytes.Contains(b1, []byte(key)) {
			t.Fatalf("expected flat JSON key %s in save file", key)
		}
	}
}
