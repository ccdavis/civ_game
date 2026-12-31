// models.cpp - translation of internal/game/models.go.
#include "api.h"

// PORT-NOTE: NationOrder, NationPair and MakePair are defined in support.cpp, and the structs of
// models.go are declared in types.h; only the functions and methods are here.

// Titled is the deputy's title and name together, without repeating a title the name already
// carries: "Chief Ephor" and "Ephor Theron" make "Chief Ephor Theron".
Str Deputy::Titled() const {
    Str last = sfrom(Title, slastIndex(Title, " ") + 1);
    if (!seq(last, "")) {
        return strimSpace(scat3(Title, " ", strimPrefix(Name, scat(last, " "))));
    }
    return strimSpace(scat3(Title, " ", Name));
}

// TotalLevel returns the sum of all four technology levels.
Int TechState::TotalLevel() const { return Agronomy + Mechanics + Civic + Philosophy; }

// ValidWorksFocus reports whether v is one of the valid public works focus values.
bool ValidWorksFocus(Str v) {
    return seq(v, "balanced") || seq(v, "roads") || seq(v, "canals") || seq(v, "aqueducts") || seq(v, "harbors");
}

void initialWorksWeights(Str nationID, real *roads, real *canals, real *aqueducts, real *harbors) {
    // NationOrder: thalassos, orestia, kratos, ardasha, qart_melqart, veldria, solyma
    static const FixedRaw tbl[NATION_COUNT][4] = {
        {0.22, 0.15, 0.26, 0.37},
        {0.34, 0.20, 0.25, 0.21},
        {0.43, 0.25, 0.11, 0.21},
        {0.325, 0.30, 0.20, 0.175},
        {0.18, 0.18, 0.24, 0.40},
        {0.35, 0.30, 0.05, 0.30},
        {0.15, 0.38, 0.265, 0.205},
    };
    int i = nationIndex(nationID);
    if (i >= 0) {
        *roads = fromFixedRaw(tbl[i][0]);
        *canals = fromFixedRaw(tbl[i][1]);
        *aqueducts = fromFixedRaw(tbl[i][2]);
        *harbors = fromFixedRaw(tbl[i][3]);
    } else {
        *roads = 0.25;
        *canals = 0.25;
        *aqueducts = 0.25;
        *harbors = 0.25;
    }
}

real *GreerState::workPtr(Str kind) {
    if (seq(kind, "roads")) {
        return &Roads;
    } else if (seq(kind, "canals")) {
        return &Canals;
    } else if (seq(kind, "aqueducts")) {
        return &Aqueducts;
    } else if (seq(kind, "harbors")) {
        return &Harbors;
    } else {
        return 0;
    }
}

void GreerState::reconcileWorksRemainder(real target) {
    real sum = Roads + Canals + Aqueducts + Harbors;
    real diff = RoundTo(target - sum, 2);
    if (diff == 0) {
        return;
    }
    real *ptrs[4];
    ptrs[0] = &Roads;
    ptrs[1] = &Canals;
    ptrs[2] = &Aqueducts;
    ptrs[3] = &Harbors;
    real *best = ptrs[0];
    for (int i = 1; i < 4; i++) {
        real *p = ptrs[i];
        if (*p > *best) {
            best = p;
        }
    }
    *best = RoundTo(fmax2(0.0, *best + diff), 2);
}

// SyncWorks keeps the four public works networks synchronized with Capital
// so that Capital == 12.0 + Roads + Canals + Aqueducts + Harbors.
void GreerState::SyncWorks(Str nationID) {
    Capital = Clamp(Capital, 12.0, 160.0);
    if (Roads < 0) {
        Roads = 0;
    }
    if (Canals < 0) {
        Canals = 0;
    }
    if (Aqueducts < 0) {
        Aqueducts = 0;
    }
    if (Harbors < 0) {
        Harbors = 0;
    }
    real target = fmax2(0.0, Capital - 12.0);
    if (target <= 0.001) {
        Roads = 0;
        Canals = 0;
        Aqueducts = 0;
        Harbors = 0;
        Capital = 12.0;
        return;
    }
    real sum = Roads + Canals + Aqueducts + Harbors;
    if (sum <= 0.001) {
        real wR, wC, wA, wH;
        initialWorksWeights(nationID, &wR, &wC, &wA, &wH);
        Roads = RoundTo(target * wR, 2);
        Canals = RoundTo(target * wC, 2);
        Aqueducts = RoundTo(target * wA, 2);
        Harbors = RoundTo(target * wH, 2);
        reconcileWorksRemainder(RoundTo(target, 2));
        Capital = Clamp(RoundTo(12.0 + Roads + Canals + Aqueducts + Harbors, 2), 12.0, 160.0);
        return;
    }
    if (goAbs(sum - target) > 0.01) {
        real scale = target / sum;
        Roads = RoundTo(Roads * scale, 2);
        Canals = RoundTo(Canals * scale, 2);
        Aqueducts = RoundTo(Aqueducts * scale, 2);
        Harbors = RoundTo(Harbors * scale, 2);
        reconcileWorksRemainder(RoundTo(target, 2));
        Capital = Clamp(RoundTo(12.0 + Roads + Canals + Aqueducts + Harbors, 2), 12.0, 160.0);
    }
}

// AdjustWork adds delta to one public works network, clamping the work >= 0 and total Capital <= 160.0.
real GreerState::AdjustWork(Str kind, real delta) {
    real *ptr = workPtr(kind);
    if (ptr == 0 || delta == 0) {
        return 0;
    }
    real before = *ptr;
    if (delta > 0) {
        real room = fmax2(0.0, 160.0 - (12.0 + Roads + Canals + Aqueducts + Harbors));
        delta = fmin2(delta, room);
    }
    *ptr = RoundTo(fmax2(0.0, before + delta), 2);
    Capital = Clamp(RoundTo(12.0 + Roads + Canals + Aqueducts + Harbors, 2), 12.0, 160.0);
    Peak = fmax2(Peak, Capital);
    return RoundTo(*ptr - before, 2);
}

real Nation::TotalPopulation() { return Smallholders + UrbanFree + Slaves; }

real Nation::FreePopulation() { return Smallholders + UrbanFree; }

real Nation::SlaveRatio() {
    real total = TotalPopulation();
    if (total <= 0) {
        return 0.0;
    }
    return Slaves / total;
}

real Nation::GranaryCapacity() {
    GreerState g = Greer;
    g.SyncWorks(ID);
    return fmax2(40.0, g.Capital * 1.6 + g.Harbors * 5.2 + (real)Tech.Civic * 25.0 + (real)Provinces * 18.0 + (real)imax(0, Granaries) * GranaryStoragePerComplex);
}

Int Nation::MaxLevyPool(MilitaryDoctrine doc) {
    real citizenBase = Smallholders * 12.0 + UrbanFree * 7.5;
    real mercBonus = doc.MercenaryReliance * (Treasury * 14.0);
    if (seq(doc.ID, "spartan")) {
        citizenBase *= 0.65;
    } else if (seq(doc.ID, "persian")) {
        citizenBase *= 1.30;
    } else if (seq(doc.ID, "roman")) {
        citizenBase *= 1.15;
    }
    return realToInt(fmax2(1500.0, citizenBase + mercBonus));
}

// FormatPopK formats a population count stored in thousands (e.g. 1760 -> "1.76M", 420 -> "420k", 4.5 -> "4.5k").
Str FormatPopK(real k) {
    if (k >= 999.5) {
        return sfmt("%.2fM", k / 1000.0);
    }
    if (k >= 10.0) {
        return sfmt("%.0fk", k);
    }
    return sfmt("%.1fk", k);
}

// EstimateMilitiaCapability calculates how large and effective an emergency home-defense militia
// this nation can raise against a province conquest ("conquer_border") or capital attack ("besiege_capital").
MilitiaCapability Nation::EstimateMilitiaCapability(Str objective) {
    // 1. Doctrine baseline (Frontier is by far the best at raising & fighting with militias)
    real docCap = 0, docTrain = 0, docEff = 0;
    if (seq(DoctrineID, "frontier")) {
        docCap = 0.032;
        docTrain = 44.0;
        docEff = 0.78;
    } else if (seq(DoctrineID, "roman")) {
        docCap = 0.020;
        docTrain = 36.0;
        docEff = 0.62;
    } else if (seq(DoctrineID, "athenian")) {
        docCap = 0.018;
        docTrain = 33.0;
        docEff = 0.58;
    } else if (seq(DoctrineID, "persian")) {
        docCap = 0.014;
        docTrain = 26.0;
        docEff = 0.50;
    } else if (seq(DoctrineID, "macedonian")) {
        docCap = 0.014;
        docTrain = 28.0;
        docEff = 0.52;
    } else if (seq(DoctrineID, "carthaginian")) {
        docCap = 0.012;
        docTrain = 25.0;
        docEff = 0.48;
    } else if (seq(DoctrineID, "spartan")) {
        docCap = 0.012;
        docTrain = 34.0;
        docEff = 0.55;
    } else {
        docCap = 0.015;
        docTrain = 28.0;
        docEff = 0.52;
    }

    // 2. Country cultural / societal modifier
    real cCap = 0, cTrain = 0, cEff = 0;
    if (seq(ID, "veldria")) {
        cCap = 0.008;
        cTrain = 4.0;
        cEff = 0.06;
    } else if (seq(ID, "orestia")) {
        cCap = 0.002;
        cTrain = 2.0;
        cEff = 0.03;
    } else if (seq(ID, "thalassos")) {
        cCap = 0.001;
        cTrain = 0.0;
        cEff = 0.02;
    } else if (seq(ID, "solyma")) {
        cCap = 0.001;
        cTrain = 0.0;
        cEff = 0.00;
    } else if (seq(ID, "ardasha")) {
        cCap = -0.001;
        cTrain = -2.0;
        cEff = -0.02;
    } else if (seq(ID, "qart_melqart")) {
        cCap = -0.002;
        cTrain = -2.0;
        cEff = -0.03;
    } else if (seq(ID, "kratos")) {
        cCap = -0.002;
        cTrain = 2.0;
        cEff = 0.00;
    }

    // Social cohesion adjustments (severe instability or extreme latifundia hurts turnout)
    real socPen = 0.0;
    if (Stability < 45.0) {
#if defined(KALYRIA_FIXED)
        socPen += ((45.0 - Stability) * 0.15) / 1000.0;
#else
        socPen += (45.0 - Stability) * 0.00015;
#endif
    }
    if (EstateShare > 0.55) {
        socPen += (EstateShare - 0.55) * 0.015;
    }

    real maxFrac = Clamp(docCap + cCap - socPen, 0.006, MaxMilitiaPopFraction);
    real train = Clamp(docTrain + cTrain, 18.0, 50.0);
    real eff = Clamp(docEff + cEff, 0.40, 0.86);

    // 3. Threatened free population scope
    real freePopK = FreePopulation();
    real provs = (real)imax(1, Provinces);
    real scopePopK = freePopK / provs;
    if (seq(objective, "besiege_capital")) {
        scopePopK = fmin2(freePopK, freePopK * fmin2(1.0, 1.5 / provs));
    }

#if defined(KALYRIA_FIXED)
    Int maxFromScope = fxKToHeadcount(scopePopK * maxFrac);
    // Enforce absolute 4% ceiling of total free population AND preserve minimum civil society (100k free pop)
    Int absPopCap = fxKToHeadcount(freePopK * MaxMilitiaPopFraction);
    Int civilFloorCap = fxKToHeadcount(freePopK - 100.0);
#else
    Int maxFromScope = (Int)(goFloor(scopePopK * 1000.0 * maxFrac));
    // Enforce absolute 4% ceiling of total free population AND preserve minimum civil society (100k free pop)
    Int absPopCap = (Int)(goFloor(freePopK * 1000.0 * MaxMilitiaPopFraction));
    Int civilFloorCap = imax(0, (Int)(goFloor((freePopK - 100.0) * 1000.0)));
#endif
    Int maxTroops = imin(maxFromScope, imin(absPopCap, civilFloorCap));
    if (maxTroops < 0) {
        maxTroops = 0;
    }

    Str summary = sfmt(
        "Up to %s militia (%.1f%% of %s local free folk | Training %.0f, Effectiveness %.0f%%)",
        FormatComma(maxTroops), maxFrac * 100.0, FormatPopK(scopePopK), train, eff * 100.0);
    MilitiaCapability cap;
    cap.MaxPopFraction = RoundTo(maxFrac, 3);
    cap.ScopePopK = RoundTo(scopePopK, 2);
    cap.MaxTroops = maxTroops;
    cap.Training = RoundTo(train, 1);
    cap.Effectiveness = RoundTo(eff, 2);
    cap.Objective = objective;
    cap.Summary = summary;
    return cap;
}

