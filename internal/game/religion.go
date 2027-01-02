package game

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// ReligionSpec describes a classical religion or regional branch in Kalyria.
type ReligionSpec struct {
	ID              string
	ParentID        string // shared parent tradition (e.g. "saronian" spans Thalassos, Orestia, Kratos)
	Name            string
	ShortName       string
	PriesthoodTitle string
	Monotheistic    bool
	Intolerant      bool
	UrgesConquest   bool    // priesthood urges ruler to conquer neighbors to convert & endow temples
	ScholarRelation string  // "unified", "conflict", "traditionalist", "independent"
	OpposesMedicine bool    // priests oppose secular medicine/philosophy as competing with temple healing
	BattleFervor    float64 // 0..1 belief in supernatural aid in battle
	SeasonalBelief  float64 // 0..1 belief that rites sway weather, harvests, and plagues
	DonationRate    float64 // multiplier on direct popular offerings to temples
	ConversionPower float64 // relative strength of missionary / passive conversion
	// Zeal (0..1) is how readily the faith's followers act on it against a state that is not
	// theirs: agitating as a minority, and siding with a co-religionist invader (see faithwar.go).
	Zeal        float64
	Description string
}

// ReligionOrder defines the canonical display and iteration order of Kalyria's 7 religious branches.
var ReligionOrder = []string{
	"saronian_civic",
	"saronian_augury",
	"saronian_martial",
	"solymic_solar",
	"flame_ardasha",
	"melqart_covenant",
	"sylvan_hearth",
}

// Religions holds the 7 distinct religions and branches across Kalyria's seven civilizations.
var Religions = map[string]ReligionSpec{
	"saronian_civic": {
		ID:              "saronian_civic",
		ParentID:        "saronian",
		Name:            "Saronian Civic Cult (Sea & Agora Branch)",
		ShortName:       "Saronian Civic",
		PriesthoodTitle: "Oracle-Wardens of the Gulf",
		Monotheistic:    false,
		Intolerant:      false,
		UrgesConquest:   false,
		ScholarRelation: "independent",
		OpposesMedicine: false,
		BattleFervor:    0.30,
		SeasonalBelief:  0.40,
		DonationRate:    0.85,
		ConversionPower: 0.40,
		Zeal:            0.15,
		Description:     "A maritime polytheism honoring the gods of sea, craft, and the city agora. Tolerant of foreign shrines and modest in its claims upon the state, it coexists amicably with natural philosophers.",
	},
	"saronian_augury": {
		ID:              "saronian_augury",
		ParentID:        "saronian",
		Name:            "Saronian State Augury (Halyx Rite)",
		ShortName:       "Saronian Augury",
		PriesthoodTitle: "College of Halyx Augurs",
		Monotheistic:    false,
		Intolerant:      false,
		UrgesConquest:   true,
		ScholarRelation: "independent",
		OpposesMedicine: false,
		BattleFervor:    0.60,
		SeasonalBelief:  0.55,
		DonationRate:    1.00,
		ConversionPower: 0.55,
		Zeal:            0.40,
		Description:     "A civic rite of the Saronian pantheon rooted in bird-augury, public vows, and sacred oaths. Though ready to welcome foreign gods into its calendar, its augurs readily read the auspices in favor of conquest.",
	},
	"saronian_martial": {
		ID:              "saronian_martial",
		ParentID:        "saronian",
		Name:            "Saronian Hero-Cult (Iron Rite)",
		ShortName:       "Saronian Iron Rite",
		PriesthoodTitle: "Priests of the Twin Heroes",
		Monotheistic:    false,
		Intolerant:      false,
		UrgesConquest:   true,
		ScholarRelation: "traditionalist",
		OpposesMedicine: false,
		BattleFervor:    0.90,
		SeasonalBelief:  0.45,
		DonationRate:    0.75,
		ConversionPower: 0.45,
		Zeal:            0.55,
		Description:     "An austere warrior cult of the Saronian tradition venerating hero-ancestors and battlefield omens. Its priests hold that blood-sacrifice and favorable entrails decide the fate of armies, and view foreign learning with suspicion.",
	},
	"solymic_solar": {
		ID:              "solymic_solar",
		ParentID:        "solymic",
		Name:            "The Solar Canon (Sun-Temples of Solyma)",
		ShortName:       "Solar Canon",
		PriesthoodTitle: "College of Sun-Scribes",
		Monotheistic:    true,
		Intolerant:      true,
		UrgesConquest:   false,
		ScholarRelation: "unified",
		OpposesMedicine: false,
		BattleFervor:    0.65,
		SeasonalBelief:  0.95,
		DonationRate:    1.25,
		ConversionPower: 0.85,
		Zeal:            0.50,
		Description:     "Ancient worship of the One Undying Sun. In Solyma the priesthood and the learned orders are one—astronomers, physicians, and temple scribes alike—fostering inquiry at home while brooking no rival cult.",
	},
	"flame_ardasha": {
		ID:              "flame_ardasha",
		ParentID:        "flame",
		Name:            "Order of the Eternal Flame",
		ShortName:       "Eternal Flame",
		PriesthoodTitle: "High Magi of the Eternal Flame",
		Monotheistic:    true,
		Intolerant:      true,
		UrgesConquest:   true,
		ScholarRelation: "conflict",
		OpposesMedicine: true,
		BattleFervor:    0.85,
		SeasonalBelief:  0.80,
		DonationRate:    1.30,
		ConversionPower: 1.05,
		Zeal:            0.90,
		Description:     "A militant fire-priesthood proclaiming eternal war between sacred order and darkness. Exclusive and zealous, its magi urge wars of conquest to endow new fire-altars and oppose lay physicians whose clinics rival temple healing.",
	},
	"melqart_covenant": {
		ID:              "melqart_covenant",
		ParentID:        "melqart",
		Name:            "Covenant of Ba'al-Melqart",
		ShortName:       "Ba'al-Melqart",
		PriesthoodTitle: "High Sanctuary of Melqart",
		Monotheistic:    true,
		Intolerant:      true,
		UrgesConquest:   true,
		ScholarRelation: "conflict",
		OpposesMedicine: true,
		BattleFervor:    0.75,
		SeasonalBelief:  0.85,
		DonationRate:    1.45,
		ConversionPower: 0.75,
		Zeal:            0.75,
		Description:     "A wealthy maritime temple hierarchy enriched by merchant tithes and votive offerings. Teaching that stern vows govern tempest and pestilence alike, its sanctuaries urge profitable conquests and resist lay medicine that diminishes temple revenues.",
	},
	"sylvan_hearth": {
		ID:              "sylvan_hearth",
		ParentID:        "sylvan",
		Name:            "Old Hearth & Twin-River Lore",
		ShortName:       "Hearth & River",
		PriesthoodTitle: "Keepers of the Sacred Ash",
		Monotheistic:    false,
		Intolerant:      false,
		UrgesConquest:   false,
		ScholarRelation: "independent",
		OpposesMedicine: false,
		BattleFervor:    0.25,
		SeasonalBelief:  0.50,
		DonationRate:    0.55,
		ConversionPower: 0.30,
		Zeal:            0.10,
		Description:     "Northern reverence for ancestral hearths, cedar groves, and the spirits of the twin rivers. Hospitable to neighboring rites and light in its demands upon clan elders, it places no bar before practical learning.",
	},
}

