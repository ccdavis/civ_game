// military2.cpp - translation of internal/game/military.go, lines 1048-2212: ResolveBattle.
// (military1.cpp holds the part of military.go before it, military3.cpp the part after.)
#include "api.h"

// ---------------------------------------------------------------------------------------------
// The closures of ResolveBattle, in the order the Go function defines them. Each takes what the
// Go closure captured as its leading parameters, then the closure's own parameters.
//
// PORT-NOTE: a BattleSideState the Go closure takes by value and only reads is passed here as a
// const reference (no copy is changed while the helper runs), to spare the small DOS stack.
// ---------------------------------------------------------------------------------------------

// Go: initMorale := func(n *Nation, docID string, rulerHere bool, vetBonus float64) float64
LOCAL real ResolveBattle_initMorale(Nation *n, Str docID, bool rulerHere, real vetBonus) {
    const MilitaryDoctrine &doc = Doctrines(docID);
    real m = 62.0 + (n->ArmyTraining - 60.0) * 0.35 + (n->Stability - 60.0) * 0.20 + vetBonus * 25.0;
    if (rulerHere) {
        m += 7.0;
    }
    if (doc.MercenaryReliance >= 0.35) {
        if (n->CoinPurity < 0.78) {
            m -= (0.78 - n->CoinPurity) * 45.0;
        }
        if (n->Treasury < 30.0) {
            m -= 12.0;
        }
    }
    return Clamp(m, 35.0, 98.0);
}

// Go: captureRate := func(meSide, foeSide BattleSideState, myPre, foePre int) float64
LOCAL real ResolveBattle_captureRate(const BattleSideState &meSide, const BattleSideState &foeSide, Int myPre, Int foePre) {
    real moraleGap = fmax2(0.0, foeSide.Morale - meSide.Morale);
    real lowMorale = fmax2(0.0, 55.0 - meSide.Morale);
    real trainGap = fmax2(0.0, foeSide.Training - meSide.Training);
    real lowTrain = fmax2(0.0, 65.0 - meSide.Training);
    real outnum = fmax2(0.0, ((real)foePre / (real)imax(1, myPre)) - 1.25);
    return Clamp(
        0.04 + moraleGap * 0.0045 + lowMorale * 0.0045 + trainGap * 0.0040 + lowTrain * 0.0030 + outnum * 0.09,
        0.04, 0.55);
}

// Go: syncSideSplit := func(s *BattleSideState)
LOCAL void ResolveBattle_syncSideSplit(BattleSideState *s) {
    if (s->MilitiaTroops <= 0) {
        s->RegularTroops = s->Troops;
        return;
    }
    if (s->Troops <= 0) {
        s->RegularTroops = 0;
        s->MilitiaTroops = 0;
        return;
    }
    if (s->RegularTroops <= 0) {
        s->MilitiaTroops = s->Troops;
        return;
    }
    Int tot = s->RegularTroops + s->MilitiaTroops;
    if (tot <= 0) {
        s->RegularTroops = s->Troops;
        s->MilitiaTroops = 0;
        return;
    }
    // Keep RegularTroops + MilitiaTroops == Troops in sync as casualties accrue
#if defined(KALYRIA_FIXED)
    Int newMil = ClampInt(realToInt(goRound((real)s->Troops * ((real)s->MilitiaTroops / (real)tot))), 0, s->Troops);
#else
    Int newMil = ClampInt((Int)goRound((real)s->Troops * (real)s->MilitiaTroops / (real)tot), 0, s->Troops);
#endif
    s->MilitiaTroops = newMil;
    s->RegularTroops = s->Troops - newMil;
}

// The sick stand out of the first round. They are regular soldiers; militia called out this year
// come fresh from home.
// Go: layUp := func(s *BattleSideState, sick int)
LOCAL void ResolveBattle_layUp(BattleSideState *s, Int sick) {
    ResolveBattle_syncSideSplit(s);
    sick = imax(0, imin(imin(sick, s->RegularTroops), s->Troops - 1));
    s->Sick = sick;
    s->Troops -= sick;
    s->RegularTroops -= sick;
}

// Go: recoverSick := func()   (captures atk and dfn, and changes both)
LOCAL void ResolveBattle_recoverSick(BattleSideState *atk, BattleSideState *dfn) {
    BattleSideState *sides[2];
    sides[0] = atk;
    sides[1] = dfn;
    for (int i = 0; i < 2; i++) {
        BattleSideState *s = sides[i];
        s->Troops += s->Sick;
        s->RegularTroops += s->Sick;
        s->Sick = 0;
    }
}

// Go: count := func(r *BattleRoundReport)   (captures atkWas, dfnWas, atk, dfn)
LOCAL void ResolveBattle_count(const BattleSideState &atkWas, const BattleSideState &dfnWas, const BattleSideState &atk, const BattleSideState &dfn, BattleRoundReport *r) { // before the sick return to the ranks
    r->AttackerReady = atkWas.Troops;
    r->DefenderReady = dfnWas.Troops;
    r->AttackerLost = atkWas.Troops - atk.Troops;
    r->DefenderLost = dfnWas.Troops - dfn.Troops;
    r->AttackerMoraleWas = RoundTo(atkWas.Morale, 1);
    r->DefenderMoraleWas = RoundTo(dfnWas.Morale, 1);
}

// Go: withdrawRate := func(withdrawer, pursuer BattleSideState) (float64, string)   (captures rng)
LOCAL void ResolveBattle_withdrawRate(RNG *rng, const BattleSideState &withdrawer, const BattleSideState &pursuer, real *out1, Str *out2) {
    real rate = rng->Uniform(0.04, 0.08);
    if (withdrawer.FastCavalry > pursuer.FastCavalry + 100) {
        real cut = Clamp((real)(withdrawer.FastCavalry - pursuer.FastCavalry) / 1000.0 * 0.35, 0.08, 0.35);
        rate *= 1.0 - cut;
        *out1 = rate;
        *out2 = sfmt(" %s's fast horsemen screened the retreat.", withdrawer.Name);
        return;
    }
    if (pursuer.FastCavalry > withdrawer.FastCavalry + 100) {
        real boost = Clamp((real)(pursuer.FastCavalry - withdrawer.FastCavalry) / 1000.0 * 0.45, 0.10, 0.45);
        rate *= 1.0 + boost;
        *out1 = rate;
        *out2 = sfmt(" %s's fast horsemen harried the withdrawing columns!", pursuer.Name);
        return;
    }
    *out1 = rate;
    *out2 = "";
}

// Go: sideDynamicMult := func(mine, foe BattleSideState, myTac string) (mult float64, chScale float64)
// (captures muddy and event)
LOCAL void ResolveBattle_sideDynamicMult(bool muddy, const BattleEvent &event, const BattleSideState &mine, const BattleSideState &foe, Str myTac, real *multOut, real *chScaleOut) {
    real mult = 0.0;
    real chScale = 0.0;
    mult = 1.0;
    real cavRatio = (real)mine.FastCavalry / (real)imax(800, mine.Troops);
    if (seq(myTac, "flank_cavalry")) {
        mult *= 1.0 + Clamp(cavRatio * 0.22, 0.0, 0.20);
        if (muddy) {
            mult *= 0.90;
        }
        if (foe.Cohesion < 65.0) {
            mult *= 1.0 + Clamp((65.0 - foe.Cohesion) * 0.004, 0.0, 0.16);
        }
    } else if (seq(myTac, "skirmish_harass")) {
        mult *= 1.0 + Clamp(cavRatio * 0.14, 0.0, 0.14);
        if (muddy) {
            mult *= 0.92;
        }
        if (mine.SkirmishRounds >= 3) {
            mult *= fmax2(0.52, 1.0 - (real)(mine.SkirmishRounds - 2) * 0.12);
        }
    } else if (seq(myTac, "feigned_retreat")) {
        if (mine.FastCavalry > 0) {
            mult *= 1.0 + Clamp(cavRatio * 0.40, 0.0, 0.10);
        }
    } else if (seq(myTac, "phalanx_push") || seq(myTac, "shield_wall")) {
        if (mine.Cohesion < 65.0) {
            mult *= 1.0 - Clamp((65.0 - mine.Cohesion) * 0.0045, 0.0, 0.18);
        }
    } else if (seq(myTac, "chariot_shock")) {
        chScale = Clamp((real)mine.Chariots * 35.0 / (real)imax(800, mine.Troops), 0.45, 1.35);
        real chTer = 0.0;
        if (seq(event.Terrain, "plain")) {
            chTer = 0.22;
        } else if (seq(event.Terrain, "hills")) {
            chTer = -0.35;
        } else if (seq(event.Terrain, "river")) {
            chTer = -0.22;
        }
        mult *= chScale * (1.0 + chTer);
        if (muddy) {
            mult *= 0.38;
        }
    }
    if (mine.Fatigue > 30.0) {
        mult *= 1.0 - Clamp((mine.Fatigue - 30.0) * 0.003, 0.0, 0.18);
    }
    *multOut = mult;
    *chScaleOut = chScale;
}