// DefaultServiceTerm returns a doctrine's historical default service model ("short_term" or "career").
Str DefaultServiceTerm(Str doctrineID) {
    if (seq(doctrineID, "spartan") || seq(doctrineID, "macedonian") || seq(doctrineID, "carthaginian")) {
        return "career";
    } else {
        return "short_term";
    }
}

// DefaultCaptivePolicy returns the default captive disposition ("enslave" or "hold_prisoners").
Str DefaultCaptivePolicy(Str nationID, Str slaveryPolicy) {
    if (seq(slaveryPolicy, "restrict_manumit") || seq(nationID, "veldria")) {
        return "hold_prisoners";
    }
    return "enslave";
}

// InitTroopCohorts distributes StandingTroops into realistic service-year cohorts if uninitialized.
void Nation::InitTroopCohorts() {
    if (!seq(ServiceTerm, "short_term") && !seq(ServiceTerm, "career")) {
        ServiceTerm = DefaultServiceTerm(DoctrineID); // a literal
    }
    if (StandingTroops <= 0) {
        TroopCohorts.clear();
        return;
    }
    if (TroopCohorts.len() > 0) {
        ReconcileTroopCohorts();
        return;
    }
    if (seq(ServiceTerm, "short_term")) {
        static const FixedRaw weightVals[4] = {0.30, 0.27, 0.23, 0.20};
        Int rem = StandingTroops;
        for (int yr = 0; yr < 4; yr++) {
            real wt = fromFixedRaw(weightVals[yr]);
            Int cnt = realToInt(goRound((real)StandingTroops * wt));
            if (yr == 3 || cnt > rem) {
                cnt = rem;
            }
            if (cnt > 0) {
                TroopCohort tc;
                tc.Count = cnt;
                tc.Term = "short_term";
                tc.YearsServed = yr;
                TroopCohorts.push(tc);
                rem -= cnt;
            }
        }
        return;
    }
    // Career (25-year) exponential decay distribution reflecting ancient mortality & war attrition
    List<real> weights;
    weights.resize((int)CareerServiceYears);
    real sumW = 0.0;
    for (int yr = 0; yr < (int)CareerServiceYears; yr++) {
        real w = goPow(0.90, (real)yr);
        weights[yr] = w;
        sumW += w;
    }
    Int rem = StandingTroops;
    for (int yr = 0; yr < weights.len(); yr++) {
        real w = weights[yr];
        Int cnt = realToInt(goRound((real)StandingTroops * (w / sumW)));
        if (yr == weights.len() - 1 || cnt > rem) {
            cnt = rem;
        }
        if (cnt > 0) {
            TroopCohort tc;
            tc.Count = cnt;
            tc.Term = "career";
            tc.YearsServed = yr;
            TroopCohorts.push(tc);
            rem -= cnt;
        }
    }
}

// PORT-NOTE: Go's local type `key` of ReconcileTroopCohorts, moved to file scope (a template
// argument must be declared there) and named for its function.
struct ReconcileTroopCohorts_key {
    Str term;
    Int yrs;

    ReconcileTroopCohorts_key() : term(""), yrs(0) {}
};

// ReconcileTroopCohorts ensures sum(TroopCohorts) == StandingTroops and strips empty cohorts.
void Nation::ReconcileTroopCohorts() {
    if (!seq(ServiceTerm, "short_term") && !seq(ServiceTerm, "career")) {
        ServiceTerm = DefaultServiceTerm(DoctrineID); // a literal
    }
    if (StandingTroops <= 0) {
        StandingTroops = 0;
        TroopCohorts.clear();
        return;
    }
    // Merge duplicate (term, yearsServed) cohorts and strip <= 0
    // PORT-NOTE: Go's map[key]int `merged` is the list `merged` beside `order`: merged[j] is the
    // count for the key order[j], found by a linear search.
    List<Int> merged;
    List<ReconcileTroopCohorts_key> order;
    Int total = 0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
        const TroopCohort &c = TroopCohorts[i];
        if (c.Count <= 0) {
            continue;
        }
        Str term = c.Term;
        if (!seq(term, "short_term") && !seq(term, "career")) {
            term = ServiceTerm;
        }
        ReconcileTroopCohorts_key k;
        k.term = term;
        k.yrs = imax(0, c.YearsServed);
        int at = -1;
        for (int j = 0; j < order.len(); j++) {
            if (seq(order[j].term, k.term) && order[j].yrs == k.yrs) {
                at = j;
                break;
            }
        }
        if (at < 0) {
            order.push(k);
            merged.push(0);
            at = order.len() - 1;
        }
        merged[at] += c.Count;
        total += c.Count;
    }
    TroopCohorts.clear();
    for (int i = 0; i < order.len(); i++) {
        const ReconcileTroopCohorts_key &k = order[i];
        TroopCohort tc;
        tc.Count = merged[i];
        tc.Term = k.term; // from the world: a cohort's own term or ServiceTerm
        tc.YearsServed = k.yrs;
        TroopCohorts.push(tc);
    }
    if (total == 0) {
        InitTroopCohorts();
        return;
    }
    if (total < StandingTroops) {
        AddTroopsToCohorts(StandingTroops - total, ServiceTerm, 0);
    } else if (total > StandingTroops) {
        RemoveTroopsProportionally(total - StandingTroops);
    }
}

// AddTroopsToCohorts adds soldiers to the matching (term, yearsServed) cohort.
void Nation::AddTroopsToCohorts(Int count, Str term, Int yearsServed) {
    if (count <= 0) {
        return;
    }
    if (!seq(term, "short_term") && !seq(term, "career")) {
        term = ServiceTerm;
        if (!seq(term, "short_term") && !seq(term, "career")) {
            term = DefaultServiceTerm(DoctrineID);
        }
    }
    yearsServed = imax(0, yearsServed);
    for (int i = 0; i < TroopCohorts.len(); i++) {
        if (seq(TroopCohorts[i].Term, term) && TroopCohorts[i].YearsServed == yearsServed) {
            TroopCohorts[i].Count += count;
            return;
        }
    }
    TroopCohort tc;
    tc.Count = count;
    tc.Term = keep(term);
    tc.YearsServed = yearsServed;
    TroopCohorts.push(tc);
}

// RemoveTroopsProportionally removes count soldiers proportionally across all cohorts.
void Nation::RemoveTroopsProportionally(Int count) {
    if (count <= 0 || TroopCohorts.len() == 0) {
        return;
    }
    Int total = 0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
        const TroopCohort &c = TroopCohorts[i];
        total += c.Count;
    }
    if (total <= 0) {
        TroopCohorts.clear();
        return;
    }
    if (count >= total) {
        TroopCohorts.clear();
        return;
    }
    Int removed = 0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
#if defined(KALYRIA_FIXED)
        Int share = realToInt(goFloor((real)TroopCohorts[i].Count * ((real)count / (real)total)));
#else
        Int share = (Int)(goFloor((real)TroopCohorts[i].Count * (real)count / (real)total));
#endif
        if (share > TroopCohorts[i].Count) {
            share = TroopCohorts[i].Count;
        }
        TroopCohorts[i].Count -= share;
        removed += share;
    }
    Int leftover = count - removed;
    for (int i = 0; i < TroopCohorts.len() && leftover > 0; i++) {
        if (TroopCohorts[i].Count > 0) {
            Int take = imin(TroopCohorts[i].Count, leftover);
            TroopCohorts[i].Count -= take;
            leftover -= take;
        }
    }
    // slices.DeleteFunc: keep, in order, the cohorts that still hold soldiers.
    int keptN = 0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
        if (TroopCohorts[i].Count <= 0) {
            continue;
        }
        TroopCohorts[keptN++] = TroopCohorts[i];
    }
    TroopCohorts.n = keptN;
}

// The comparison of RemoveTroopsForDisband's sort; ctx is the realm. No two indices compare
// equal (the last test is a - b), so any correct sort gives Go's order.
LOCAL bool RemoveTroopsForDisband_less(const Int &a, const Int &b, void *ctx) {
    Nation *n = (Nation *)ctx;
    const TroopCohort &ca = n->TroopCohorts[(int)a];
    const TroopCohort &cb = n->TroopCohorts[(int)b];
    if (!seq(ca.Term, cb.Term)) {
        if (seq(ca.Term, "short_term")) {
            return true;
        }
        return false;
    }
    if (ca.YearsServed != cb.YearsServed) {
        if (ca.YearsServed < cb.YearsServed) {
            return true;
        }
        return false;
    }
    return a - b < 0;
}

// RemoveTroopsForDisband removes count soldiers starting from least-experienced cohorts first.
void Nation::RemoveTroopsForDisband(Int count) {
    if (count <= 0 || TroopCohorts.len() == 0) {
        return;
    }
    // Build indices sorted by (short_term first, lowest YearsServed first)
    List<Int> idxs;
    idxs.resize(TroopCohorts.len());
    for (int i = 0; i < idxs.len(); i++) {
        idxs[i] = i;
    }
    sortStableCtx(idxs.p, idxs.len(), RemoveTroopsForDisband_less, (void *)this);
    Int rem = count;
    for (int i = 0; i < idxs.len(); i++) {
        int idx = (int)idxs[i];
        if (rem <= 0) {
            break;
        }
        Int take = imin(TroopCohorts[idx].Count, rem);
        TroopCohorts[idx].Count -= take;
        rem -= take;
    }
    // slices.DeleteFunc: keep, in order, the cohorts that still hold soldiers.
    int keptN = 0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
        if (TroopCohorts[i].Count <= 0) {
            continue;
        }
        TroopCohorts[keptN++] = TroopCohorts[i];
    }
    TroopCohorts.n = keptN;
}

