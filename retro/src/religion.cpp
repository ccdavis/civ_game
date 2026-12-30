// religion.cpp - translation of internal/game/religion.go.
#include "api.h"

// ReligionOrder defines the canonical display and iteration order of Kalyria's 7 religious branches.
const Str ReligionOrder[] = {
    "saronian_civic",
    "saronian_augury",
    "saronian_martial",
    "solymic_solar",
    "flame_ardasha",
    "melqart_covenant",
    "sylvan_hearth",
};
const int ReligionOrder_COUNT = 7;

// Religions holds the 7 distinct religions and branches across Kalyria's seven civilizations.
// PORT-NOTE: the Go map literal is a table of structs filled on first use; its entries are kept
// in the order of the Go literal (which is ReligionOrder). Religions(id) returns the entry, or a
// zero-valued one when id names no religion; HasReligion(id) is the Go presence test.
// PORT-NOTE: a RawArr, not an array (see RawArr in core.h): each entry is given its zero value
// before it is filled.
static RawArr<ReligionSpec, 7> religionTable;
static bool religionTableFilled = false;
// PORT-NOTE: kept in a RawArr and given its zero value on first use, not declared as an object:
// an object built at program start was not possible in the 16-bit build (set aside on the git
// branch retro-dos16), and this way is kept.
static RawArr<ReligionSpec, 1> religionAbsent;
static bool religionAbsentMade = false;

LOCAL void fillReligions() {
    ReligionSpec *s;

    s = &religionTable[0];
    *s = ReligionSpec();
    s->ID = "saronian_civic";
    s->ParentID = "saronian";
    s->Name = "Saronian Civic Cult (Sea & Agora Branch)";
    s->ShortName = "Saronian Civic";
    s->PriesthoodTitle = "Oracle-Wardens of the Gulf";
    s->Monotheistic = false;
    s->Intolerant = false;
    s->UrgesConquest = false;
    s->ScholarRelation = "independent";
    s->OpposesMedicine = false;
    s->BattleFervor = 0.30;
    s->SeasonalBelief = 0.40;
    s->DonationRate = 0.85;
    s->ConversionPower = 0.40;
    s->Zeal = 0.15;
    s->Description = "A maritime polytheism honoring the gods of sea, craft, and the city agora. Tolerant of foreign shrines and modest in its claims upon the state, it coexists amicably with natural philosophers.";

    s = &religionTable[1];
    *s = ReligionSpec();
    s->ID = "saronian_augury";
    s->ParentID = "saronian";
    s->Name = "Saronian State Augury (Halyx Rite)";
    s->ShortName = "Saronian Augury";
    s->PriesthoodTitle = "College of Halyx Augurs";
    s->Monotheistic = false;
    s->Intolerant = false;
    s->UrgesConquest = true;
    s->ScholarRelation = "independent";
    s->OpposesMedicine = false;
    s->BattleFervor = 0.60;
    s->SeasonalBelief = 0.55;
    s->DonationRate = 1.00;
    s->ConversionPower = 0.55;
    s->Zeal = 0.40;
    s->Description = "A civic rite of the Saronian pantheon rooted in bird-augury, public vows, and sacred oaths. Though ready to welcome foreign gods into its calendar, its augurs readily read the auspices in favor of conquest.";

    s = &religionTable[2];
    *s = ReligionSpec();
    s->ID = "saronian_martial";
    s->ParentID = "saronian";
    s->Name = "Saronian Hero-Cult (Iron Rite)";
    s->ShortName = "Saronian Iron Rite";
    s->PriesthoodTitle = "Priests of the Twin Heroes";
    s->Monotheistic = false;
    s->Intolerant = false;
    s->UrgesConquest = true;
    s->ScholarRelation = "traditionalist";
    s->OpposesMedicine = false;
    s->BattleFervor = 0.90;
    s->SeasonalBelief = 0.45;
    s->DonationRate = 0.75;
    s->ConversionPower = 0.45;
    s->Zeal = 0.55;
    s->Description = "An austere warrior cult of the Saronian tradition venerating hero-ancestors and battlefield omens. Its priests hold that blood-sacrifice and favorable entrails decide the fate of armies, and view foreign learning with suspicion.";

    s = &religionTable[3];
    *s = ReligionSpec();
    s->ID = "solymic_solar";
    s->ParentID = "solymic";
    s->Name = "The Solar Canon (Sun-Temples of Solyma)";
    s->ShortName = "Solar Canon";
    s->PriesthoodTitle = "College of Sun-Scribes";
    s->Monotheistic = true;
    s->Intolerant = true;
    s->UrgesConquest = false;
    s->ScholarRelation = "unified";
    s->OpposesMedicine = false;
    s->BattleFervor = 0.65;
    s->SeasonalBelief = 0.95;
    s->DonationRate = 1.25;
    s->ConversionPower = 0.85;
    s->Zeal = 0.50;
    s->Description = "Ancient worship of the One Undying Sun. In Solyma the priesthood and the learned orders are one—astronomers, physicians, and temple scribes alike—fostering inquiry at home while brooking no rival cult.";

    s = &religionTable[4];
    *s = ReligionSpec();
    s->ID = "flame_ardasha";
    s->ParentID = "flame";
    s->Name = "Order of the Eternal Flame";
    s->ShortName = "Eternal Flame";
    s->PriesthoodTitle = "High Magi of the Eternal Flame";
    s->Monotheistic = true;
    s->Intolerant = true;
    s->UrgesConquest = true;
    s->ScholarRelation = "conflict";
    s->OpposesMedicine = true;
    s->BattleFervor = 0.85;
    s->SeasonalBelief = 0.80;
    s->DonationRate = 1.30;
    s->ConversionPower = 1.05;
    s->Zeal = 0.90;
    s->Description = "A militant fire-priesthood proclaiming eternal war between sacred order and darkness. Exclusive and zealous, its magi urge wars of conquest to endow new fire-altars and oppose lay physicians whose clinics rival temple healing.";

    s = &religionTable[5];
    *s = ReligionSpec();
    s->ID = "melqart_covenant";
    s->ParentID = "melqart";
    s->Name = "Covenant of Ba'al-Melqart";
    s->ShortName = "Ba'al-Melqart";
    s->PriesthoodTitle = "High Sanctuary of Melqart";
    s->Monotheistic = true;
    s->Intolerant = true;
    s->UrgesConquest = true;
    s->ScholarRelation = "conflict";
    s->OpposesMedicine = true;
    s->BattleFervor = 0.75;
    s->SeasonalBelief = 0.85;
    s->DonationRate = 1.45;
    s->ConversionPower = 0.75;
    s->Zeal = 0.75;
    s->Description = "A wealthy maritime temple hierarchy enriched by merchant tithes and votive offerings. Teaching that stern vows govern tempest and pestilence alike, its sanctuaries urge profitable conquests and resist lay medicine that diminishes temple revenues.";

    s = &religionTable[6];
    *s = ReligionSpec();
    s->ID = "sylvan_hearth";
    s->ParentID = "sylvan";
    s->Name = "Old Hearth & Twin-River Lore";
    s->ShortName = "Hearth & River";
    s->PriesthoodTitle = "Keepers of the Sacred Ash";
    s->Monotheistic = false;
    s->Intolerant = false;
    s->UrgesConquest = false;
    s->ScholarRelation = "independent";
    s->OpposesMedicine = false;
    s->BattleFervor = 0.25;
    s->SeasonalBelief = 0.50;
    s->DonationRate = 0.55;
    s->ConversionPower = 0.30;
    s->Zeal = 0.10;
    s->Description = "Northern reverence for ancestral hearths, cedar groves, and the spirits of the twin rivers. Hospitable to neighboring rites and light in its demands upon clan elders, it places no bar before practical learning.";
}

LOCAL int religionIndex(Str id) {
    // The table is unfilled while its first entry has no ID. (Tested on the entry itself rather
    // than a flag, so that a lookup made before this file's static constructors have run cannot
    // leave the table marked as filled and then emptied.)
    if (!religionTableFilled) {
        religionTableFilled = true;
        fillReligions();
    }
    for (int i = 0; i < 7; i++) {
        if (religionTable[i].ID == id || seq(religionTable[i].ID, id)) {
            return i;
        }
    }
    return -1;
}

const ReligionSpec &Religions(Str id) {
    int i = religionIndex(id);
    if (i < 0) {
        if (!religionAbsentMade) {
            religionAbsent[0] = ReligionSpec();
            religionAbsentMade = true;
        }
        return religionAbsent[0];
    }
    return religionTable[i];
}