// ReligiousRequest represents a pending demand or appeal from the realm's priesthood.
type ReligiousRequest struct {
	Kind           string  `json:"kind"` // "donation", "temple_project", "conquest_urge", "oppose_medicine"
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	TargetNationID string  `json:"target_nation_id,omitempty"`
	CoinCost       float64 `json:"coin_cost,omitempty"`
	TimberCost     float64 `json:"timber_cost,omitempty"`
	YearsLeft      int     `json:"years_left"`
	Accepted       bool    `json:"accepted,omitempty"`
}

func thePriesthood(name string) string {
	if strings.HasPrefix(strings.ToLower(name), "the ") {
		return name
	}
	return "the " + name
}

// PatronizeAnnualCost returns the annual royal stipend required under the "patronize" policy.
func (t TempleState) PatronizeAnnualCost() float64 {
	return RoundTo(8.0+(t.PriesthoodInfluence/100.0)*14.0, 1)
}

// TempleState tracks a realm's temples, priesthood influence/satisfaction, wealth, and religious demographics.
type TempleState struct {
	StateReligionID        string             `json:"state_religion_id"`
	FaithShares            map[string]float64 `json:"faith_shares"`
	PriesthoodName         string             `json:"priesthood_name"`
	PriesthoodInfluence    float64            `json:"priesthood_influence"`    // 5..100
	PriesthoodSatisfaction float64            `json:"priesthood_satisfaction"` // 0..100
	TempleWealth           float64            `json:"temple_wealth"`           // accumulated offerings & endowments
	TempleNetwork          float64            `json:"temple_network"`          // 5..100 scale of sanctuaries/temples
	GreatTemples           int                `json:"great_temples,omitempty"` // founded by the throne
	Policy                 string             `json:"policy"`                  // "patronize", "balanced", "restrain"
	RitesHeldThisYear      bool               `json:"rites_held_this_year,omitempty"`
	LastPopularOfferings   float64            `json:"last_popular_offerings,omitempty"`
	PendingRequest         *ReligiousRequest  `json:"pending_request,omitempty"`
}

// InitDefaultReligion builds a realm's historical starting religion, minorities, and priesthood state.
func InitDefaultReligion(nationID string) TempleState {
	switch nationID {
	case "thalassos":
		return TempleState{
			StateReligionID:        "saronian_civic",
			FaithShares:            map[string]float64{"saronian_civic": 0.72, "melqart_covenant": 0.18, "solymic_solar": 0.10},
			PriesthoodName:         Religions["saronian_civic"].PriesthoodTitle,
			PriesthoodInfluence:    38.0,
			PriesthoodSatisfaction: 68.0,
			TempleWealth:           45.0,
			TempleNetwork:          46.0,
			Policy:                 "balanced",
		}
	case "orestia":
		return TempleState{
			StateReligionID:        "saronian_augury",
			FaithShares:            map[string]float64{"saronian_augury": 0.74, "sylvan_hearth": 0.14, "saronian_civic": 0.12},
			PriesthoodName:         Religions["saronian_augury"].PriesthoodTitle,
			PriesthoodInfluence:    55.0,
			PriesthoodSatisfaction: 70.0,
			TempleWealth:           58.0,
			TempleNetwork:          54.0,
			Policy:                 "balanced",
		}
	case "kratos":
		return TempleState{
			StateReligionID:        "saronian_martial",
			FaithShares:            map[string]float64{"saronian_martial": 0.76, "sylvan_hearth": 0.14, "solymic_solar": 0.10},
			PriesthoodName:         Religions["saronian_martial"].PriesthoodTitle,
			PriesthoodInfluence:    64.0,
			PriesthoodSatisfaction: 72.0,
			TempleWealth:           34.0,
			TempleNetwork:          48.0,
			Policy:                 "patronize",
		}
	case "ardasha":
		return TempleState{
			StateReligionID:        "flame_ardasha",
			FaithShares:            map[string]float64{"flame_ardasha": 0.70, "solymic_solar": 0.18, "saronian_augury": 0.12},
			PriesthoodName:         Religions["flame_ardasha"].PriesthoodTitle,
			PriesthoodInfluence:    76.0,
			PriesthoodSatisfaction: 66.0,
			TempleWealth:           115.0,
			TempleNetwork:          74.0,
			Policy:                 "patronize",
		}
	case "qart_melqart":
		return TempleState{
			StateReligionID:        "melqart_covenant",
			FaithShares:            map[string]float64{"melqart_covenant": 0.74, "saronian_civic": 0.16, "solymic_solar": 0.10},
			PriesthoodName:         Religions["melqart_covenant"].PriesthoodTitle,
			PriesthoodInfluence:    70.0,
			PriesthoodSatisfaction: 68.0,
			TempleWealth:           130.0,
			TempleNetwork:          68.0,
			Policy:                 "patronize",
		}
	case "veldria":
		return TempleState{
			StateReligionID:        "sylvan_hearth",
			FaithShares:            map[string]float64{"sylvan_hearth": 0.82, "saronian_augury": 0.12, "saronian_civic": 0.06},
			PriesthoodName:         Religions["sylvan_hearth"].PriesthoodTitle,
			PriesthoodInfluence:    28.0,
			PriesthoodSatisfaction: 74.0,
			TempleWealth:           22.0,
			TempleNetwork:          30.0,
			Policy:                 "balanced",
		}
	case "solyma":
		return TempleState{
			StateReligionID:        "solymic_solar",
			FaithShares:            map[string]float64{"solymic_solar": 0.84, "melqart_covenant": 0.10, "flame_ardasha": 0.06},
			PriesthoodName:         Religions["solymic_solar"].PriesthoodTitle,
			PriesthoodInfluence:    82.0,
			PriesthoodSatisfaction: 74.0,
			TempleWealth:           120.0,
			TempleNetwork:          82.0,
			Policy:                 "patronize",
		}
	default:
		return TempleState{
			StateReligionID:        "saronian_civic",
			FaithShares:            map[string]float64{"saronian_civic": 1.0},
			PriesthoodName:         Religions["saronian_civic"].PriesthoodTitle,
			PriesthoodInfluence:    45.0,
			PriesthoodSatisfaction: 65.0,
			TempleWealth:           30.0,
			TempleNetwork:          40.0,
			Policy:                 "balanced",
		}
	}
}

// Normalize ensures TempleState has valid religion IDs, normalized faith shares summing to 1.0, and valid bounds.
func (t *TempleState) Normalize(nationID string) {
	if _, ok := Religions[t.StateReligionID]; !ok {
		*t = InitDefaultReligion(nationID)
		return
	}
	if t.PriesthoodName == "" {
		t.PriesthoodName = Religions[t.StateReligionID].PriesthoodTitle
	}
	if t.Policy != "patronize" && t.Policy != "balanced" && t.Policy != "restrain" {
		t.Policy = "balanced"
	}
	t.PriesthoodInfluence = Clamp(t.PriesthoodInfluence, 5.0, 100.0)
	t.PriesthoodSatisfaction = Clamp(t.PriesthoodSatisfaction, 0.0, 100.0)
	t.TempleWealth = math.Max(0.0, t.TempleWealth)
	t.TempleNetwork = Clamp(t.TempleNetwork, 5.0, 100.0)
	t.NormalizeShares()
}

