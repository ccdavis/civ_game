package game

import (
	"fmt"
	"slices"
	"strings"
)

// NationMapColor holds the cartographic shading palette for each Kalyrian realm.
type NationMapColor struct {
	Fill   string `json:"fill"`
	Stroke string `json:"stroke"`
	Badge  string `json:"badge"`
	Name   string `json:"name"`
}

// NationMapColors gives each realm its shading on the map. The seven fills were chosen by
// measurement, as they appear when drawn over the parchment at ProvinceFillOpacity: every pair is
// at least 16 apart for ordinary vision (15 is the least that can be told apart) and at least 8.4
// apart under simulated red-green colour blindness (8 is the target). Changing a fill or the
// opacity means measuring again.
var NationMapColors = map[string]NationMapColor{
	"thalassos":    {Fill: "#3787e0", Stroke: "#1e4a7b", Badge: "#2c6cb3", Name: "Aegean Blue"},
	"veldria":      {Fill: "#338955", Stroke: "#1c4b2f", Badge: "#296e44", Name: "Forest Green"},
	"orestia":      {Fill: "#8d0d1e", Stroke: "#4e0710", Badge: "#710a18", Name: "Crimson"},
	"kratos":       {Fill: "#4b2f86", Stroke: "#291a4a", Badge: "#3c266b", Name: "Iron Indigo"},
	"ardasha":      {Fill: "#d9a400", Stroke: "#775a00", Badge: "#ae8300", Name: "Royal Gold"},
	"qart_melqart": {Fill: "#d8599f", Stroke: "#773157", Badge: "#ad477f", Name: "Tyrian Rose"},
	"solyma":       {Fill: "#bd5b00", Stroke: "#683200", Badge: "#974900", Name: "Burnt Amber"},
}

// ProvinceFillOpacity is how strongly a realm's colour is laid over the parchment.
const ProvinceFillOpacity = 0.84

// GetNationMapColor returns the shading palette for a nation ID (with a neutral fallback).
func GetNationMapColor(nationID string) NationMapColor {
	if c, ok := NationMapColors[nationID]; ok {
		return c
	}
	return NationMapColor{Fill: "#8c8377", Stroke: "#4e473f", Badge: "#6e665c", Name: "Neutral"}
}

// ProvinceSpec defines one of the 31 canonical map provinces of Kalyria.
type ProvinceSpec struct {
	ID           string
	Name         string
	InitialOwner string
	IsCapital    bool
	Neighbors    []string
	Polygon      []pt
}

// landmass names the body of land a province stands on. Thalassos and Qart-Melqart are islands; the
// provinces listed as their neighbors on other shores lie across water.
func (p ProvinceSpec) landmass() string {
	switch p.InitialOwner {
	case "thalassos", "qart_melqart":
		return p.InitialOwner
	}
	return "mainland"
}

// homeTerrain is the ground an army meets when it fights inside each realm's original provinces.
var homeTerrain = map[string]string{
	"thalassos": "hills", "veldria": "hills", "orestia": "plain", "kratos": "pass",
	"ardasha": "plain", "qart_melqart": "plain", "solyma": "river",
}

// bordersByLand reports whether p touches, on the same landmass, a province nationID holds.
func (w *WorldState) bordersByLand(p ProvinceSpec, nationID string) bool {
	return slices.ContainsFunc(p.Neighbors, func(nb string) bool {
		return w.ProvinceOwners[nb] == nationID && provinceByID[nb].landmass() == p.landmass()
	})
}