// ShortTermTroopCount returns total soldiers currently serving 4-year short-term enlistments.
Int Nation::ShortTermTroopCount() {
    Int sum = 0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
        const TroopCohort &c = TroopCohorts[i];
        if (seq(c.Term, "short_term")) {
            sum += c.Count;
        }
    }
    return sum;
}

// CareerTroopCount returns total soldiers currently serving 25-year career enlistments.
Int Nation::CareerTroopCount() {
    Int sum = 0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
        const TroopCohort &c = TroopCohorts[i];
        if (seq(c.Term, "career")) {
            sum += c.Count;
        }
    }
    return sum;
}

// AverageServiceYears returns weighted mean years served across all active troop cohorts.
real Nation::AverageServiceYears() {
    if (TroopCohorts.len() == 0) {
        return 0.0;
    }
    Int total = 0;
    real weighted = 0.0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
        const TroopCohort &c = TroopCohorts[i];
        if (c.Count > 0) {
            total += c.Count;
            weighted += (real)c.Count * (real)c.YearsServed;
        }
    }
    if (total <= 0) {
        return 0.0;
    }
    return RoundTo(weighted / (real)total, 1);
}

// VeteranCombatBonus returns the combat skill multiplier bonus (0.0 .. +0.18) from experienced cohorts.
real Nation::VeteranCombatBonus() {
    if (TroopCohorts.len() == 0) {
        return 0.0;
    }
    Int total = 0;
    real weighted = 0.0;
    for (int i = 0; i < TroopCohorts.len(); i++) {
        const TroopCohort &c = TroopCohorts[i];
        if (c.Count <= 0) {
            continue;
        }
        real vet;
        if (c.YearsServed <= 0) {
            vet = 0.0;
        } else if (c.YearsServed == 1) {
            vet = 0.02;
        } else if (c.YearsServed == 2) {
            vet = 0.045;
        } else if (c.YearsServed == 3) {
            vet = 0.07;
        } else {
            vet = 0.08 + fmin2(0.12, (real)(c.YearsServed - 4) * 0.01);
        }
        total += c.Count;
        weighted += (real)c.Count * vet;
    }
    if (total <= 0) {
        return 0.0;
    }
    return RoundTo(Clamp(weighted / (real)total, 0.0, 0.18), 3);
}

// QuoteRecruitCost returns the (coin, grain) cost to recruit amount soldiers under term ("short_term" or "career").
// Short-term levies start cheaper than career troops, but their price escalates as more are mobilized.
void Nation::QuoteRecruitCost(Int amount, Str term, real *out1, real *out2) {
    if (amount <= 0) {
        *out1 = 0;
        *out2 = 0;
        return;
    }
    const MilitaryDoctrine &doc = Doctrines(DoctrineID);
    if (!seq(term, "short_term") && !seq(term, "career")) {
        term = ServiceTerm;
        if (!seq(term, "short_term") && !seq(term, "career")) {
            term = DefaultServiceTerm(DoctrineID);
        }
    }
    if (seq(term, "career")) {
        real coinPerK = 42.0 + doc.MercenaryReliance * 22.0;
        *out1 = RoundTo(((real)amount / 1000.0) * coinPerK, 1);
        *out2 = RoundTo(((real)amount / 1000.0) * 7.0, 1);
        return;
    }
    // Short-term escalating tranche pricing (chunked in 100-man increments so raising 2000 == 1000 + 1000)
    real maxPool = (real)imax(2000, MaxLevyPool(doc));
    real basePerK = 20.0 + doc.MercenaryReliance * 16.0;
    Int existingST = ShortTermTroopCount();
    if (existingST == 0 && TroopCohorts.len() == 0 && seq(ServiceTerm, "short_term")) {
        existingST = StandingTroops;
    }
    real coin = 0.0;
    Int raised = 0;
    while (raised < amount) {
        Int chunk = imin(100, amount - raised);
        real midST = (real)(existingST + raised) + (real)chunk * 0.5;
        real midRush = (real)(ShortTermRaisedThisYear + raised) + (real)chunk * 0.5;
        real mobRatio = midST / maxPool;
        real rushRatio = midRush / 2000.0;
        real mult = 1.0 + 1.5 * mobRatio * mobRatio + 0.35 * rushRatio;
        coin += ((real)chunk / 1000.0) * basePerK * mult;
        raised += chunk;
    }
    real grain = ((real)amount / 1000.0) * 5.0;
    *out1 = RoundTo(coin, 1);
    *out2 = RoundTo(grain, 1);
}

// DrawCiviliansForTroops removes amount/1000.0 civilians from Smallholders and UrbanFree to enlist as soldiers.
OkMsg Nation::DrawCiviliansForTroops(Int amount) {
    if (amount <= 0) {
        return OkMsg(false, "The number of recruits must be greater than zero.");
    }
    real amtK = (real)amount / 1000.0;
    const real minFreePopK = 100.0;
    real availK = FreePopulation() - minFreePopK;
    if (availK < amtK) {
#if defined(KALYRIA_FIXED)
        Int maxRecruit = fxKToHeadcount(availK);
#else
        Int maxRecruit = imax(0, (Int)(goFloor(availK * 1000.0)));
#endif
        return OkMsg(false, sfmt("Too few free citizens remain to levy %s recruits; at most %s can be called up without stripping the fields and towns.", FormatComma(amount), FormatComma(maxRecruit)));
    }
    real free = FreePopulation();
    real smallShare = 0.65;
    if (free > 0) {
        smallShare = Smallholders / free;
    }
    real takeSmall = fmin2(amtK * smallShare, fmax2(0.0, Smallholders - 60.0));
    real takeUrban = amtK - takeSmall;
    if (takeUrban > UrbanFree) {
        real overflow = takeUrban - UrbanFree;
        takeUrban = UrbanFree;
        takeSmall = fmin2(Smallholders - 40.0, takeSmall + overflow);
    }
    Smallholders = fmax2(40.0, Smallholders - takeSmall);
    UrbanFree = fmax2(0.0, UrbanFree - takeUrban);
    return OkMsg(true, "");
}

// ReturnSoldiersToCivilians converts amount soldiers (amount/1000.0k) back into Smallholders and UrbanFree.
void Nation::ReturnSoldiersToCivilians(Int amount) {
    if (amount <= 0) {
        return;
    }
    real amtK = (real)amount / 1000.0;
    real free = FreePopulation();
    real smallShare = 0.65;
    if (free > 1.0) {
        smallShare = Clamp(Smallholders / free, 0.25, 0.85);
    }
    Smallholders += amtK * smallShare;
    UrbanFree += amtK * (1.0 - smallShare);
}

// HeldPrisonerCounts returns total military headcount and civilian thousands currently held as prisoners (not enslaved).
void Nation::HeldPrisonerCounts(Int *out1, real *out2) {
    Int mil = 0;
    real civK = 0.0;
    for (int i = 0; i < Captives.len(); i++) {
        const CaptiveCohort &c = Captives[i];
        if (!seq(c.Status, "prisoner")) {
            continue;
        }
        if (seq(c.Kind, "military")) {
            mil += c.Count;
        } else if (seq(c.Kind, "civilian")) {
            civK += c.AmountK;
        }
    }
    *out1 = mil;
    *out2 = RoundTo(civK, 3);
}

// EligiblePrisonerCounts returns prisoners held >= MinPrisonerFreeYears (2 yrs) who may be freed into citizens.
void Nation::EligiblePrisonerCounts(Int *out1, real *out2) {
    Int mil = 0;
    real civK = 0.0;
    for (int i = 0; i < Captives.len(); i++) {
        const CaptiveCohort &c = Captives[i];
        if (!seq(c.Status, "prisoner") || c.YearsHeld < MinPrisonerFreeYears) {
            continue;
        }
        if (seq(c.Kind, "military")) {
            mil += c.Count;
        } else if (seq(c.Kind, "civilian")) {
            civK += c.AmountK;
        }
    }
    *out1 = mil;
    *out2 = RoundTo(civK, 3);
}

// ForeignSlaveCounts returns (totalForeignSlavesK, restiveHeadcountK, eligibleManumitK).
// All three values are actual headcounts in thousands (restiveHeadcountK <= totalForeignSlavesK).
void Nation::ForeignSlaveCounts(real *out1, real *out2, real *out3) {
    real totalK = 0.0;
    real restiveK = 0.0;
    real eligK = 0.0;
    for (int i = 0; i < Captives.len(); i++) {
        const CaptiveCohort &c = Captives[i];
        if (!seq(c.Status, "slave")) {
            continue;
        }
        real k;
        if (seq(c.Kind, "military")) {
            k = (real)c.Count / 1000.0;
        } else {
            k = c.AmountK;
        }
        if (k <= 0) {
            continue;
        }
        totalK += k;
        if (c.ForeignRestiveYears > 0) {
            restiveK += k;
        }
        if (c.YearsHeld >= MinSlaveManumitYears) {
            eligK += k;
        }
    }
    *out1 = RoundTo(totalK, 3);
    *out2 = RoundTo(restiveK, 3);
    *out3 = RoundTo(eligK, 3);
}

// ForeignSlaveRestiveWeight returns the unrest-weighted volume of recently enslaved foreign captives
// (captured soldiers carry 1.35x unrest weight relative to civilians while ForeignRestiveYears > 0).
real Nation::ForeignSlaveRestiveWeight() {
    real weighted = 0.0;
    for (int i = 0; i < Captives.len(); i++) {
        const CaptiveCohort &c = Captives[i];
        if (!seq(c.Status, "slave") || c.ForeignRestiveYears <= 0) {
            continue;
        }
        if (seq(c.Kind, "military")) {
            weighted += ((real)c.Count / 1000.0) * 1.35;
        } else {
            weighted += c.AmountK;
        }
    }
    return RoundTo(weighted, 3);
}

// PrisonerUpkeep returns annual (coin, grain) upkeep required to guard and feed held prisoners.
void Nation::PrisonerUpkeep(real *out1, real *out2) {
    Int mil;
    real civK;
    HeldPrisonerCounts(&mil, &civK);
    real milK = (real)mil / 1000.0;
    real coin = milK * 4.0 + civK * 1.8;
    real grain = milK * 1.05 + civK * 0.30;
    *out1 = RoundTo(coin, 2);
    *out2 = RoundTo(grain, 2);
}

// ScaleCaptives scales captive cohorts (optionally filtering by status: "prisoner", "slave", or "" for all) by factor.
void Nation::ScaleCaptives(Str statusFilter, real factor) {
    if (factor >= 1.0 || Captives.len() == 0) {
        return;
    }
    factor = fmax2(0.0, factor);
    // PORT-NOTE: Go's `kept := n.Captives[:0]` filters the list in place; here `kept` counts the
    // cohorts kept so far and Captives[kept++] = c is the append. The same is done wherever the
    // Go code filters Captives this way.
    int kept = 0;
    int count = Captives.len();
    for (int i = 0; i < count; i++) {
        CaptiveCohort c = Captives[i];
        if (!seq(statusFilter, "") && !seq(c.Status, statusFilter)) {
            Captives[kept++] = c;
            continue;
        }
        if (seq(c.Kind, "military") || seq(c.Kind, "priest")) {
            c.Count = realToInt(goFloor((real)c.Count * factor));
            if (c.Count > 0) {
                Captives[kept++] = c;
            }
        } else {
            c.AmountK = RoundTo(c.AmountK * factor, 3);
            if (c.AmountK > 0.01) {
                Captives[kept++] = c;
            }
        }
    }
    Captives.n = kept;
}