// NormalizeShares prunes negligible slivers (<0.5%) and rescales FaithShares to sum cleanly to 1.0.
func (t *TempleState) NormalizeShares() {
	if len(t.FaithShares) == 0 {
		t.FaithShares = map[string]float64{t.StateReligionID: 1.0}
		return
	}
	sum := 0.0
	for rid, share := range t.FaithShares {
		if _, ok := Religions[rid]; !ok || !(share >= 0.005) {
			delete(t.FaithShares, rid)
		}
	}
	// Summed in a fixed order: float sums depend on it, and a game must replay exactly.
	for _, rid := range ReligionOrder {
		sum += t.FaithShares[rid]
	}
	if sum <= 0.0 {
		t.FaithShares = map[string]float64{t.StateReligionID: 1.0}
		return
	}
	for rid, share := range t.FaithShares {
		t.FaithShares[rid] = RoundTo(share/sum, 4)
	}
	// Fix rounding drift on largest key
	checkSum := 0.0
	maxKey := ""
	maxVal := -1.0
	for _, rid := range ReligionOrder {
		if v, ok := t.FaithShares[rid]; ok {
			checkSum += v
			if v > maxVal {
				maxVal = v
				maxKey = rid
			}
		}
	}
	if maxKey != "" && math.Abs(1.0-checkSum) > 0.00001 {
		t.FaithShares[maxKey] = RoundTo(math.Max(0.0, t.FaithShares[maxKey]+(1.0-checkSum)), 4)
	}
}

// StateFaithShare returns the share (0..1) of the population following the state religion.
func (t TempleState) StateFaithShare() float64 {
	return t.FaithShares[t.StateReligionID]
}

// MinorityFaithShare returns the share (0..1) of the population NOT following the state religion.
func (t TempleState) MinorityFaithShare() float64 {
	return math.Max(0.0, 1.0-t.StateFaithShare())
}

// AlienFaithShare returns the share (0..1) following a completely different parent religion (not even a sister branch).
func (t TempleState) AlienFaithShare() float64 {
	stateParent := Religions[t.StateReligionID].ParentID
	sum := 0.0
	for _, rid := range ReligionOrder {
		if rid != t.StateReligionID && Religions[rid].ParentID != stateParent {
			sum += t.FaithShares[rid]
		}
	}
	return sum
}

// OrderedFaithIDs returns religion IDs present in FaithShares sorted descending by share (tie-broken by ReligionOrder).
func (t TempleState) OrderedFaithIDs() []string {
	var ids []string
	for _, rid := range ReligionOrder {
		if t.FaithShares[rid] > 0.005 {
			ids = append(ids, rid)
		}
	}
	slices.SortStableFunc(ids, func(a, b string) int {
		sa, sb := t.FaithShares[a], t.FaithShares[b]
		if sa > sb {
			return -1
		}
		if sa < sb {
			return 1
		}
		return 0
	})
	return ids
}

// FormatFaithSummary returns a compact readable breakdown like "Hearth & River 82%, Saronian Augury 12%, Saronian Civic 6%"
// with displayed integer percentages guaranteed to sum to 100%.
func (t TempleState) FormatFaithSummary() string {
	ids := t.OrderedFaithIDs()
	if len(ids) == 0 {
		return ""
	}
	pcts := make([]int, len(ids))
	rems := make([]float64, len(ids))
	total := 0
	for i, rid := range ids {
		exact := t.FaithShares[rid] * 100.0
		fl := int(math.Floor(exact))
		pcts[i] = fl
		rems[i] = exact - float64(fl)
		total += fl
	}
	for total < 100 {
		best := 0
		for i := 1; i < len(rems); i++ {
			if rems[i] > rems[best] {
				best = i
			}
		}
		pcts[best]++
		rems[best] = -1.0
		total++
	}
	parts := make([]string, 0, len(ids))
	for i, rid := range ids {
		if pcts[i] <= 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d%%", Religions[rid].ShortName, pcts[i]))
	}
	return strings.Join(parts, ", ")
}

// ReligionsShareParent reports whether two religion IDs belong to the same parent religious tradition.
func ReligionsShareParent(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	ra, okA := Religions[a]
	rb, okB := Religions[b]
	return okA && okB && ra.ParentID == rb.ParentID
}

// BlendForeignPopulation adjusts FaithShares when addedPopK people of faithID join a realm now totaling newTotalPopK.
func (t *TempleState) BlendForeignPopulation(faithID string, addedPopK, newTotalPopK float64) {
	if _, ok := Religions[faithID]; !ok || addedPopK <= 0.01 || newTotalPopK <= 0.1 {
		return
	}
	frac := Clamp(addedPopK/newTotalPopK, 0.0, 0.45)
	if frac <= 0.001 {
		return
	}
	for rid, share := range t.FaithShares {
		t.FaithShares[rid] = share * (1.0 - frac)
	}
	t.FaithShares[faithID] += frac
	t.NormalizeShares()
}

// ConvertToward shifts up to delta (0..1) of minority faith shares into targetFaithID; returns actual shifted fraction.
func (t *TempleState) ConvertToward(targetFaithID string, delta float64) float64 {
	if _, ok := Religions[targetFaithID]; !ok || delta <= 0.0 {
		return 0.0
	}
	nonTarget := 0.0
	for _, rid := range ReligionOrder {
		if rid != targetFaithID {
			nonTarget += t.FaithShares[rid]
		}
	}
	if nonTarget <= 0.005 {
		return 0.0
	}
	actual := math.Min(delta, nonTarget)
	for rid, share := range t.FaithShares {
		if rid != targetFaithID {
			t.FaithShares[rid] = math.Max(0.0, share-actual*(share/nonTarget))
		}
	}
	t.FaithShares[targetFaithID] += actual
	t.NormalizeShares()
	return RoundTo(actual, 4)
}

// ReligiousBattleMoraleBonus computes morale bonus (or penalty if priests denounce the ruler) in battle.
func ReligiousBattleMoraleBonus(n, enemy *Nation) float64 {
	if n == nil {
		return 0.0
	}
	rel, ok := Religions[n.Religion.StateReligionID]
	if !ok {
		return 0.0
	}
	weight := (n.Religion.PriesthoodInfluence / 100.0) * rel.BattleFervor
	if weight <= 0.02 {
		return 0.0
	}
	sat := n.Religion.PriesthoodSatisfaction
	var delta float64
	if sat >= 55.0 {
		delta = ((sat - 50.0) / 50.0) * 8.0 * weight
		if n.Religion.RitesHeldThisYear {
			delta += 3.5 * weight
		}
		if enemy != nil && rel.Intolerant && !ReligionsShareParent(n.Religion.StateReligionID, enemy.Religion.StateReligionID) {
			delta += 2.5 * weight
		}
	} else if sat < 35.0 {
		// Furious priesthood undermines martial morale by declaring ill omens / impiety
		delta = -((35.0 - sat) / 35.0) * 9.0 * weight
	}
	return RoundTo(Clamp(delta, -8.0, 10.0), 1)
}