// KalyriaProvinces lists all 31 provinces (matching initial realm province counts:
// Thalassos 4, Veldria 4, Orestia 5, Kratos 4, Ardasha 6, Qart-Melqart 4, Solyma 4).
// Polygons partition the mainland and islands cleanly and are clipped to the coastline in SVG.
var KalyriaProvinces = []ProvinceSpec{
	// --- THALASSOS (4) ---
	{
		ID: "thal_ostrakon", Name: "Ostrakon Isle", InitialOwner: "thalassos",
		Neighbors: []string{"thal_sound", "thal_kyme", "vel_west"},
		Polygon:   []pt{{95, 200}, {215, 200}, {215, 268}, {155, 268}, {95, 268}},
	},
	{
		ID: "thal_sound", Name: "Sound of Kyme", InitialOwner: "thalassos",
		Neighbors: []string{"thal_ostrakon", "thal_kyme", "vel_west", "ore_west"},
		Polygon:   []pt{{215, 200}, {318, 200}, {318, 302}, {215, 302}, {215, 268}},
	},
	{
		ID: "thal_kyme", Name: "Kyme-on-the-Sound", InitialOwner: "thalassos", IsCapital: true,
		Neighbors: []string{"thal_ostrakon", "thal_sound", "thal_lykos", "ore_west"},
		Polygon:   []pt{{155, 268}, {215, 268}, {215, 302}, {318, 302}, {318, 358}, {155, 358}},
	},
	{
		ID: "thal_lykos", Name: "Cape Lykos", InitialOwner: "thalassos",
		Neighbors: []string{"thal_kyme", "ore_west", "kra_crags", "qart_west"},
		Polygon:   []pt{{155, 358}, {318, 358}, {318, 434}, {155, 434}},
	},

	// --- VELDRIA (4) ---
	{
		ID: "vel_west", Name: "West Timberlands", InitialOwner: "veldria",
		Neighbors: []string{"vel_branford", "ore_west", "thal_sound", "thal_ostrakon"},
		Polygon:   []pt{{300, 95}, {422, 95}, {422, 259}, {398, 256}, {352, 260}, {300, 260}},
	},
	{
		ID: "vel_branford", Name: "Branford", InitialOwner: "veldria", IsCapital: true,
		Neighbors: []string{"vel_west", "vel_twin", "ore_west", "ore_north"},
		Polygon:   []pt{{422, 95}, {534, 95}, {534, 254}, {492, 252}, {458, 259}, {446, 262}, {422, 259}},
	},
	{
		ID: "vel_twin", Name: "Twin Rivers", InitialOwner: "veldria",
		Neighbors: []string{"vel_branford", "vel_copper", "ore_north", "ard_plains"},
		Polygon:   []pt{{534, 95}, {654, 95}, {654, 224}, {594, 240}, {534, 254}},
	},
	{
		ID: "vel_copper", Name: "Copper Hills", InitialOwner: "veldria",
		Neighbors: []string{"vel_twin", "ard_plains", "ard_north"},
		Polygon:   []pt{{654, 95}, {825, 95}, {825, 140}, {804, 174}, {762, 188}, {712, 204}, {654, 224}},
	},

	// --- ORESTIA (5) ---
	{
		ID: "ore_west", Name: "Saronian Coast", InitialOwner: "orestia",
		Neighbors: []string{"ore_north", "ore_orestium", "ore_halyx", "vel_west", "vel_branford", "kra_crags", "thal_kyme", "thal_sound"},
		Polygon:   []pt{{300, 260}, {352, 260}, {398, 256}, {422, 259}, {446, 262}, {458, 259}, {463, 308}, {468, 348}, {454, 441}, {424, 444}, {350, 444}, {300, 444}},
	},
	{
		ID: "ore_north", Name: "Upper Halyx", InitialOwner: "orestia",
		Neighbors: []string{"ore_west", "ore_orestium", "ore_royal", "vel_branford", "vel_twin", "ard_plains"},
		Polygon:   []pt{{458, 259}, {492, 252}, {534, 254}, {596, 276}, {586, 314}, {463, 308}},
	},
	{
		ID: "ore_orestium", Name: "Orestium", InitialOwner: "orestia", IsCapital: true,
		Neighbors: []string{"ore_west", "ore_north", "ore_royal", "ore_halyx"},
		Polygon:   []pt{{463, 308}, {586, 314}, {586, 376}, {468, 348}},
	},
	{
		ID: "ore_royal", Name: "Royal Road Marches", InitialOwner: "orestia",
		Neighbors: []string{"ore_north", "ore_orestium", "ore_halyx", "ard_plains", "sol_foothills"},
		Polygon:   []pt{{596, 276}, {652, 304}, {682, 356}, {696, 412}, {654, 428}, {612, 442}, {568, 452}, {586, 376}, {586, 314}},
	},
	{
		ID: "ore_halyx", Name: "Lower Halyx Vale", InitialOwner: "orestia",
		Neighbors: []string{"ore_west", "ore_orestium", "ore_royal", "kra_crags", "kra_ironpass", "sol_foothills"},
		Polygon:   []pt{{468, 348}, {586, 376}, {568, 452}, {534, 444}, {498, 438}, {460, 441}, {454, 441}},
	},

	// --- KRATOS (4) ---
	{
		ID: "kra_crags", Name: "West Crags", InitialOwner: "kratos",
		Neighbors: []string{"kra_ironpass", "kra_lakedor", "ore_west", "ore_halyx", "thal_lykos"},
		Polygon:   []pt{{350, 444}, {424, 444}, {454, 441}, {460, 441}, {498, 438}, {496, 512}, {350, 512}},
	},
	{
		ID: "kra_ironpass", Name: "Iron Pass", InitialOwner: "kratos",
		Neighbors: []string{"kra_crags", "kra_lakedor", "kra_basin", "ore_halyx", "sol_foothills"},
		Polygon:   []pt{{498, 438}, {534, 444}, {568, 452}, {572, 496}, {564, 540}, {496, 512}},
	},
	{
		ID: "kra_lakedor", Name: "Lakedor", InitialOwner: "kratos", IsCapital: true,
		Neighbors: []string{"kra_crags", "kra_ironpass", "kra_basin", "qart_isles", "qart_promontory"},
		Polygon:   []pt{{350, 512}, {496, 512}, {488, 665}, {406, 665}, {406, 646}, {386, 612}, {375, 588}, {350, 588}},
	},
	{
		ID: "kra_basin", Name: "Highland Basin", InitialOwner: "kratos",
		Neighbors: []string{"kra_ironpass", "kra_lakedor", "sol_foothills", "sol_delta"},
		Polygon:   []pt{{496, 512}, {564, 540}, {555, 578}, {548, 612}, {548, 665}, {488, 665}},
	},

	// --- SOLYMA (4) ---
	{
		ID: "sol_foothills", Name: "Terraced Foothills", InitialOwner: "solyma",
		Neighbors: []string{"sol_heliopolis", "sol_delta", "ore_royal", "ore_halyx", "kra_ironpass", "kra_basin"},
		Polygon:   []pt{{568, 452}, {612, 442}, {654, 428}, {696, 412}, {678, 504}, {564, 540}, {572, 496}},
	},
	{
		ID: "sol_heliopolis", Name: "Heliopolis-Solyma", InitialOwner: "solyma", IsCapital: true,
		Neighbors: []string{"sol_foothills", "sol_delta", "sol_oasis", "ard_steppe", "ard_midsteppe"},
		Polygon:   []pt{{696, 412}, {748, 450}, {798, 496}, {752, 568}, {656, 574}, {678, 504}},
	},
	{
		ID: "sol_delta", Name: "Halyx Delta", InitialOwner: "solyma",
		Neighbors: []string{"sol_foothills", "sol_heliopolis", "sol_oasis", "kra_basin", "qart_isles"},
		Polygon:   []pt{{564, 540}, {678, 504}, {656, 574}, {752, 568}, {754, 665}, {548, 665}, {548, 612}, {555, 578}},
	},
	{
		ID: "sol_oasis", Name: "Oasis Terraces", InitialOwner: "solyma",
		Neighbors: []string{"sol_heliopolis", "sol_delta", "ard_steppe"},
		Polygon:   []pt{{798, 496}, {844, 546}, {882, 594}, {910, 665}, {754, 665}, {752, 568}},
	},

	// --- ARDASHA (6) ---
	{
		ID: "ard_plains", Name: "Western Plains", InitialOwner: "ardasha",
		Neighbors: []string{"ard_north", "ard_susa", "ard_midsteppe", "vel_twin", "vel_copper", "ore_north", "ore_royal"},
		Polygon:   []pt{{534, 254}, {594, 240}, {654, 224}, {712, 204}, {762, 188}, {804, 174}, {825, 140}, {830, 275}, {798, 386}, {696, 412}, {682, 356}, {652, 304}, {596, 276}},
	},
	{
		ID: "ard_north", Name: "Northern Steppe", InitialOwner: "ardasha",
		Neighbors: []string{"ard_plains", "ard_susa", "ard_estuary", "vel_copper"},
		Polygon:   []pt{{825, 140}, {1130, 140}, {1130, 278}, {968, 278}, {830, 275}},
	},
	{
		ID: "ard_susa", Name: "Susa-Kalyr", InitialOwner: "ardasha", IsCapital: true,
		Neighbors: []string{"ard_plains", "ard_north", "ard_estuary", "ard_midsteppe"},
		Polygon:   []pt{{830, 275}, {968, 278}, {962, 404}, {798, 386}},
	},
	{
		ID: "ard_estuary", Name: "Eastern Estuary", InitialOwner: "ardasha",
		Neighbors: []string{"ard_north", "ard_susa", "ard_steppe"},
		Polygon:   []pt{{968, 278}, {1130, 278}, {1130, 418}, {962, 404}},
	},
	{
		ID: "ard_midsteppe", Name: "Central Steppe", InitialOwner: "ardasha",
		Neighbors: []string{"ard_plains", "ard_susa", "ard_steppe", "sol_heliopolis"},
		Polygon:   []pt{{696, 412}, {798, 386}, {962, 404}, {910, 514}, {798, 496}, {748, 450}},
	},
	{
		ID: "ard_steppe", Name: "Steppe Marches", InitialOwner: "ardasha",
		Neighbors: []string{"ard_estuary", "ard_midsteppe", "sol_oasis", "qart_isles"},
		Polygon:   []pt{{798, 496}, {910, 514}, {962, 404}, {1130, 418}, {1130, 665}, {910, 665}, {882, 594}, {844, 546}},
	},

	// --- QART-MELQART (4) ---
	{
		ID: "qart_west", Name: "Western Harbor", InitialOwner: "qart_melqart",
		Neighbors: []string{"qart_hadasht", "thal_lykos"},
		Polygon:   []pt{{130, 548}, {222, 548}, {222, 685}, {130, 685}},
	},
	{
		ID: "qart_hadasht", Name: "Qart-Hadasht", InitialOwner: "qart_melqart", IsCapital: true,
		Neighbors: []string{"qart_west", "qart_promontory"},
		Polygon:   []pt{{222, 548}, {290, 548}, {290, 685}, {222, 685}},
	},
	{
		ID: "qart_promontory", Name: "Eastern Promontory", InitialOwner: "qart_melqart",
		Neighbors: []string{"qart_hadasht", "qart_isles", "kra_lakedor"},
		Polygon:   []pt{{290, 548}, {348, 548}, {348, 588}, {348, 685}, {290, 685}},
	},
	{
		ID: "qart_isles", Name: "Barrier Isles", InitialOwner: "qart_melqart",
		Neighbors: []string{"qart_promontory", "kra_lakedor", "sol_delta", "ard_steppe"},
		Polygon:   []pt{{348, 588}, {350, 588}, {375, 588}, {386, 612}, {406, 646}, {406, 665}, {406, 685}, {348, 685}},
	},
}