// CleanRulerName makes a name typed by the player fit to print: one line, no unprintable characters,
// and not too long. Anything else is the player's own affair.
//
// PORT-NOTE: text is bytes here, not runes. ASCII whitespace becomes a space and ASCII control
// characters (below 0x20, and 0x7F) are dropped; every other byte is kept, including the bytes of
// UTF-8 sequences (Go also turns non-ASCII spaces into a space and drops non-ASCII unprintable
// runes and invalid UTF-8). Runs of spaces are collapsed as strings.Fields and Join do. The name
// is then cut to maxRulerName bytes (Go: runes), backing up so that a UTF-8 sequence is not
// split, and trimmed.
Str CleanRulerName(Str name) {
    int len = slen(name);
    char *mapped = (char *)tmpAlloc((unsigned)len + 1);
    int w = 0;
    for (int i = 0; i < len; i++) {
        unsigned char r = (unsigned char)name[i];
        if (r == ' ' || (r >= 0x09 && r <= 0x0D)) {
            mapped[w++] = ' ';
        } else if (r < 0x20 || r == 0x7F) {
            continue;
        } else {
            mapped[w++] = (char)r;
        }
    }
    mapped[w] = 0;
    name = mapped;
    Str runes = sjoin(sfields(name), " ");
    int cut = (int)imin(slen(runes), maxRulerName);
    while (cut > 0 && ((unsigned char)runes[cut] & 0xC0) == 0x80) {
        cut--;
    }
    return strimSpace(ssub(runes, 0, cut));
}

// BeginCampaignSeason fixes who is at home for the season's battles.
void WorldState::BeginCampaignSeason() {
    ReconcileCampaignForces();
    seasonGarrison.make();
    seasonFleet.make();
    seasonCavalry.make();
    seasonChariots.make();
    for (int i = 0; i < NATION_COUNT; i++) {
        Str id = NationOrder[i];
        if (!Nations.has(id)) continue;
        seasonGarrison.set(id, HomeTroops(id));
        seasonFleet.set(id, homeFleet(id));
        seasonCavalry.set(id, HomeCavalry(id));
        seasonChariots.set(id, HomeChariots(id));
    }
}

// EndCampaignSeason releases the season's bookkeeping: returning armies are home again.
void WorldState::EndCampaignSeason() {
    seasonGarrison.setNil();
    seasonFleet.setNil();
    seasonCavalry.setNil();
    seasonChariots.setNil();
}

// NoteHomeLosses records what a realm lost defending its own land this season.
void WorldState::NoteHomeLosses(Str nationID, Int soldiers, Int ships) {
    if (seasonGarrison.isNil()) {
        return;
    }
    seasonGarrison.set(nationID, imax(0, seasonGarrison.get(nationID) - imax(0, soldiers)));
    seasonFleet.set(nationID, imax(0, seasonFleet.get(nationID) - imax(0, ships)));
}

// NoteHomeMountedLosses records cavalry and war-chariot losses sustained defending the homeland this season.
void WorldState::NoteHomeMountedLosses(Str nationID, Int cavalry, Int chariots) {
    if (!seasonCavalry.isNil()) {
        seasonCavalry.set(nationID, imax(0, seasonCavalry.get(nationID) - imax(0, cavalry)));
    }
    if (!seasonChariots.isNil()) {
        seasonChariots.set(nationID, imax(0, seasonChariots.get(nationID) - imax(0, chariots)));
    }
}

// HomeCavalry returns fast horsemen not currently away on campaign or on the homeward march.
Int WorldState::HomeCavalry(Str nationID) {
    Nation *n = Nations.get(nationID);
    if (n == 0) {
        return 0;
    }
    Int away = 0;
    for (int i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        if (seq(c->AttackerID, nationID)) {
            away += c->CavalryCommitted;
        }
    }
    return imax(0, n->FastCavalry - away - CavalryOnRoadHome(nationID));
}

// CavalryAtHome is GarrisonAtHome for fast cavalry.
Int WorldState::CavalryAtHome(Str nationID) {
    Int home = HomeCavalry(nationID);
    if (!seasonCavalry.isNil()) {
        if (seasonCavalry.has(nationID)) {
            Int start = seasonCavalry.get(nationID);
            return imin(home, start);
        }
    }
    return home;
}

// HomeChariots returns war-chariots not currently away on campaign or on the homeward march.
Int WorldState::HomeChariots(Str nationID) {
    Nation *n = Nations.get(nationID);
    if (n == 0) {
        return 0;
    }
    Int away = 0;
    for (int i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        if (seq(c->AttackerID, nationID)) {
            away += c->ChariotsCommitted;
        }
    }
    return imax(0, n->Chariots - away - ChariotsOnRoadHome(nationID));
}

// ChariotsAtHome is GarrisonAtHome for war-chariots.
Int WorldState::ChariotsAtHome(Str nationID) {
    Int home = HomeChariots(nationID);
    if (!seasonChariots.isNil()) {
        if (seasonChariots.has(nationID)) {
            Int start = seasonChariots.get(nationID);
            return imin(home, start);
        }
    }
    return home;
}

Int WorldState::homeFleet(Str nationID) {
    Nation *n = Nations.get(nationID);
    if (n == 0) {
        return 0;
    }
    Int away = 0;
    for (int i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        if (seq(c->AttackerID, nationID)) {
            away += c->FleetCommitted;
        }
    }
    return imax(0, n->Fleet - away - FleetOnRoadHome(nationID));
}

// GarrisonAtHome returns the soldiers who can actually defend the homeland right now: those not
// on campaign and, during the campaigning season, not on the road back from one that ended this year.
Int WorldState::GarrisonAtHome(Str nationID) {
    Int home = HomeTroops(nationID);
    if (!seasonGarrison.isNil()) {
        if (seasonGarrison.has(nationID)) {
            Int start = seasonGarrison.get(nationID);
            return imin(home, start);
        }
    }
    return home;
}

// FleetAtHome is GarrisonAtHome for warships.
Int WorldState::FleetAtHome(Str nationID) {
    Int home = homeFleet(nationID);
    if (!seasonFleet.isNil()) {
        if (seasonFleet.has(nationID)) {
            Int start = seasonFleet.get(nationID);
            return imin(home, start);
        }
    }
    return home;
}

// Normalize ensures all maps and slices are non-nil after loading legacy JSON saves.
void WorldState::Normalize() {
    // PORT-NOTE: `w.Nations == nil` cannot happen (the table always exists), and the table holds
    // only realms of NationOrder and no nil entries, so Go's loop that drops what a damaged file
    // holds has nothing to do. Go's loops over the Nations map visit the realms in NationOrder.
    {
        int keptN = 0;
        for (int i = 0; i < Campaigns.len(); i++) {
            Campaign *c = Campaigns[i];
            if (c == 0 || Nations.get(c->AttackerID) == 0 || Nations.get(c->DefenderID) == 0) {
                continue;
            }
            Campaigns[keptN++] = c;
        }
        Campaigns.n = keptN;
    }
    for (int i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        if (!seq(c->SupplyMode, "depot") && !seq(c->SupplyMode, "forage")) {
            c->SupplyMode = "depot";
        }
        if (c->SupplyLevel <= 0) {
            c->SupplyLevel = 100.0;
        } else {
            c->SupplyLevel = Clamp(c->SupplyLevel, 15.0, 100.0);
        }
        c->CavalryCommitted = imax(0, c->CavalryCommitted);
        c->ChariotsCommitted = imax(0, c->ChariotsCommitted);
    }
    {
        int keptN = 0;
        for (int i = 0; i < ReturningArmies.len(); i++) {
            const ReturningArmy &r = ReturningArmies[i];
            if (Nations.get(r.NationID) == 0 || Nations.get(r.From) == 0) {
                continue;
            }
            ReturningArmies[keptN++] = ReturningArmies[i];
        }
        ReturningArmies.n = keptN;
    }
    for (int i = 0; i < ReturningArmies.len(); i++) {
        ReturningArmies[i].Cavalry = imax(0, ReturningArmies[i].Cavalry);
        ReturningArmies[i].Chariots = imax(0, ReturningArmies[i].Chariots);
    }
    for (int ni = 0; ni < NATION_COUNT; ni++) {
        Str id = NationOrder[ni];
        Nation *n = Nations.get(id);
        if (n == 0) continue;
        n->FastCavalry = imax(0, n->FastCavalry);
        n->Chariots = imax(0, n->Chariots);
        n->Granaries = imin(MaxDedicatedGranaries, imax(0, n->Granaries));
        if (n->GrainSoldThisYear < 0) {
            n->GrainSoldThisYear = 0;
        }
        n->Greer.CollapseStage = imax(0, n->Greer.CollapseStage);
        if (n->Greer.Peak == 0) { // a save from before it was remembered
            n->Greer.Peak = n->Greer.Capital;
        }
        TechState *t = &n->Tech;
        t->Agronomy = imax(0, t->Agronomy);
        t->Mechanics = imax(0, t->Mechanics);
        t->Civic = imax(0, t->Civic);
        t->Philosophy = imax(0, t->Philosophy);
        if (n->Guile == 0) { // saves made before the trait existed
            n->Guile = defaultGuile(id);
        }
        if (n->General.Loyalty <= 0) {
            n->General.Loyalty = 75.0;
        } else {
            n->General.Loyalty = Clamp(n->General.Loyalty, 5.0, 100.0);
        }
        n->General.YearsInPost = imax(0, n->General.YearsInPost);
        if (n->Deputy.Loyalty <= 0) {
            n->Deputy.Loyalty = 75.0;
        } else {
            n->Deputy.Loyalty = Clamp(n->Deputy.Loyalty, 5.0, 100.0);
        }
        n->Deputy.YearsInPost = imax(0, n->Deputy.YearsInPost);
    }
    if (Relations.isNil()) {
        Relations.make();
    }
    // PORT-NOTE: Wars, TradePacts, Alliances, TurnActionsUsed, Campaigns and Chronicle are lists
    // held in place, never nil: nothing to do for them.
    if (Tributes.isNil()) {
        Tributes.make();
    }
    if (Truces.isNil()) {
        Truces.make();
    }
    if (UnderminedAlliances.isNil()) {
        UnderminedAlliances.make();
    }
    if (MilitaryPrisoners.isNil()) {
        MilitaryPrisoners.make();
    }
    if (CivilianCaptives.isNil()) {
        CivilianCaptives.make();
    }
    if (CapturedPriests.isNil()) {
        CapturedPriests.make();
    }
    if (NextCampaignNum <= 0) {
        NextCampaignNum = 1;
    }
    for (int ni = 0; ni < NATION_COUNT; ni++) {
        Str nid = NationOrder[ni];
        Nation *n = Nations.get(nid);
        if (n == 0) continue;
        if (seq(n->LastWeather, "")) {
            n->LastWeather = "Normal";
        }
        if (seq(n->RulerLocation, "")) {
            n->RulerLocation = "capital";
        }
        if (seq(n->Greer.CrisisType, "")) {
            n->Greer.CrisisType = "none";
        }
        if (seq(n->Tech.Focus, "")) {
            n->Tech.Focus = "agronomy";
        }
        if (!seq(n->ServiceTerm, "short_term") && !seq(n->ServiceTerm, "career")) {
            n->ServiceTerm = DefaultServiceTerm(n->DoctrineID); // a literal
        }
        if (!seq(n->Policy.CaptivePolicy, "enslave") && !seq(n->Policy.CaptivePolicy, "hold_prisoners")) {
            n->Policy.CaptivePolicy = DefaultCaptivePolicy(nid, n->Policy.SlaveryPolicy); // a literal
        }
        if (!ValidWorksFocus(n->Policy.WorksFocus)) {
            n->Policy.WorksFocus = "balanced";
        }
        n->Greer.SyncWorks(nid);
        n->Religion.Normalize(nid);
        n->InitTroopCohorts();
    }

    // Migrate legacy saves that only have MilitaryPrisoners / CivilianCaptives maps (without Captives slices).
    StrList holderIDs = OrderedNationIDs();
    for (int hi = 0; hi < holderIDs.len(); hi++) {
        Str holderID = holderIDs[hi];
        Nation *holder = Nations.get(holderID);
        if (holder == 0 || holder->Captives.len() > 0) {
            continue;
        }
        if (MilitaryPrisoners.hasRow(holderID)) {
            StrList originIDs = OrderedNationIDs();
            for (int oi = 0; oi < originIDs.len(); oi++) {
                Str originID = originIDs[oi];
                Int cnt = MilitaryPrisoners.get(holderID, originID);
                if (cnt > 0 && !seq(originID, holderID)) {
                    CaptiveCohort cc;
                    cc.OriginID = originID;
                    cc.Kind = "military";
                    cc.Status = "prisoner";
                    cc.Count = cnt;
                    cc.YearsHeld = 1;
                    holder->Captives.push(cc);
                }
            }
        }
        if (CivilianCaptives.hasRow(holderID)) {
            StrList originIDs = OrderedNationIDs();
            for (int oi = 0; oi < originIDs.len(); oi++) {
                Str originID = originIDs[oi];
                real amt = CivilianCaptives.get(holderID, originID);
                if (amt > 0.01 && !seq(originID, holderID)) {
                    // Legacy saves already added raided civilians to holder.Slaves.
                    CaptiveCohort cc;
                    cc.OriginID = originID;
                    cc.Kind = "civilian";
                    cc.Status = "slave";
                    cc.AmountK = RoundTo(amt, 3);
                    cc.YearsHeld = 1;
                    cc.ForeignRestiveYears = 3;
                    holder->Captives.push(cc);
                }
            }
        }
        if (CapturedPriests.hasRow(holderID)) {
            StrList originIDs = OrderedNationIDs();
            for (int oi = 0; oi < originIDs.len(); oi++) {
                Str originID = originIDs[oi];
                Int cnt = CapturedPriests.get(holderID, originID);
                if (cnt > 0 && !seq(originID, holderID)) {
                    CaptiveCohort cc;
                    cc.OriginID = originID;
                    cc.Kind = "priest";
                    cc.Status = "prisoner";
                    cc.Count = cnt;
                    cc.YearsHeld = 1;
                    holder->Captives.push(cc);
                }
            }
        }
    }
    SyncCaptiveMaps();
    NormalizeProvinces();
}