// ReligiousTechModifier returns the multiplier on annual tech progress for focus and an optional friction message.
func ReligiousTechModifier(n *Nation, focus string) (float64, string) {
	rel, ok := Religions[n.Religion.StateReligionID]
	if !ok {
		return 1.0, ""
	}
	inf := n.Religion.PriesthoodInfluence / 100.0
	sat := n.Religion.PriesthoodSatisfaction

	switch rel.ScholarRelation {
	case "unified":
		// Priests and scholars are one and the same (e.g. Sun-Scribes of Solyma)
		if focus == "philosophy" || focus == "agronomy" {
			if sat >= 60.0 {
				bonus := 0.10 + ((sat-60.0)/40.0)*0.18*inf
				return 1.0 + bonus, ""
			}
			if sat < 35.0 {
				return math.Max(0.78, 1.0-0.22*inf), fmt.Sprintf("Discontent among %s slowed temple scholarship.", n.Religion.PriesthoodName)
			}
		}
		return 1.0, ""

	case "conflict":
		// Strong priesthood opposes secular philosophy/medicine (competes with temple healing offerings)
		if focus == "philosophy" && rel.OpposesMedicine && n.Religion.PriesthoodInfluence >= 48.0 {
			drag := 0.18 + (inf-0.48)*0.40
			if sat < 50.0 {
				drag += 0.08
			}
			if n.Religion.Policy == "restrain" {
				drag *= 0.45
			}
			drag = Clamp(drag, 0.08, 0.40)
			note := fmt.Sprintf("Priest-scholar friction: %s opposed secular medicine & natural philosophy (-%.0f%% speed), fearing clinics will undercut temple healing offerings.",
				thePriesthood(n.Religion.PriesthoodName), drag*100)
			return 1.0 - drag, note
		}
		return 1.0, ""

	case "traditionalist":
		if focus == "philosophy" && n.Religion.PriesthoodInfluence >= 55.0 {
			drag := Clamp(0.10*inf, 0.05, 0.14)
			return 1.0 - drag, ""
		}
		return 1.0, ""

	default:
		return 1.0, ""
	}
}