bool HasReligion(Str id) { return religionIndex(id) >= 0; }

// PORT-NOTE: world.TurnActionsUsed is a FixedVec<Str, N>, which has no text search; this is
// slices.Contains(world.TurnActionsUsed, action) written as a loop with seq.
LOCAL bool religion_turnActionUsed(WorldState *world, Str action) {
    for (int i = 0; i < world->TurnActionsUsed.len(); i++) {
        if (seq(world->TurnActionsUsed[i], action)) {
            return true;
        }
    }
    return false;
}

Str thePriesthood(Str name) {
    if (shasPrefix(slower(name), "the ")) {
        return name;
    }
    return scat("the ", name);
}

// PatronizeAnnualCost returns the annual royal stipend required under the "patronize" policy.
real TempleState::PatronizeAnnualCost() const { return RoundTo(8.0 + (PriesthoodInfluence / 100.0) * 14.0, 1); }

// InitDefaultReligion builds a realm's historical starting religion, minorities, and priesthood state.
TempleState InitDefaultReligion(Str nationID) {
    TempleState t;
    if (seq(nationID, "thalassos")) {
        t.StateReligionID = "saronian_civic";
        t.FaithShares.set("saronian_civic", 0.72);
        t.FaithShares.set("melqart_covenant", 0.18);
        t.FaithShares.set("solymic_solar", 0.10);
        t.PriesthoodName = Religions("saronian_civic").PriesthoodTitle;
        t.PriesthoodInfluence = 38.0;
        t.PriesthoodSatisfaction = 68.0;
        t.TempleWealth = 45.0;
        t.TempleNetwork = 46.0;
        t.Policy = "balanced";
        return t;
    } else if (seq(nationID, "orestia")) {
        t.StateReligionID = "saronian_augury";
        t.FaithShares.set("saronian_augury", 0.74);
        t.FaithShares.set("sylvan_hearth", 0.14);
        t.FaithShares.set("saronian_civic", 0.12);
        t.PriesthoodName = Religions("saronian_augury").PriesthoodTitle;
        t.PriesthoodInfluence = 55.0;
        t.PriesthoodSatisfaction = 70.0;
        t.TempleWealth = 58.0;
        t.TempleNetwork = 54.0;
        t.Policy = "balanced";
        return t;
    } else if (seq(nationID, "kratos")) {
        t.StateReligionID = "saronian_martial";
        t.FaithShares.set("saronian_martial", 0.76);
        t.FaithShares.set("sylvan_hearth", 0.14);
        t.FaithShares.set("solymic_solar", 0.10);
        t.PriesthoodName = Religions("saronian_martial").PriesthoodTitle;
        t.PriesthoodInfluence = 64.0;
        t.PriesthoodSatisfaction = 72.0;
        t.TempleWealth = 34.0;
        t.TempleNetwork = 48.0;
        t.Policy = "patronize";
        return t;
    } else if (seq(nationID, "ardasha")) {
        t.StateReligionID = "flame_ardasha";
        t.FaithShares.set("flame_ardasha", 0.70);
        t.FaithShares.set("solymic_solar", 0.18);
        t.FaithShares.set("saronian_augury", 0.12);
        t.PriesthoodName = Religions("flame_ardasha").PriesthoodTitle;
        t.PriesthoodInfluence = 76.0;
        t.PriesthoodSatisfaction = 66.0;
        t.TempleWealth = 115.0;
        t.TempleNetwork = 74.0;
        t.Policy = "patronize";
        return t;
    } else if (seq(nationID, "qart_melqart")) {
        t.StateReligionID = "melqart_covenant";
        t.FaithShares.set("melqart_covenant", 0.74);
        t.FaithShares.set("saronian_civic", 0.16);
        t.FaithShares.set("solymic_solar", 0.10);
        t.PriesthoodName = Religions("melqart_covenant").PriesthoodTitle;
        t.PriesthoodInfluence = 70.0;
        t.PriesthoodSatisfaction = 68.0;
        t.TempleWealth = 130.0;
        t.TempleNetwork = 68.0;
        t.Policy = "patronize";
        return t;
    } else if (seq(nationID, "veldria")) {
        t.StateReligionID = "sylvan_hearth";
        t.FaithShares.set("sylvan_hearth", 0.82);
        t.FaithShares.set("saronian_augury", 0.12);
        t.FaithShares.set("saronian_civic", 0.06);
        t.PriesthoodName = Religions("sylvan_hearth").PriesthoodTitle;
        t.PriesthoodInfluence = 28.0;
        t.PriesthoodSatisfaction = 74.0;
        t.TempleWealth = 22.0;
        t.TempleNetwork = 30.0;
        t.Policy = "balanced";
        return t;
    } else if (seq(nationID, "solyma")) {
        t.StateReligionID = "solymic_solar";
        t.FaithShares.set("solymic_solar", 0.84);
        t.FaithShares.set("melqart_covenant", 0.10);
        t.FaithShares.set("flame_ardasha", 0.06);
        t.PriesthoodName = Religions("solymic_solar").PriesthoodTitle;
        t.PriesthoodInfluence = 82.0;
        t.PriesthoodSatisfaction = 74.0;
        t.TempleWealth = 120.0;
        t.TempleNetwork = 82.0;
        t.Policy = "patronize";
        return t;
    } else {
        t.StateReligionID = "saronian_civic";
        t.FaithShares.set("saronian_civic", 1.0);
        t.PriesthoodName = Religions("saronian_civic").PriesthoodTitle;
        t.PriesthoodInfluence = 45.0;
        t.PriesthoodSatisfaction = 65.0;
        t.TempleWealth = 30.0;
        t.TempleNetwork = 40.0;
        t.Policy = "balanced";
        return t;
    }
}

// Normalize ensures TempleState has valid religion IDs, normalized faith shares summing to 1.0, and valid bounds.
void TempleState::Normalize(Str nationID) {
    if (!HasReligion(StateReligionID)) {
        *this = InitDefaultReligion(nationID);
        // PORT-NOTE: a TempleState copied by value carries a PendingRequest pointer into the
        // object it was copied from; re-point it at this object's own store. (InitDefaultReligion
        // never sets a request, so this is 0 here, as Go's nil.)
        if (PendingRequest) {
            PendingRequest = &PendingStore;
        }
        return;
    }
    if (sempty(PriesthoodName)) {
        PriesthoodName = Religions(StateReligionID).PriesthoodTitle;
    }
    if (!seq(Policy, "patronize") && !seq(Policy, "balanced") && !seq(Policy, "restrain")) {
        Policy = "balanced";
    }
    PriesthoodInfluence = Clamp(PriesthoodInfluence, 5.0, 100.0);
    PriesthoodSatisfaction = Clamp(PriesthoodSatisfaction, 0.0, 100.0);
    TempleWealth = fmax2(0.0, TempleWealth);
    TempleNetwork = Clamp(TempleNetwork, 5.0, 100.0);
    NormalizeShares();
}

// NormalizeShares prunes negligible slivers (<0.5%) and rescales FaithShares to sum cleanly to 1.0.
void TempleState::NormalizeShares() {
    int i;
    if (FaithShares.len() == 0) {
        FaithShares.make();
        FaithShares.set(StateReligionID, 1.0);
        return;
    }
    real sum = 0.0;
    // PORT-NOTE: Go ranges over the map here, deleting as it goes. This loop must also reach
    // keys that name no religion, so it walks the map's own entries (last to first, with delAt)
    // rather than ReligionOrder. It only deletes, so the visiting order cannot change the result.
    for (i = FaithShares.len() - 1; i >= 0; i--) {
        Str rid = FaithShares.keys[i];
        real share = FaithShares.vals[i];
        if (!HasReligion(rid) || !(share >= 0.005)) {
            FaithShares.delAt(i);
        }
    }
    // Summed in a fixed order: float sums depend on it, and a game must replay exactly.
    for (i = 0; i < ReligionOrder_COUNT; i++) {
        Str rid = ReligionOrder[i];
        sum += FaithShares.get(rid);
    }
    if (sum <= 0.0) {
        FaithShares.make();
        FaithShares.set(StateReligionID, 1.0);
        return;
    }
    // PORT-NOTE: Go ranges over the map; walked in ReligionOrder here (every key left is a
    // religion). Each entry is rescaled on its own, so the visiting order cannot change the result.
    for (i = 0; i < ReligionOrder_COUNT; i++) {
        Str rid = ReligionOrder[i];
        if (!FaithShares.has(rid)) continue;
        real share = FaithShares.get(rid);
        FaithShares.set(rid, RoundTo(share / sum, 4));
    }
    // Fix rounding drift on largest key
    real checkSum = 0.0;
    Str maxKey = "";
    real maxVal = -1.0;
    for (i = 0; i < ReligionOrder_COUNT; i++) {
        Str rid = ReligionOrder[i];
        if (FaithShares.has(rid)) {
            real v = FaithShares.get(rid);
            checkSum += v;
            if (v > maxVal) {
                maxVal = v;
                maxKey = rid;
            }
        }
    }
    if (!sempty(maxKey) && goAbs(1.0 - checkSum) > 0.00001) {
        FaithShares.set(maxKey, RoundTo(fmax2(0.0, FaithShares.get(maxKey) + (1.0 - checkSum)), 4));
    }
}