var provinceByID = func() map[string]ProvinceSpec {
	m := make(map[string]ProvinceSpec, len(KalyriaProvinces))
	for _, p := range KalyriaProvinces {
		m[p.ID] = p
	}
	return m
}()

// NormalizeProvinces initializes ProvinceOwners if absent and reconciles map province ownership
// counts with each nation's Provinces field (including when loading legacy saves).
func (w *WorldState) NormalizeProvinces() {
	if w.ProvinceOwners == nil {
		w.ProvinceOwners = make(map[string]string, len(KalyriaProvinces))
	}
	for _, p := range KalyriaProvinces {
		owner, ok := w.ProvinceOwners[p.ID]
		if !ok || w.Nations[owner] == nil {
			w.ProvinceOwners[p.ID] = p.InitialOwner
		}
	}

	// Count current map provinces per nation and reconcile any mismatches (e.g. legacy saves).
	counts := make(map[string]int, len(w.Nations))
	for _, p := range KalyriaProvinces {
		counts[w.ProvinceOwners[p.ID]]++
	}
	for iter := 0; iter < 32; iter++ {
		var deficits, surpluses []string
		for _, nid := range w.OrderedNationIDs() {
			n := w.Nations[nid]
			if !n.Alive {
				continue
			}
			diff := n.Provinces - counts[nid]
			if diff > 0 {
				deficits = append(deficits, nid)
			} else if diff < 0 {
				surpluses = append(surpluses, nid)
			}
		}
		if len(deficits) == 0 || len(surpluses) == 0 {
			break
		}
		moved := false
		for _, winner := range deficits {
			for _, loser := range surpluses {
				if counts[winner] >= w.Nations[winner].Provinces || counts[loser] <= w.Nations[loser].Provinces {
					continue
				}
				if pid := w.pickBorderProvinceToTransfer(winner, loser); pid != "" {
					w.ProvinceOwners[pid] = winner
					counts[winner]++
					counts[loser]--
					moved = true
					break
				}
			}
		}
		if !moved {
			break
		}
	}
}