// RunAnnualReligion simulates direct popular temple donations, self-funded shrines, policy effects,
// scholar-priest friction, weather/season reactions, slow conversion, stability impact, and priesthood requests.
func RunAnnualReligion(nation *Nation, world *WorldState, rng *RNG, weatherName string, weatherMult float64) []string {
	var notes []string
	if !nation.Alive {
		return notes
	}
	r := &nation.Religion
	r.Normalize(nation.ID)
	rel := Religions[r.StateReligionID]

	// 1. Direct popular donations from the faithful populace (self-funding temples!)
	pop := nation.TotalPopulation()
	faithfulPop := pop * r.StateFaithShare()
	medicineLoss := 1.0
	if rel.OpposesMedicine && nation.Tech.Philosophy > 0 {
		// Secular clinics measurably cut into temple healing offerings!
		medicineLoss = math.Max(0.55, 1.0-float64(nation.Tech.Philosophy)*0.09)
	}
	offerings := faithfulPop * 0.016 * rel.DonationRate * (0.45 + 0.55*(r.PriesthoodInfluence/100.0)) * (0.65 + 0.35*(nation.Stability/100.0)) * medicineLoss
	if weatherMult < 0.85 && rel.SeasonalBelief >= 0.50 {
		// Frightened faithful bring extra propitiation offerings in bad seasons
		offerings *= 1.18
	}
	r.LastPopularOfferings = RoundTo(offerings, 1)
	r.TempleWealth += offerings

	// Temples can self-fund local shrine/sanctuary expansion from popular donations
	if r.TempleWealth >= 85.0 && r.TempleNetwork < 96.0 {
		spent := 60.0
		r.TempleWealth -= spent
		r.TempleNetwork = Clamp(r.TempleNetwork+3.5, 5.0, 100.0)
		r.PriesthoodInfluence = Clamp(r.PriesthoodInfluence+1.2, 5.0, 100.0)
		nation.Greer.Capital = Clamp(nation.Greer.Capital+0.5, 12.0, 160.0)
		nation.Greer.SyncWorks(nation.ID)
		if nation.ID == world.PlayerID {
			notes = append(notes, fmt.Sprintf(
				"Temple works: %s devoted %.0f in popular offerings to enlarge local sanctuaries (Temple Network %.0f).",
				thePriesthood(r.PriesthoodName), spent, r.TempleNetwork,
			))
		}
	}

	// Wealthy temples spend excess coffers on ongoing temple upkeep, alms, and civic festivals (prevents runaway hoarding)
	templeUpkeep := r.TempleNetwork * 0.16
	r.TempleWealth = math.Max(0.0, r.TempleWealth-templeUpkeep)
	if r.TempleWealth >= 180.0 {
		excess := r.TempleWealth - 120.0
		charity := RoundTo(excess*0.22, 1)
		r.TempleWealth = math.Max(0.0, r.TempleWealth-charity)
		if r.PriesthoodSatisfaction >= 55.0 {
			nation.Stability = Clamp(nation.Stability+1.5, 0.0, 100.0)
			nation.Prestige = Clamp(nation.Prestige+0.8, 0.0, 100.0)
			if nation.GrainStores < 40.0 && charity >= 25.0 {
				reliefGrain := math.Min(18.0, charity*0.35)
				nation.GrainStores += reliefGrain
				if nation.ID == world.PlayerID {
					notes = append(notes, fmt.Sprintf(
						"Temple alms: %s distributed coin and %.0fk emergency grain from its treasuries (+1.5 Stability).",
						thePriesthood(r.PriesthoodName), reliefGrain,
					))
				}
			}
		}
	}

	// 2. State Religious Policy effects
	switch r.Policy {
	case "patronize":
		patronCost := r.PatronizeAnnualCost()
		if nation.Treasury >= patronCost {
			nation.Treasury -= patronCost
			r.TempleWealth += patronCost * 0.8
			r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction+3.5, 0.0, 100.0)
			r.PriesthoodInfluence = Clamp(r.PriesthoodInfluence+0.8, 5.0, 100.0)
		} else {
			r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction-2.5, 0.0, 100.0)
		}
	case "restrain":
		r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction-4.5, 0.0, 100.0)
		r.PriesthoodInfluence = Clamp(r.PriesthoodInfluence-1.6, 5.0, 100.0)
	default: // balanced
		r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction+(62.0-r.PriesthoodSatisfaction)*0.06, 0.0, 100.0)
	}

	// 3. Priest vs Scholar conflict when funding secular philosophy/medicine
	if rel.OpposesMedicine && nation.Tech.Focus == "philosophy" && nation.Policy.TechPatronage == "generous" && r.PriesthoodInfluence >= 50.0 {
		r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction-3.5, 0.0, 100.0)
		if nation.ID == world.PlayerID {
			notes = append(notes, fmt.Sprintf(
				"Temple healers of %s protested generous funding for secular physicians (-3.5 Priesthood Satisfaction).",
				thePriesthood(r.PriesthoodName),
			))
		}
	}

	// 4. Supernatural beliefs reacting to seasonal weather
	if rel.SeasonalBelief >= 0.45 && r.PriesthoodInfluence >= 35.0 {
		if weatherMult >= 1.10 {
			r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction+2.5*rel.SeasonalBelief, 0.0, 100.0)
			nation.Stability = Clamp(nation.Stability+1.5*rel.SeasonalBelief, 0.0, 100.0)
		} else if weatherMult <= 0.80 {
			if r.RitesHeldThisYear {
				if nation.ID == world.PlayerID {
					notes = append(notes, fmt.Sprintf(
						"Amid %s, your Sacred Rites steadied the faithful of %s against panic.",
						weatherName, rel.ShortName,
					))
				}
			} else {
				stabLoss := RoundTo(2.5*rel.SeasonalBelief*(r.PriesthoodInfluence/100.0), 1)
				nation.Stability = Clamp(nation.Stability-stabLoss, 0.0, 100.0)
				r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction-2.0*rel.SeasonalBelief, 0.0, 100.0)
				if nation.ID == world.PlayerID && stabLoss >= 1.0 {
					notes = append(notes, fmt.Sprintf(
						"Ill omens: %s led devout citizens to question royal piety (-%.1f Stability; Sacred Rites or donations can calm the temples).",
						weatherName, stabLoss,
					))
				}
			}
		}
	}

	// 5. Priesthood satisfaction, captive-priest outrage & interfaith friction impact on civic Stability
	if captivePriests := world.TotalCapturedPriestsOf(nation.ID); captivePriests > 0 {
		satDrop := RoundTo(math.Min(8.0, 2.0+float64(captivePriests)*0.45), 1)
		stabDrop := RoundTo(math.Min(3.0, 0.5+float64(captivePriests)*0.15), 1)
		r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction-satDrop, 0.0, 100.0)
		nation.Stability = Clamp(nation.Stability-stabDrop, 0.0, 100.0)
		if nation.ID == world.PlayerID {
			notes = append(notes, fmt.Sprintf(
				"CAPTIVE PRIESTS: %d %s of %s remain held in foreign hands (-%.1f Priesthood Satisfaction, -%.1f Stability)! Ransom or exchange them in [4] Diplomacy.",
				captivePriests, Pluralize(captivePriests, "priest", "priests"), thePriesthood(r.PriesthoodName), satDrop, stabDrop,
			))
		}
	}
	inf := r.PriesthoodInfluence / 100.0
	if r.PriesthoodSatisfaction >= 62.0 {
		stabLift := ((r.PriesthoodSatisfaction - 60.0) / 40.0) * 3.2 * inf * (0.5 + 0.5*(r.TempleNetwork/100.0))
		nation.Stability = Clamp(nation.Stability+stabLift, 0.0, 100.0)
	} else if r.PriesthoodSatisfaction < 38.0 {
		stabDrag := ((38.0 - r.PriesthoodSatisfaction) / 38.0) * 5.0 * inf
		nation.Stability = Clamp(nation.Stability-stabDrag, 0.0, 100.0)
		if r.PriesthoodSatisfaction < 26.0 && r.PriesthoodInfluence >= 55.0 && rng.Float64() < 0.35 {
			nation.Stability = Clamp(nation.Stability-4.0, 0.0, 100.0)
			notes = append(notes, fmt.Sprintf(
				"RELIGIOUS DISCORD! Alienated priests of %s denounced royal policy from the temple steps (-4 Stability)!",
				thePriesthood(r.PriesthoodName),
			))
		}
	}
	if rel.Intolerant {
		alien := r.AlienFaithShare()
		if alien > 0.16 {
			friction := math.Min(3.0, (alien-0.16)*9.0*inf)
			nation.Stability = Clamp(nation.Stability-friction, 0.0, 100.0)
		}
	}

	// 5b. Zealous foreign faiths among the people breed strife, whatever the state's own piety.
	if loss, worst := religiousStrife(nation); loss > 0.05 {
		nation.Stability = Clamp(nation.Stability-loss, 0.0, 100.0)
		if worst != "" && rng.Float64() < math.Min(0.40, 0.12+(r.FaithShares[worst]-strifeOutbreakShare)*2.0) {
			nation.Stability = Clamp(nation.Stability-2.0, 0.0, 100.0)
			notes = append(notes, fmt.Sprintf(
				"RELIGIOUS STRIFE! Adherents of %s and of %s clashed in the streets of %s; %.0f in every hundred of the people now hold to that foreign rite.",
				FaithWords(worst), FaithWords(rel.ID), nation.Capital, r.FaithShares[worst]*100,
			))
		}
	}

	// 6. Slow, realistic religious conversion & trade-partner minority diffusion
	if r.MinorityFaithShare() > 0.02 && r.TempleNetwork >= 40.0 && r.PriesthoodSatisfaction >= 52.0 {
		passiveRate := 0.003 * rel.ConversionPower * (r.TempleNetwork / 65.0)
		if r.Policy == "patronize" {
			passiveRate *= 1.45
		}
		if rel.Intolerant {
			passiveRate *= 1.35
		}
		r.ConvertToward(r.StateReligionID, passiveRate)
	}
	// Tolerant trading realms occasionally pick up small foreign merchant quarters (capped at 18%)
	if !rel.Intolerant && rng.Float64() < 0.18 {
		partners := world.TradePartnersOf(nation.ID)
		if len(partners) > 0 {
			partnerID := rng.Pick(partners)
			if pN := world.Nations[partnerID]; pN != nil && pN.Religion.StateReligionID != r.StateReligionID {
				pFaith := pN.Religion.StateReligionID
				if r.FaithShares[pFaith] < 0.18 {
					// One in a hundred: a smaller quarter would be pruned as negligible.
					pop := math.Max(200.0, nation.TotalPopulation())
					r.BlendForeignPopulation(pFaith, pop*0.01, pop)
				}
			}
		}
	}

	// 7. Tick or generate Pending Priesthood Request (for player)
	if req := r.PendingRequest; req != nil && req.Kind == "conquest_urge" {
		if tgt := world.Nations[req.TargetNationID]; tgt == nil || !tgt.Alive {
			r.PendingRequest = nil // the realm is gone, and the demand with it
			if nation.ID == world.PlayerID {
				notes = append(notes, "With the fall of the realm our priests urged us to conquer, their sacred demand lapses.")
			}
			return notes
		}
	}
	if r.PendingRequest != nil {
		r.PendingRequest.YearsLeft--
		if r.PendingRequest.YearsLeft <= 0 {
			expired := r.PendingRequest
			r.PendingRequest = nil
			if expired.Accepted {
				r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction-8.0, 0.0, 100.0)
				if nation.ID == world.PlayerID {
					notes = append(notes, fmt.Sprintf(
						"Sacred mandate unfulfilled: %s grew displeased that '%s' was not completed in time (-8 Priesthood Satisfaction).",
						thePriesthood(r.PriesthoodName), expired.Title,
					))
				}
			} else {
				r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction-10.0, 0.0, 100.0)
				if nation.ID == world.PlayerID {
					notes = append(notes, fmt.Sprintf(
						"Priesthood request unanswered: %s grew displeased that their appeal (%s) went ignored (-10 Priesthood Satisfaction).",
						thePriesthood(r.PriesthoodName), expired.Title,
					))
				}
			}
		}
	} else if nation.ID == world.PlayerID {
		reqChance := 0.14 + inf*0.20
		if rng.Float64() < reqChance {
			if req := generatePriesthoodRequest(nation, world, rng); req != nil {
				r.PendingRequest = req
				notes = append(notes, fmt.Sprintf(
					"PRIESTHOOD APPEAL (%s): %s — respond in [8] Religion & Temples.",
					r.PriesthoodName, req.Title,
				))
			}
		}
	}

	// Reset 1-year sacred rites flag at end of year
	r.RitesHeldThisYear = false
	r.NormalizeShares()
	return notes
}