// StateFaithShare returns the share (0..1) of the population following the state religion.
real TempleState::StateFaithShare() const { return FaithShares.get(StateReligionID); }

// MinorityFaithShare returns the share (0..1) of the population NOT following the state religion.
real TempleState::MinorityFaithShare() const { return fmax2(0.0, 1.0 - StateFaithShare()); }

// AlienFaithShare returns the share (0..1) following a completely different parent religion (not even a sister branch).
real TempleState::AlienFaithShare() const {
    Str stateParent = Religions(StateReligionID).ParentID;
    real sum = 0.0;
    for (int i = 0; i < ReligionOrder_COUNT; i++) {
        Str rid = ReligionOrder[i];
        if (!seq(rid, StateReligionID) && !seq(Religions(rid).ParentID, stateParent)) {
            sum += FaithShares.get(rid);
        }
    }
    return sum;
}

// PORT-NOTE: the closure given to slices.SortStableFunc in OrderedFaithIDs; ctx is the TempleState.
// It is true when Go's comparison is negative (a's share is the greater).
LOCAL bool TempleState_OrderedFaithIDs_less(const Str &a, const Str &b, void *ctx) {
    const TempleState *t = (const TempleState *)ctx;
    real sa = t->FaithShares.get(a);
    real sb = t->FaithShares.get(b);
    return sa > sb;
}

// OrderedFaithIDs returns religion IDs present in FaithShares sorted descending by share (tie-broken by ReligionOrder).
StrList TempleState::OrderedFaithIDs() const {
    StrList ids;
    for (int i = 0; i < ReligionOrder_COUNT; i++) {
        Str rid = ReligionOrder[i];
        if (FaithShares.get(rid) > 0.005) {
            ids.push(rid);
        }
    }
    sortStableCtx(ids.p, ids.len(), TempleState_OrderedFaithIDs_less, (void *)this);
    return ids;
}

// FormatFaithSummary returns a compact readable breakdown like "Hearth & River 82%, Saronian Augury 12%, Saronian Civic 6%"
// with displayed integer percentages guaranteed to sum to 100%.
Str TempleState::FormatFaithSummary() const {
    int i;
    StrList ids = OrderedFaithIDs();
    if (ids.len() == 0) {
        return "";
    }
    List<Int> pcts;
    pcts.resize(ids.len());
    List<real> rems;
    rems.resize(ids.len());
    Int total = 0;
    for (i = 0; i < ids.len(); i++) {
        Str rid = ids[i];
        real exact = FaithShares.get(rid) * 100.0;
        Int fl = (Int)(goFloor(exact));
        pcts[i] = fl;
        rems[i] = exact - (real)fl;
        total += fl;
    }
    while (total < 100) {
        int best = 0;
        for (i = 1; i < rems.len(); i++) {
            if (rems[i] > rems[best]) {
                best = i;
            }
        }
        pcts[best]++;
        rems[best] = -1.0;
        total++;
    }
    StrList parts;
    for (i = 0; i < ids.len(); i++) {
        Str rid = ids[i];
        if (pcts[i] <= 0) {
            continue;
        }
        parts.push(sfmt("%s %ld%%", Religions(rid).ShortName, pcts[i]));
    }
    return sjoin(parts, ", ");
}

// ReligionsShareParent reports whether two religion IDs belong to the same parent religious tradition.
bool ReligionsShareParent(Str a, Str b) {
    if (sempty(a) || sempty(b)) {
        return false;
    }
    ReligionSpec ra = Religions(a);
    bool okA = HasReligion(a);
    ReligionSpec rb = Religions(b);
    bool okB = HasReligion(b);
    return okA && okB && seq(ra.ParentID, rb.ParentID);
}

// BlendForeignPopulation adjusts FaithShares when addedPopK people of faithID join a realm now totaling newTotalPopK.
void TempleState::BlendForeignPopulation(Str faithID, real addedPopK, real newTotalPopK) {
    if (!HasReligion(faithID) || addedPopK <= 0.01 || newTotalPopK <= 0.1) {
        return;
    }
    real frac = Clamp(addedPopK / newTotalPopK, 0.0, 0.45);
    if (frac <= 0.001) {
        return;
    }
    // PORT-NOTE: Go ranges over the map; walked in ReligionOrder here. Each entry is scaled on
    // its own, so the visiting order cannot change the result. (A key that names no religion is
    // not scaled, but NormalizeShares below deletes it either way.)
    for (int i = 0; i < ReligionOrder_COUNT; i++) {
        Str rid = ReligionOrder[i];
        if (!FaithShares.has(rid)) continue;
        real share = FaithShares.get(rid);
        FaithShares.set(rid, share * (1.0 - frac));
    }
    FaithShares.at(faithID) += frac;
    NormalizeShares();
}

// ConvertToward shifts up to delta (0..1) of minority faith shares into targetFaithID; returns actual shifted fraction.
real TempleState::ConvertToward(Str targetFaithID, real delta) {
    int i;
    if (!HasReligion(targetFaithID) || delta <= 0.0) {
        return 0.0;
    }
    real nonTarget = 0.0;
    for (i = 0; i < ReligionOrder_COUNT; i++) {
        Str rid = ReligionOrder[i];
        if (!seq(rid, targetFaithID)) {
            nonTarget += FaithShares.get(rid);
        }
    }
    if (nonTarget <= 0.005) {
        return 0.0;
    }
    real actual = fmin2(delta, nonTarget);
    // PORT-NOTE: Go ranges over the map; walked in ReligionOrder here. Each entry is reduced on
    // its own, so the visiting order cannot change the result. (A key that names no religion is
    // not reduced, but NormalizeShares below deletes it either way.)
    for (i = 0; i < ReligionOrder_COUNT; i++) {
        Str rid = ReligionOrder[i];
        if (!FaithShares.has(rid)) continue;
        real share = FaithShares.get(rid);
        if (!seq(rid, targetFaithID)) {
            FaithShares.set(rid, fmax2(0.0, share - actual * (share / nonTarget)));
        }
    }
    FaithShares.at(targetFaithID) += actual;
    NormalizeShares();
    return RoundTo(actual, 4);
}

// ReligiousBattleMoraleBonus computes morale bonus (or penalty if priests denounce the ruler) in battle.
real ReligiousBattleMoraleBonus(Nation *n, Nation *enemy) {
    if (n == 0) {
        return 0.0;
    }
    ReligionSpec rel = Religions(n->Religion.StateReligionID);
    bool ok = HasReligion(n->Religion.StateReligionID);
    if (!ok) {
        return 0.0;
    }
    real weight = (n->Religion.PriesthoodInfluence / 100.0) * rel.BattleFervor;
    if (weight <= 0.02) {
        return 0.0;
    }
    real sat = n->Religion.PriesthoodSatisfaction;
    real delta = 0.0;
    if (sat >= 55.0) {
        delta = ((sat - 50.0) / 50.0) * 8.0 * weight;
        if (n->Religion.RitesHeldThisYear) {
            delta += 3.5 * weight;
        }
        if (enemy != 0 && rel.Intolerant && !ReligionsShareParent(n->Religion.StateReligionID, enemy->Religion.StateReligionID)) {
            delta += 2.5 * weight;
        }
    } else if (sat < 35.0) {
        // Furious priesthood undermines martial morale by declaring ill omens / impiety
        delta = -((35.0 - sat) / 35.0) * 9.0 * weight;
    }
    return RoundTo(Clamp(delta, -8.0, 10.0), 1);
}