func (w *WorldState) pickBorderProvinceToTransfer(attackerID, defenderID string) string {
	// Prefer a non-capital province of defenderID adjacent to a province currently owned by attackerID.
	best := ""
	bestScore := -1
	for _, p := range KalyriaProvinces {
		if w.ProvinceOwners[p.ID] != defenderID {
			continue
		}
		if p.IsCapital && p.InitialOwner == defenderID {
			continue
		}
		score := 1
		// Bonus if directly adjacent on the map to any province owned by attackerID
		for _, nbID := range p.Neighbors {
			if w.ProvinceOwners[nbID] == attackerID {
				score += 10
				break
			}
		}
		// An army takes the province it can walk to before one across the water.
		if w.bordersByLand(p, attackerID) {
			score++
		}
		// Bonus if it originally belonged to attackerID (reclaiming lost territory!)
		if p.InitialOwner == attackerID {
			score += 20
		}
		if score > bestScore {
			bestScore = score
			best = p.ID
		}
	}
	return best
}

// TransferBorderProvince flips one border province on the map from defenderID to attackerID,
// returning the transferred province's name (or "" if none available).
func (w *WorldState) TransferBorderProvince(attackerID, defenderID string) string {
	w.NormalizeProvinces()
	pid := w.pickBorderProvinceToTransfer(attackerID, defenderID)
	if pid == "" {
		return ""
	}
	w.ProvinceOwners[pid] = attackerID
	return provinceByID[pid].Name
}