// OrderedNationIDs returns all nation IDs present in WorldState in deterministic canonical order.
//
// PORT-NOTE: the table of realms holds only the realms of NationOrder, so there are no "extras"
// to sort and append; the ids returned are the NationOrder literals.
StrList WorldState::OrderedNationIDs() {
    StrList ids;
    for (int i = 0; i < NATION_COUNT; i++) {
        Str id = NationOrder[i];
        if (Nations.has(id)) {
            ids.push(id);
        }
    }
    return ids;
}

// PORT-NOTE: AllNations is dropped: callers range over OrderedNationIDs() and look each realm up.

// AliveNations yields (id, *Nation) for every living realm in deterministic canonical order.
//
// PORT-NOTE: here it is AliveNationIDs, which returns the ids; callers look each realm up.
StrList WorldState::AliveNationIDs() {
    StrList alive;
    StrList ids = OrderedNationIDs();
    for (int i = 0; i < ids.len(); i++) {
        Str id = ids[i];
        Nation *n = Nations.get(id);
        if (n->Alive) {
            alive.push(id);
        }
    }
    return alive;
}

bool WorldState::AtWar(Str a, Str b) { return Wars.contains(MakePair(a, b)); }

bool WorldState::HasTradePact(Str a, Str b) { return TradePacts.contains(MakePair(a, b)); }

bool WorldState::IsAllied(Str a, Str b) { return Alliances.contains(MakePair(a, b)); }

void WorldState::RemoveWar(Str a, Str b) {
    NationPair p = MakePair(a, b);
    int keptN = 0;
    for (int i = 0; i < Wars.len(); i++) {
        if (Wars[i] == p) {
            continue;
        }
        Wars[keptN++] = Wars[i];
    }
    Wars.n = keptN;
}

void WorldState::RemoveTradePact(Str a, Str b) {
    NationPair p = MakePair(a, b);
    int keptN = 0;
    for (int i = 0; i < TradePacts.len(); i++) {
        if (TradePacts[i] == p) {
            continue;
        }
        TradePacts[keptN++] = TradePacts[i];
    }
    TradePacts.n = keptN;
}

void WorldState::RemoveAlliance(Str a, Str b) {
    NationPair p = MakePair(a, b);
    int keptN = 0;
    for (int i = 0; i < Alliances.len(); i++) {
        if (Alliances[i] == p) {
            continue;
        }
        Alliances[keptN++] = Alliances[i];
    }
    Alliances.n = keptN;
}

Str WorldState::TruceKey(Str a, Str b) {
    NationPair p = MakePair(a, b);
    return scat3(p[0], ":", p[1]);
}

Int WorldState::TruceYears(Str a, Str b) { return Truces.get(TruceKey(a, b)); }

void WorldState::SetTruce(Str a, Str b, Int years) {
    if (years <= 0) {
        years = 4;
    }
    Truces.set(TruceKey(a, b), years);
}

Int WorldState::AllianceStrain(Str a, Str b) { return UnderminedAlliances.get(TruceKey(a, b)); }

void WorldState::SetAllianceStrain(Str a, Str b, Int years) {
    Str key = TruceKey(a, b);
    Int cur = UnderminedAlliances.get(key);
    if (years > cur) {
        UnderminedAlliances.set(key, years);
    }
}

StrList WorldState::EnemiesOf(Str nationID) {
    StrList res;
    for (int i = 0; i < Wars.len(); i++) {
        const NationPair &p = Wars[i];
        if (seq(p[0], nationID) && Nations.get(p[1]) != 0 && Nations.get(p[1])->Alive) {
            res.push(p[1]);
        } else if (seq(p[1], nationID) && Nations.get(p[0]) != 0 && Nations.get(p[0])->Alive) {
            res.push(p[0]);
        }
    }
    return res;
}

StrList WorldState::AlliesOf(Str nationID) {
    StrList res;
    for (int i = 0; i < Alliances.len(); i++) {
        const NationPair &p = Alliances[i];
        if (seq(p[0], nationID) && Nations.get(p[1]) != 0 && Nations.get(p[1])->Alive) {
            res.push(p[1]);
        } else if (seq(p[1], nationID) && Nations.get(p[0]) != 0 && Nations.get(p[0])->Alive) {
            res.push(p[0]);
        }
    }
    return res;
}

StrList WorldState::TradePartnersOf(Str nationID) {
    StrList res;
    for (int i = 0; i < TradePacts.len(); i++) {
        const NationPair &p = TradePacts[i];
        if (seq(p[0], nationID) && Nations.get(p[1]) != 0 && Nations.get(p[1])->Alive) {
            res.push(p[1]);
        } else if (seq(p[1], nationID) && Nations.get(p[0]) != 0 && Nations.get(p[0])->Alive) {
            res.push(p[0]);
        }
    }
    return res;
}

// SyncCaptiveMaps rebuilds MilitaryPrisoners, CivilianCaptives, and CapturedPriests from every nation's Captives cohorts.
void WorldState::SyncCaptiveMaps() {
    MilitaryPrisoners.make();
    CivilianCaptives.make();
    CapturedPriests.make();
    StrList holderIDs = OrderedNationIDs();
    for (int hi = 0; hi < holderIDs.len(); hi++) {
        Str holderID = holderIDs[hi];
        Nation *holder = Nations.get(holderID);
        if (holder == 0 || holder->Captives.len() == 0) {
            continue;
        }
        // Prune empty cohorts in place
        int kept = 0;
        int count = holder->Captives.len();
        for (int i = 0; i < count; i++) {
            CaptiveCohort c = holder->Captives[i];
            if (seq(c.OriginID, "") || seq(c.OriginID, holderID)) {
                continue;
            }
            if (seq(c.Kind, "military") && c.Count > 0) {
                holder->Captives[kept++] = c;
                if (!MilitaryPrisoners.hasRow(holderID)) {
                    MilitaryPrisoners.row(holderID);
                }
                MilitaryPrisoners.at(holderID, c.OriginID) += c.Count;
            } else if (seq(c.Kind, "priest") && c.Count > 0) {
                holder->Captives[kept++] = c;
                if (!CapturedPriests.hasRow(holderID)) {
                    CapturedPriests.row(holderID);
                }
                CapturedPriests.at(holderID, c.OriginID) += c.Count;
            } else if (seq(c.Kind, "civilian") && c.AmountK > 0.01) {
                c.AmountK = RoundTo(c.AmountK, 3);
                holder->Captives[kept++] = c;
                if (!CivilianCaptives.hasRow(holderID)) {
                    CivilianCaptives.row(holderID);
                }
                CivilianCaptives.set(holderID, c.OriginID, RoundTo(CivilianCaptives.get(holderID, c.OriginID) + c.AmountK, 3));
            }
        }
        holder->Captives.n = kept;
    }
}

void Nation::appendCaptiveCohort(CaptiveCohort cohort) {
    for (int i = 0; i < Captives.len(); i++) {
        CaptiveCohort *c = &Captives[i];
        if (seq(c->OriginID, cohort.OriginID) && seq(c->Kind, cohort.Kind) && seq(c->Status, cohort.Status) &&
            c->YearsHeld == cohort.YearsHeld && c->ForeignRestiveYears == cohort.ForeignRestiveYears) {
            if (seq(cohort.Kind, "military") || seq(cohort.Kind, "priest")) {
                c->Count += cohort.Count;
            } else {
                c->AmountK = RoundTo(c->AmountK + cohort.AmountK, 3);
            }
            return;
        }
    }
    Captives.push(cohort);
}

Int WorldState::GetMilitaryPrisoners(Str holderID, Str originID) {
    if (MilitaryPrisoners.hasRow(holderID)) {
        return MilitaryPrisoners.get(holderID, originID);
    }
    return 0;
}

