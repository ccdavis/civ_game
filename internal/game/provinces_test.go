package game

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestProvinceOwnershipInitializationTransferAndSVGShading(t *testing.T) {
	w := mustNewWorld(t, "orestia", "roman", 42, 50)

	// Verify all 31 provinces match initial nation counts
	counts := make(map[string]int)
	for _, p := range KalyriaProvinces {
		owner := w.ProvinceOwners[p.ID]
		if owner != p.InitialOwner {
			t.Fatalf("province %s owner=%q want %q", p.ID, owner, p.InitialOwner)
		}
		counts[owner]++
	}
	for nid, n := range w.Nations {
		if counts[nid] != n.Provinces {
			t.Fatalf("nation %s map province count %d != Nation.Provinces %d", nid, counts[nid], n.Provinces)
		}
	}

	// Transfer a border province from Ardasha to Orestia
	moved := w.TransferBorderProvince("orestia", "ardasha")
	if moved == "" {
		t.Fatalf("expected border province to transfer from ardasha to orestia")
	}
	w.Nations["orestia"].Provinces++
	w.Nations["ardasha"].Provinces--

	// Render SVG and verify valid XML + province polygons + country colors + transferred owner
	svg := RenderSVGMap(w)
	var root struct {
		XMLName xml.Name
	}
	if err := xml.Unmarshal([]byte(svg), &root); err != nil {
		t.Fatalf("RenderSVGMap produced invalid XML: %v", err)
	}
	if !strings.Contains(svg, `id="kalyria-provinces"`) || !strings.Contains(svg, `PROVINCE CONTROL`) {
		t.Fatalf("expected province shading group and legend in SVG")
	}
	if !strings.Contains(svg, `formerly Ardasha`) {
		t.Fatalf("expected conquered province tooltip to reflect transfer from Ardasha")
	}
	for _, nid := range NationOrder {
		col := GetNationMapColor(nid)
		if !strings.Contains(svg, col.Fill) {
			t.Fatalf("SVG missing country fill color %s for %s", col.Fill, nid)
		}
	}
}