// ReligiousTechModifier returns the multiplier on annual tech progress for focus and an optional friction message.
void ReligiousTechModifier(Nation *n, Str focus, real *out1, Str *out2) {
    ReligionSpec rel = Religions(n->Religion.StateReligionID);
    bool ok = HasReligion(n->Religion.StateReligionID);
    if (!ok) {
        *out1 = 1.0;
        *out2 = "";
        return;
    }
    real inf = n->Religion.PriesthoodInfluence / 100.0;
    real sat = n->Religion.PriesthoodSatisfaction;

    if (seq(rel.ScholarRelation, "unified")) {
        // Priests and scholars are one and the same (e.g. Sun-Scribes of Solyma)
        if (seq(focus, "philosophy") || seq(focus, "agronomy")) {
            if (sat >= 60.0) {
                real bonus = 0.10 + ((sat - 60.0) / 40.0) * 0.18 * inf;
                *out1 = 1.0 + bonus;
                *out2 = "";
                return;
            }
            if (sat < 35.0) {
                *out1 = fmax2(0.78, 1.0 - 0.22 * inf);
                *out2 = sfmt("Discontent among %s slowed temple scholarship.", n->Religion.PriesthoodName);
                return;
            }
        }
        *out1 = 1.0;
        *out2 = "";
        return;

    } else if (seq(rel.ScholarRelation, "conflict")) {
        // Strong priesthood opposes secular philosophy/medicine (competes with temple healing offerings)
        if (seq(focus, "philosophy") && rel.OpposesMedicine && n->Religion.PriesthoodInfluence >= 48.0) {
            real drag = 0.18 + (inf - 0.48) * 0.40;
            if (sat < 50.0) {
                drag += 0.08;
            }
            if (seq(n->Religion.Policy, "restrain")) {
                drag *= 0.45;
            }
            drag = Clamp(drag, 0.08, 0.40);
            Str note = sfmt("Priest-scholar friction: %s opposed secular medicine & natural philosophy (-%.0f%% speed), fearing clinics will undercut temple healing offerings.",
                            thePriesthood(n->Religion.PriesthoodName), drag * 100);
            *out1 = 1.0 - drag;
            *out2 = note;
            return;
        }
        *out1 = 1.0;
        *out2 = "";
        return;

    } else if (seq(rel.ScholarRelation, "traditionalist")) {
        if (seq(focus, "philosophy") && n->Religion.PriesthoodInfluence >= 55.0) {
            real drag = Clamp(0.10 * inf, 0.05, 0.14);
            *out1 = 1.0 - drag;
            *out2 = "";
            return;
        }
        *out1 = 1.0;
        *out2 = "";
        return;

    } else {
        *out1 = 1.0;
        *out2 = "";
        return;
    }
}