// Mounted attrition (cavalry and wrecked war-chariots)
// Go: applyMountedRoundLosses := func(s *BattleSideState, myTac, foeTac string, lossRate float64, romanLanes bool)
// (captures rng and muddy)
LOCAL void ResolveBattle_applyMountedRoundLosses(RNG *rng, bool muddy, BattleSideState *s, Str myTac, Str foeTac, real lossRate, bool romanLanes) {
    if (s->FastCavalry > 0) {
        real cavMult = 0.90;
        if (seq(myTac, "flank_cavalry")) {
            cavMult = 1.15;
        } else if (seq(myTac, "shield_wall")) {
            cavMult = 0.70;
        }
        Int cavLost = imin(s->FastCavalry, realToInt(goRound((real)s->FastCavalry * lossRate * cavMult)));
        s->FastCavalry = imax(0, s->FastCavalry - cavLost);
    }
    if (s->Chariots > 0) {
        if (seq(myTac, "chariot_shock")) {
            real wreckRate = rng->Uniform(0.20, 0.35);
            if (seq(foeTac, "skirmish_harass") || muddy || romanLanes) {
                wreckRate = fmin2(0.48, wreckRate * 1.25);
            }
            Int chLost = imin(s->Chariots, imax(1, realToInt(goRound((real)s->Chariots * wreckRate))));
            s->Chariots = imax(0, s->Chariots - chLost);
        } else {
            Int chLost = imin(s->Chariots, realToInt(goRound((real)s->Chariots * lossRate * 0.45)));
            s->Chariots = imax(0, s->Chariots - chLost);
        }
    }
}

// Go: applyOwnFatigueAndCohesion := func(mine *BattleSideState, myTac string, myLossRate float64)
// (captures hot)
LOCAL void ResolveBattle_applyOwnFatigueAndCohesion(bool hot, BattleSideState *mine, Str myTac, real myLossRate) {
    real fatGain = 8.0;
    if (seq(myTac, "phalanx_push")) {
        fatGain = 14.0;
        if (hot) {
            fatGain *= 1.35;
        }
    } else if (seq(myTac, "flank_cavalry")) {
        fatGain = 13.0;
    } else if (seq(myTac, "chariot_shock")) {
        fatGain = 15.0;
    } else if (seq(myTac, "shield_wall")) {
        fatGain = 3.0;
    }
    if (mine->Supply < 60.0) {
        fatGain *= 1.35;
    }
    mine->Fatigue = RoundTo(Clamp(mine->Fatigue + fatGain, 0.0, 100.0), 1);

    real cohDelta = -myLossRate * 24.0;
    if (seq(myTac, "shield_wall")) {
        cohDelta += 8.0;
    }
    mine->Cohesion = RoundTo(Clamp(mine->Cohesion + cohDelta, 10.0, 100.0), 1);
}

// Go: applyEnemyCohesionShock := func(mine, foe *BattleSideState, myTac, foeTac string, myChScale float64, romanLanes bool)
// (captures rng, muddy, event and tacticFlavorNotes, which it appends to)
LOCAL void ResolveBattle_applyEnemyCohesionShock(RNG *rng, bool muddy, const BattleEvent &event, StrList *tacticFlavorNotes, BattleSideState *mine, BattleSideState *foe, Str myTac, Str foeTac, real myChScale, bool romanLanes) {
    real foeCohLoss = 0.0;
    if (seq(myTac, "chariot_shock")) {
        if (muddy) {
            tacticFlavorNotes->push(sfmt("%s's chariot wheels mired in the mud!", mine->Name));
        } else if (romanLanes) {
            foeCohLoss = rng->Uniform(3.0, 6.0);
            tacticFlavorNotes->push(sfmt("%s's disciplined maniples opened lanes to let the chariots pass!", foe->Name));
        } else if (seq(foeTac, "skirmish_harass")) {
            foeCohLoss = rng->Uniform(3.0, 6.0);
            tacticFlavorNotes->push(sfmt("%s's missile screens shot down %s's chariot teams before impact!", foe->Name, mine->Name));
        } else if (seq(event.Terrain, "plain") || seq(event.Terrain, "coastal")) {
            real shockRoll = rng->Uniform(14.0, 24.0);
            foeCohLoss = shockRoll * Clamp(0.85 + myChScale * 0.25, 0.95, 1.20);
            tacticFlavorNotes->push(sfmt("%s's war-chariots tore into %s's formation, shattering its cohesion!", mine->Name, foe->Name));
        } else {
            foeCohLoss = rng->Uniform(5.0, 9.0);
        }
    } else if (seq(myTac, "skirmish_harass")) {
        if (seq(foeTac, "phalanx_push") || seq(foeTac, "shield_wall")) {
            foeCohLoss = rng->Uniform(10.0, 13.0);
        } else {
            foeCohLoss = rng->Uniform(7.0, 11.0);
        }
    }
    if (foeCohLoss > 0) {
        foe->Cohesion = RoundTo(Clamp(foe->Cohesion - foeCohLoss, 10.0, 100.0), 1);
    }
}