func generatePriesthoodRequest(nation *Nation, world *WorldState, rng *RNG) *ReligiousRequest {
	r := &nation.Religion
	rel := Religions[r.StateReligionID]

	type cand struct {
		req    *ReligiousRequest
		weight float64
	}
	var cands []cand

	// 1. Oppose medicine request (strong conflict religions when player focuses on philosophy/medicine)
	if rel.OpposesMedicine && r.PriesthoodInfluence >= 55.0 && (nation.Tech.Focus == "philosophy" || nation.Tech.Philosophy >= 1) && nation.Policy.TechPatronage != "none" {
		cands = append(cands, cand{
			req: &ReligiousRequest{
				Kind:        "oppose_medicine",
				Title:       "Curb Secular Physicians",
				Description: fmt.Sprintf("%s demands you halt generous state patronage of secular physicians & philosophy, which undercut temple healing offerings.", r.PriesthoodName),
				YearsLeft:   2,
			},
			weight: 2.2,
		})
	}

	// 2. Conquest urge (for faiths that urge expansion to convert & fund temples)
	if rel.UrgesConquest && r.PriesthoodInfluence >= 50.0 {
		var foes []string
		for _, nb := range OrderedNeighbors(nation.ID) {
			t := world.Nations[nb]
			if t != nil && t.Alive && !world.IsAllied(nation.ID, nb) && world.TruceYears(nation.ID, nb) == 0 &&
				!ReligionsShareParent(r.StateReligionID, t.Religion.StateReligionID) {
				foes = append(foes, nb)
			}
		}
		if len(foes) > 0 {
			tgtID := rng.Pick(foes)
			tgt := world.Nations[tgtID]
			cands = append(cands, cand{
				req: &ReligiousRequest{
					Kind:           "conquest_urge",
					Title:          fmt.Sprintf("Sacred Conquest against %s", tgt.ShortName),
					Description:    fmt.Sprintf("%s urges you to seize border lands from %s (%s) to spread %s and endow new temples with spoils!", r.PriesthoodName, tgt.ShortName, Religions[tgt.Religion.StateReligionID].ShortName, rel.ShortName),
					TargetNationID: tgtID,
					YearsLeft:      3,
				},
				weight: 1.6,
			})
		}
	}

	// 3. Temple project request
	if r.TempleNetwork < 88.0 && nation.Treasury >= 90.0 && nation.Greer.Forests >= 20.0 {
		cost := RoundTo(65.0+(r.PriesthoodInfluence/100.0)*35.0, 0)
		cands = append(cands, cand{
			req: &ReligiousRequest{
				Kind:        "temple_project",
				Title:       fmt.Sprintf("Build Grand Sanctuary (%.0f coin, 3 timber)", cost),
				Description: fmt.Sprintf("%s requests royal patronage to raise a grand sanctuary (+10 Temple Network, +14 Satisfaction, +4 Stability, +2.0 Capital).", r.PriesthoodName),
				CoinCost:    cost,
				TimberCost:  3.0,
				YearsLeft:   2,
			},
			weight: 1.4,
		})
	}

	// 4. Direct royal donation request (only when temple coffers are not already overflowing)
	if r.TempleWealth < 180.0 {
		donCost := RoundTo(30.0+(r.PriesthoodInfluence/100.0)*20.0, 0)
		cands = append(cands, cand{
			req: &ReligiousRequest{
				Kind:        "donation",
				Title:       fmt.Sprintf("Sacred Treasury Donation (%.0f coin)", donCost),
				Description: fmt.Sprintf("%s requests a royal offering of %.0f %s for sacred festivals, vestments, and temple alms (+12 Satisfaction, +3 Stability).", thePriesthood(r.PriesthoodName), donCost, nation.CurrencyName),
				CoinCost:    donCost,
				YearsLeft:   2,
			},
			weight: 1.5,
		})
	}

	if len(cands) == 0 {
		return nil
	}
	reqs := make([]*ReligiousRequest, len(cands))
	weights := make([]float64, len(cands))
	for i, c := range cands {
		reqs[i] = c.req
		weights[i] = c.weight
	}
	return rng.WeightedPick(reqs, weights)
}

// CheckConquestUrgeFulfilled rewards the ruler if they conquered a province from a realm urged by their priesthood.
func CheckConquestUrgeFulfilled(world *WorldState, conqueror, defeated *Nation) string {
	req := conqueror.Religion.PendingRequest
	if req == nil || req.Kind != "conquest_urge" || req.TargetNationID != defeated.ID {
		return ""
	}
	conqueror.Religion.PendingRequest = nil
	conqueror.Religion.PriesthoodSatisfaction = Clamp(conqueror.Religion.PriesthoodSatisfaction+16.0, 0.0, 100.0)
	conqueror.Religion.TempleWealth += 35.0
	conqueror.Prestige = Clamp(conqueror.Prestige+4.0, 0.0, 100.0)
	// Modest immediate conversion in newly conquered shrines
	conqueror.Religion.ConvertToward(conqueror.Religion.StateReligionID, 0.03)
	return fmt.Sprintf("SACRED MANDATE FULFILLED! %s hailed the conquest from %s (+16 Priesthood Satisfaction, +35 Temple Wealth, +4 Prestige)!",
		conqueror.Religion.PriesthoodName, defeated.ShortName)
}

// ---------------------------------------------------------------------------
// Player Religious Actions
// ---------------------------------------------------------------------------

func SetReligiousPolicyAction(nation *Nation, policy string) (bool, string) {
	if policy != "patronize" && policy != "balanced" && policy != "restrain" {
		return false, "Invalid religious policy (must be patronize, balanced, or restrain)."
	}
	nation.Religion.Policy = policy
	switch policy {
	case "patronize":
		return true, fmt.Sprintf("Enacted State Patronage of %s (%.0f coin/yr royal stipend strengthens Priesthood Satisfaction and Influence).",
			thePriesthood(nation.Religion.PriesthoodName), nation.Religion.PatronizeAnnualCost())
	case "restrain":
		return true, fmt.Sprintf("Moved to Restrain %s, curbing priestly sway and interference with scholars at the cost of temple displeasure.",
			thePriesthood(nation.Religion.PriesthoodName))
	default:
		return true, fmt.Sprintf("Adopted Balanced Stewardship toward %s, keeping respectful custom without heavy royal stipends.",
			thePriesthood(nation.Religion.PriesthoodName))
	}
}

func DonateToTemplesAction(nation *Nation, world *WorldState) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "temple_donate") {
		return false, "You have already made a royal temple donation this year."
	}
	cost := 35.0
	if nation.Treasury < cost {
		return false, fmt.Sprintf("Need %.0f %s for a royal temple offering (have %.0f).", cost, nation.CurrencyName, nation.Treasury)
	}
	nation.Treasury -= cost
	nation.Religion.TempleWealth += cost
	nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+10.0, 0.0, 100.0)
	nation.Stability = Clamp(nation.Stability+3.0, 0.0, 100.0)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "temple_donate")
	}
	return true, fmt.Sprintf("Donated %.0f %s to %s (Priesthood Satisfaction %.0f, Stability %.0f).",
		cost, nation.CurrencyName, nation.Religion.PriesthoodName, nation.Religion.PriesthoodSatisfaction, nation.Stability)
}