// RunAnnualReligion simulates direct popular temple donations, self-funded shrines, policy effects,
// scholar-priest friction, weather/season reactions, slow conversion, stability impact, and priesthood requests.
StrList RunAnnualReligion(Nation *nation, WorldState *world, RNG *rng, Str weatherName, real weatherMult) {
    StrList notes;
    if (!nation->Alive) {
        return notes;
    }
    TempleState *r = &nation->Religion;
    r->Normalize(nation->ID);
    ReligionSpec rel = Religions(r->StateReligionID);

    // 1. Direct popular donations from the faithful populace (self-funding temples!)
    real pop = nation->TotalPopulation();
    real faithfulPop = pop * r->StateFaithShare();
    real medicineLoss = 1.0;
    if (rel.OpposesMedicine && nation->Tech.Philosophy > 0) {
        // Secular clinics measurably cut into temple healing offerings!
        medicineLoss = fmax2(0.55, 1.0 - (real)nation->Tech.Philosophy * 0.09);
    }
    real offerings = faithfulPop * 0.016 * rel.DonationRate * (0.45 + 0.55 * (r->PriesthoodInfluence / 100.0)) * (0.65 + 0.35 * (nation->Stability / 100.0)) * medicineLoss;
    if (weatherMult < 0.85 && rel.SeasonalBelief >= 0.50) {
        // Frightened faithful bring extra propitiation offerings in bad seasons
        offerings *= 1.18;
    }
    r->LastPopularOfferings = RoundTo(offerings, 1);
    r->TempleWealth += offerings;

    // Temples can self-fund local shrine/sanctuary expansion from popular donations
    if (r->TempleWealth >= 85.0 && r->TempleNetwork < 96.0) {
        real spent = 60.0;
        r->TempleWealth -= spent;
        r->TempleNetwork = Clamp(r->TempleNetwork + 3.5, 5.0, 100.0);
        r->PriesthoodInfluence = Clamp(r->PriesthoodInfluence + 1.2, 5.0, 100.0);
        nation->Greer.Capital = Clamp(nation->Greer.Capital + 0.5, 12.0, 160.0);
        nation->Greer.SyncWorks(nation->ID);
        if (seq(nation->ID, world->PlayerID)) {
            notes.push(sfmt(
                "Temple works: %s devoted %.0f in popular offerings to enlarge local sanctuaries (Temple Network %.0f).",
                thePriesthood(r->PriesthoodName), spent, r->TempleNetwork));
        }
    }

    // Wealthy temples spend excess coffers on ongoing temple upkeep, alms, and civic festivals (prevents runaway hoarding)
    real templeUpkeep = r->TempleNetwork * 0.16;
    r->TempleWealth = fmax2(0.0, r->TempleWealth - templeUpkeep);
    if (r->TempleWealth >= 180.0) {
        real excess = r->TempleWealth - 120.0;
        real charity = RoundTo(excess * 0.22, 1);
        r->TempleWealth = fmax2(0.0, r->TempleWealth - charity);
        if (r->PriesthoodSatisfaction >= 55.0) {
            nation->Stability = Clamp(nation->Stability + 1.5, 0.0, 100.0);
            nation->Prestige = Clamp(nation->Prestige + 0.8, 0.0, 100.0);
            if (nation->GrainStores < 40.0 && charity >= 25.0) {
                real reliefGrain = fmin2(18.0, charity * 0.35);
                nation->GrainStores += reliefGrain;
                if (seq(nation->ID, world->PlayerID)) {
                    notes.push(sfmt(
                        "Temple alms: %s distributed coin and %.0fk emergency grain from its treasuries (+1.5 Stability).",
                        thePriesthood(r->PriesthoodName), reliefGrain));
                }
            }
        }
    }

    // 2. State Religious Policy effects
    if (seq(r->Policy, "patronize")) {
        real patronCost = r->PatronizeAnnualCost();
        if (nation->Treasury >= patronCost) {
            nation->Treasury -= patronCost;
            r->TempleWealth += patronCost * 0.8;
            r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction + 3.5, 0.0, 100.0);
            r->PriesthoodInfluence = Clamp(r->PriesthoodInfluence + 0.8, 5.0, 100.0);
        } else {
            r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction - 2.5, 0.0, 100.0);
        }
    } else if (seq(r->Policy, "restrain")) {
        r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction - 4.5, 0.0, 100.0);
        r->PriesthoodInfluence = Clamp(r->PriesthoodInfluence - 1.6, 5.0, 100.0);
    } else { // balanced
        r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction + (62.0 - r->PriesthoodSatisfaction) * 0.06, 0.0, 100.0);
    }

    // 3. Priest vs Scholar conflict when funding secular philosophy/medicine
    if (rel.OpposesMedicine && seq(nation->Tech.Focus, "philosophy") && seq(nation->Policy.TechPatronage, "generous") && r->PriesthoodInfluence >= 50.0) {
        r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction - 3.5, 0.0, 100.0);
        if (seq(nation->ID, world->PlayerID)) {
            notes.push(sfmt(
                "Temple healers of %s protested generous funding for secular physicians (-3.5 Priesthood Satisfaction).",
                thePriesthood(r->PriesthoodName)));
        }
    }

    // 4. Supernatural beliefs reacting to seasonal weather
    if (rel.SeasonalBelief >= 0.45 && r->PriesthoodInfluence >= 35.0) {
        if (weatherMult >= 1.10) {
            r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction + 2.5 * rel.SeasonalBelief, 0.0, 100.0);
            nation->Stability = Clamp(nation->Stability + 1.5 * rel.SeasonalBelief, 0.0, 100.0);
        } else if (weatherMult <= 0.80) {
            if (r->RitesHeldThisYear) {
                if (seq(nation->ID, world->PlayerID)) {
                    notes.push(sfmt(
                        "Amid %s, your Sacred Rites steadied the faithful of %s against panic.",
                        weatherName, rel.ShortName));
                }
            } else {
                real stabLoss = RoundTo(2.5 * rel.SeasonalBelief * (r->PriesthoodInfluence / 100.0), 1);
                nation->Stability = Clamp(nation->Stability - stabLoss, 0.0, 100.0);
                r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction - 2.0 * rel.SeasonalBelief, 0.0, 100.0);
                if (seq(nation->ID, world->PlayerID) && stabLoss >= 1.0) {
                    notes.push(sfmt(
                        "Ill omens: %s led devout citizens to question royal piety (-%.1f Stability; Sacred Rites or donations can calm the temples).",
                        weatherName, stabLoss));
                }
            }
        }
    }

    // 5. Priesthood satisfaction, captive-priest outrage & interfaith friction impact on civic Stability
    {
        Int captivePriests = world->TotalCapturedPriestsOf(nation->ID);
        if (captivePriests > 0) {
            real satDrop = RoundTo(fmin2(8.0, 2.0 + (real)captivePriests * 0.45), 1);
            real stabDrop = RoundTo(fmin2(3.0, 0.5 + (real)captivePriests * 0.15), 1);
            r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction - satDrop, 0.0, 100.0);
            nation->Stability = Clamp(nation->Stability - stabDrop, 0.0, 100.0);
            if (seq(nation->ID, world->PlayerID)) {
                notes.push(sfmt(
                    "CAPTIVE PRIESTS: %ld %s of %s remain held in foreign hands (-%.1f Priesthood Satisfaction, -%.1f Stability)! Ransom or exchange them in [4] Diplomacy.",
                    captivePriests, Pluralize(captivePriests, "priest", "priests"), thePriesthood(r->PriesthoodName), satDrop, stabDrop));
            }
        }
    }
    real inf = r->PriesthoodInfluence / 100.0;
    if (r->PriesthoodSatisfaction >= 62.0) {
        real stabLift = ((r->PriesthoodSatisfaction - 60.0) / 40.0) * 3.2 * inf * (0.5 + 0.5 * (r->TempleNetwork / 100.0));
        nation->Stability = Clamp(nation->Stability + stabLift, 0.0, 100.0);
    } else if (r->PriesthoodSatisfaction < 38.0) {
        real stabDrag = ((38.0 - r->PriesthoodSatisfaction) / 38.0) * 5.0 * inf;
        nation->Stability = Clamp(nation->Stability - stabDrag, 0.0, 100.0);
        if (r->PriesthoodSatisfaction < 26.0 && r->PriesthoodInfluence >= 55.0 && rng->Float64() < 0.35) {
            nation->Stability = Clamp(nation->Stability - 4.0, 0.0, 100.0);
            notes.push(sfmt(
                "RELIGIOUS DISCORD! Alienated priests of %s denounced royal policy from the temple steps (-4 Stability)!",
                thePriesthood(r->PriesthoodName)));
        }
    }
    if (rel.Intolerant) {
        real alien = r->AlienFaithShare();
        if (alien > 0.16) {
            real friction = fmin2(3.0, (alien - 0.16) * 9.0 * inf);
            nation->Stability = Clamp(nation->Stability - friction, 0.0, 100.0);
        }
    }

    // 5b. Zealous foreign faiths among the people breed strife, whatever the state's own piety.
    {
        real loss;
        Str worst;
        religiousStrife(nation, &loss, &worst);
        if (loss > 0.05) {
            nation->Stability = Clamp(nation->Stability - loss, 0.0, 100.0);
            if (!sempty(worst)) {
                real roll = rng->Float64();
                if (roll < fmin2(0.40, 0.12 + (r->FaithShares.get(worst) - strifeOutbreakShare) * 2.0)) {
                    nation->Stability = Clamp(nation->Stability - 2.0, 0.0, 100.0);
                    notes.push(sfmt(
                        "RELIGIOUS STRIFE! Adherents of %s and of %s clashed in the streets of %s; %.0f in every hundred of the people now hold to that foreign rite.",
                        FaithWords(worst), FaithWords(rel.ID), nation->Capital, r->FaithShares.get(worst) * 100));
                }
            }
        }
    }

    // 6. Slow, realistic religious conversion & trade-partner minority diffusion
    if (r->MinorityFaithShare() > 0.02 && r->TempleNetwork >= 40.0 && r->PriesthoodSatisfaction >= 52.0) {
        real passiveRate = 0.003 * rel.ConversionPower * (r->TempleNetwork / 65.0);
        if (seq(r->Policy, "patronize")) {
            passiveRate *= 1.45;
        }
        if (rel.Intolerant) {
            passiveRate *= 1.35;
        }
        r->ConvertToward(r->StateReligionID, passiveRate);
    }
    // Tolerant trading realms occasionally pick up small foreign merchant quarters (capped at 18%)
    if (!rel.Intolerant && rng->Float64() < 0.18) {
        StrList partners = world->TradePartnersOf(nation->ID);
        if (partners.len() > 0) {
            Str partnerID = rngPick(rng, partners);
            Nation *pN = world->Nations.get(partnerID);
            if (pN != 0 && !seq(pN->Religion.StateReligionID, r->StateReligionID)) {
                Str pFaith = pN->Religion.StateReligionID;
                if (r->FaithShares.get(pFaith) < 0.18) {
                    // One in a hundred: a smaller quarter would be pruned as negligible.
                    real pop = fmax2(200.0, nation->TotalPopulation());
                    r->BlendForeignPopulation(pFaith, pop * 0.01, pop);
                }
            }
        }
    }

    // 7. Tick or generate Pending Priesthood Request (for player)
    {
        ReligiousRequest *req = r->PendingRequest;
        if (req != 0 && seq(req->Kind, "conquest_urge")) {
            Nation *tgt = world->Nations.get(req->TargetNationID);
            if (tgt == 0 || !tgt->Alive) {
                r->PendingRequest = 0; // the realm is gone, and the demand with it
                if (seq(nation->ID, world->PlayerID)) {
                    notes.push("With the fall of the realm our priests urged us to conquer, their sacred demand lapses.");
                }
                return notes;
            }
        }
    }
    if (r->PendingRequest != 0) {
        r->PendingRequest->YearsLeft--;
        if (r->PendingRequest->YearsLeft <= 0) {
            // PORT-NOTE: expired points at r->PendingStore, which keeps its contents after the
            // pointer is cleared, as Go's request object lives on while expired refers to it.
            ReligiousRequest *expired = r->PendingRequest;
            r->PendingRequest = 0;
            if (expired->Accepted) {
                r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction - 8.0, 0.0, 100.0);
                if (seq(nation->ID, world->PlayerID)) {
                    notes.push(sfmt(
                        "Sacred mandate unfulfilled: %s grew displeased that '%s' was not completed in time (-8 Priesthood Satisfaction).",
                        thePriesthood(r->PriesthoodName), expired->Title));
                }
            } else {
                r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction - 10.0, 0.0, 100.0);
                if (seq(nation->ID, world->PlayerID)) {
                    notes.push(sfmt(
                        "Priesthood request unanswered: %s grew displeased that their appeal (%s) went ignored (-10 Priesthood Satisfaction).",
                        thePriesthood(r->PriesthoodName), expired->Title));
                }
            }
        }
    } else if (seq(nation->ID, world->PlayerID)) {
        real reqChance = 0.14 + inf * 0.20;
        if (rng->Float64() < reqChance) {
            ReligiousRequest *req = generatePriesthoodRequest(nation, world, rng);
            if (req != 0) {
                // PORT-NOTE: the request is copied into the realm's own store (its strings were
                // kept by generatePriesthoodRequest) and the pointer set to that store.
                r->PendingStore = *req;
                r->PendingRequest = &r->PendingStore;
                notes.push(sfmt(
                    "PRIESTHOOD APPEAL (%s): %s — respond in [8] Religion & Temples.",
                    r->PriesthoodName, req->Title));
            }
        }
    }

    // Reset 1-year sacred rites flag at end of year
    r->RitesHeldThisYear = false;
    r->NormalizeShares();
    return notes;
}

// PORT-NOTE: Go's local type `cand` in generatePriesthoodRequest, moved to file scope (a type
// used as a template argument cannot be local) under a name no other file will use.
struct generatePriesthoodRequest_cand {
    ReligiousRequest *req;
    real weight;

    generatePriesthoodRequest_cand() : req(0), weight(0) {}
};

// PORT-NOTE: Go's &ReligiousRequest{...}: a zero-valued request in the tmp arena. It is a
// temporary; whoever stores it copies it into TempleState::PendingStore.
LOCAL ReligiousRequest *generatePriesthoodRequest_newRequest() {
    ReligiousRequest *req = (ReligiousRequest *)tmpAlloc((unsigned)sizeof(ReligiousRequest));
    *req = ReligiousRequest();
    return req;
}