real WorldState::GetCivilianCaptives(Str holderID, Str originID) {
    if (CivilianCaptives.hasRow(holderID)) {
        return CivilianCaptives.get(holderID, originID);
    }
    return 0.0;
}

Int WorldState::GetCapturedPriests(Str holderID, Str originID) {
    if (CapturedPriests.hasRow(holderID)) {
        return CapturedPriests.get(holderID, originID);
    }
    return 0;
}

// TotalCapturedPriestsOf returns the total number of originID's priests currently held captive by all other realms.
Int WorldState::TotalCapturedPriestsOf(Str originID) {
    Int total = 0;
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!CapturedPriests.hasRowAt(i)) continue;
        Str holderID = NationOrder[i];
        if (!seq(holderID, originID)) {
            total += CapturedPriests.rows[i].get(originID);
        }
    }
    return total;
}

// CapturePriests records high-value priests captured during a temple raid (held for premium ransom).
void WorldState::CapturePriests(Str holderID, Str originID, Int count) {
    if (count <= 0 || seq(holderID, originID)) {
        return;
    }
    Nation *holder = Nations.get(holderID);
    if (holder == 0) {
        return;
    }
    CaptiveCohort cc;
    cc.OriginID = keep(originID);
    cc.Kind = "priest";
    cc.Status = "prisoner";
    cc.Count = count;
    cc.YearsHeld = 0;
    holder->appendCaptiveCohort(cc);
    SyncCaptiveMaps();
}

// ReleaseCapturedPriests releases up to count (or all if count < 0) captured priests held by holderID back to originID,
// restoring priesthood satisfaction and civic morale in their homeland.
Int WorldState::ReleaseCapturedPriests(Str holderID, Str originID, Int count) {
    Nation *holder = Nations.get(holderID);
    if (holder == 0) {
        return 0;
    }
    Int held = GetCapturedPriests(holderID, originID);
    if (held <= 0) {
        return 0;
    }
    Int want = held;
    if (count >= 0) {
        want = ClampInt(count, 0, held);
    }
    if (want <= 0) {
        return 0;
    }
    Int rem = want;
    Int released = 0;
    for (int i = 0; i < holder->Captives.len(); i++) {
        if (rem <= 0) {
            break;
        }
        CaptiveCohort *c = &holder->Captives[i];
        if (!seq(c->OriginID, originID) || !seq(c->Kind, "priest") || c->Count <= 0) {
            continue;
        }
        Int take = imin(c->Count, rem);
        c->Count -= take;
        rem -= take;
        released += take;
    }
    SyncCaptiveMaps();
    if (released > 0) {
        Nation *origin = Nations.get(originID);
        if (origin != 0 && origin->Alive) {
            origin->Religion.PriesthoodSatisfaction = Clamp(origin->Religion.PriesthoodSatisfaction + fmin2(18.0, (real)released * 1.4), 0.0, 100.0);
            origin->Stability = Clamp(origin->Stability + fmin2(4.0, (real)released * 0.25), 0.0, 100.0);
        }
    }
    return released;
}

// AddMilitaryPrisoners records captured enemy soldiers as held prisoners (paying upkeep).
void WorldState::AddMilitaryPrisoners(Str holderID, Str originID, Int count) {
    if (count <= 0 || seq(holderID, originID)) {
        return;
    }
    Nation *holder = Nations.get(holderID);
    if (holder == 0) {
        return;
    }
    CaptiveCohort cc;
    cc.OriginID = keep(originID);
    cc.Kind = "military";
    cc.Status = "prisoner";
    cc.Count = count;
    cc.YearsHeld = 0;
    holder->appendCaptiveCohort(cc);
    SyncCaptiveMaps();
}

// AddCivilianCaptives records raided civilians already present in holder.Slaves (backwards-compatible helper).
void WorldState::AddCivilianCaptives(Str holderID, Str originID, real amountK) {
    if (amountK <= 0.01 || seq(holderID, originID)) {
        return;
    }
    Nation *holder = Nations.get(holderID);
    if (holder == 0) {
        return;
    }
    CaptiveCohort cc;
    cc.OriginID = keep(originID);
    cc.Kind = "civilian";
    cc.Status = "slave";
    cc.AmountK = RoundTo(amountK, 3);
    cc.YearsHeld = 0;
    cc.ForeignRestiveYears = ForeignSlaveRestYears;
    holder->appendCaptiveCohort(cc);
    SyncCaptiveMaps();
}

// CaptureMilitary processes soldiers captured in battle according to holder's CaptivePolicy
// ("enslave" -> adds to holder.Slaves with foreign restiveness; "hold_prisoners" -> held for upkeep).
// Returns true if the captives were immediately enslaved.
bool WorldState::CaptureMilitary(Str holderID, Str originID, Int count) {
    if (count <= 0 || seq(holderID, originID)) {
        return false;
    }
    Nation *holder = Nations.get(holderID);
    if (holder == 0) {
        return false;
    }
    if (seq(holder->Policy.CaptivePolicy, "enslave")) {
        holder->Slaves += (real)count / 1000.0;
        CaptiveCohort cc;
        cc.OriginID = keep(originID);
        cc.Kind = "military";
        cc.Status = "slave";
        cc.Count = count;
        cc.YearsHeld = 0;
        cc.ForeignRestiveYears = ForeignSlaveRestYears;
        holder->appendCaptiveCohort(cc);
        // Immediate restiveness shock when newly captured enemy soldiers are put in chains
        real milK = (real)count / 1000.0;
        real shock = fmin2(12.0, (milK / fmax2(20.0, holder->Slaves)) * 120.0 + milK * 1.1);
        holder->SlaveUnrest = Clamp(holder->SlaveUnrest + shock, 0.0, 100.0);
        SyncCaptiveMaps();
        return true;
    }
    CaptiveCohort cc;
    cc.OriginID = keep(originID);
    cc.Kind = "military";
    cc.Status = "prisoner";
    cc.Count = count;
    cc.YearsHeld = 0;
    holder->appendCaptiveCohort(cc);
    SyncCaptiveMaps();
    return false;
}

// CaptureCivilians processes civilians captured in raids/conquests according to holder's CaptivePolicy.
// Caller must already have subtracted amountK from origin's population.
// Returns true if the captives were immediately enslaved.
bool WorldState::CaptureCivilians(Str holderID, Str originID, real amountK) {
    if (amountK <= 0.01 || seq(holderID, originID)) {
        return false;
    }
    Nation *holder = Nations.get(holderID);
    if (holder == 0) {
        return false;
    }
    real amt = RoundTo(amountK, 3);
    if (seq(holder->Policy.CaptivePolicy, "enslave")) {
        holder->Slaves += amt;
        CaptiveCohort cc;
        cc.OriginID = keep(originID);
        cc.Kind = "civilian";
        cc.Status = "slave";
        cc.AmountK = amt;
        cc.YearsHeld = 0;
        cc.ForeignRestiveYears = ForeignSlaveRestYears;
        holder->appendCaptiveCohort(cc);
        real shock = fmin2(8.0, (amt / fmax2(20.0, holder->Slaves)) * 70.0 + amt * 0.45);
        holder->SlaveUnrest = Clamp(holder->SlaveUnrest + shock, 0.0, 100.0);
        SyncCaptiveMaps();
        return true;
    }
    CaptiveCohort cc;
    cc.OriginID = keep(originID);
    cc.Kind = "civilian";
    cc.Status = "prisoner";
    cc.AmountK = amt;
    cc.YearsHeld = 0;
    holder->appendCaptiveCohort(cc);
    SyncCaptiveMaps();
    return false;
}

// ReleaseMilitaryPrisonersDetailed releases up to count (or all if count < 0) military captives of originID
// held by holderID (either as prisoners or enslaved). Only up to origin's SustainableTroops rejoin StandingTroops;
// any excess returning soldiers demobilize directly into origin's civilian population.
void WorldState::ReleaseMilitaryPrisonersDetailed(Str holderID, Str originID, Int count, Int *total, Int *toArmy, Int *toCivilians) {
    *total = 0;
    *toArmy = 0;
    *toCivilians = 0;
    Nation *holder = Nations.get(holderID);
    if (holder == 0) {
        return;
    }
    Int held = GetMilitaryPrisoners(holderID, originID);
    if (held <= 0) {
        return;
    }
    Int want = held;
    if (count >= 0) {
        want = ClampInt(count, 0, held);
    }
    if (want <= 0) {
        return;
    }

    Int remaining = want;
    Int fromPrisoners = 0;
    Int fromSlaves = 0;

    // Take from "prisoner" cohorts first, then "slave" cohorts
    static const Str statuses[2] = {"prisoner", "slave"};
    for (int si = 0; si < 2; si++) {
        Str status = statuses[si];
        for (int i = 0; i < holder->Captives.len(); i++) {
            if (remaining <= 0) {
                break;
            }
            CaptiveCohort *c = &holder->Captives[i];
            if (!seq(c->OriginID, originID) || !seq(c->Kind, "military") || !seq(c->Status, status) || c->Count <= 0) {
                continue;
            }
            Int take = imin(c->Count, remaining);
            if (seq(status, "slave")) {
                // Ensure holder.Slaves actually has enough headcount to release (guarding against float epsilon)
#if defined(KALYRIA_FIXED)
                Int maxFromSlaves = fxKToHeadcount(holder->Slaves);
#else
                Int maxFromSlaves = (Int)(goFloor(fmax2(0.0, holder->Slaves) * 1000.0 + 1e-6));
#endif
                Int actualTake = imin(take, maxFromSlaves);
                c->Count -= take; // remove full tracked cohort share even if slaves were depleted
                holder->Slaves = fmax2(0.0, holder->Slaves - (real)actualTake / 1000.0);
                fromSlaves += actualTake;
            } else {
                c->Count -= take;
                fromPrisoners += take;
            }
            remaining -= take;
        }
    }
    SyncCaptiveMaps();

    *total = fromPrisoners + fromSlaves;
    if (*total <= 0) {
        *total = 0;
        *toArmy = 0;
        *toCivilians = 0;
        return;
    }

    Nation *origin = Nations.get(originID);
    if (origin != 0 && origin->Alive) {
        Int sust = origin->SustainableTroops(this);
        Int room = imax(0, sust - origin->StandingTroops);
        *toArmy = imin(*total, room);
        *toCivilians = *total - *toArmy;
        if (*toArmy > 0) {
            origin->StandingTroops += *toArmy;
            origin->AddTroopsToCohorts(*toArmy, origin->ServiceTerm, 1);
        }
        if (*toCivilians > 0) {
            origin->ReturnSoldiersToCivilians(*toCivilians);
        }
    }
}

// ReleaseMilitaryPrisoners releases up to count (or all if count < 0) military prisoners held by holderID back to originID.
Int WorldState::ReleaseMilitaryPrisoners(Str holderID, Str originID, Int count) {
    Int total, toArmy, toCivilians;
    ReleaseMilitaryPrisonersDetailed(holderID, originID, count, &total, &toArmy, &toCivilians);
    return total;
}