// ResolveBattle resolves a multi-round classical battle.
BattleResult ResolveBattle(
    WorldState *world,
    BattleEvent event,
    RNG *rng,
    bool playerVisits,
    TacticChooserFn tacticChooser,
    PreBattleBriefFn preBattleBrief) {
    Nation *atkN = world->Nations.get(event.AttackerID);
    Nation *defN = world->Nations.get(event.DefenderID);
    // PORT-NOTE: Go copies the two doctrines; the table never changes, so they are read in place.
    const MilitaryDoctrine &atkDoc = Doctrines(atkN->DoctrineID);
    const MilitaryDoctrine &defDoc = Doctrines(defN->DoctrineID);

    real atkVetBonus = atkN->VeteranCombatBonus();
    real defVetBonus = defN->VeteranCombatBonus();

    bool atkRuler = seq(event.PlayerSide, "attacker") && event.PlayerAlreadyPresent;
    bool defRuler = (seq(event.PlayerSide, "defender") && event.PlayerAlreadyPresent) || (event.IsMeetingEngagement && event.DefenderRulerPresent);

    Str atkCmdName = atkN->General.Name;
    Int atkCmdSkill = atkN->General.Competence;
    for (int ci = 0; ci < world->Campaigns.len(); ci++) {
        Campaign *c = world->Campaigns[ci];
        if (seq(c->ID, event.CampaignID) && !seq(c->GeneralName, "") && !seq(c->GeneralName, atkN->General.Name)) {
            atkCmdName = c->GeneralName;
            atkCmdSkill = imax(4, atkN->General.Competence - 2);
            break;
        }
    }

    Str defCmdName = defN->General.Name;
    Int defCmdSkill = defN->General.Competence;
    if (event.IsMeetingEngagement && !seq(event.DefenderGeneralName, "") && !seq(event.DefenderGeneralName, defN->General.Name)) {
        defCmdName = event.DefenderGeneralName;
        defCmdSkill = imax(4, defN->General.Competence - 2);
    }
    real defForts = defN->Fortifications;
    if (event.IsMeetingEngagement) {
        defForts = 0.0;
    }

    Int defReg = imax(0, event.DefenderTroops);
    Int defMil = imax(0, event.DefenderMilitiaTroops);
    Int defTotal = defReg + defMil;
    MilitiaCapability milCap = defN->EstimateMilitiaCapability("conquer_border");
    if (seq(event.Terrain, "siege")) {
        milCap = defN->EstimateMilitiaCapability("besiege_capital");
    }

    real atkRelMorale = ReligiousBattleMoraleBonus(atkN, defN);
    real defRelMorale = ReligiousBattleMoraleBonus(defN, atkN);
    real atkGenLoyaltyMorale = 0.0;
    if (!atkRuler && seq(atkCmdName, atkN->General.Name)) {
        if (atkN->General.Loyalty >= 82.0) {
            atkGenLoyaltyMorale = 3.0;
        } else if (atkN->General.Loyalty < 38.0) {
            atkGenLoyaltyMorale = -4.0;
        }
    }
    real defGenLoyaltyMorale = 0.0;
    if (!defRuler && seq(defCmdName, defN->General.Name)) {
        if (defN->General.Loyalty >= 82.0) {
            defGenLoyaltyMorale = 3.0;
        } else if (defN->General.Loyalty < 38.0) {
            defGenLoyaltyMorale = -4.0;
        }
    }
    real atkMorale = Clamp(ResolveBattle_initMorale(atkN, atkN->DoctrineID, atkRuler, atkVetBonus) + atkRelMorale + atkGenLoyaltyMorale, 30.0, 98.0);
    real defMorale = Clamp(ResolveBattle_initMorale(defN, defN->DoctrineID, defRuler, defVetBonus) + defRelMorale + defGenLoyaltyMorale, 30.0, 98.0);
    if (defMil > 0) {
        // Home-defense militia always enter battle with higher morale than the invading army
        atkMorale = fmin2(atkMorale, 93.0);
        defMorale = Clamp(fmax2(defMorale + 12.0, atkMorale + 8.0), 78.0, 99.0);
    }
    real defDisplayTrain = defN->ArmyTraining;
    if (defTotal > 0 && defMil > 0) {
#if defined(KALYRIA_FIXED)
        defDisplayTrain = RoundTo(defN->ArmyTraining * ((real)defReg / (real)defTotal) + milCap.Training * ((real)defMil / (real)defTotal), 1);
#else
        defDisplayTrain = RoundTo(((real)defReg * defN->ArmyTraining + (real)defMil * milCap.Training) / (real)defTotal, 1);
#endif
    }

    Str weather = event.Weather;
    if (seq(weather, "")) {
        weather = "Normal";
    }

    real atkSupply = event.AttackerSupply;
    if (atkSupply <= 0) {
        atkSupply = 100.0;
    }
    real defSupply = event.DefenderSupply;
    if (defSupply <= 0) {
        defSupply = 100.0;
    }

    Int atkInitialCav = imax(0, event.AttackerCavalry);
    Int defInitialCav = imax(0, event.DefenderCavalry);
    Int atkInitialCh = imax(0, event.AttackerChariots);
    Int defInitialCh = imax(0, event.DefenderChariots);

    BattleSideState atk;
    atk.NationID = atkN->ID;
    atk.Name = atkN->ShortName;
    atk.DoctrineID = atkN->DoctrineID;
    atk.Troops = imax(0, event.AttackerTroops);
    atk.InitialTroops = imax(0, event.AttackerTroops);
    atk.RegularTroops = imax(0, event.AttackerTroops);
    atk.FastCavalry = atkInitialCav;
    atk.Chariots = atkInitialCh;
    atk.Fleet = event.AttackerFleet;
    atk.Morale = atkMorale;
    atk.Cohesion = 100.0;
    atk.Fatigue = 0.0;
    atk.Training = atkN->ArmyTraining;
    atk.CommanderSkill = atkCmdSkill;
    atk.CommanderTrait = atkN->General.Trait;
    atk.CommanderName = atkCmdName;
    atk.RulerCommanding = atkRuler;
    atk.Fortifications = 0.0;
    atk.Supply = atkSupply;
    atk.Terrain = event.Terrain;
    atk.Weather = weather;
    BattleSideState dfn;
    dfn.NationID = defN->ID;
    dfn.Name = defN->ShortName;
    dfn.DoctrineID = defN->DoctrineID;
    dfn.Troops = defTotal;
    dfn.InitialTroops = defTotal;
    dfn.RegularTroops = defReg;
    dfn.MilitiaTroops = defMil;
    dfn.MilitiaTraining = milCap.Training;
    dfn.MilitiaEffectiveness = milCap.Effectiveness;
    dfn.FastCavalry = defInitialCav;
    dfn.Chariots = defInitialCh;
    dfn.Fleet = event.DefenderFleet;
    dfn.Morale = defMorale;
    dfn.Cohesion = 100.0;
    dfn.Fatigue = 0.0;
    dfn.Training = defDisplayTrain;
    dfn.CommanderSkill = defCmdSkill;
    dfn.CommanderTrait = defN->General.Trait;
    dfn.CommanderName = defCmdName;
    dfn.RulerCommanding = defRuler;
    dfn.Fortifications = defForts;
    dfn.Supply = defSupply;
    dfn.Terrain = event.Terrain;
    dfn.Weather = weather;
    dfn.IsDefender = true;

    // Active surprise attack shock (blunted by defender fast cavalry outriders and watchtowers)
    Str surpriseNote = "";
    Str surpriseRound1Tag = "";
    if (event.IsSurpriseAttack && !event.IsMeetingEngagement) {
        real moralePen = 10.0;
        real cohPen = 18.0;
        Str screenMsg = "";
        if (dfn.FastCavalry >= 250) {
            real cut = Clamp((real)dfn.FastCavalry / 800.0, 0.40, 0.85);
            moralePen *= 1.0 - cut;
            cohPen *= 1.0 - cut;
            screenMsg = sfmt(" (%s outriders blunted the ambush by %.0f%%)", FormatComma(dfn.FastCavalry), cut * 100);
        }
        if (dfn.Fortifications >= 70.0) {
            moralePen *= 0.75;
            cohPen *= 0.75;
            if (seq(screenMsg, "")) {
                screenMsg = " (watchtowers blunted the shock)";
            } else {
                screenMsg = scat(strimSuffix(screenMsg, ")"), "; watchtowers aided)");
            }
        }
        dfn.Morale = Clamp(dfn.Morale - moralePen, 20.0, 99.0);
        dfn.Cohesion = Clamp(dfn.Cohesion - cohPen, 25.0, 100.0);
        surpriseNote = sfmt(" | Surprise Attack: %s Morale -%.0f, Cohesion -%.0f%s", dfn.Name, moralePen, cohPen, screenMsg);
        if (dfn.FastCavalry >= 250) {
            surpriseRound1Tag = sfmt(" %s's fast outriders sounded the alarm early, blunting the surprise assault.", dfn.Name);
        } else {
            surpriseRound1Tag = sfmt(" Caught off guard by the sudden attack, %s's ranks scrambled into line in disorder!", dfn.Name);
        }
    }

    // Coastal / naval prelude (only on coastal/amphibious engagements — fleets cannot fight on inland hills/plains/passes/rivers)
    Int atkFleetLoss = 0;
    Int defFleetLoss = 0;
    real navalEdgeAtk = 0.0;
    Str navalReport = "";
    if (seq(event.Terrain, "coastal") && (atk.Fleet > 0 || dfn.Fleet > 0)) {
        real atkSeaRoll = rng->Uniform(0.85, 1.15);
        real atkSea = (real)atk.Fleet * atkDoc.Naval * atkSeaRoll;
        real defSeaRoll = rng->Uniform(0.85, 1.15);
        real defSea = (real)dfn.Fleet * defDoc.Naval * defSeaRoll;
        if (atkSea > defSea * 1.15) {
            real ratioSea = atkSea / fmax2(1.0, defSea);
            navalEdgeAtk = fmin2(0.24, 0.12 + fmin2(0.12, (ratioSea - 1.15) * 0.06));
            real defLossFrac = fmin2(0.55, 0.22 + (ratioSea - 1.15) * 0.08);
            if (dfn.Fleet > 0) {
                defFleetLoss = imin(dfn.Fleet, imax(1, realToInt(goRound((real)dfn.Fleet * defLossFrac))));
                atkFleetLoss = imin(atk.Fleet, realToInt(goRound((defSea / fmax2(1.0, atkSea)) * (real)imin(atk.Fleet, dfn.Fleet) * 0.28)));
            }
            navalReport = sfmt(
                "NAVAL CLASH: %s's fleet (%ld %s) swept %s's squadron (%ld %s) [ships lost: %s -%ld, %s -%ld], securing +%.0f%% coastal/supply combat edge!",
                atk.Name, atk.Fleet, Pluralize(atk.Fleet, "ship", "ships"),
                dfn.Name, dfn.Fleet, Pluralize(dfn.Fleet, "ship", "ships"),
                atk.Name, atkFleetLoss, dfn.Name, defFleetLoss, navalEdgeAtk * 100);
        } else if (defSea > atkSea * 1.15) {
            real ratioSea = defSea / fmax2(1.0, atkSea);
            navalEdgeAtk = -fmin2(0.24, 0.12 + fmin2(0.12, (ratioSea - 1.15) * 0.06));
            atk.Supply = fmax2(15.0, atk.Supply - 20.0);
            real atkLossFrac = fmin2(0.55, 0.22 + (ratioSea - 1.15) * 0.08);
            if (atk.Fleet > 0) {
                atkFleetLoss = imin(atk.Fleet, imax(1, realToInt(goRound((real)atk.Fleet * atkLossFrac))));
                defFleetLoss = imin(dfn.Fleet, realToInt(goRound((atkSea / fmax2(1.0, defSea)) * (real)imin(atk.Fleet, dfn.Fleet) * 0.28)));
            }
            Str landingNote = "";
            if (seq(event.Terrain, "coastal") && ratioSea >= 1.35 && atk.Troops > 0) {
                real sinkRate = fmin2(0.12, 0.04 + (ratioSea - 1.35) * 0.03);
                Int sunkTroops = imin(atk.Troops, imax(50, realToInt((real)atk.Troops * sinkRate)));
                atk.Troops = imax(0, atk.Troops - sunkTroops);
                atk.Morale = Clamp(atk.Morale - 6.0, 0.0, 100.0);
                landingNote = sfmt(" and sank transports carrying %s troops before landing", FormatComma(sunkTroops));
            }
            navalReport = sfmt(
                "NAVAL CLASH: %s's fleet (%ld %s) outfought %s's squadron (%ld %s) [ships lost: %s -%ld, %s -%ld], giving %s +%.0f%% combat edge%s!",
                dfn.Name, dfn.Fleet, Pluralize(dfn.Fleet, "ship", "ships"),
                atk.Name, atk.Fleet, Pluralize(atk.Fleet, "ship", "ships"),
                dfn.Name, defFleetLoss, atk.Name, atkFleetLoss, dfn.Name, goAbs(navalEdgeAtk) * 100, landingNote);
        } else {
            Int minFleet = imax(atk.Fleet, dfn.Fleet);
            if (atk.Fleet > 0 && dfn.Fleet > 0) {
                minFleet = imin(atk.Fleet, dfn.Fleet);
            }
            if (atk.Fleet > 0) {
                atkFleetLoss = imin(atk.Fleet, imax(1, realToInt(goRound((real)minFleet * 0.15))));
            }
            if (dfn.Fleet > 0) {
                defFleetLoss = imin(dfn.Fleet, imax(1, realToInt(goRound((real)minFleet * 0.15))));
            }
            navalReport = sfmt(
                "NAVAL CLASH: %s (%ld %s) and %s (%ld %s) fought an indecisive sea skirmish [ships lost: %s -%ld, %s -%ld].",
                atk.Name, atk.Fleet, Pluralize(atk.Fleet, "ship", "ships"),
                dfn.Name, dfn.Fleet, Pluralize(dfn.Fleet, "ship", "ships"),
                atk.Name, atkFleetLoss, dfn.Name, defFleetLoss);
        }
        atk.Fleet = imax(0, atk.Fleet - atkFleetLoss);
        dfn.Fleet = imax(0, dfn.Fleet - defFleetLoss);
    }

    if (atk.Supply < 72.0) {
        atk.Morale = Clamp(atk.Morale - (72.0 - atk.Supply) * 0.22, 20.0, 98.0);
    }
    if (dfn.Supply < 72.0) {
        dfn.Morale = Clamp(dfn.Morale - (72.0 - dfn.Supply) * 0.22, 20.0, 99.0);
    }

    real fortBonus = 0.0;
    if (!event.IsMeetingEngagement) {
        fortBonus = defN->Fortifications / 500.0;
        if (seq(event.Terrain, "siege")) {
            fortBonus = fmax2(0.0, (defN->Fortifications / 200.0) - (atkDoc.Siege - 1.0) * 0.25);
        }
#if defined(KALYRIA_COMPACT)
        Int fortProvs = world->ProvinceKindCount(defN->ID, PK_FORTRESS);
#else
        Int fortProvs = world->ProvinceCountsByKind(defN->ID).get("fortress");
#endif
        fortBonus += fmin2(0.045, (real)fortProvs * 0.015);
    }
    fortBonus *= 1.0 - event.WallsBetrayed; // a fifth column inside the walls (see faithwar.go)
    real atkTrainMult = 0.65 + atk.Training / 160.0;
    real defRegEffMult = (0.65 + defN->ArmyTraining / 160.0) * (1.0 + defVetBonus);
    real defMilEffMult = (0.65 + dfn.MilitiaTraining / 160.0) * dfn.MilitiaEffectiveness;
    real defTrainMult = 0.65 + dfn.Training / 160.0;
    real defCombinedSkillMult = defRegEffMult;
    if (defTotal > 0 && defMil > 0) {
        defCombinedSkillMult = ((real)defReg * defRegEffMult + (real)defMil * defMilEffMult) / (real)defTotal;
    }
    Str modifiersSummary = "";
    if (event.IsMeetingEngagement) {
        modifiersSummary = sfmt(
            "Battle Factors -> Meeting Engagement (neutral ground) | Training: %s %.0f (x%.2f) vs %s %.0f (x%.2f)",
            atk.Name, atk.Training, atkTrainMult, dfn.Name, dfn.Training, defTrainMult);
    } else {
        real fortPct = goRound(fortBonus * 100);
        if (fortPct == 0) {
            fortPct = 0;
        }
        modifiersSummary = sfmt(
            "Battle Factors -> Training: %s %.0f (x%.2f) vs %s %.0f (x%.2f) | %s Forts %.0f (%+.0f%% def)",
            atk.Name, atk.Training, atkTrainMult, dfn.Name, dfn.Training, defTrainMult, dfn.Name, defN->Fortifications, fortPct);
    }
    if (defMil > 0) {
        modifiersSummary = scat(modifiersSummary, sfmt(" | Militia: %s (Train %.0f, Eff %.0f%%, High Morale %.0f vs %.0f)",
            FormatComma(defMil), dfn.MilitiaTraining, dfn.MilitiaEffectiveness * 100, dfn.Morale, atk.Morale));
    }
    if (atkVetBonus >= 0.01 || (defVetBonus >= 0.01 && defReg > 0)) {
        modifiersSummary = scat(modifiersSummary, sfmt(" | Veterans: %s +%.0f%% vs %s +%.0f%%", atk.Name, atkVetBonus * 100, dfn.Name, defVetBonus * 100));
    }
    if (goAbs(atkRelMorale) >= 2.0 || goAbs(defRelMorale) >= 2.0) {
        modifiersSummary = scat(modifiersSummary, sfmt(" | Faith Morale: %s %+.0f vs %s %+.0f", atk.Name, atkRelMorale, dfn.Name, defRelMorale));
    }
    if (seq(event.Terrain, "coastal") && (event.AttackerFleet > 0 || event.DefenderFleet > 0)) {
        modifiersSummary = scat(modifiersSummary, sfmt(" | Fleet: %ld %s vs %ld %s",
            event.AttackerFleet, Pluralize(event.AttackerFleet, "ship", "ships"),
            event.DefenderFleet, Pluralize(event.DefenderFleet, "ship", "ships")));
    }
    if (atk.Supply < 80.0 || dfn.Supply < 80.0) {
        modifiersSummary = scat(modifiersSummary, sfmt(" | Supply: %s %.0f%% vs %s %.0f%%", atk.Name, atk.Supply, dfn.Name, dfn.Supply));
    }
    if (atk.FastCavalry > 0 || dfn.FastCavalry > 0) {
        Str atkCavTxt = FormatComma(atk.FastCavalry);
        Str dfnCavTxt = FormatComma(dfn.FastCavalry);
        modifiersSummary = scat(modifiersSummary, sfmt(" | Fast Cavalry: %s %s vs %s %s", atk.Name, atkCavTxt, dfn.Name, dfnCavTxt));
    }
    if (atk.Chariots > 0 || dfn.Chariots > 0) {
        modifiersSummary = scat(modifiersSummary, sfmt(" | War Chariots: %s %ld vs %s %ld", atk.Name, atk.Chariots, dfn.Name, dfn.Chariots));
    }
    if (!seq(weather, "Normal")) {
        modifiersSummary = scat(modifiersSummary, sfmt(" | Weather: %s", weather));
    }
    if (!seq(surpriseNote, "")) {
        modifiersSummary = scat(modifiersSummary, surpriseNote);
    }

    bool willPlayerCommand = event.IsPlayerInvolved &&
        tacticChooser != 0 &&
        (event.PlayerAlreadyPresent || playerVisits) &&
        dfn.Troops > 0 && atk.Troops > 0;
    if (willPlayerCommand && preBattleBrief != 0) {
        preBattleBrief(modifiersSummary, navalReport);
    }

    List<BattleRoundReport> reports;
    Int maxRounds = 4;
    Str winnerSide = "draw";
    bool overwhelmingVictory = false;
    Int atkTotalCaptured = 0;
    Int defTotalCaptured = 0;
    bool visitedLate = event.IsPlayerInvolved && !event.PlayerAlreadyPresent && playerVisits;

    if (dfn.Troops <= 0) {
        Int wallAttrition = 0;
        if (defN->Fortifications >= 25.0 && atk.Troops > 0) {
            real div = 1400.0;
            if (seq(event.Terrain, "siege")) {
                div = 600.0;
            }
            wallAttrition = imin(atk.Troops, realToInt((real)atk.Troops * (defN->Fortifications / div)));
            atk.Troops = imax(0, atk.Troops - wallAttrition);
        }
        if (atk.Troops > 0) {
            winnerSide = "attacker";
            overwhelmingVictory = true;
        } else {
            winnerSide = "draw";
        }
        Str wallMsg = "";
        if (wallAttrition > 0) {
            wallMsg = sfmt(" Local watchmen behind fortifications (%.0f) inflicted %s casualties before yielding.", defN->Fortifications, FormatComma(wallAttrition));
        }
        BattleRoundReport rep;
        rep.RoundNum = 1;
        rep.AttackerTactic = "phalanx_push";
        rep.DefenderTactic = "shield_wall";
        rep.AttackerCasualties = wallAttrition;
        rep.DefenderCasualties = 0;
        rep.AttackerMorale = RoundTo(atk.Morale, 1);
        rep.DefenderMorale = 0.0;
        rep.CommanderControlledPlayer = false;
        rep.Narrative = sfmt("%s had no standing troops left to keep the field; %s advanced almost unopposed.%s", dfn.Name, atk.Name, wallMsg);
        reports.push(rep);
    } else if (atk.Troops <= 0) {
        winnerSide = "defender";
        BattleRoundReport rep;
        rep.RoundNum = 1;
        rep.AttackerTactic = "orderly_withdraw";
        rep.DefenderTactic = "shield_wall";
        rep.AttackerCasualties = 0;
        rep.DefenderCasualties = 0;
        rep.AttackerMorale = 0.0;
        rep.DefenderMorale = RoundTo(dfn.Morale, 1);
        rep.CommanderControlledPlayer = false;
        rep.Narrative = sfmt("%s's landing force was shattered at sea before reaching the shore!", atk.Name);
        reports.push(rep);
    } else {
        bool brokeEarly = false;
        for (Int rnd = 1; rnd <= maxRounds && !brokeEarly; rnd++) {
            if (rnd == 1) {
                ResolveBattle_layUp(&atk, event.AttackerSick);
                ResolveBattle_layUp(&dfn, event.DefenderSick);
            }
            Str sickTag = "";
            BattleSideState *bothSides[2];
            bothSides[0] = &atk;
            bothSides[1] = &dfn;
            for (int si = 0; si < 2; si++) {
                BattleSideState *s = bothSides[si];
                if (s->Sick > 0) {
                    sickTag = scat(sickTag, sfmt(" %s of %s's soldiers lay sick in camp.", FormatComma(s->Sick), s->Name));
                }
            }
            bool playerCommandsThisRound = false;
            if (event.IsPlayerInvolved && tacticChooser != 0) {
                if (event.PlayerAlreadyPresent || (visitedLate && rnd >= 2)) {
                    playerCommandsThisRound = true;
                }
            }

            if (visitedLate && rnd == 2) {
                if (seq(event.PlayerSide, "attacker")) {
                    atk.RulerCommanding = true;
                    atk.Morale = Clamp(atk.Morale + 5.0, 0.0, 100.0);
                } else if (seq(event.PlayerSide, "defender")) {
                    dfn.RulerCommanding = true;
                    dfn.Morale = Clamp(dfn.Morale + 5.0, 0.0, 100.0);
                }
            }

            BattleSideState atkWas = atk;
            BattleSideState dfnWas = dfn;
            // (the closure `count` is ResolveBattle_count, above)

            Str atkTac = "";
            Str defTac = "";
            if (playerCommandsThisRound && seq(event.PlayerSide, "attacker")) {
                atkTac = tacticChooser(atk, dfn, event.Terrain, rnd, reports);
            } else {
                atkTac = ChooseGeneralTactic(atk, dfn, event.Terrain, rnd, rng, reports);
            }
            if (!slContains(AllowedTacticsForSide(atk), atkTac)) {
                atkTac = AllowedCombatTacticsForSide(atk)[0];
            }
            if (playerCommandsThisRound && seq(event.PlayerSide, "defender")) {
                defTac = tacticChooser(dfn, atk, event.Terrain, rnd, reports);
            } else {
                defTac = ChooseGeneralTactic(dfn, atk, event.Terrain, rnd, rng, reports);
            }
            if (!slContains(AllowedTacticsForSide(dfn), defTac)) {
                defTac = AllowedCombatTacticsForSide(dfn)[0];
            }

            // Handle withdrawal (fast cavalry screens own withdrawal or harries fleeing foe)
            if (seq(atkTac, "orderly_withdraw") || seq(defTac, "orderly_withdraw")) {
                Int atkCas = 0;
                Int defCas = 0;
                Str narr = "";
                // (the closure `withdrawRate` is ResolveBattle_withdrawRate, above)
                if (seq(atkTac, "orderly_withdraw") && !seq(defTac, "orderly_withdraw")) {
                    real wRate;
                    Str cavTxt;
                    ResolveBattle_withdrawRate(rng, atk, dfn, &wRate, &cavTxt);
                    atkCas = imin(atk.Troops, realToInt((real)atk.Troops * wRate));
                    real harryRoll = rng->Uniform(0.01, 0.03);
                    defCas = imin(dfn.Troops, imax(0, realToInt((real)imin(dfn.Troops, atk.Troops) * harryRoll)));
                    atk.Troops = imax(0, atk.Troops - atkCas);
                    dfn.Troops = imax(0, dfn.Troops - defCas);
                    if (atk.FastCavalry > 0) {
                        atk.FastCavalry = imax(0, atk.FastCavalry - imin(atk.FastCavalry, realToInt(goRound((real)atk.FastCavalry * wRate * 0.8))));
                    }
                    winnerSide = "defender";
                    overwhelmingVictory = (real)dfn.Troops >= (real)imax(1, atk.InitialTroops) * 3.0;
                    narr = sfmt("Round %ld: %s executed an orderly withdrawal from the field, ceding victory to %s.%s", rnd, atk.Name, dfn.Name, cavTxt);
                } else if (seq(defTac, "orderly_withdraw") && !seq(atkTac, "orderly_withdraw")) {
                    real wRate;
                    Str cavTxt;
                    ResolveBattle_withdrawRate(rng, dfn, atk, &wRate, &cavTxt);
                    defCas = imin(dfn.Troops, realToInt((real)dfn.Troops * wRate));
                    real harryRoll = rng->Uniform(0.01, 0.03);
                    atkCas = imin(atk.Troops, imax(0, realToInt((real)imin(atk.Troops, dfn.Troops) * harryRoll)));
                    atk.Troops = imax(0, atk.Troops - atkCas);
                    dfn.Troops = imax(0, dfn.Troops - defCas);
                    if (dfn.FastCavalry > 0) {
                        dfn.FastCavalry = imax(0, dfn.FastCavalry - imin(dfn.FastCavalry, realToInt(goRound((real)dfn.FastCavalry * wRate * 0.8))));
                    }
                    winnerSide = "attacker";
                    overwhelmingVictory = (real)atk.Troops >= (real)imax(1, dfn.InitialTroops) * 3.0;
                    narr = sfmt("Round %ld: %s withdrew in good order, leaving %s masters of the field.%s", rnd, dfn.Name, atk.Name, cavTxt);
                } else {
                    atkCas = imin(atk.Troops, realToInt((real)atk.Troops * 0.02));
                    defCas = imin(dfn.Troops, realToInt((real)dfn.Troops * 0.02));
                    atk.Troops = imax(0, atk.Troops - atkCas);
                    dfn.Troops = imax(0, dfn.Troops - defCas);
                    winnerSide = "draw";
                    narr = sfmt("Round %ld: Both armies broke off contact simultaneously after an indecisive standoff.", rnd);
                }
                BattleRoundReport rep;
                rep.RoundNum = rnd;
                rep.AttackerTactic = atkTac;
                rep.DefenderTactic = defTac;
                rep.AttackerCasualties = atkCas;
                rep.DefenderCasualties = defCas;
                rep.AttackerMorale = RoundTo(atk.Morale, 1);
                rep.DefenderMorale = RoundTo(dfn.Morale, 1);
                rep.CommanderControlledPlayer = playerCommandsThisRound;
                rep.Narrative = narr;
                reports.push(rep);
                ResolveBattle_count(atkWas, dfnWas, atk, dfn, &reports[reports.len() - 1]);
                if (!seq(winnerSide, "draw")) {
                    reports[reports.len() - 1].Edge = winnerSide;
                }
                ResolveBattle_recoverSick(&atk, &dfn);
                brokeEarly = true;
                break;
            }

            real atkTerrain = atkDoc.TerrainBonuses.get(event.Terrain);
            real defTerrain = defDoc.TerrainBonuses.get(event.Terrain);
            real defHomeEdge = 0.0;
            if (!event.IsMeetingEngagement) {
                SMap<real, 4> homeEdges;
                homeEdges.set("siege", 0.22);
                homeEdges.set("pass", 0.16);
                homeEdges.set("river", 0.12);
                homeEdges.set("hills", 0.10);
                real baseHome = homeEdges.get(event.Terrain);
                bool ok = homeEdges.has(event.Terrain);
                if (!ok) {
                    baseHome = 0.03;
                }
                defHomeEdge = baseHome + fortBonus;
            }

            bool matchOk = false;
            real atkMatch = TacticMatchups(atkTac, defTac, &matchOk);
            real defMatch = TacticMatchups(defTac, atkTac, &matchOk);

            // Veteran Roman maniples open lanes against charging war-chariots
            bool atkRomanLanes = seq(atkTac, "chariot_shock") && seq(dfn.DoctrineID, "roman") && dfn.Training >= 72.0 && !dfn.IsMilitiaForce();
            bool defRomanLanes = seq(defTac, "chariot_shock") && seq(atk.DoctrineID, "roman") && atk.Training >= 72.0 && !atk.IsMilitiaForce();
            if (atkRomanLanes) {
                atkMatch -= 0.14;
                defMatch += 0.10;
            }
            if (defRomanLanes) {
                defMatch -= 0.14;
                atkMatch += 0.10;
            }

            real atkCmd = (real)(atk.CommanderSkill - 5) * 0.025;
            if (atk.RulerCommanding) {
                atkCmd += 0.06;
            }
            real defCmd = (real)(dfn.CommanderSkill - 5) * 0.025;
            if (dfn.RulerCommanding) {
                defCmd += 0.06;
            }

            real frontageExp = 0.88;
            if (seq(event.Terrain, "pass") || seq(event.Terrain, "siege")) {
                frontageExp = 0.78;
            }

            real atkSupplyMult = 1.0;
            if (atk.Supply < 72.0) {
                atkSupplyMult = fmax2(0.45, 1.0 - (72.0 - atk.Supply) * (0.0035 + (real)(rnd - 1) * 0.0010));
            }
            real defSupplyMult = 1.0;
            if (dfn.Supply < 72.0) {
                defSupplyMult = fmax2(0.45, 1.0 - (72.0 - dfn.Supply) * (0.0035 + (real)(rnd - 1) * 0.0010));
            }

            // Mounted wings, weather, cohesion, fatigue, and missile depletion modifiers
            bool muddy = isMuddyWeather(weather);
            bool hot = isHotWeather(weather);

            if (seq(atkTac, "skirmish_harass")) {
                atk.SkirmishRounds++;
            }
            if (seq(defTac, "skirmish_harass")) {
                dfn.SkirmishRounds++;
            }

            // (the closure `sideDynamicMult` is ResolveBattle_sideDynamicMult, above)
            real atkDynMult;
            real atkChScale;
            ResolveBattle_sideDynamicMult(muddy, event, atk, dfn, atkTac, &atkDynMult, &atkChScale);
            real defDynMult;
            real defChScale;
            ResolveBattle_sideDynamicMult(muddy, event, dfn, atk, defTac, &defDynMult, &defChScale);

            // The dice roll is the last operand of each product in Go; nothing before it rolls or
            // changes state, so it is taken first and the product keeps Go's order and grouping.
            real atkPowerRoll = rng->Uniform(0.88, 1.14);
            real atkPower = goPow((real)imax(1, atk.Troops), frontageExp) *
                doctrineTacticFit(atk.DoctrineID, atkTac) *
                atkTrainMult *
                (1.0 + atkVetBonus) *
                (0.75 + atk.Morale / 240.0) *
                (1.0 + atkTerrain + atkMatch + atkCmd + navalEdgeAtk) *
                atkSupplyMult *
                atkDynMult *
                atkPowerRoll;
            real defPowerRoll = rng->Uniform(0.88, 1.14);
            real defPower = goPow((real)imax(1, dfn.Troops), frontageExp) *
                doctrineTacticFit(dfn.DoctrineID, defTac) *
                defCombinedSkillMult *
                (0.75 + dfn.Morale / 240.0) *
                (1.0 + defTerrain + defMatch + defCmd + defHomeEdge - navalEdgeAtk) *
                defSupplyMult *
                defDynMult *
                defPowerRoll;

            if (seq(atkTac, "feigned_retreat") && (atk.Morale < 48.0 || atk.Training < 62.0) && rng->Float64() < 0.35) {
                atkPower *= 0.65;
            }
            if (seq(defTac, "feigned_retreat") && (dfn.Morale < 48.0 || dfn.Training < 62.0) && rng->Float64() < 0.35) {
                defPower *= 0.65;
            }

            real ratio = atkPower / fmax2(1.0, defPower);
            real outmatched = fmax2(ratio, 1.0 / fmax2(0.01, ratio));

            real atkLossRate = Clamp(0.11 / fmax2(0.12, ratio), 0.004, 0.62);
            real defLossRate = Clamp(0.11 * fmin2(8.0, ratio), 0.004, 0.62);
            real swMult = 0.75;
            if (outmatched >= 3.0) {
                swMult = 0.85;
            }
            if (seq(atkTac, "shield_wall")) {
                atkLossRate *= swMult;
            }
            if (seq(defTac, "shield_wall")) {
                defLossRate *= swMult;
            }

            real defLethalityCap = 0.30;
            if ((seq(event.Terrain, "siege") || seq(event.Terrain, "pass")) && defN->Fortifications >= 40.0) {
                defLethalityCap = 0.38;
            }
            Int maxAtkInflict = imax(1, realToInt((real)atk.Troops * 0.30));
            Int maxDefInflict = imax(1, realToInt((real)dfn.Troops * defLethalityCap));

            Int atkPreTroops = atk.Troops;
            Int defPreTroops = dfn.Troops;

            Int atkCas = imin(atk.Troops, imin(maxDefInflict, imax(1, realToInt((real)atk.Troops * atkLossRate))));
            Int defCas = imin(dfn.Troops, imin(maxAtkInflict, imax(1, realToInt((real)dfn.Troops * defLossRate))));
            atk.Troops = imax(0, atk.Troops - atkCas);
            dfn.Troops = imax(0, dfn.Troops - defCas);
            ResolveBattle_syncSideSplit(&atk);
            ResolveBattle_syncSideSplit(&dfn);

            // Mounted attrition (cavalry and wrecked war-chariots)
            // (the closure `applyMountedRoundLosses` is ResolveBattle_applyMountedRoundLosses, above)
            ResolveBattle_applyMountedRoundLosses(rng, muddy, &atk, atkTac, defTac, atkLossRate, atkRomanLanes);
            ResolveBattle_applyMountedRoundLosses(rng, muddy, &dfn, defTac, atkTac, defLossRate, defRomanLanes);

            // Cohesion & Fatigue tactical arc (apply own fatigue/rally first, then enemy shocks symmetrically)
            StrList tacticFlavorNotes;
            // (the closures `applyOwnFatigueAndCohesion` and `applyEnemyCohesionShock` are above)
            ResolveBattle_applyOwnFatigueAndCohesion(hot, &atk, atkTac, atkLossRate);
            ResolveBattle_applyOwnFatigueAndCohesion(hot, &dfn, defTac, defLossRate);
            ResolveBattle_applyEnemyCohesionShock(rng, muddy, event, &tacticFlavorNotes, &atk, &dfn, atkTac, defTac, atkChScale, atkRomanLanes);
            ResolveBattle_applyEnemyCohesionShock(rng, muddy, event, &tacticFlavorNotes, &dfn, &atk, defTac, atkTac, defChScale, defRomanLanes);
            if (atk.SkirmishRounds >= 3 && seq(atkTac, "skirmish_harass")) {
                tacticFlavorNotes.push(sfmt("%s's skirmishers ran low on arrows and javelins.", atk.Name));
            }
            if (dfn.SkirmishRounds >= 3 && seq(defTac, "skirmish_harass")) {
                tacticFlavorNotes.push(sfmt("%s's skirmishers ran low on arrows and javelins.", dfn.Name));
            }
            if (rnd == 1 && !seq(surpriseRound1Tag, "")) {
                tacticFlavorNotes.push(strimSpace(surpriseRound1Tag));
            }
            if (hot && (seq(atkTac, "phalanx_push") || seq(defTac, "phalanx_push")) && (atk.Fatigue >= 35.0 || dfn.Fatigue >= 35.0)) {
                tacticFlavorNotes.push(sfmt("Scorching %s heat weighed heavily upon the armored foot.", slower(weather)));
            }

            real atkMoraleDelta = 0.0;
            real defMoraleDelta = 0.0;
            if (ratio >= 1.0) {
                atkMoraleDelta = fmin2(2.5, ratio - 1.0) * 14.0 - atkLossRate * 52.0;
                defMoraleDelta = -fmin2(3.5, ratio - 1.0) * 15.0 - defLossRate * 52.0;
            } else {
                real invRatio = 1.0 / fmax2(0.10, ratio);
                defMoraleDelta = fmin2(2.5, invRatio - 1.0) * 14.0 - defLossRate * 52.0;
                atkMoraleDelta = -fmin2(3.5, invRatio - 1.0) * 15.0 - atkLossRate * 52.0;
            }
            atk.Morale = Clamp(atk.Morale + atkMoraleDelta, 0.0, 100.0);
            dfn.Morale = Clamp(dfn.Morale + defMoraleDelta, 0.0, 100.0);

            Int atkCapRnd = imin(atkCas, realToInt((real)atkCas * ResolveBattle_captureRate(atk, dfn, atkPreTroops, defPreTroops)));
            Int defCapRnd = imin(defCas, realToInt((real)defCas * ResolveBattle_captureRate(dfn, atk, defPreTroops, atkPreTroops)));

            StrList surrenderNotes;
            if (atk.Troops > 0 && (real)dfn.Troops > (real)atk.Troops * 1.30 && atk.Morale < 36.0) {
                real surrFrac = Clamp(
                    (36.0 - atk.Morale) * 0.012 + fmax2(0.0, ((real)dfn.Troops / (real)imax(1, atk.Troops)) - 1.30) * 0.08 + fmax2(0.0, 65.0 - atk.Training) * 0.004,
                    0.05, 0.55);
                Int surrendered = imin(atk.Troops, imax(1, realToInt((real)atk.Troops * surrFrac)));
                atk.Troops = imax(0, atk.Troops - surrendered);
                ResolveBattle_syncSideSplit(&atk);
                atkCapRnd += surrendered;
                surrenderNotes.push(sfmt("%s %s soldiers laid down their arms and surrendered!", FormatComma(surrendered), atk.Name));
            }
            if (dfn.Troops > 0 && (real)atk.Troops > (real)dfn.Troops * 1.30 && dfn.Morale < 36.0) {
                real surrFrac = Clamp(
                    (36.0 - dfn.Morale) * 0.012 + fmax2(0.0, ((real)atk.Troops / (real)imax(1, dfn.Troops)) - 1.30) * 0.08 + fmax2(0.0, 65.0 - dfn.Training) * 0.004,
                    0.05, 0.55);
                Int surrendered = imin(dfn.Troops, imax(1, realToInt((real)dfn.Troops * surrFrac)));
                dfn.Troops = imax(0, dfn.Troops - surrendered);
                ResolveBattle_syncSideSplit(&dfn);
                defCapRnd += surrendered;
                surrenderNotes.push(sfmt("%s %s soldiers laid down their arms and surrendered!", FormatComma(surrendered), dfn.Name));
            }

            atkTotalCaptured += atkCapRnd;
            defTotalCaptured += defCapRnd;

            Str atkLabel = Tactics(atkTac).Name;
            Str defLabel = Tactics(defTac).Name;
            Str edge = "";
            Str edgeText = "Shield clashed on shield in a brutal, swaying struggle.";
            if (ratio > 1.15) {
                edge = "attacker";
                edgeText = sfmt("%s seized the initiative and drove %s back!", atk.Name, dfn.Name);
            } else if (ratio < 0.85) {
                edge = "defender";
                edgeText = sfmt("%s held the upper hand and bloodied %s's ranks!", dfn.Name, atk.Name);
            }

            Str lateTag = "";
            if (visitedLate && rnd == 1) {
                lateTag = " [You were still riding to the field; your general directed Round 1.]";
            } else if (visitedLate && rnd == 2) {
                lateTag = " [You rode onto the field and took command in person!]";
            }

            StrList capParts;
            if (atkCapRnd > 0) {
                capParts.push(sfmt("%s from %s", FormatComma(atkCapRnd), atk.Name));
            }
            if (defCapRnd > 0) {
                capParts.push(sfmt("%s from %s", FormatComma(defCapRnd), dfn.Name));
            }
            Str capTag = "";
            if (capParts.len() > 0) {
                capTag = sfmt(" [Prisoners taken: %s]", sjoin(capParts, ", "));
            }
            Str surrTag = "";
            if (surrenderNotes.len() > 0) {
                surrTag = scat(" ", sjoin(surrenderNotes, " "));
            }
            Str flavorTag = "";
            if (tacticFlavorNotes.len() > 0) {
                flavorTag = scat(" ", sjoin(tacticFlavorNotes, " "));
            }

            Str atkCasTxt = FormatComma(atkCas);
            Str defCasTxt = FormatComma(defCas);
            Str narr = sfmt(
                "Round %ld: %s used %s vs %s's %s. %s Losses: %s -%s, %s -%s.%s%s%s%s%s",
                rnd, atk.Name, atkLabel, dfn.Name, defLabel, edgeText,
                atk.Name, atkCasTxt, dfn.Name, defCasTxt,
                flavorTag, capTag, surrTag, sickTag, lateTag);
            BattleRoundReport rep;
            rep.RoundNum = rnd;
            rep.AttackerTactic = atkTac;
            rep.DefenderTactic = defTac;
            rep.AttackerCasualties = atkCas;
            rep.DefenderCasualties = defCas;
            rep.AttackerMorale = RoundTo(atk.Morale, 1);
            rep.DefenderMorale = RoundTo(dfn.Morale, 1);
            rep.CommanderControlledPlayer = playerCommandsThisRound;
            rep.Narrative = narr;
            rep.AttackerCaptured = atkCapRnd;
            rep.DefenderCaptured = defCapRnd;
            rep.Edge = edge;
            reports.push(rep);
            ResolveBattle_count(atkWas, dfnWas, atk, dfn, &reports[reports.len() - 1]);

            ResolveBattle_recoverSick(&atk, &dfn); // back in the ranks for the next round, or caught up in the rout

            // Check for rout / break (fast cavalry accelerates pursuit and captures)
            if (dfn.Troops <= 0 || dfn.Morale < 18.0 || (real)dfn.Troops < (real)dfn.InitialTroops * 0.25) {
                winnerSide = "attacker";
                real troopAdv = (real)atk.Troops / (real)imax(1, dfn.Troops);
                real routSeverity = fmax2(outmatched, troopAdv * 0.75);
                real routFrac = Clamp(0.14 + fmax2(0.0, routSeverity - 2.0) * 0.18, 0.14, 0.85);
                real baseCap = 0.30;
                if (routSeverity >= 2.8) {
                    baseCap = 0.55;
                }
                real routCapShare = Clamp(
                    baseCap + fmax2(0.0, atk.Morale - dfn.Morale) * 0.0025 + fmax2(0.0, atk.Training - dfn.Training) * 0.0025,
                    0.25, 0.75);
                Str pursuitNote = "";
                if (atk.FastCavalry < 150 && atkDoc.Cavalry < 0.95) {
                    routFrac *= 0.80;
                } else if (atk.FastCavalry > dfn.FastCavalry + 100) {
                    real adv = Clamp((real)(atk.FastCavalry - dfn.FastCavalry) / 1200.0, 0.0, 1.0);
                    routFrac = Clamp(routFrac + adv * 0.22, 0.14, 0.88);
                    routCapShare = Clamp(routCapShare + adv * 0.18, 0.25, 0.82);
                    pursuitNote = sfmt(" Fast horsemen of %s swept down the fleeing host in ruthless pursuit!", atk.Name);
                }
                Int routExtra = imin(dfn.Troops, realToInt((real)dfn.Troops * routFrac));
                dfn.Troops = imax(0, dfn.Troops - routExtra);
                Int routCaptured = imin(routExtra, realToInt((real)routExtra * routCapShare));
                defTotalCaptured += routCaptured;
                reports[reports.len() - 1].DefenderCaptured += routCaptured;
                reports[reports.len() - 1].DefenderLost += routExtra;
                if (routSeverity >= 2.8) {
                    overwhelmingVictory = true;
                    Str routCapTxt = "";
                    if (routCaptured > 0) {
                        routCapTxt = sfmt(" (%s taken prisoner in the rout)", FormatComma(routCaptured));
                    }
                    reports[reports.len() - 1].Narrative = scat(reports[reports.len() - 1].Narrative, sfmt(" Overwhelmed and encircled, %s's remnant was shattered%s!%s", dfn.Name, routCapTxt, pursuitNote));
                } else {
                    Str capNote = "";
                    if (routCaptured > 0) {
                        capNote = sfmt(" (%s captured)", FormatComma(routCaptured));
                    }
                    reports[reports.len() - 1].Narrative = scat(reports[reports.len() - 1].Narrative, sfmt(" %s's line broke in rout%s!%s", dfn.Name, capNote, pursuitNote));
                }
                brokeEarly = true;
            } else if (atk.Troops <= 0 || atk.Morale < 18.0 || (real)atk.Troops < (real)atk.InitialTroops * 0.25) {
                winnerSide = "defender";
                real troopAdv = (real)dfn.Troops / (real)imax(1, atk.Troops);
                real routSeverity = fmax2(outmatched, troopAdv * 0.75);
                real routFrac = Clamp(0.14 + fmax2(0.0, routSeverity - 2.0) * 0.18, 0.14, 0.85);
                real baseCap = 0.30;
                if (routSeverity >= 2.8) {
                    baseCap = 0.55;
                }
                real routCapShare = Clamp(
                    baseCap + fmax2(0.0, dfn.Morale - atk.Morale) * 0.0025 + fmax2(0.0, dfn.Training - atk.Training) * 0.0025,
                    0.25, 0.75);
                Str pursuitNote = "";
                if (dfn.FastCavalry < 150 && defDoc.Cavalry < 0.95) {
                    routFrac *= 0.80;
                } else if (dfn.FastCavalry > atk.FastCavalry + 100) {
                    real adv = Clamp((real)(dfn.FastCavalry - atk.FastCavalry) / 1200.0, 0.0, 1.0);
                    routFrac = Clamp(routFrac + adv * 0.22, 0.14, 0.88);
                    routCapShare = Clamp(routCapShare + adv * 0.18, 0.25, 0.82);
                    pursuitNote = sfmt(" Fast horsemen of %s swept down the fleeing host in ruthless pursuit!", dfn.Name);
                }
                Int routExtra = imin(atk.Troops, realToInt((real)atk.Troops * routFrac));
                atk.Troops = imax(0, atk.Troops - routExtra);
                Int routCaptured = imin(routExtra, realToInt((real)routExtra * routCapShare));
                atkTotalCaptured += routCaptured;
                reports[reports.len() - 1].AttackerCaptured += routCaptured;
                reports[reports.len() - 1].AttackerLost += routExtra;
                if (routSeverity >= 2.8) {
                    overwhelmingVictory = true;
                    Str routCapTxt = "";
                    if (routCaptured > 0) {
                        routCapTxt = sfmt(" (%s taken prisoner in the rout)", FormatComma(routCaptured));
                    }
                    reports[reports.len() - 1].Narrative = scat(reports[reports.len() - 1].Narrative, sfmt(" Overwhelmed and encircled, %s's small host was shattered%s!%s", atk.Name, routCapTxt, pursuitNote));
                } else {
                    Str capNote = "";
                    if (routCaptured > 0) {
                        capNote = sfmt(" (%s captured)", FormatComma(routCaptured));
                    }
                    reports[reports.len() - 1].Narrative = scat(reports[reports.len() - 1].Narrative, sfmt(" %s's line shattered in retreat%s!%s", atk.Name, capNote, pursuitNote));
                }
                brokeEarly = true;
            }
        }

        if (!brokeEarly) {
            real atkScore = atk.Morale + ((real)atk.Troops / (real)imax(1, atk.InitialTroops)) * 35.0;
            real defScore = dfn.Morale + ((real)dfn.Troops / (real)imax(1, dfn.InitialTroops)) * 35.0;
            if (atkScore > defScore + 6.0) {
                winnerSide = "attacker";
            } else if (defScore > atkScore + 6.0) {
                winnerSide = "defender";
            } else {
                winnerSide = "draw";
            }
        }
    }

    Int atkTotalLoss = imax(0, atk.InitialTroops - atk.Troops);
    Int defTotalLoss = imax(0, dfn.InitialTroops - dfn.Troops);
    atkTotalCaptured = imin(atkTotalLoss, atkTotalCaptured);
    defTotalCaptured = imin(defTotalLoss, defTotalCaptured);

    Str atkCapStr = "";
    if (atkTotalCaptured > 0) {
        atkCapStr = sfmt(", %s captured", FormatComma(atkTotalCaptured));
    }
    Str defCapStr = "";
    if (defTotalCaptured > 0) {
        defCapStr = sfmt(", %s captured", FormatComma(defTotalCaptured));
    }

    Str meetPrefix = "";
    if (event.IsMeetingEngagement) {
        meetPrefix = "MEETING ENGAGEMENT: ";
    }
    Str terrainLoc = sfmt("on %s ground", event.Terrain);
    if (seq(event.Terrain, "siege")) {
        terrainLoc = "in the siege";
    }
    Str summary = "";
    Str atkTotalLossTxt = FormatComma(atkTotalLoss);
    Str defTotalLossTxt = FormatComma(defTotalLoss);
    if (seq(winnerSide, "attacker")) {
        summary = sfmt(
            "%sVICTORY FOR %s %s! (%s lost %s%s; %s lost %s%s).",
            meetPrefix, supper(atk.Name), terrainLoc, atk.Name, atkTotalLossTxt, atkCapStr, dfn.Name, defTotalLossTxt, defCapStr);
    } else if (seq(winnerSide, "defender")) {
        summary = sfmt(
            "%sVICTORY FOR %s %s! (%s lost %s%s; %s lost %s%s).",
            meetPrefix, supper(dfn.Name), terrainLoc, dfn.Name, defTotalLossTxt, defCapStr, atk.Name, atkTotalLossTxt, atkCapStr);
    } else {
        summary = sfmt(
            "%sBLOODY STALEMATE between %s and %s! (%s lost %s%s; %s lost %s%s).",
            meetPrefix, atk.Name, dfn.Name, atk.Name, atkTotalLossTxt, atkCapStr, dfn.Name, defTotalLossTxt, defCapStr);
    }

    // Split defender casualties & captures between regulars and militia (unarmored militia bleed ~1.15x faster)
    Int defMilLoss = 0;
    Int defMilCap = 0;
    if (defMil > 0 && defTotalLoss > 0) {
        if (defReg <= 0) {
            defMilLoss = imin(defMil, defTotalLoss);
            defMilCap = imin(defMilLoss, defTotalCaptured);
        } else {
            real milWeight = (real)defMil * 1.15;
            real regWeight = (real)defReg;
            real milShare = milWeight / fmax2(1.0, milWeight + regWeight);
            defMilLoss = realToInt(goRound((real)defTotalLoss * milShare));
            defMilLoss = ClampInt(defMilLoss, imax(0, defTotalLoss - defReg), imin(defMil, defTotalLoss));
            if (defTotalCaptured > 0) {
                Int defRegLoss = defTotalLoss - defMilLoss;
#if defined(KALYRIA_FIXED)
                defMilCap = realToInt(goRound((real)defTotalCaptured * ((real)defMilLoss / (real)imax(1, defTotalLoss))));
#else
                defMilCap = (Int)goRound((real)defTotalCaptured * (real)defMilLoss / (real)imax(1, defTotalLoss));
#endif
                defMilCap = ClampInt(defMilCap, imax(0, defTotalCaptured - defRegLoss), imin(defMilLoss, defTotalCaptured));
            }
        }
    }

    Int atkCavLoss = imax(0, atkInitialCav - atk.FastCavalry);
    Int defCavLoss = imax(0, defInitialCav - dfn.FastCavalry);
    Int atkChLoss = imax(0, atkInitialCh - atk.Chariots);
    Int defChLoss = imax(0, defInitialCh - dfn.Chariots);

    BattleResult result;
    result.AttackerID = atk.NationID;
    result.DefenderID = dfn.NationID;
    result.Terrain = event.Terrain;
    result.WinnerSide = winnerSide;
    result.AttackerLosses = atkTotalLoss;
    result.DefenderLosses = defTotalLoss;
    result.DefenderMilitiaInitial = defMil;
    result.DefenderMilitiaLosses = defMilLoss;
    result.DefenderMilitiaCaptured = defMilCap;
    result.AttackerCavalryLosses = atkCavLoss;
    result.DefenderCavalryLosses = defCavLoss;
    result.AttackerChariotLosses = atkChLoss;
    result.DefenderChariotLosses = defChLoss;
    result.AttackerFleetLosses = atkFleetLoss;
    result.DefenderFleetLosses = defFleetLoss;
    result.Weather = weather;
    result.RoundsFought = reports.len();
    result.PlayerVisitedLate = visitedLate;
    result.RoundReports = reports;
    result.Summary = summary;
    result.NavalReport = navalReport;
    result.ModifiersSummary = modifiersSummary;
    result.OverwhelmingVictory = overwhelmingVictory;
    result.AttackerCaptured = atkTotalCaptured;
    result.DefenderCaptured = defTotalCaptured;
    result.IsMeetingEngagement = event.IsMeetingEngagement;
    result.AttackerVeteranBonus = atkVetBonus;
    result.DefenderVeteranBonus = defVetBonus;
    result.AttackerInitial = atk.InitialTroops;
    result.DefenderInitial = dfn.InitialTroops;
    result.AttackerSick = event.AttackerSick;
    result.DefenderSick = event.DefenderSick;
    return result;
}