ReligiousRequest *generatePriesthoodRequest(Nation *nation, WorldState *world, RNG *rng) {
    int i;
    TempleState *r = &nation->Religion;
    ReligionSpec rel = Religions(r->StateReligionID);

    List<generatePriesthoodRequest_cand> cands;

    // 1. Oppose medicine request (strong conflict religions when player focuses on philosophy/medicine)
    if (rel.OpposesMedicine && r->PriesthoodInfluence >= 55.0 && (seq(nation->Tech.Focus, "philosophy") || nation->Tech.Philosophy >= 1) && !seq(nation->Policy.TechPatronage, "none")) {
        generatePriesthoodRequest_cand c;
        c.req = generatePriesthoodRequest_newRequest();
        c.req->Kind = "oppose_medicine";
        c.req->Title = "Curb Secular Physicians";
        c.req->Description = sfmt("%s demands you halt generous state patronage of secular physicians & philosophy, which undercut temple healing offerings.", r->PriesthoodName);
        c.req->YearsLeft = 2;
        c.weight = 2.2;
        cands.push(c);
    }

    // 2. Conquest urge (for faiths that urge expansion to convert & fund temples)
    if (rel.UrgesConquest && r->PriesthoodInfluence >= 50.0) {
        StrList foes;
        StrList neighbors = OrderedNeighbors(nation->ID);
        for (i = 0; i < neighbors.len(); i++) {
            Str nb = neighbors[i];
            Nation *t = world->Nations.get(nb);
            if (t != 0 && t->Alive && !world->IsAllied(nation->ID, nb) && world->TruceYears(nation->ID, nb) == 0 &&
                !ReligionsShareParent(r->StateReligionID, t->Religion.StateReligionID)) {
                foes.push(nb);
            }
        }
        if (foes.len() > 0) {
            Str tgtID = rngPick(rng, foes);
            Nation *tgt = world->Nations.get(tgtID);
            generatePriesthoodRequest_cand c;
            c.req = generatePriesthoodRequest_newRequest();
            c.req->Kind = "conquest_urge";
            c.req->Title = sfmt("Sacred Conquest against %s", tgt->ShortName);
            c.req->Description = sfmt("%s urges you to seize border lands from %s (%s) to spread %s and endow new temples with spoils!", r->PriesthoodName, tgt->ShortName, Religions(tgt->Religion.StateReligionID).ShortName, rel.ShortName);
            c.req->TargetNationID = tgtID;
            c.req->YearsLeft = 3;
            c.weight = 1.6;
            cands.push(c);
        }
    }

    // 3. Temple project request
    if (r->TempleNetwork < 88.0 && nation->Treasury >= 90.0 && nation->Greer.Forests >= 20.0) {
        real cost = RoundTo(65.0 + (r->PriesthoodInfluence / 100.0) * 35.0, 0);
        generatePriesthoodRequest_cand c;
        c.req = generatePriesthoodRequest_newRequest();
        c.req->Kind = "temple_project";
        c.req->Title = sfmt("Build Grand Sanctuary (%.0f coin, 3 timber)", cost);
        c.req->Description = sfmt("%s requests royal patronage to raise a grand sanctuary (+10 Temple Network, +14 Satisfaction, +4 Stability, +2.0 Capital).", r->PriesthoodName);
        c.req->CoinCost = cost;
        c.req->TimberCost = 3.0;
        c.req->YearsLeft = 2;
        c.weight = 1.4;
        cands.push(c);
    }

    // 4. Direct royal donation request (only when temple coffers are not already overflowing)
    if (r->TempleWealth < 180.0) {
        real donCost = RoundTo(30.0 + (r->PriesthoodInfluence / 100.0) * 20.0, 0);
        generatePriesthoodRequest_cand c;
        c.req = generatePriesthoodRequest_newRequest();
        c.req->Kind = "donation";
        c.req->Title = sfmt("Sacred Treasury Donation (%.0f coin)", donCost);
        c.req->Description = sfmt("%s requests a royal offering of %.0f %s for sacred festivals, vestments, and temple alms (+12 Satisfaction, +3 Stability).", thePriesthood(r->PriesthoodName), donCost, nation->CurrencyName);
        c.req->CoinCost = donCost;
        c.req->YearsLeft = 2;
        c.weight = 1.5;
        cands.push(c);
    }

    if (cands.len() == 0) {
        return 0;
    }
    List<ReligiousRequest *> reqs;
    reqs.resize(cands.len());
    List<real> weights;
    weights.resize(cands.len());
    for (i = 0; i < cands.len(); i++) {
        generatePriesthoodRequest_cand c = cands[i];
        reqs[i] = c.req;
        weights[i] = c.weight;
    }
    ReligiousRequest *picked = rngWeightedPick(rng, reqs, weights);
    // PORT-NOTE: the request is bound for the world (TempleState), so the strings of the one
    // chosen are kept here; those of the candidates not chosen stay temporaries.
    picked->Title = keep(picked->Title);
    picked->Description = keep(picked->Description);
    picked->TargetNationID = keep(picked->TargetNationID);
    return picked;
}

// CheckConquestUrgeFulfilled rewards the ruler if they conquered a province from a realm urged by their priesthood.
Str CheckConquestUrgeFulfilled(WorldState *world, Nation *conqueror, Nation *defeated) {
    (void)world; // unused in Go as well
    ReligiousRequest *req = conqueror->Religion.PendingRequest;
    if (req == 0 || !seq(req->Kind, "conquest_urge") || !seq(req->TargetNationID, defeated->ID)) {
        return "";
    }
    conqueror->Religion.PendingRequest = 0;
    conqueror->Religion.PriesthoodSatisfaction = Clamp(conqueror->Religion.PriesthoodSatisfaction + 16.0, 0.0, 100.0);
    conqueror->Religion.TempleWealth += 35.0;
    conqueror->Prestige = Clamp(conqueror->Prestige + 4.0, 0.0, 100.0);
    // Modest immediate conversion in newly conquered shrines
    conqueror->Religion.ConvertToward(conqueror->Religion.StateReligionID, 0.03);
    return sfmt("SACRED MANDATE FULFILLED! %s hailed the conquest from %s (+16 Priesthood Satisfaction, +35 Temple Wealth, +4 Prestige)!",
                conqueror->Religion.PriesthoodName, defeated->ShortName);
}

// ---------------------------------------------------------------------------
// Player Religious Actions
// ---------------------------------------------------------------------------

OkMsg SetReligiousPolicyAction(Nation *nation, Str policy) {
    if (!seq(policy, "patronize") && !seq(policy, "balanced") && !seq(policy, "restrain")) {
        return OkMsg(false, "Invalid religious policy (must be patronize, balanced, or restrain).");
    }
    nation->Religion.Policy = keep(policy);
    if (seq(policy, "patronize")) {
        return OkMsg(true, sfmt("Enacted State Patronage of %s (%.0f coin/yr royal stipend strengthens Priesthood Satisfaction and Influence).",
                                thePriesthood(nation->Religion.PriesthoodName), nation->Religion.PatronizeAnnualCost()));
    } else if (seq(policy, "restrain")) {
        return OkMsg(true, sfmt("Moved to Restrain %s, curbing priestly sway and interference with scholars at the cost of temple displeasure.",
                                thePriesthood(nation->Religion.PriesthoodName)));
    } else {
        return OkMsg(true, sfmt("Adopted Balanced Stewardship toward %s, keeping respectful custom without heavy royal stipends.",
                                thePriesthood(nation->Religion.PriesthoodName)));
    }
}

OkMsg DonateToTemplesAction(Nation *nation, WorldState *world) {
    if (world != 0 && religion_turnActionUsed(world, "temple_donate")) {
        return OkMsg(false, "You have already made a royal temple donation this year.");
    }
    real cost = 35.0;
    if (nation->Treasury < cost) {
        return OkMsg(false, sfmt("Need %.0f %s for a royal temple offering (have %.0f).", cost, nation->CurrencyName, nation->Treasury));
    }
    nation->Treasury -= cost;
    nation->Religion.TempleWealth += cost;
    nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 10.0, 0.0, 100.0);
    nation->Stability = Clamp(nation->Stability + 3.0, 0.0, 100.0);
    if (world != 0) {
        world->TurnActionsUsed.push("temple_donate");
    }
    return OkMsg(true, sfmt("Donated %.0f %s to %s (Priesthood Satisfaction %.0f, Stability %.0f).",
                            cost, nation->CurrencyName, nation->Religion.PriesthoodName, nation->Religion.PriesthoodSatisfaction, nation->Stability));
}