func SponsorTempleProjectAction(nation *Nation, world *WorldState) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "temple_project") {
		return false, "You have already sponsored a temple construction project this year."
	}
	costCoin := 85.0
	timber := 3.0
	importedTimber := false
	if nation.Greer.Forests < 14.0+timber {
		_, _, hasTimberPartner, _ := TradeEndowmentBonuses(nation, world)
		importedTimber = true
		if hasTimberPartner {
			costCoin += 18.0
		} else {
			costCoin += 40.0
		}
		timber = 0
	}
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s to sponsor a grand temple project (have %.0f).", costCoin, nation.CurrencyName, nation.Treasury)
	}
	nation.Treasury -= costCoin
	if timber > 0 {
		nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-timber)
	}
	nation.Religion.TempleNetwork = Clamp(nation.Religion.TempleNetwork+10.0, 5.0, 100.0)
	nation.Religion.GreatTemples++
	nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+12.0, 0.0, 100.0)
	nation.Religion.PriesthoodInfluence = Clamp(nation.Religion.PriesthoodInfluence+2.5, 5.0, 100.0)
	nation.Stability = Clamp(nation.Stability+4.0, 0.0, 100.0)
	nation.Prestige = Clamp(nation.Prestige+3.0, 0.0, 100.0)
	nation.Greer.Capital = Clamp(nation.Greer.Capital+2.0, 12.0, 160.0)
	nation.Greer.SyncWorks(nation.ID)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "temple_project")
	}
	timDesc := fmt.Sprintf("-%.0f timber", timber)
	if importedTimber {
		timDesc = "timber imported"
	}
	return true, fmt.Sprintf("Commissioned a grand sanctuary for %s (-%.0f %s, %s): Temple Network %.0f, Satisfaction %.0f, Stability %.0f (+2.0 Capital).",
		nation.Religion.PriesthoodName, costCoin, nation.CurrencyName, timDesc, nation.Religion.TempleNetwork, nation.Religion.PriesthoodSatisfaction, nation.Stability)
}

func HoldSacredRitesAction(nation *Nation, world *WorldState) (bool, string) {
	if nation.Religion.RitesHeldThisYear || (world != nil && slices.Contains(world.TurnActionsUsed, "sacred_rites")) {
		return false, "Sacred rites and sacrifices have already been performed this year."
	}
	costCoin := 25.0
	costGrain := 6.0
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s for sacred rites and offerings.", costCoin, nation.CurrencyName)
	}
	if nation.GrainStores < costGrain {
		return false, fmt.Sprintf("Need %.0fk grain for altar offerings.", costGrain)
	}
	nation.Treasury -= costCoin
	nation.GrainStores -= costGrain
	nation.Religion.RitesHeldThisYear = true
	nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+6.0, 0.0, 100.0)
	nation.Stability = Clamp(nation.Stability+2.5, 0.0, 100.0)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "sacred_rites")
	}
	rel := Religions[nation.Religion.StateReligionID]
	return true, fmt.Sprintf("Celebrated solemn Sacred Rites of %s (-%.0f %s, -%.0fk grain), heartening the ranks in battle and steadying the faithful against hard seasons and pestilence.",
		rel.ShortName, costCoin, nation.CurrencyName, costGrain)
}

func MissionaryEffortAction(nation *Nation, world *WorldState, rng *RNG) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "missionary") {
		return false, "You have already sponsored a missionary effort this year."
	}
	if nation.Religion.MinorityFaithShare() < 0.02 {
		return false, "Your populace is already overwhelmingly unified in the state religion."
	}
	cost := 45.0
	if nation.Treasury < cost {
		return false, fmt.Sprintf("Need %.0f %s to fund missionary preaching and shrines (have %.0f).", cost, nation.CurrencyName, nation.Treasury)
	}
	rel := Religions[nation.Religion.StateReligionID]
	shifted, stabHit := sponsorHomeMission(nation, rng)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "missionary")
	}
	return true, fmt.Sprintf("Missionaries converted ~%.1f%% of the populace to %s (now %.0f%% of realm; minor resistance -%.1f Stability).",
		shifted*100, rel.ShortName, nation.Religion.StateFaithShare()*100, stabHit)
}

func AnswerReligiousRequestAction(nation *Nation, world *WorldState, accept bool) (bool, string) {
	req := nation.Religion.PendingRequest
	if req == nil {
		return false, "There is no pending priesthood request to answer."
	}
	if !accept {
		title := req.Title
		nation.Religion.PendingRequest = nil
		nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction-10.0, 0.0, 100.0)
		return true, fmt.Sprintf("Declined priesthood request '%s' (%s displeased, -10 Satisfaction, now %.0f).",
			title, nation.Religion.PriesthoodName, nation.Religion.PriesthoodSatisfaction)
	}

	if req.Accepted {
		return false, fmt.Sprintf("You have already sworn to '%s' (%d years left to fulfil it).", req.Title, req.YearsLeft)
	}
	switch req.Kind {
	case "donation":
		if nation.Treasury < req.CoinCost {
			return false, fmt.Sprintf("Need %.0f %s to fulfill the donation request (have %.0f).", req.CoinCost, nation.CurrencyName, math.Floor(nation.Treasury))
		}
		nation.Treasury -= req.CoinCost
		nation.Religion.TempleWealth += req.CoinCost
		nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+12.0, 0.0, 100.0)
		nation.Stability = Clamp(nation.Stability+3.0, 0.0, 100.0)
		nation.Religion.PendingRequest = nil
		return true, fmt.Sprintf("Granted %.0f %s to %s! Priesthood Satisfaction rose to %.0f and Stability to %.0f.",
			req.CoinCost, nation.CurrencyName, nation.Religion.PriesthoodName, nation.Religion.PriesthoodSatisfaction, nation.Stability)

	case "temple_project":
		coinCost := req.CoinCost
		timberCost := req.TimberCost
		if nation.Greer.Forests < 14.0+timberCost {
			_, _, hasTimberPartner, _ := TradeEndowmentBonuses(nation, world)
			if hasTimberPartner {
				coinCost += math.Round(timberCost * 6.0)
			} else {
				coinCost += math.Round(timberCost * 14.0)
			}
			timberCost = 0
		}
		if nation.Treasury < coinCost {
			return false, fmt.Sprintf("Need %.0f %s for the grand sanctuary (have %.0f).", coinCost, nation.CurrencyName, math.Floor(nation.Treasury))
		}
		nation.Treasury -= coinCost
		if timberCost > 0 {
			nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-timberCost)
		}
		nation.Religion.TempleNetwork = Clamp(nation.Religion.TempleNetwork+10.0, 5.0, 100.0)
		nation.Religion.GreatTemples++
		nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+14.0, 0.0, 100.0)
		nation.Religion.PriesthoodInfluence = Clamp(nation.Religion.PriesthoodInfluence+2.5, 5.0, 100.0)
		nation.Stability = Clamp(nation.Stability+4.0, 0.0, 100.0)
		nation.Prestige = Clamp(nation.Prestige+3.0, 0.0, 100.0)
		nation.Greer.Capital = Clamp(nation.Greer.Capital+2.0, 12.0, 160.0)
		nation.Greer.SyncWorks(nation.ID)
		nation.Religion.PendingRequest = nil
		return true, fmt.Sprintf("Fulfilled temple project for %s! Temple Network %.0f, Satisfaction %.0f, Stability %.0f (+2.0 Capital).",
			nation.Religion.PriesthoodName, nation.Religion.TempleNetwork, nation.Religion.PriesthoodSatisfaction, nation.Stability)

	case "oppose_medicine":
		if nation.Tech.Focus == "philosophy" {
			nation.Tech.Focus = "civic"
		}
		if nation.Policy.TechPatronage == "generous" {
			nation.Policy.TechPatronage = "modest"
		}
		nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+12.0, 0.0, 100.0)
		nation.Religion.PriesthoodInfluence = Clamp(nation.Religion.PriesthoodInfluence+3.0, 5.0, 100.0)
		nation.Religion.PendingRequest = nil
		return true, fmt.Sprintf("Curbed secular physician patronage to appease %s (Satisfaction %.0f, Influence %.0f; research shifted away from Philosophy).",
			nation.Religion.PriesthoodName, nation.Religion.PriesthoodSatisfaction, nation.Religion.PriesthoodInfluence)

	case "conquest_urge":
		if world == nil {
			return false, "World state required."
		}
		tgt := world.Nations[req.TargetNationID]
		if tgt == nil || !tgt.Alive {
			nation.Religion.PendingRequest = nil
			return true, "The targeted realm has fallen; the sacred mandate closes."
		}
		req.Accepted = true
		if !world.AtWar(nation.ID, tgt.ID) {
			okW, msgW := DiplomacyAction(world, tgt.ID, "declare_war", NewRNG(world.RNGSeed+int64(world.Year)*17))
			if !okW {
				req.Accepted = false
				return false, msgW
			}
			nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+10.0, 0.0, 100.0)
			nation.Stability = Clamp(nation.Stability+3.0, 0.0, 100.0)
			req.YearsLeft = max(req.YearsLeft, 3)
			return true, fmt.Sprintf("SACRED PRETEXT WAR DECLARED on %s! %s blessed your banners (+10 Priesthood Satisfaction, +3 Stability). Conquer a province within %d years to fulfill the mandate!",
				tgt.ShortName, thePriesthood(nation.Religion.PriesthoodName), req.YearsLeft)
		}
		req.YearsLeft = max(req.YearsLeft, 3)
		return true, fmt.Sprintf("Sacred mandate accepted! Seize a border province from %s within %d years to fulfill %s's demand!",
			tgt.ShortName, req.YearsLeft, thePriesthood(nation.Religion.PriesthoodName))
	}
	return false, "Unknown request type."
}