// conquerProvince flips on the map the province a campaign has won, and returns its name.
func (w *WorldState) conquerProvince(c *Campaign) string {
	if c.Frontier {
		w.NormalizeProvinces()
		if p, ok := w.frontierProvince(c.AttackerID, c.DefenderID); ok {
			w.ProvinceOwners[p.ID] = c.AttackerID
			return p.Name
		}
	}
	return w.TransferBorderProvince(c.AttackerID, c.DefenderID)
}

// ProvincesControlledBy returns the ordered names of provinces currently controlled by nationID.
func (w *WorldState) ProvincesControlledBy(nationID string) []string {
	if w == nil {
		return nil
	}
	var out []string
	for _, p := range KalyriaProvinces {
		owner := p.InitialOwner
		if w.ProvinceOwners != nil {
			if o, ok := w.ProvinceOwners[p.ID]; ok && o != "" {
				owner = o
			}
		}
		if owner == nationID {
			out = append(out, p.Name)
		}
	}
	return out
}

func polygonPointsAttr(pts []pt) string {
	parts := make([]string, len(pts))
	for i, p := range pts {
		parts[i] = fmt.Sprintf("%.1f,%.1f", p.x, p.y)
	}
	return strings.Join(parts, " ")
}

// sharedEdgeKey canonically identifies an undirected segment between two rounded points
// so we can render internal province borders vs bold national borders cleanly.
func edgeKey(a, b pt) string {
	ka := fmt.Sprintf("%.0f,%.0f", a.x, a.y)
	kb := fmt.Sprintf("%.0f,%.0f", b.x, b.y)
	if ka <= kb {
		return ka + "|" + kb
	}
	return kb + "|" + ka
}

// Check if any province belongs to an alive nation (helper for rendering).
func isProvinceOwnerAlive(world *WorldState, ownerID string) bool {
	if world == nil {
		return true
	}
	n := world.Nations[ownerID]
	return n != nil && n.Alive
}