OkMsg SponsorTempleProjectAction(Nation *nation, WorldState *world) {
    if (world != 0 && religion_turnActionUsed(world, "temple_project")) {
        return OkMsg(false, "You have already sponsored a temple construction project this year.");
    }
    real costCoin = 85.0;
    real timber = 3.0;
    bool importedTimber = false;
    if (nation->Greer.Forests < 14.0 + timber) {
        real extraGrain;
        real extraCoin;
        bool hasTimberPartner;
        bool hasOrePartner;
        TradeEndowmentBonuses(nation, world, &extraGrain, &extraCoin, &hasTimberPartner, &hasOrePartner);
        importedTimber = true;
        if (hasTimberPartner) {
            costCoin += 18.0;
        } else {
            costCoin += 40.0;
        }
        timber = 0;
    }
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.0f %s to sponsor a grand temple project (have %.0f).", costCoin, nation->CurrencyName, nation->Treasury));
    }
    nation->Treasury -= costCoin;
    if (timber > 0) {
        nation->Greer.Forests = fmax2(12.0, nation->Greer.Forests - timber);
    }
    nation->Religion.TempleNetwork = Clamp(nation->Religion.TempleNetwork + 10.0, 5.0, 100.0);
    nation->Religion.GreatTemples++;
    nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 12.0, 0.0, 100.0);
    nation->Religion.PriesthoodInfluence = Clamp(nation->Religion.PriesthoodInfluence + 2.5, 5.0, 100.0);
    nation->Stability = Clamp(nation->Stability + 4.0, 0.0, 100.0);
    nation->Prestige = Clamp(nation->Prestige + 3.0, 0.0, 100.0);
    nation->Greer.Capital = Clamp(nation->Greer.Capital + 2.0, 12.0, 160.0);
    nation->Greer.SyncWorks(nation->ID);
    if (world != 0) {
        world->TurnActionsUsed.push("temple_project");
    }
    Str timDesc = sfmt("-%.0f timber", timber);
    if (importedTimber) {
        timDesc = "timber imported";
    }
    return OkMsg(true, sfmt("Commissioned a grand sanctuary for %s (-%.0f %s, %s): Temple Network %.0f, Satisfaction %.0f, Stability %.0f (+2.0 Capital).",
                            nation->Religion.PriesthoodName, costCoin, nation->CurrencyName, timDesc, nation->Religion.TempleNetwork, nation->Religion.PriesthoodSatisfaction, nation->Stability));
}

OkMsg HoldSacredRitesAction(Nation *nation, WorldState *world) {
    if (nation->Religion.RitesHeldThisYear || (world != 0 && religion_turnActionUsed(world, "sacred_rites"))) {
        return OkMsg(false, "Sacred rites and sacrifices have already been performed this year.");
    }
    real costCoin = 25.0;
    real costGrain = 6.0;
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.0f %s for sacred rites and offerings.", costCoin, nation->CurrencyName));
    }
    if (nation->GrainStores < costGrain) {
        return OkMsg(false, sfmt("Need %.0fk grain for altar offerings.", costGrain));
    }
    nation->Treasury -= costCoin;
    nation->GrainStores -= costGrain;
    nation->Religion.RitesHeldThisYear = true;
    nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 6.0, 0.0, 100.0);
    nation->Stability = Clamp(nation->Stability + 2.5, 0.0, 100.0);
    if (world != 0) {
        world->TurnActionsUsed.push("sacred_rites");
    }
    ReligionSpec rel = Religions(nation->Religion.StateReligionID);
    return OkMsg(true, sfmt("Celebrated solemn Sacred Rites of %s (-%.0f %s, -%.0fk grain), heartening the ranks in battle and steadying the faithful against hard seasons and pestilence.",
                            rel.ShortName, costCoin, nation->CurrencyName, costGrain));
}

OkMsg MissionaryEffortAction(Nation *nation, WorldState *world, RNG *rng) {
    if (world != 0 && religion_turnActionUsed(world, "missionary")) {
        return OkMsg(false, "You have already sponsored a missionary effort this year.");
    }
    if (nation->Religion.MinorityFaithShare() < 0.02) {
        return OkMsg(false, "Your populace is already overwhelmingly unified in the state religion.");
    }
    real cost = 45.0;
    if (nation->Treasury < cost) {
        return OkMsg(false, sfmt("Need %.0f %s to fund missionary preaching and shrines (have %.0f).", cost, nation->CurrencyName, nation->Treasury));
    }
    ReligionSpec rel = Religions(nation->Religion.StateReligionID);
    real shifted;
    real stabHit;
    sponsorHomeMission(nation, rng, &shifted, &stabHit);
    if (world != 0) {
        world->TurnActionsUsed.push("missionary");
    }
    return OkMsg(true, sfmt("Missionaries converted ~%.1f%% of the populace to %s (now %.0f%% of realm; minor resistance -%.1f Stability).",
                            shifted * 100, rel.ShortName, nation->Religion.StateFaithShare() * 100, stabHit));
}

OkMsg AnswerReligiousRequestAction(Nation *nation, WorldState *world, bool accept) {
    // PORT-NOTE: req points at nation->Religion.PendingStore, which keeps its contents after
    // PendingRequest is cleared, as Go's request object lives on while req refers to it.
    ReligiousRequest *req = nation->Religion.PendingRequest;
    if (req == 0) {
        return OkMsg(false, "There is no pending priesthood request to answer.");
    }
    if (!accept) {
        Str title = req->Title;
        nation->Religion.PendingRequest = 0;
        nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction - 10.0, 0.0, 100.0);
        return OkMsg(true, sfmt("Declined priesthood request '%s' (%s displeased, -10 Satisfaction, now %.0f).",
                                title, nation->Religion.PriesthoodName, nation->Religion.PriesthoodSatisfaction));
    }

    if (req->Accepted) {
        return OkMsg(false, sfmt("You have already sworn to '%s' (%ld years left to fulfil it).", req->Title, req->YearsLeft));
    }
    if (seq(req->Kind, "donation")) {
        if (nation->Treasury < req->CoinCost) {
            return OkMsg(false, sfmt("Need %.0f %s to fulfill the donation request (have %.0f).", req->CoinCost, nation->CurrencyName, nation->Treasury));
        }
        nation->Treasury -= req->CoinCost;
        nation->Religion.TempleWealth += req->CoinCost;
        nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 12.0, 0.0, 100.0);
        nation->Stability = Clamp(nation->Stability + 3.0, 0.0, 100.0);
        nation->Religion.PendingRequest = 0;
        return OkMsg(true, sfmt("Granted %.0f %s to %s! Priesthood Satisfaction rose to %.0f and Stability to %.0f.",
                                req->CoinCost, nation->CurrencyName, nation->Religion.PriesthoodName, nation->Religion.PriesthoodSatisfaction, nation->Stability));

    } else if (seq(req->Kind, "temple_project")) {
        real coinCost = req->CoinCost;
        real timberCost = req->TimberCost;
        if (nation->Greer.Forests < 14.0 + timberCost) {
            real extraGrain;
            real extraCoin;
            bool hasTimberPartner;
            bool hasOrePartner;
            TradeEndowmentBonuses(nation, world, &extraGrain, &extraCoin, &hasTimberPartner, &hasOrePartner);
            if (hasTimberPartner) {
                coinCost += goRound(timberCost * 6.0);
            } else {
                coinCost += goRound(timberCost * 14.0);
            }
            timberCost = 0;
        }
        if (nation->Treasury < coinCost) {
            return OkMsg(false, sfmt("Need %.0f %s for the grand sanctuary (have %.0f).", coinCost, nation->CurrencyName, nation->Treasury));
        }
        nation->Treasury -= coinCost;
        if (timberCost > 0) {
            nation->Greer.Forests = fmax2(12.0, nation->Greer.Forests - timberCost);
        }
        nation->Religion.TempleNetwork = Clamp(nation->Religion.TempleNetwork + 10.0, 5.0, 100.0);
        nation->Religion.GreatTemples++;
        nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 14.0, 0.0, 100.0);
        nation->Religion.PriesthoodInfluence = Clamp(nation->Religion.PriesthoodInfluence + 2.5, 5.0, 100.0);
        nation->Stability = Clamp(nation->Stability + 4.0, 0.0, 100.0);
        nation->Prestige = Clamp(nation->Prestige + 3.0, 0.0, 100.0);
        nation->Greer.Capital = Clamp(nation->Greer.Capital + 2.0, 12.0, 160.0);
        nation->Greer.SyncWorks(nation->ID);
        nation->Religion.PendingRequest = 0;
        return OkMsg(true, sfmt("Fulfilled temple project for %s! Temple Network %.0f, Satisfaction %.0f, Stability %.0f (+2.0 Capital).",
                                nation->Religion.PriesthoodName, nation->Religion.TempleNetwork, nation->Religion.PriesthoodSatisfaction, nation->Stability));

    } else if (seq(req->Kind, "oppose_medicine")) {
        if (seq(nation->Tech.Focus, "philosophy")) {
            nation->Tech.Focus = "civic";
        }
        if (seq(nation->Policy.TechPatronage, "generous")) {
            nation->Policy.TechPatronage = "modest";
        }
        nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 12.0, 0.0, 100.0);
        nation->Religion.PriesthoodInfluence = Clamp(nation->Religion.PriesthoodInfluence + 3.0, 5.0, 100.0);
        nation->Religion.PendingRequest = 0;
        return OkMsg(true, sfmt("Curbed secular physician patronage to appease %s (Satisfaction %.0f, Influence %.0f; research shifted away from Philosophy).",
                                nation->Religion.PriesthoodName, nation->Religion.PriesthoodSatisfaction, nation->Religion.PriesthoodInfluence));

    } else if (seq(req->Kind, "conquest_urge")) {
        if (world == 0) {
            return OkMsg(false, "World state required.");
        }
        Nation *tgt = world->Nations.get(req->TargetNationID);
        if (tgt == 0 || !tgt->Alive) {
            nation->Religion.PendingRequest = 0;
            return OkMsg(true, "The targeted realm has fallen; the sacred mandate closes.");
        }
        req->Accepted = true;
        if (!world->AtWar(nation->ID, tgt->ID)) {
            RNG rngStore(world->RNGSeed + (i64)world->Year * 17);
            OkMsg resW = DiplomacyAction(world, tgt->ID, "declare_war", &rngStore);
            bool okW = resW.ok;
            Str msgW = resW.msg;
            if (!okW) {
                req->Accepted = false;
                return OkMsg(false, msgW);
            }
            nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 10.0, 0.0, 100.0);
            nation->Stability = Clamp(nation->Stability + 3.0, 0.0, 100.0);
            req->YearsLeft = imax(req->YearsLeft, 3);
            return OkMsg(true, sfmt("SACRED PRETEXT WAR DECLARED on %s! %s blessed your banners (+10 Priesthood Satisfaction, +3 Stability). Conquer a province within %ld years to fulfill the mandate!",
                                    tgt->ShortName, thePriesthood(nation->Religion.PriesthoodName), req->YearsLeft));
        }
        req->YearsLeft = imax(req->YearsLeft, 3);
        return OkMsg(true, sfmt("Sacred mandate accepted! Seize a border province from %s within %ld years to fulfill %s's demand!",
                                tgt->ShortName, req->YearsLeft, thePriesthood(nation->Religion.PriesthoodName)));
    }
    return OkMsg(false, "Unknown request type.");
}