// ReleaseCivilianCaptives releases up to amountK (or all if amountK < 0) civilian captives held by holderID back to originID.
real WorldState::ReleaseCivilianCaptives(Str holderID, Str originID, real amountK) {
    Nation *holder = Nations.get(holderID);
    if (holder == 0) {
        return 0.0;
    }
    real held = GetCivilianCaptives(holderID, originID);
    if (held <= 0.01) {
        return 0.0;
    }
    real want = held;
    if (amountK >= 0.0) {
        want = Clamp(amountK, 0.0, held);
    }
    if (want <= 0.01) {
        return 0.0;
    }

    real remaining = want;
    real actual = 0.0;
    static const Str statuses[2] = {"prisoner", "slave"};
    for (int si = 0; si < 2; si++) {
        Str status = statuses[si];
        for (int i = 0; i < holder->Captives.len(); i++) {
            if (remaining <= 0.001) {
                break;
            }
            CaptiveCohort *c = &holder->Captives[i];
            if (!seq(c->OriginID, originID) || !seq(c->Kind, "civilian") || !seq(c->Status, status) || c->AmountK <= 0.001) {
                continue;
            }
            real take = fmin2(c->AmountK, remaining);
            c->AmountK = RoundTo(fmax2(0.0, c->AmountK - take), 3);
            if (seq(status, "slave")) {
                real fromSlaves = fmin2(take, fmax2(0.0, holder->Slaves));
                holder->Slaves = fmax2(0.0, holder->Slaves - fromSlaves);
                actual += fromSlaves;
            } else {
                actual += take;
            }
            remaining -= take;
        }
    }
    SyncCaptiveMaps();

    Nation *origin = Nations.get(originID);
    if (origin != 0 && origin->Alive && actual > 0.0) {
        origin->Smallholders += actual;
    }
    return RoundTo(actual, 2);
}

// EnslaveHeldPrisoners converts all currently held prisoners of nationID into foreign slaves,
// ending prisoner upkeep immediately but swelling nation.Slaves and sparking foreign slave restiveness.
void WorldState::EnslaveHeldPrisoners(Str nationID, Int *out1, real *out2) {
    Nation *nation = Nations.get(nationID);
    if (nation == 0) {
        *out1 = 0;
        *out2 = 0.0;
        return;
    }
    Int mil = 0;
    real civK = 0.0;
    for (int i = 0; i < nation->Captives.len(); i++) {
        CaptiveCohort *c = &nation->Captives[i];
        if (!seq(c->Status, "prisoner")) {
            continue;
        }
        if (seq(c->Kind, "military") && c->Count > 0) {
            mil += c->Count;
            nation->Slaves += (real)c->Count / 1000.0;
            c->Status = "slave";
            c->YearsHeld = 0;
            c->ForeignRestiveYears = ForeignSlaveRestYears;
        } else if (seq(c->Kind, "civilian") && c->AmountK > 0.01) {
            civK += c->AmountK;
            nation->Slaves += c->AmountK;
            c->Status = "slave";
            c->YearsHeld = 0;
            c->ForeignRestiveYears = ForeignSlaveRestYears;
        }
    }
    real totalAddedK = (real)mil / 1000.0 + civK;
    if (totalAddedK > 0) {
        real shock = fmin2(18.0, (totalAddedK / fmax2(20.0, nation->Slaves)) * 110.0 + ((real)mil / 1000.0) * 1.2 + civK * 0.45);
        nation->SlaveUnrest = Clamp(nation->SlaveUnrest + shock, 0.0, 100.0);
    }
    SyncCaptiveMaps();
    *out1 = mil;
    *out2 = RoundTo(civK, 2);
}

// FreeEligiblePrisoners frees and resettles prisoners held for >= MinPrisonerFreeYears (2 years)
// into nationID's civilian population. Newly freed foreign captives introduce civilian unhappiness.
void WorldState::FreeEligiblePrisoners(Str nationID, Int *out1, real *out2, real *out3) {
    Nation *nation = Nations.get(nationID);
    if (nation == 0) {
        *out1 = 0;
        *out2 = 0.0;
        *out3 = 0.0;
        return;
    }
    Int mil = 0;
    real civK = 0.0;
    NationMap<real> freedByOrigin;
    freedByOrigin.make();
    int kept = 0;
    int count = nation->Captives.len();
    for (int i = 0; i < count; i++) {
        CaptiveCohort c = nation->Captives[i];
        if (seq(c.Status, "prisoner") && c.YearsHeld >= MinPrisonerFreeYears) {
            if (seq(c.Kind, "military") && c.Count > 0) {
                mil += c.Count;
                freedByOrigin.at(c.OriginID) += (real)c.Count / 1000.0;
                continue;
            }
            if (seq(c.Kind, "civilian") && c.AmountK > 0.01) {
                civK += c.AmountK;
                freedByOrigin.at(c.OriginID) += c.AmountK;
                continue;
            }
        }
        nation->Captives[kept++] = c;
    }
    nation->Captives.n = kept;
    real freedK = (real)mil / 1000.0 + civK;
    if (freedK <= 0.001) {
        *out1 = 0;
        *out2 = 0.0;
        *out3 = 0.0;
        return;
    }
    nation->Smallholders += freedK * 0.55;
    nation->UrbanFree += freedK * 0.45;
    StrList origIDs = OrderedNationIDs();
    for (int oi = 0; oi < origIDs.len(); oi++) {
        Str origID = origIDs[oi];
        real amt = freedByOrigin.get(origID);
        if (amt > 0.01) {
            Nation *orig = Nations.get(origID);
            if (orig != 0) {
                nation->Religion.BlendForeignPopulation(orig->Religion.StateReligionID, amt, nation->TotalPopulation());
            }
        }
    }
    // Unhappiness from integrating newly freed foreign captives (scales smoothly with share of populace)
    real share = freedK / fmax2(15.0, nation->FreePopulation());
    real stabHit = RoundTo(Clamp(0.2 + share * 55.0, 0.2, 12.0), 1);
    nation->Stability = Clamp(nation->Stability - stabHit, 0.0, 100.0);
    nation->AssimilationUnrest = Clamp(nation->AssimilationUnrest + stabHit * 1.25, 0.0, 25.0);
    SyncCaptiveMaps();
    *out1 = mil;
    *out2 = RoundTo(civK, 2);
    *out3 = stabHit;
}

// ManumitEligibleForeignSlaves frees up to fraction (0..1) of foreign slaves held >= MinSlaveManumitYears (3 years)
// into nationID's civilian population. Requires SlaveryPolicy == "restrict_manumit".
void WorldState::ManumitEligibleForeignSlaves(Str nationID, real fraction, real *out1, real *out2) {
    Nation *nation = Nations.get(nationID);
    if (nation == 0 || !seq(nation->Policy.SlaveryPolicy, "restrict_manumit") || fraction <= 0) {
        *out1 = 0.0;
        *out2 = 0.0;
        return;
    }
    fraction = Clamp(fraction, 0.0, 1.0);
    real freedK = 0.0;
    NationMap<real> freedByOrigin;
    freedByOrigin.make();
    int kept = 0;
    int count = nation->Captives.len();
    for (int i = 0; i < count; i++) {
        CaptiveCohort c = nation->Captives[i];
        if (seq(c.Status, "slave") && c.YearsHeld >= MinSlaveManumitYears) {
            if (seq(c.Kind, "military") && c.Count > 0) {
                Int freeCnt = realToInt(goRound((real)c.Count * fraction));
                if (fraction >= 0.999 || freeCnt >= c.Count) {
                    freeCnt = c.Count;
                }
                if (freeCnt > 0) {
                    real amtK = fmin2((real)freeCnt / 1000.0, fmax2(0.0, nation->Slaves));
                    nation->Slaves = fmax2(0.0, nation->Slaves - amtK);
                    freedK += amtK;
                    freedByOrigin.at(c.OriginID) += amtK;
                    c.Count -= freeCnt;
                }
                if (c.Count > 0) {
                    nation->Captives[kept++] = c;
                }
                continue;
            }
            if (seq(c.Kind, "civilian") && c.AmountK > 0.01) {
                real freeAmt = RoundTo(c.AmountK * fraction, 3);
                if (fraction >= 0.999 || freeAmt >= c.AmountK - 0.01) {
                    freeAmt = c.AmountK;
                }
                if (freeAmt > 0.005) {
                    real amtK = fmin2(freeAmt, fmax2(0.0, nation->Slaves));
                    nation->Slaves = fmax2(0.0, nation->Slaves - amtK);
                    freedK += amtK;
                    freedByOrigin.at(c.OriginID) += amtK;
                    c.AmountK = RoundTo(fmax2(0.0, c.AmountK - freeAmt), 3);
                }
                if (c.AmountK > 0.01) {
                    nation->Captives[kept++] = c;
                }
                continue;
            }
        }
        nation->Captives[kept++] = c;
    }
    nation->Captives.n = kept;
    if (freedK <= 0.005) {
        SyncCaptiveMaps();
        *out1 = 0.0;
        *out2 = 0.0;
        return;
    }
    nation->Smallholders += freedK * 0.45;
    nation->UrbanFree += freedK * 0.55;
    StrList origIDs = OrderedNationIDs();
    for (int oi = 0; oi < origIDs.len(); oi++) {
        Str origID = origIDs[oi];
        real amt = freedByOrigin.get(origID);
        if (amt > 0.01) {
            Nation *orig = Nations.get(origID);
            if (orig != 0) {
                nation->Religion.BlendForeignPopulation(orig->Religion.StateReligionID, amt, nation->TotalPopulation());
            }
        }
    }
    real share = freedK / fmax2(15.0, nation->FreePopulation());
    real stabHit = RoundTo(Clamp(0.2 + share * 48.0, 0.2, 10.0), 1);
    nation->Stability = Clamp(nation->Stability - stabHit, 0.0, 100.0);
    nation->AssimilationUnrest = Clamp(nation->AssimilationUnrest + stabHit * 1.1, 0.0, 25.0);
    SyncCaptiveMaps();
    *out1 = RoundTo(freedK, 2);
    *out2 = stabHit;
}

// ReturnAllPrisonersBetween returns all military, civilian, and priest captives held on both sides between aID and bID.
ReturnedPrisoners WorldState::ReturnAllPrisonersBetween(Str aID, Str bID) {
    Int milA, armA, civAFromMil;
    ReleaseMilitaryPrisonersDetailed(bID, aID, -1, &milA, &armA, &civAFromMil);
    Int milB, armB, civBFromMil;
    ReleaseMilitaryPrisonersDetailed(aID, bID, -1, &milB, &armB, &civBFromMil);
    ReturnedPrisoners r;
    r.MilToA = milA;
    r.MilToAArm = armA;
    r.MilToACiv = civAFromMil;
    r.MilToB = milB;
    r.MilToBArm = armB;
    r.MilToBCiv = civBFromMil;
    r.CivToA = ReleaseCivilianCaptives(bID, aID, -1);
    r.CivToB = ReleaseCivilianCaptives(aID, bID, -1);
    r.PriestsToA = ReleaseCapturedPriests(bID, aID, -1);
    r.PriestsToB = ReleaseCapturedPriests(aID, bID, -1);
    return r;
}