// AdoptStateReligionAction lets a ruler take the rare, momentous step of adopting a large minority faith (>=30%) as state religion.
func AdoptStateReligionAction(nation *Nation, world *WorldState, newRelID string) (bool, string) {
	newRel, ok := Religions[newRelID]
	if !ok {
		return false, "Unknown religion."
	}
	if newRelID == nation.Religion.StateReligionID {
		return false, "That is already your state religion."
	}
	share := nation.Religion.FaithShares[newRelID]
	if share < 0.30 {
		return false, fmt.Sprintf("Cannot adopt %s as state religion: only %.0f%% of your populace follows it (need at least 30%%).", newRel.ShortName, share*100)
	}
	oldName := Religions[nation.Religion.StateReligionID].ShortName
	nation.Religion.StateReligionID = newRelID
	nation.Religion.PriesthoodName = newRel.PriesthoodTitle
	nation.Religion.PriesthoodSatisfaction = 75.0
	nation.Religion.PendingRequest = nil
	nation.Stability = Clamp(nation.Stability-14.0, 0.0, 100.0)
	if world != nil {
		world.Chronicle = append(world.Chronicle, fmt.Sprintf(
			"Year %d: RELIGIOUS REFORMATION! %s abandoned %s and adopted %s as its state religion amid civic upheaval!",
			world.Year, nation.Name, oldName, newRel.Name,
		))
	}
	return true, fmt.Sprintf("ADOPTED %s! Displaced priests of %s sparked turmoil (-14 Stability), while %s took charge of the temples.",
		newRel.Name, oldName, newRel.PriesthoodTitle)
}

// RunAIReligionPolicy manages an AI realm's religious policy, donations, and rites each year.
// homeMissionCost is what a season of preaching the state faith at home costs.
const homeMissionCost = 45.0

// sponsorHomeMission pays for preaching the state faith among the realm's own people and returns
// the share won back and the stability lost to resistance. The rule is the same for every realm.
func sponsorHomeMission(nation *Nation, rng *RNG) (shifted, stabHit float64) {
	nation.Treasury -= homeMissionCost
	rel := Religions[nation.Religion.StateReligionID]
	baseShift := (0.015 + 0.028*rel.ConversionPower) * (0.6 + 0.4*(nation.Religion.TempleNetwork/100.0))
	if rng != nil {
		baseShift *= rng.Uniform(0.80, 1.20)
	}
	shifted = nation.Religion.ConvertToward(nation.Religion.StateReligionID, baseShift)
	stabHit = 1.5
	if rel.Intolerant {
		stabHit = 2.8
		nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+6.0, 0.0, 100.0)
	} else {
		nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+3.0, 0.0, 100.0)
	}
	nation.Stability = Clamp(nation.Stability-stabHit, 0.0, 100.0)
	return shifted, stabHit
}

func RunAIReligionPolicy(nation *Nation, world *WorldState, rng *RNG) {
	r := &nation.Religion
	r.Normalize(nation.ID)
	rel := Religions[r.StateReligionID]

	// A zealous foreign faith taking root is answered with preaching of the realm's own, as the
	// player can answer it.
	if _, zealous := religiousStrife(nation); nation.Treasury > homeMissionCost+90.0 {
		threatened := zealous != ""
		for faithID, share := range r.FaithShares {
			if faithID != r.StateReligionID && share >= 0.14 && Religions[faithID].Zeal >= 0.5 && !ReligionsShareParent(faithID, r.StateReligionID) {
				threatened = true
			}
		}
		if threatened && rng.Float64() < 0.55 {
			sponsorHomeMission(nation, rng)
		}
	}

	if r.PriesthoodSatisfaction < 48.0 && nation.Treasury > 80.0 {
		r.Policy = "patronize"
		if nation.Treasury > 140.0 && rng.Float64() < 0.45 {
			nation.Treasury -= 35.0
			r.TempleWealth += 35.0
			r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction+10.0, 0.0, 100.0)
		}
	} else if nation.Treasury < 55.0 {
		r.Policy = "balanced"
	} else if r.PriesthoodInfluence >= 65.0 {
		r.Policy = "patronize"
	} else {
		r.Policy = "balanced"
	}

	// Devout AI realms hold sacred rites during war or harsh climate
	if !r.RitesHeldThisYear && rel.BattleFervor+rel.SeasonalBelief >= 1.1 && nation.Treasury > 90.0 && nation.GrainStores > 40.0 {
		if len(world.EnemiesOf(nation.ID)) > 0 || world.ClimatePhase == "Arid Drift" || world.ClimatePhase == "Volcanic Chill" {
			if rng.Float64() < 0.40 {
				nation.Treasury -= 25.0
				nation.GrainStores -= 6.0
				r.RitesHeldThisYear = true
				r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction+5.0, 0.0, 100.0)
			}
		}
	}
}