// AdoptStateReligionAction lets a ruler take the rare, momentous step of adopting a large minority faith (>=30%) as state religion.
OkMsg AdoptStateReligionAction(Nation *nation, WorldState *world, Str newRelID) {
    ReligionSpec newRel = Religions(newRelID);
    bool ok = HasReligion(newRelID);
    if (!ok) {
        return OkMsg(false, "Unknown religion.");
    }
    if (seq(newRelID, nation->Religion.StateReligionID)) {
        return OkMsg(false, "That is already your state religion.");
    }
    real share = nation->Religion.FaithShares.get(newRelID);
    if (share < 0.30) {
        return OkMsg(false, sfmt("Cannot adopt %s as state religion: only %.0f%% of your populace follows it (need at least 30%%).", newRel.ShortName, share * 100));
    }
    Str oldName = Religions(nation->Religion.StateReligionID).ShortName;
    nation->Religion.StateReligionID = keep(newRelID);
    nation->Religion.PriesthoodName = newRel.PriesthoodTitle;
    nation->Religion.PriesthoodSatisfaction = 75.0;
    nation->Religion.PendingRequest = 0;
    nation->Stability = Clamp(nation->Stability - 14.0, 0.0, 100.0);
    if (world != 0) {
        world->Chronicle.push(sfmt(
            "Year %ld: RELIGIOUS REFORMATION! %s abandoned %s and adopted %s as its state religion amid civic upheaval!",
            world->Year, nation->Name, oldName, newRel.Name));
    }
    return OkMsg(true, sfmt("ADOPTED %s! Displaced priests of %s sparked turmoil (-14 Stability), while %s took charge of the temples.",
                            newRel.Name, oldName, newRel.PriesthoodTitle));
}

// RunAIReligionPolicy manages an AI realm's religious policy, donations, and rites each year.
// homeMissionCost is what a season of preaching the state faith at home costs.

// sponsorHomeMission pays for preaching the state faith among the realm's own people and returns
// the share won back and the stability lost to resistance. The rule is the same for every realm.
void sponsorHomeMission(Nation *nation, RNG *rng, real *shifted, real *stabHit) {
    nation->Treasury -= homeMissionCost;
    ReligionSpec rel = Religions(nation->Religion.StateReligionID);
    real baseShift = (0.015 + 0.028 * rel.ConversionPower) * (0.6 + 0.4 * (nation->Religion.TempleNetwork / 100.0));
    if (rng != 0) {
        baseShift *= rng->Uniform(0.80, 1.20);
    }
    *shifted = nation->Religion.ConvertToward(nation->Religion.StateReligionID, baseShift);
    *stabHit = 1.5;
    if (rel.Intolerant) {
        *stabHit = 2.8;
        nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 6.0, 0.0, 100.0);
    } else {
        nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 3.0, 0.0, 100.0);
    }
    nation->Stability = Clamp(nation->Stability - *stabHit, 0.0, 100.0);
}

void RunAIReligionPolicy(Nation *nation, WorldState *world, RNG *rng) {
    TempleState *r = &nation->Religion;
    r->Normalize(nation->ID);
    ReligionSpec rel = Religions(r->StateReligionID);

    // A zealous foreign faith taking root is answered with preaching of the realm's own, as the
    // player can answer it.
    {
        real strifeLoss;
        Str zealous;
        religiousStrife(nation, &strifeLoss, &zealous);
        // PORT-NOTE: homeMissionCost+90.0 is a Go constant expression; its exact value is 135.0.
        if (nation->Treasury > 135.0) {
            bool threatened = !sempty(zealous);
            // PORT-NOTE: Go ranges over the map; walked in ReligionOrder here (Normalize above
            // leaves only religions as keys). The loop only sets a flag when any entry
            // qualifies, so the visiting order cannot change the result.
            for (int i = 0; i < ReligionOrder_COUNT; i++) {
                Str faithID = ReligionOrder[i];
                if (!r->FaithShares.has(faithID)) continue;
                real share = r->FaithShares.get(faithID);
                if (!seq(faithID, r->StateReligionID) && share >= 0.14 && Religions(faithID).Zeal >= 0.5 && !ReligionsShareParent(faithID, r->StateReligionID)) {
                    threatened = true;
                }
            }
            if (threatened && rng->Float64() < 0.55) {
                real shifted;
                real stabHit;
                sponsorHomeMission(nation, rng, &shifted, &stabHit);
            }
        }
    }

    if (r->PriesthoodSatisfaction < 48.0 && nation->Treasury > 80.0) {
        r->Policy = "patronize";
        if (nation->Treasury > 140.0 && rng->Float64() < 0.45) {
            nation->Treasury -= 35.0;
            r->TempleWealth += 35.0;
            r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction + 10.0, 0.0, 100.0);
        }
    } else if (nation->Treasury < 55.0) {
        r->Policy = "balanced";
    } else if (r->PriesthoodInfluence >= 65.0) {
        r->Policy = "patronize";
    } else {
        r->Policy = "balanced";
    }

    // Devout AI realms hold sacred rites during war or harsh climate
    if (!r->RitesHeldThisYear && rel.BattleFervor + rel.SeasonalBelief >= 1.1 && nation->Treasury > 90.0 && nation->GrainStores > 40.0) {
        if (world->EnemiesOf(nation->ID).len() > 0 || seq(world->ClimatePhase, "Arid Drift") || seq(world->ClimatePhase, "Volcanic Chill")) {
            if (rng->Float64() < 0.40) {
                nation->Treasury -= 25.0;
                nation->GrainStores -= 6.0;
                r->RitesHeldThisYear = true;
                r->PriesthoodSatisfaction = Clamp(r->PriesthoodSatisfaction + 5.0, 0.0, 100.0);
            }
        }
    }
}
