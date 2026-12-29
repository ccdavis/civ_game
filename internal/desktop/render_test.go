package desktop

import (
	"testing"

	"kalyria/internal/art"
	"kalyria/internal/game"
)

func TestRenderArtAndMapPureGo(t *testing.T) {
	w, err := game.CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}

	// Verify all 7 nations' city art + muster + scholars rasterize cleanly without error
	for _, nid := range game.NationOrder {
		cityPic := art.OfCity(w, w.Nations[nid])
		img, err := RenderArt(cityPic, 480, 160)
		if err != nil {
			t.Fatalf("RenderArt(city %s) failed: %v", nid, err)
		}
		if img.Bounds().Dx() != 480 || img.Bounds().Dy() != 160 {
			t.Fatalf("unexpected image bounds for %s: %v", nid, img.Bounds())
		}
	}

	musterPic := art.OfMuster(w, w.Nations["orestia"])
	if _, err := RenderArt(musterPic, 480, 160); err != nil {
		t.Fatalf("RenderArt(muster) failed: %v", err)
	}
	if _, err := RenderArt(art.OfScholars(w.Nations["orestia"]), 480, 160); err != nil {
		t.Fatalf("RenderArt(scholars) failed: %v", err)
	}

	// Verify map rendering and hit-testing
	mapImg, regions := RenderMap(w, 460, 320)
	if mapImg.Bounds().Dx() != 460 || mapImg.Bounds().Dy() != 320 {
		t.Fatalf("unexpected map bounds: %v", mapImg.Bounds())
	}
	if len(regions) != len(game.KalyriaProvinces) {
		t.Fatalf("expected %d hit regions, got %d", len(game.KalyriaProvinces), len(regions))
	}
	// Hit-testing the centroid of the first region should find a province
	r0 := regions[0]
	cx, cy := 0, 0
	for _, p := range r0.Points {
		cx += p.X
		cy += p.Y
	}
	cx /= len(r0.Points)
	cy /= len(r0.Points)
	hit, ok := HitTestMap(regions, cx, cy)
	if !ok || hit.OwnerID == "" {
		t.Fatalf("expected map hit at (%d,%d), got ok=%v hit=%+v", cx, cy, ok, hit)
	}
}