// SetRelation sets symmetric diplomatic relations clamped to [-100, 100].
Int WorldState::SetRelation(Str a, Str b, Int val) {
    Int v = ClampInt(val, -100, 100);
    if (!Relations.hasRow(a)) {
        Relations.row(a);
    }
    if (!Relations.hasRow(b)) {
        Relations.row(b);
    }
    Relations.set(a, b, v);
    Relations.set(b, a, v);
    return v;
}

// AdjustRelation shifts symmetric diplomatic relations by delta, clamped to [-100, 100].
Int WorldState::AdjustRelation(Str a, Str b, Int delta) { return SetRelation(a, b, Relations.get(a, b) + delta); }

// ReconcileCampaignForces ensures active campaigns never involve dead/non-warring realms,
// never commit more total troops or ships than a realm actually possesses (e.g. after plagues,
// uprisings, storms, desertion, sabotage, or simultaneous battles), and never leave any
// ruler_location orphaned pointing to a removed campaign.
void WorldState::ReconcileCampaignForces() {
    // Go: defer w.trimReturningArmies() - called before the one return, at the end.
    // 1. Remove campaigns whose realms are dead or no longer at war.
    List<Campaign *> kept;
    for (int i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        Nation *atk = Nations.get(c->AttackerID);
        Nation *dfn = Nations.get(c->DefenderID);
        if (atk == 0 || dfn == 0 || !atk->Alive || !dfn->Alive || !AtWar(atk->ID, dfn->ID)) {
            rulerComesHome(c);
            continue;
        }
        kept.push(c);
    }
    Campaigns.assign(kept);

    // 2. Cap combined committed troops, cavalry, chariots, and fleet per attacker to actual nation strengths.
    StrList ids = OrderedNationIDs();
    for (int ni = 0; ni < ids.len(); ni++) {
        Str nid = ids[ni];
        Nation *atk = Nations.get(nid);
        atk->FastCavalry = imax(0, atk->FastCavalry);
        atk->Chariots = imax(0, atk->Chariots);
        List<Campaign *> camps;
        Int totalTroops = 0;
        Int totalFleet = 0;
        Int totalCav = 0;
        Int totalChariots = 0;
        for (int i = 0; i < Campaigns.len(); i++) {
            Campaign *c = Campaigns[i];
            if (seq(c->AttackerID, nid)) {
                c->CavalryCommitted = imax(0, c->CavalryCommitted);
                c->ChariotsCommitted = imax(0, c->ChariotsCommitted);
                camps.push(c);
                totalTroops += c->TroopsCommitted;
                totalFleet += c->FleetCommitted;
                totalCav += c->CavalryCommitted;
                totalChariots += c->ChariotsCommitted;
            }
        }
        if (camps.len() == 0) {
            continue;
        }

        if (totalTroops > atk->StandingTroops) {
            Int remaining = imax(0, atk->StandingTroops);
            for (int i = 0; i < camps.len(); i++) {
                Campaign *c = camps[i];
                if (remaining <= 0 || totalTroops <= 0) {
                    c->TroopsCommitted = 0;
                    continue;
                }
                if (i == camps.len() - 1) {
                    c->TroopsCommitted = imin(c->TroopsCommitted, remaining);
                } else {
#if defined(KALYRIA_FIXED)
                    Int scaled = realToInt((real)c->TroopsCommitted * ((real)atk->StandingTroops / (real)totalTroops));
#else
                    Int scaled = (Int)((real)c->TroopsCommitted * (real)atk->StandingTroops / (real)totalTroops);
#endif
                    c->TroopsCommitted = imin(scaled, remaining);
                }
                remaining -= c->TroopsCommitted;
            }
        }

        if (totalFleet > atk->Fleet) {
            Int remaining = imax(0, atk->Fleet);
            for (int i = 0; i < camps.len(); i++) {
                Campaign *c = camps[i];
                if (remaining <= 0 || totalFleet <= 0) {
                    c->FleetCommitted = 0;
                    continue;
                }
                if (i == camps.len() - 1) {
                    c->FleetCommitted = imin(c->FleetCommitted, remaining);
                } else {
#if defined(KALYRIA_FIXED)
                    Int scaled = realToInt((real)c->FleetCommitted * ((real)atk->Fleet / (real)totalFleet));
#else
                    Int scaled = (Int)((real)c->FleetCommitted * (real)atk->Fleet / (real)totalFleet);
#endif
                    c->FleetCommitted = imin(scaled, remaining);
                }
                remaining -= c->FleetCommitted;
            }
        }

        if (totalCav > atk->FastCavalry) {
            Int remaining = imax(0, atk->FastCavalry);
            for (int i = 0; i < camps.len(); i++) {
                Campaign *c = camps[i];
                if (remaining <= 0 || totalCav <= 0) {
                    c->CavalryCommitted = 0;
                    continue;
                }
                if (i == camps.len() - 1) {
                    c->CavalryCommitted = imin(c->CavalryCommitted, remaining);
                } else {
#if defined(KALYRIA_FIXED)
                    Int scaled = realToInt((real)c->CavalryCommitted * ((real)atk->FastCavalry / (real)totalCav));
#else
                    Int scaled = (Int)((real)c->CavalryCommitted * (real)atk->FastCavalry / (real)totalCav);
#endif
                    c->CavalryCommitted = imin(scaled, remaining);
                }
                remaining -= c->CavalryCommitted;
            }
        }

        if (totalChariots > atk->Chariots) {
            Int remaining = imax(0, atk->Chariots);
            for (int i = 0; i < camps.len(); i++) {
                Campaign *c = camps[i];
                if (remaining <= 0 || totalChariots <= 0) {
                    c->ChariotsCommitted = 0;
                    continue;
                }
                if (i == camps.len() - 1) {
                    c->ChariotsCommitted = imin(c->ChariotsCommitted, remaining);
                } else {
#if defined(KALYRIA_FIXED)
                    Int scaled = realToInt((real)c->ChariotsCommitted * ((real)atk->Chariots / (real)totalChariots));
#else
                    Int scaled = (Int)((real)c->ChariotsCommitted * (real)atk->Chariots / (real)totalChariots);
#endif
                    c->ChariotsCommitted = imin(scaled, remaining);
                }
                remaining -= c->ChariotsCommitted;
            }
        }
    }

    // 3. Dissolve campaigns that fell below minimum viable strength (< 500 troops).
    // (Go filters w.Campaigns in place here; rulerComesHome does not read the list, so filling
    // kept afresh and assigning it comes to the same.)
    kept.clear();
    for (int i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        if (c->TroopsCommitted < 500) {
            rulerComesHome(c);
            continue;
        }
        kept.push(c);
    }
    Campaigns.assign(kept);

    // 4. Safety check: never leave any nation's RulerLocation pointing at a nonexistent campaign.
    ids = OrderedNationIDs();
    for (int ni = 0; ni < ids.len(); ni++) {
        Str nid = ids[ni];
        Nation *n = Nations.get(nid);
        if (seq(n->RulerLocation, "capital") || seq(n->RulerLocation, "returning")) {
            continue;
        }
        bool found = false;
        for (int i = 0; i < Campaigns.len(); i++) {
            Campaign *c = Campaigns[i];
            if (seq(c->ID, n->RulerLocation) && seq(c->AttackerID, nid)) {
                found = true;
                break;
            }
        }
        if (!found) {
            n->RulerLocation = "capital";
        }
    }
    trimReturningArmies();
}

// DissolveNation's closure heldFrom: the realms a row of a captive map holds people from, sorted
// by id as slices.Sort sorts them.
LOCAL StrList DissolveNation_heldFrom(const NationMap<Int> &inner) {
    StrList ids;
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!inner.hasAt(i)) continue;
        Str oid = NationOrder[i];
        ids.push(oid);
    }
    sortStrs(ids);
    return ids;
}

// CleanupCollapsedNation removes all diplomatic ties, wars, truces, tributes, and campaigns
// referencing a realm that has collapsed, and resets any affected ruler locations.
// DissolveNation ends a realm as a power: it is marked dead, everyone it held captive goes free,
// and its wars, pacts, tributes and truces are cleared.
void WorldState::DissolveNation(Str nid) {
    Nation *nation = Nations.get(nid);
    if (nation == 0) {
        return;
    }
    nation->Alive = false;
    // PORT-NOTE: each list of ids is taken before the releases begin, as in Go, where `inner` is
    // the map as it stood before SyncCaptiveMaps (called by each release) replaced it.
    if (MilitaryPrisoners.hasRow(nid)) {
        StrList ids = DissolveNation_heldFrom(MilitaryPrisoners.row(nid));
        for (int i = 0; i < ids.len(); i++) {
            Str oid = ids[i];
            ReleaseMilitaryPrisoners(nid, oid, -1);
        }
    }
    if (CivilianCaptives.hasRow(nid)) {
        const NationMap<real> &inner = CivilianCaptives.row(nid);
        StrList ids;
        for (int i = 0; i < NATION_COUNT; i++) {
            if (!inner.hasAt(i)) continue;
            Str oid = NationOrder[i];
            ids.push(oid);
        }
        sortStrs(ids);
        for (int i = 0; i < ids.len(); i++) {
            Str oid = ids[i];
            ReleaseCivilianCaptives(nid, oid, -1);
        }
    }
    if (CapturedPriests.hasRow(nid)) {
        StrList ids = DissolveNation_heldFrom(CapturedPriests.row(nid));
        for (int i = 0; i < ids.len(); i++) {
            Str oid = ids[i];
            ReleaseCapturedPriests(nid, oid, -1);
        }
    }
    CleanupCollapsedNation(nid);
}

// CleanupCollapsedNation's closure containsNID.
LOCAL bool CleanupCollapsedNation_containsNID(const NationPair &p, Str nid) { return seq(p[0], nid) || seq(p[1], nid); }

void WorldState::CleanupCollapsedNation(Str nid) {
    {
        int keptN = 0;
        for (int i = 0; i < Wars.len(); i++) {
            if (CleanupCollapsedNation_containsNID(Wars[i], nid)) continue;
            Wars[keptN++] = Wars[i];
        }
        Wars.n = keptN;
    }
    {
        int keptN = 0;
        for (int i = 0; i < TradePacts.len(); i++) {
            if (CleanupCollapsedNation_containsNID(TradePacts[i], nid)) continue;
            TradePacts[keptN++] = TradePacts[i];
        }
        TradePacts.n = keptN;
    }
    {
        int keptN = 0;
        for (int i = 0; i < Alliances.len(); i++) {
            if (CleanupCollapsedNation_containsNID(Alliances[i], nid)) continue;
            Alliances[keptN++] = Alliances[i];
        }
        Alliances.n = keptN;
    }

    for (int i = 0; i < NATION_COUNT; i++) {
        if (!Tributes.hasAt(i)) continue;
        Str tribID = NationOrder[i];
        const Tribute &info = Tributes.vals[i];
        if (seq(tribID, nid) || seq(info.Overlord, nid)) {
            Tributes.del(tribID);
        }
    }
    StrList otherIDs = OrderedNationIDs();
    for (int i = 0; i < otherIDs.len(); i++) {
        Str otherID = otherIDs[i];
        if (seq(otherID, nid)) {
            continue;
        }
        Str key = TruceKey(nid, otherID);
        Truces.del(key);
        UnderminedAlliances.del(key);
    }
    ReconcileCampaignForces();
}
