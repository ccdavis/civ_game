// cli_play.cpp - translation of the last part of internal/cli/cli.go (from PrintPreBattleBrief
// to the end): the questions the simulation puts to the player in the middle of a year, the
// year's chronicle, the ledger, saving and loading, and the closing page.
#include "cli.h"

#if defined(__WATCOMC__)
#include <direct.h>
#include <dirent.h>
#elif defined(__TURBOC__)
#include <dir.h>
#include <dirent.h>
#include <sys/stat.h>
#else
#include <dirent.h>
#include <sys/stat.h>
#include <sys/types.h>
#endif

void CLI::PrintPreBattleBrief(Str modifiersSummary, Str navalReport) {
    hr("-", 78);
    if (!sempty(modifiersSummary)) {
        outln(scat("  ", Style.Dim(modifiersSummary)));
    }
    if (!sempty(navalReport)) {
        outln(scat("  ", Style.Cyan(navalReport)));
    }
}

bool CLI::PromptTransitRequest(Str attackerID, Str targetID, Int troops, bool canGoAround) {
    WorldState *w = World;
    Nation *p = w->Nations.get(w->PlayerID);
    Nation *atk = w->Nations.get(attackerID);
    Nation *tgt = w->Nations.get(targetID);
    Int relAtk = w->Relations.get(p->ID, attackerID);
    Int relTgt = w->Relations.get(p->ID, targetID);
    StrList tgtTags;
    if (w->IsAllied(p->ID, targetID)) {
        tgtTags.push("YOUR ALLY");
    }
    if (w->HasTradePact(p->ID, targetID)) {
        tgtTags.push("TRADE PARTNER");
    }
    if (w->AtWar(p->ID, targetID)) {
        tgtTags.push("YOUR ENEMY");
    }
    Str tgtTagStr = "";
    if (tgtTags.len() > 0) {
        tgtTagStr = scat3(" [", sjoin(tgtTags, ", "), "]");
    }

    hr("*", 78);
    outln(Style.Gold("  *** FOREIGN MILITARY PASSAGE REQUEST ***"));
    outf("  %s (%s troops, Warlike %ld/10, Rel %+ld) requests permission to march through %s to invade %s (Rel %+ld)%s.\n",
         atk->Name, FormatComma(troops), atk->Warlikeness, relAtk, p->ShortName, tgt->Name, relTgt, tgtTagStr);
    if (Verbose) {
        if (canGoAround) {
            outf("  - Granting passage warms ties with %s (+8) but angers %s (-12).\n"
                 "  - Denying cools ties with %s (-10); they have an alternate route and will likely go around.\n",
                 atk->ShortName, tgt->ShortName, atk->ShortName);
        } else {
            outf("  - Granting passage warms ties with %s (+8) but angers %s (-12).\n"
                 "  - Denying cools ties with %s (-10); with no other open route, they may back down—or force passage and spark war!\n",
                 atk->ShortName, tgt->ShortName, atk->ShortName);
        }
    }
    hr("*", 78);
    Str ans = slower(Ask(sfmt("Grant %s military passage across your realm? (y = allow / n = deny): ", atk->ShortName)));
    return seq(ans, "y");
}

// PromptEnvoy puts a foreign realm's proposal (peace, trade, alliance or ransom) to the player.
// The wording comes from the engine, so it is the same question the browser asks.
bool CLI::PromptEnvoy(EnvoyProposal pr) {
    hr("*", 78);
    outln(Style.Gold(scat3("  *** ", supper(pr.Title), " ***")));
    outln(scat("  ", pr.Text));
    if (seq(pr.Kind, "tribute")) {
        outf("  [y] %s\n  [n] %s\n", pr.Accept, pr.Refuse);
    } else {
        outf("  [y] %s\n  [n] %s (they will not ask again for some years)\n", pr.Accept, pr.Refuse);
    }
    hr("*", 78);
    Str ans = slower(Ask("Your answer (y / n): "));
    return seq(ans, "y");
}

void CLI::AnnounceIncomingBattle(BattleEvent ev, Campaign *camp) {
    if (!sempty(ev.FifthColumn)) {
        // Called a second time, just before the battle, when traitors inside the walls have acted.
        outln(Style.Red(scat("  *** ", ev.FifthColumn)));
        return;
    }
    Nation *atk = World->Nations.get(ev.AttackerID);
    Nation *dfn = World->Nations.get(ev.DefenderID);
    hr("!", 78);
    if (ev.IsMeetingEngagement) {
        outln(Style.Gold("  *** FIELD INTERCEPTION — MEETING ENGAGEMENT! ***"));
        outf("  Advancing armies of %s (%s troops) and %s (%s troops) crossed paths on the %s route!\n",
             atk->Name, FormatComma(ev.AttackerTroops), dfn->Name, FormatComma(ev.DefenderTroops), ev.Terrain);
    } else if (ev.IsSurpriseAttack) {
        outln(Style.Red("  *** SURPRISE ATTACK! ***"));
        outln(Style.Red(sfmt(
            "  Without warning, %s has broken the peace and struck your realm with %s troops (%s)!",
            atk->Name, FormatComma(ev.AttackerTroops), FormatObjective(camp->Objective))));
    } else {
        outln(Style.Gold("  *** ENEMY INVASION REPORT ***"));
        outf("  %s (at war with you) has marched %s troops against your realm (%s on %s terrain).\n",
             atk->Name, FormatComma(ev.AttackerTroops), FormatObjective(camp->Objective), ev.Terrain);
    }
    hr("!", 78);
}

// printAway says how many of our soldiers are too far off to help defend the homeland.
void CLI::printAway() {
    if (World == 0) {
        return;
    }
    Nation *p = World->Nations.get(World->PlayerID);
    Int away = p->StandingTroops - World->GarrisonAtHome(p->ID);
    if (away > 0) {
        outf("  Another %s of your soldiers are away on campaign or on the homeward march, unable to reach this field.\n", FormatComma(away));
    }
}

Int CLI::PromptRaiseMilitia(BattleEvent ev, Campaign *camp, MilitiaCapability cap) {
    Nation *atk = World->Nations.get(ev.AttackerID);
    hr("*", 78);
    outln(Style.Gold("  *** EMERGENCY HOME-DEFENSE MILITIA CALL-UP ***"));
    outf("  %s (%s troops) is attempting to %s (your regular home garrison: %s troops).\n",
         atk->Name, FormatComma(ev.AttackerTroops), FormatObjective(camp->Objective), FormatComma(ev.DefenderTroops));
    printAway();
    {
        Nation *p = World->Nations.get(World->PlayerID);
        if (p->Provinces <= 1) {
            outln(Style.Red(sfmt("  %s alone remains to us; should the enemy prevail here, the realm falls.", p->Capital)));
        }
    }
    {
        Str sick = ev.SickWords();
        if (!sempty(sick)) {
            outln(scat(" ", sick));
        }
    }
    outf("  Militia Capacity: %s\n", cap.Summary);
    if (Verbose) {
        outln(Style.Dim("  - Active for 1 year only (surviving militiamen return home at year's end; must re-raise next year if needed)."));
        outln(Style.Dim("  - High morale (always exceeds the invader's), but lower training/skill and limited to irregular tactics (Skirmish / Local Ambush)."));
        outln(Style.Dim("  - Drawn directly from your free civilian population: militia losses reduce your populace and mobilization disrupts harvests."));
    }
    Str raw = slower(Ask(sfmt(
        "Raise emergency home militia? (y = max %s / n = none / or number 200-%s): ",
        FormatComma(cap.MaxTroops), FormatComma(cap.MaxTroops))));
    if (seq(raw, "y") || seq(raw, "yes")) {
        return cap.MaxTroops;
    } else if (seq(raw, "") || seq(raw, "n") || seq(raw, "no") || seq(raw, "0") || seq(raw, "q")) {
        return 0;
    } else {
        Int n;
        if (atoiStrict(raw, &n) && n >= 200) {
            return imin(n, cap.MaxTroops);
        }
        return 0;
    }
}

bool CLI::PromptVisitBattlefield(BattleEvent ev, Campaign *camp) {
    Nation *p = World->Nations.get(World->PlayerID);
    hr("*", 78);
    Str header = "  URGENT MILITARY DISPATCH — COMPLICATED CONFRONTATION!";
    if (ev.IsSurpriseAttack) {
        header = "  SURPRISE ATTACK — COMPLICATED CONFRONTATION!";
    }
    outln(Style.Red(header));
    outf("  %s\n", ev.Description);
    if (seq(ev.PlayerSide, "defender") && !ev.IsMeetingEngagement) {
        printAway();
    }
    {
        Str sick = ev.SickWords();
        if (!sempty(sick)) {
            outln(scat(" ", sick));
        }
    }
    if (camp->SickThisYear > 0 && seq(camp->AttackerID, p->ID)) {
        outf("  Sickness in the camp had already killed %s of our soldiers.\n", FormatComma(camp->SickThisYear));
    }
    outf("  You are currently in %s. If you ride/sail out to visit the battlefield:\n"
         "    - You will MISS decision-making for Round 1 (Gen. %s directs Round 1).\n"
         "    - You will take personal tactical command from Round 2 onward!\n",
         p->Capital, p->General.Name);
    if (camp->DistanceYears >= 2 && seq(ev.PlayerSide, "attacker")) {
        outln(Style.Gold(sfmt(
            "    - Warning: This front is a year's march away. Visiting means %s will run %s next spring while you travel home!",
            p->Deputy.Titled(), p->Capital)));
    }
    return seq(slower(Ask("Ride out to visit the battlefield? (y/n): ")), "y");
}

bool CLI::PromptPostVisitStay(Campaign *camp) {
    (void)camp;
    return seq(slower(Ask("Stay in the field with the army into next season? (y = stay / n = begin journey home): ")), "y");
}

Str CLI::PromptBattleTactic(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, List<BattleRoundReport> prevReports) {
    hr("-", 78);
    if (prevReports.len() > 0) {
        outln(Style.Dim(scat("  Previous: ", prevReports[prevReports.len() - 1].Narrative)));
    }
    Str myExtra = "";
    if (me.FastCavalry > 0) {
        myExtra = scat(myExtra, sfmt(" | Cav %s", FormatComma(me.FastCavalry)));
    }
    if (me.Chariots > 0) {
        myExtra = scat(myExtra, sfmt(" | Chariots %ld", me.Chariots));
    }
    if (me.Cohesion > 0 && me.Cohesion < 85.0) {
        myExtra = scat(myExtra, sfmt(" | Cohesion %.0f", me.Cohesion));
    }
    if (me.Fatigue >= 25.0) {
        myExtra = scat(myExtra, sfmt(" | Fatigue %.0f", me.Fatigue));
    }
    if (me.Fleet > 0) {
        myExtra = scat(myExtra, sfmt(" | Ships %ld", me.Fleet));
    }
    if (me.Fortifications > 0) {
        myExtra = scat(myExtra, sfmt(" | Forts %.0f", me.Fortifications));
    }
    Str foeExtra = "";
    if (enemy.FastCavalry > 0) {
        foeExtra = scat(foeExtra, sfmt(" | Cav %s", FormatComma(enemy.FastCavalry)));
    }
    if (enemy.Chariots > 0) {
        foeExtra = scat(foeExtra, sfmt(" | Chariots %ld", enemy.Chariots));
    }
    if (enemy.Cohesion > 0 && enemy.Cohesion < 85.0) {
        foeExtra = scat(foeExtra, sfmt(" | Cohesion %.0f", enemy.Cohesion));
    }
    if (enemy.Fatigue >= 25.0) {
        foeExtra = scat(foeExtra, sfmt(" | Fatigue %.0f", enemy.Fatigue));
    }
    if (enemy.Fleet > 0) {
        foeExtra = scat(foeExtra, sfmt(" | Ships %ld", enemy.Fleet));
    }
    if (enemy.Fortifications > 0) {
        foeExtra = scat(foeExtra, sfmt(" | Forts %.0f", enemy.Fortifications));
    }
    Str weatherHdr = "";
    if (!sempty(me.Weather) && !seq(me.Weather, "Normal")) {
        weatherHdr = sfmt(", Weather: %s", me.Weather);
    }
    Str myTroopTxt = scat(FormatComma(me.Troops), " troops");
    if (me.MilitiaTroops > 0) {
        myTroopTxt = sfmt("%s troops (%s reg + %s militia)", FormatComma(me.Troops), FormatComma(me.RegularTroops), FormatComma(me.MilitiaTroops));
    }
    Str foeTroopTxt = scat(FormatComma(enemy.Troops), " troops");
    if (enemy.MilitiaTroops > 0) {
        foeTroopTxt = sfmt("%s troops (%s reg + %s militia)", FormatComma(enemy.Troops), FormatComma(enemy.RegularTroops), FormatComma(enemy.MilitiaTroops));
    }
    outf("  %s (Terrain: %s%s)\n  YOUR HOST (%s):  %s | Train %.0f | Morale %.0f%s | Doctrine: %s\n  FOE HOST  (%s): %s | Train %.0f | Morale %.0f%s | Doctrine: %s\n",
         Style.Gold(sfmt("BATTLE COMMAND — ROUND %ld", roundNum)), supper(terrain), weatherHdr,
         me.Name, myTroopTxt, me.Training, me.Morale, myExtra, Doctrines(me.DoctrineID).ID,
         enemy.Name, foeTroopTxt, enemy.Training, enemy.Morale, foeExtra, Doctrines(enemy.DoctrineID).ID);

    const BattleSideState *sides[2];
    sides[0] = &me;
    sides[1] = &enemy;
    for (int si = 0; si < 2; si++) {
        const BattleSideState &side = *sides[si];
        if (side.Sick > 0) {
            outf("  Another %s of %s's soldiers lie sick and miss this round.\n", FormatComma(side.Sick), side.Name);
        }
    }
    if (me.Fortifications > 0 || me.MilitiaTroops > 0) { // walls or militia: a fight for the homeland
        printAway();
    }
    if (me.IsMilitiaForce()) {
        outln(Style.Gold("  [Militia-led host: skilled formations (Heavy Line, Shield Wall/Entrench, Flanking, Feigned Retreat) are unavailable.]"));
    }

    StrList tacKeys = AllowedTacticsForSide(me);
    Str recTac = "";
    Str adviceText = "";
    AdviseBattleTactic(me, enemy, terrain, roundNum, prevReports, &recTac, &adviceText);
    Int recNum = slIndex(tacKeys, recTac) + 1;
    if (recNum <= 0) {
        recNum = 1;
    }
    Str recName = Tactics(recTac).Name;
    Str adviceHdr = sfmt("Gen. %s (%s, Skill %ld/10) advises [%ld] %s:", me.CommanderName, me.CommanderTrait, me.CommanderSkill, recNum, recName);
    outf("  %s\n    \"%s\"\n", Style.Cyan(adviceHdr), adviceText);

    for (int i = 0; i < tacKeys.len(); i++) {
        Str k = tacKeys[i];
        const TacticMeta &meta = Tactics(k);
        Str recTag = "";
        if (seq(k, recTac)) {
            recTag = Style.Cyan(" [advised]");
        }
        if (Verbose) {
            outf("  [%d] %s — %s%s\n", i + 1, Style.Bold(sfmt("%-30s", meta.Name)), meta.Desc, recTag);
            if (!sempty(meta.Hint)) {
                outln(Style.Dim(sfmt("      (%s)", meta.Hint)));
            }
        } else {
            outf("  [%d] %s (%s)%s\n", i + 1, Style.Bold(meta.Name), meta.Hint, recTag);
        }
    }

    // The tactic returned is one of tacKeys' items: a string from the game's tables, never a
    // temporary.
    for (;;) {
        Str raw = Ask(sfmt("Choose Round %ld tactic (1-%d): ", roundNum, tacKeys.len()));
        if (seq(slower(raw), "q")) {
            return tacKeys[0];
        }
        Int idx;
        if (atoiStrict(raw, &idx) && idx >= 1 && idx <= tacKeys.len()) {
            return tacKeys[(int)idx - 1];
        }
        outln("Enter a valid tactic number.");
    }
}

// ---------------------------------------------------------------------------
// Reports, Ledger, Save/Load, Endgame
// ---------------------------------------------------------------------------

void CLI::printYearSummary(YearSummary s, Story *story) {
    int i;
    hr("=", 78);
    outln(Style.Gold(sfmt("  CHRONICLE OF YEAR %ld — CONSEQUENCES", s.Year)));
    outln(scat("  ", Style.Bold(story->Headline)));
    hr("-", 78);
    outln("  How the realm changed this year:");
    for (i = 0; i < story->Deltas.len(); i++) {
        TmpScope rowScope;
        const Delta &d = story->Deltas[i];
        outln(toned(d.Tone, sfmt("   * %s: %s to %s", d.Label, d.Before, d.After)));
    }
    if (!sempty(s.ClimateAnnouncement)) {
        outln(Style.Cyan(scat("  CLIMATE: ", s.ClimateAnnouncement)));
    }
    StrList preBattleNotes, postBattleNotes;
    for (i = 0; i < s.PlayerNotes.len(); i++) {
        Str line = s.PlayerNotes[i];
        if (scontains(line, "dispatched ") || scontains(line, "WAR DECLARED") ||
            scontains(line, "SURPRISE ATTACK") || scontains(line, "ALLIANCE HONORED") ||
            scontains(line, "ALLIANCE BROKEN") || scontains(line, "ALLIANCE UNDERMINED") ||
            scontains(line, "PASSAGE GRANTED") || scontains(line, "PASSAGE DENIED") ||
            scontains(line, "PASSAGE BLOCKED") || scontains(line, "PASSAGE FORCED") ||
            scontains(line, "secured passage")) {
            preBattleNotes.push(line);
        } else {
            postBattleNotes.push(line);
        }
    }
    if (preBattleNotes.len() > 0) {
        outln(scat("\n  ", Style.Bold("WAR & MARCH DISPATCHES:")));
        for (i = 0; i < preBattleNotes.len(); i++) {
            Str line = preBattleNotes[i];
            if (scontains(line, "WAR DECLARED") || scontains(line, "SURPRISE ATTACK") || scontains(line, "PASSAGE FORCED") || scontains(line, "ALLIANCE BROKEN")) {
                outf("   * %s\n", Style.Red(line));
            } else if (scontains(line, "ALLIANCE HONORED") || scontains(line, "PASSAGE BLOCKED")) {
                outf("   * %s\n", Style.Green(line));
            } else {
                outf("   * %s\n", line);
            }
        }
    }
    for (i = 0; i < s.BattleResults.len(); i++) {
        TmpScope brScope;
        const BattleResult &br = s.BattleResults[i];
        if (seq(World->PlayerID, br.AttackerID) || seq(World->PlayerID, br.DefenderID)) {
            Str atkName = World->Nations.get(br.AttackerID)->ShortName;
            Str defName = World->Nations.get(br.DefenderID)->ShortName;
            Str bTitle = "";
            if (br.IsMeetingEngagement) {
                Str foeName = defName;
                if (seq(br.DefenderID, World->PlayerID)) {
                    foeName = atkName;
                }
                bTitle = sfmt("BATTLE REPORT — MEETING ENGAGEMENT VS %s (%s)", supper(foeName), supper(br.Terrain));
            } else if (seq(br.AttackerID, World->PlayerID)) {
                bTitle = sfmt("BATTLE REPORT — OFFENSIVE IN %s (%s)", supper(defName), supper(br.Terrain));
            } else {
                bTitle = sfmt("BATTLE REPORT — HOME DEFENSE VS %s (%s)", supper(atkName), supper(br.Terrain));
            }
            outln(scat("\n  ", Style.Bold(bTitle)));
            if (!sempty(br.ModifiersSummary)) {
                outln(scat("   ", Style.Dim(br.ModifiersSummary)));
            }
            if (!sempty(br.NavalReport)) {
                outln(scat("   ", Style.Cyan(br.NavalReport)));
            }
            if (Verbose) {
                for (int j = 0; j < br.RoundReports.len(); j++) {
                    const BattleRoundReport &rr = br.RoundReports[j];
                    outln(scat("   ", rr.Narrative));
                }
            }
            outln(scat("   ", Style.Gold(br.Summary)));
            if (Verbose) {
                Str words = "";
                if (ResultWords(World, br, &words)) {
                    describe(words);
                }
            }
        }
    }
    if (s.BattleNotes.len() > 0) {
        outln(scat("\n  ", Style.Bold("CAMPAIGN OUTCOMES:")));
        for (i = 0; i < s.BattleNotes.len(); i++) {
            Str line = s.BattleNotes[i];
            if (scontains(line, "TEMPLE RAIDED!")) {
                outf("   * %s\n", Style.Gold(line));
            } else {
                outf("   * %s\n", line);
            }
        }
    }
    if (postBattleNotes.len() > 0) {
        outln(scat("\n  ", Style.Bold("REALM DEVELOPMENTS:")));
        StrList redKeys = strList("CRISIS", "SEVERE DECLINE", "CATABOLIC", "FAMINE", "PLAGUE", "SICKNESS", "UPRISING", "EMPTY", "RELIGIOUS DISCORD", "CAPTIVE PRIESTS", (Str)0);
        StrList goldKeys = strList("PRIESTHOOD APPEAL", "SACRED MANDATE", "Priest-scholar friction", (Str)0);
        for (i = 0; i < postBattleNotes.len(); i++) {
            Str line = postBattleNotes[i];
            Str styled = line;
            bool isStyled = false;
            int k;
            for (k = 0; k < redKeys.len(); k++) {
                if (scontains(line, redKeys[k])) {
                    styled = Style.Red(line);
                    isStyled = true;
                    break;
                }
            }
            if (!isStyled) {
                for (k = 0; k < goldKeys.len(); k++) {
                    if (scontains(line, goldKeys[k])) {
                        styled = Style.Gold(line);
                        break;
                    }
                }
            }
            outf("   * %s\n", styled);
        }
    }
    bool hasPlayerEvents = !sempty(s.ClimateAnnouncement) || s.BattleNotes.len() > 0 || s.PlayerNotes.len() > 0;
    for (i = 0; i < s.BattleResults.len(); i++) {
        TmpScope brScope;
        const BattleResult &br = s.BattleResults[i];
        if (seq(World->PlayerID, br.AttackerID) || seq(World->PlayerID, br.DefenderID)) {
            hasPlayerEvents = true;
            break;
        }
    }
    if (!hasPlayerEvents && s.WorldNews.len() == 0) {
        outln(Style.Dim("  A calm, uneventful year passed across Kalyria."));
    } else if (!hasPlayerEvents) {
        outln(Style.Dim("  A quiet year at home."));
    }
    if (s.WorldNews.len() > 0) {
        outln(scat("\n  ", Style.Dim("NEWS FROM ACROSS KALYRIA:")));
        for (i = 0; i < s.WorldNews.len(); i++) {
            Str line = s.WorldNews[i];
            outln(Style.Dim(scat("   - ", line)));
        }
    }
    hr("=", 78);
    pause("");
}

void CLI::showLedger(WorldState *w, Nation *p) {
    int i;
    GreerState g = p->Greer;
    g.SyncWorks(p->ID);
    GrainBalance gb = EstimateGrainBalance(p, w, 1.0, -1.0);
    GreerBreakdown greerBD = EstimateGreerBreakdown(p, w, 1.0, -1.0);
    hr("=", 78);
    outln(Style.Gold(sfmt("  REALM & ECONOMIC LEDGER — %s (Year %ld)", supper(p->Name), w->Year)));
    hr("-", 78);
    real displayLedgerSurplus = g.LastSurplus;
    if (goAbs(displayLedgerSurplus) < 0.05) {
        displayLedgerSurplus = 0;
    }
    real displayGrainEstNet = gb.Net;
    if (goAbs(displayGrainEstNet) < 0.05) {
        displayGrainEstNet = 0;
    }
    Str harvestStr = sfmt("+%.1fk", gb.Harvest);
    Str tradeStr = sfmt("%+.1fk", gb.TradeInflow);
    Str needStr = sfmt("-%.1fk", gb.TotalNeed);
    Str netLedgerStr = sfmt("%+.1fk/yr", displayGrainEstNet);
    Str warHitStr = "0%";
    if (goRound(gb.WarDisruptionPct) >= 1) {
        warHitStr = sfmt("-%.0f%%", goRound(gb.WarDisruptionPct));
    }
    Str prisConsStr = "";
    if (gb.PrisonerNeed >= 0.05) {
        prisConsStr = sfmt(" | Prisoners -%.1fk", gb.PrisonerNeed);
    }
    Int heldMilL = 0;
    real heldCivL = 0;
    p->HeldPrisonerCounts(&heldMilL, &heldCivL);
    real pCoinL = 0, pGrainL = 0;
    p->PrisonerUpkeep(&pCoinL, &pGrainL);
    real forSlavesL = 0, restiveL = 0, eligSlavesL = 0;
    p->ForeignSlaveCounts(&forSlavesL, &restiveL, &eligSlavesL);
    MilitiaCapability provMilL = p->EstimateMilitiaCapability("conquer_border");
    MilitiaCapability capMilL = p->EstimateMilitiaCapability("besiege_capital");
    List<ProvinceSpec> provSpecs = w->ProvincesSpecControlledBy(p->ID);
    StrList provLabels;
    provLabels.grow(provSpecs.len());
    for (i = 0; i < provSpecs.len(); i++) {
        const ProvinceSpec &ps = provSpecs[i];
        provLabels.push(sfmt("%s (%s)", ps.Name, ProvinceKindLabel(ps.Kind)));
    }
    outf("  Provinces Held (%ld): %s\n", p->Provinces, sjoin(provLabels, ", "));

    // PORT-NOTE: the Go game calls a function literal in place among printf's arguments to make
    // the mounted-arms text; it is written out here, before the printing. It reads the realm
    // and changes nothing, so its place among the arguments does not matter.
    Str mountedStr = "";
    {
        StrList parts;
        if (p->FastCavalry > 0) {
            parts.push(sfmt("%s cav", FormatComma(p->FastCavalry)));
        }
        if (p->Chariots > 0) {
            parts.push(sfmt("%ld %s", p->Chariots, Pluralize(p->Chariots, "chariot", "chariots")));
        }
        if (parts.len() != 0) {
            mountedStr = scat(" | Mounted: ", sjoin(parts, ", "));
        }
    }

    // PORT-NOTE: the Go game prints the ledger with one printf; here it is five outf calls, cut
    // between lines, so that no one call comes near the 4096 bytes the formatter has room for.
    // The text and the order of the arguments are unchanged, and none of the functions called
    // among the arguments changes anything.
    outf(
        "  Ecological Base:\n"
        "    Soil Fertility: %5.1f/120  (regenerates slowly; eroded by large estates & overpopulation)\n"
        "    Forests/Timber: %5.1f/120  (drained by shipbuilding, cities & capital expansion)\n"
        "    Mine Reserves:  %5.1f/120  (non-renewable ore seams; lower reserves raise extraction cost)\n"
        "    Virgin Land:    %5.1f/100  (frontier topsoil buffer; helps soil recover)\n",
        g.SoilFertility, g.Forests, g.MineReserves, g.VirginLand);
    outf(
        "  Food & Grain Balance (Est. Annual at Normal Weather):\n"
        "    Domestic Harvest:   %7s  (farmers + slaves, Soil %.0f, Agronomy Lv.%ld, War hit %s)\n"
        "    Trade & Sea Food:   %7s  (Trade Pacts %+.1fk [%+.0f coin] + Fisheries +%.1fk)\n"
        "    Consumption:        %7s  (Population -%.1fk | Army Rations -%.1fk%s)\n"
        "    Estimated Net:      %10s  (Granaries: %.0f/%.0fk; %ld dedicated storehouses)\n",
        harvestStr, g.SoilFertility, p->Tech.Agronomy, warHitStr,
        tradeStr, gb.TradePactsGrain, gb.TradePactsCoin, gb.Fisheries,
        needStr, gb.PopNeed, gb.ArmyNeed, prisConsStr,
        netLedgerStr, p->GrainStores, p->GranaryCapacity(), p->Granaries);
    outf(
        "  Civic Infrastructure & Maintenance:\n"
        "    Active Capital:         %6.1f  | Ruined / Neglected: %6.1f\n"
        "    Public Works Networks:  Roads %.1f | Canals %.1f | Aqueducts %.1f (%.0f%% urban water) | Harbors %.1f | Focus: %s\n"
        "    Est. Production:        %6.1f  (Agrarian %.1f | Craft %.1f | Capital %.1f | Trade %.1f; Stab x%.2f)\n"
        "    Est. Maintenance:       %6.1f  (Base Cap %.1f | Complexity Drag %.1f | Pop Strain %.1f | Military %.1f; Depletion +%.0f%%)\n"
        "    Last Year Actual:       Output %5.1f vs Maint %5.1f (%+5.1f) | Crisis Streak: %ld | Decline Stage: %ld\n",
        g.Capital, g.Waste,
        g.Roads, g.Canals, g.Aqueducts, AqueductCoverage(p) * 100, g.Harbors, p->Policy.WorksFocus,
        greerBD.Production, greerBD.OutAgrarian, greerBD.OutCraft, greerBD.OutCapital, greerBD.OutTrade, greerBD.StabMult,
        greerBD.Maintenance, greerBD.MaintBase, greerBD.MaintComplexity, greerBD.MaintPopStrain, greerBD.MaintMilitary, greerBD.DepletionOverheadPct,
        g.LastProduction, g.LastMaintenance, displayLedgerSurplus, g.CrisisStreak, g.CollapseStage);
    outf(
        "  Demographics, Military Service & Social Structure:\n"
        "    Smallholders: %s | Urban Free: %s | Slaves: %s (%.1f%%; Foreign Slaves: %.1fk, Restive: %.1fk, Elig. Free: %.1fk)\n"
        "    Last Year Vital Stats:  Births +%.1fk | Deaths -%.1fk | Assimilation Unrest: %.1f\n"
        "    Military Service:       %s (%s short-term, %s career | Avg %.1f yrs, Vet +%.0f%% | Sustainable ~%s)%s\n",
        FormatPopK(p->Smallholders), FormatPopK(p->UrbanFree), FormatPopK(p->Slaves), p->SlaveRatio() * 100, forSlavesL, restiveL, eligSlavesL,
        p->LastBirthsK, p->LastDeathsK, p->AssimilationUnrest,
        p->ServiceTerm, FormatComma(p->ShortTermTroopCount()), FormatComma(p->CareerTroopCount()),
        p->AverageServiceYears(), p->VeteranCombatBonus() * 100, FormatComma(p->SustainableTroops(w)),
        mountedStr);
    outf(
        "    Home Militia Capacity:  Province max %s / Capital max %s (%.0f%% pop cap | Train %.0f, Eff %.0f%% | Active: %s)\n"
        "    Last Year Mustering:    %s short-term mustered out | %s career veterans retired\n"
        "    Held Prisoner Camps:    %s soldiers & %.1fk civ (Upkeep %.0f %s & %.1fk grain/yr; Policy: %s)\n"
        "    Religion & Temples:     %s (%s) | Inf %.0f, Sat %.0f | Temples %.0f, Wealth %.0f (+%.1f/yr offerings)\n"
        "    Large-Estate Land Share: %.1f%% | Economy Monetized: %.1f%% | Coin Purity: %.0f%%\n\n",
        FormatComma(provMilL.MaxTroops), FormatComma(capMilL.MaxTroops), provMilL.MaxPopFraction * 100, provMilL.Training, provMilL.Effectiveness * 100, FormatComma(p->MilitiaTroops),
        FormatComma(p->LastShortTermMustered), FormatComma(p->LastCareerRetired),
        FormatComma(heldMilL), heldCivL, pCoinL, p->CurrencyName, pGrainL, p->Policy.CaptivePolicy,
        p->Religion.PriesthoodName, p->Religion.FormatFaithSummary(), p->Religion.PriesthoodInfluence, p->Religion.PriesthoodSatisfaction, p->Religion.TempleNetwork, p->Religion.TempleWealth, p->Religion.LastPopularOfferings,
        p->EstateShare * 100, p->Monetization * 100, p->CoinPurity * 100);

    StrList prisonerLines;
    StrList ids = w->OrderedNationIDs();
    for (i = 0; i < ids.len(); i++) {
        Str otherID = ids[i];
        Nation *other = w->Nations.get(otherID);
        if (seq(otherID, p->ID)) {
            continue;
        }
        Int pm = w->GetMilitaryPrisoners(p->ID, otherID);
        Int tm = w->GetMilitaryPrisoners(otherID, p->ID);
        real pc = w->GetCivilianCaptives(p->ID, otherID);
        real tc = w->GetCivilianCaptives(otherID, p->ID);
        Int pp = w->GetCapturedPriests(p->ID, otherID);
        Int tp = w->GetCapturedPriests(otherID, p->ID);
        if ((pm + tm + pp + tp) > 0 || (pc + tc) > 0.01) {
            Str pExtra = "", tExtra = "";
            if (pp > 0 || tp > 0) {
                pExtra = sfmt(" & %ld %s", pp, Pluralize(pp, "priest", "priests"));
                tExtra = sfmt(" & %ld %s", tp, Pluralize(tp, "priest", "priests"));
            }
            prisonerLines.push(sfmt(
                "    %-13s: You hold %s soldiers, %.1fk civ%s | They hold %s soldiers, %.1fk civ%s",
                other->ShortName, FormatComma(pm), pc, pExtra, FormatComma(tm), tc, tExtra));
        }
    }
    if (prisonerLines.len() > 0) {
        outln(scat("  War Captives (Prisoners & Enslaved):\n", sjoin(prisonerLines, "\n")));
    }
    outln("  Recent Historical Chronicle:");
    Int start = imax(0, w->Chronicle.len() - 8);
    for (i = (int)start; i < w->Chronicle.len(); i++) {
        Str entry = w->Chronicle[i];
        outf("    • %s\n", entry);
    }
    hr("-", 78);
    pause("");
}

// showChronicle reads out the whole chronicle, oldest entry first, so that the latest ends the page.
void CLI::showChronicle(WorldState *w) {
    hr("=", 78);
    outln(Style.Gold(sfmt("  THE CHRONICLE OF %s", supper(w->Nations.get(w->PlayerID)->ShortName))));
    hr("-", 78);
    // PORT-NOTE: the Go game cleans the whole chronicle into a list (chronicle.CleanEntries) and
    // then prints the list. The chronicle can hold 2000 entries, so here each entry is cleaned
    // (CleanEntry, the body of CleanEntries' loop) and printed in turn, without the list.
    // CleanEntries gives one line for each entry, so the list is empty exactly when the
    // chronicle is. Each cleaned line is freed once printed.
    if (w->Chronicle.len() == 0) {
        outln(Style.Dim("  Nothing is yet inscribed; the chronicle receives its first entry when Year 1 closes."));
    }
    for (int i = 0; i < w->Chronicle.len(); i++) {
        TmpScope scope;
        Str entry = CleanEntry(w->Chronicle[i]);
        outln(scat("  ", entry));
    }
    hr("-", 78);
    pause("");
}

bool CLI::saveOrLoadSubmenu(WorldState *w) {
    Str sub = Ask("  [1] Save Game  [2] Load Game  [0] Cancel: ");
    if (seq(sub, "1")) {
        saveMenu(w);
        return false;
    }
    if (seq(sub, "2")) {
        return loadMenu();
    }
    return false;
}

// PORT-NOTE: the static functions that follow (isPathSep, baseName, makeOneDir, makeDir,
// listDir) stand in for Go's library: filepath.Base, os.MkdirAll and os.ReadDir.

LOCAL bool isPathSep(char ch) { return ch == '/' || ch == '\\'; }

// baseName is filepath.Base: the last element of a path, with any trailing separators dropped
// first; "." for an empty path and "/" for one that is all separators. Both '/' and '\\' part
// the elements, as they do in a DOS path.
LOCAL Str baseName(Str s) {
    if (sempty(s)) {
        return ".";
    }
    int end = slen(s);
    while (end > 0 && isPathSep(s[end - 1])) {
        end--;
    }
    int from = end;
    while (from > 0 && !isPathSep(s[from - 1])) {
        from--;
    }
    if (from == end) {
        return "/";
    }
    return ssub(s, from, end);
}

LOCAL void makeOneDir(Str path) {
#if defined(__WATCOMC__) || defined(__TURBOC__)
    mkdir(path);
#else
    mkdir(path, 0755);
#endif
}

// makeDir is os.MkdirAll(dir, 0o755) with its error ignored, as the Go game ignores it: it
// makes dir and any directory above it that is missing.
LOCAL void makeDir(Str dir) {
    int n = slen(dir);
    if (n == 0) {
        return;
    }
    for (int i = 1; i < n; i++) {
        if (isPathSep(dir[i]) && !isPathSep(dir[i - 1])) {
            makeOneDir(ssub(dir, 0, i));
        }
    }
    makeOneDir(dir);
}

// listDir is os.ReadDir(dir) less the directories: it adds to names the name of every entry of
// dir that is not itself a directory, sorted by byte order as os.ReadDir sorts them. It
// returns false where os.ReadDir returns an error.
LOCAL bool listDir(Str dir, StrList *names) {
#if defined(__TURBOC__)
    DIR *d = opendir((char *)dir);
#else
    DIR *d = opendir(dir);
#endif
    if (d == 0) {
        return false;
    }
    for (;;) {
        struct dirent *e = readdir(d);
        if (e == 0) {
            break;
        }
        if (seq(e->d_name, ".") || seq(e->d_name, "..")) {
            continue;
        }
#if defined(__WATCOMC__)
        if ((e->d_attr & _A_SUBDIR) != 0) {
            continue;
        }
#elif defined(__TURBOC__)
        struct stat st;
        if (stat((char *)sfmt("%s/%s", dir, e->d_name), &st) == 0 && (st.st_mode & S_IFDIR) != 0) {
            continue;
        }
#else
        struct stat st;
        if (stat(sfmt("%s/%s", dir, e->d_name), &st) == 0 && S_ISDIR(st.st_mode)) {
            continue;
        }
#endif
        names->push(scat(e->d_name, "")); // a copy: readdir uses its buffer again
    }
    closedir(d);
    sortStrs(*names);
    return true;
}

void CLI::saveMenu(WorldState *w) {
    // PORT-NOTE: the name and its ending depend on the save format (see save.h): the Go game's
    // "<realm>_yr<year>.json", or a short name for DOS ending ".sav".
    Str defaultName = saveFileName(w);
    Str fname = Ask(sfmt("Save filename (Enter for %s; an existing save of that name is replaced): ", defaultName));
    if (sempty(fname)) {
        fname = defaultName;
    }
    fname = saveFileNameFrom(baseName(fname));
    Str err = "";
    Str path = SaveWorld(w, sfmt("%s/%s", SaveDir, fname), &err);
    if (!sempty(err)) {
        outln(Style.Red(sfmt("Failed to save chronicle: %s", err)));
        return;
    }
    outln(Style.Green(sfmt("Saved chronicle to %s", path)));
}

bool CLI::loadMenu() {
    int i;
    makeDir(SaveDir);
    // PORT-NOTE: listDir has already left out the directories, which the Go loop below skips
    // with e.IsDir().
    StrList entries;
    if (!listDir(SaveDir, &entries)) {
        outln(Style.Red(sfmt("No saved games found in %s.", SaveDir)));
        return false;
    }
    StrList files;
    for (i = 0; i < entries.len(); i++) {
        Str e = entries[i];
        // PORT-NOTE: DOS gives file names in capitals, so the ending is compared in small letters.
        if (shasSuffix(slower(e), SAVE_EXT)) {
            files.push(e);
        }
    }
    sortStrs(files);
    if (files.len() == 0) {
        outln(Style.Red(sfmt("No saved games found in %s.", SaveDir)));
        return false;
    }
    for (i = 0; i < files.len(); i++) {
        Str f = files[i];
        outf("  [%d] %s\n", i + 1, f);
    }
    Int idx = PickIndex("Select save number (or 0 to cancel): ", files.len());
    if (idx < 0) {
        return false;
    }
    Str chosen = files[(int)idx];
    Str err = "";
    WorldState *w = LoadWorld(sfmt("%s/%s", SaveDir, chosen), &err);
    if (!sempty(err)) {
        outln(Style.Red(sfmt("Could not load save file: %s", err)));
        return false;
    }
    setWorld(w);
    outln(Style.Green(sfmt("Loaded %s (Year %ld).", chosen, World->Year)));
    return true;
}

// printEndgameChronicle writes the closing page: the verdict, the realm then and now, and what the
// chronicle remembers.
void CLI::printEndgameChronicle(WorldState *w) {
    int i;
    Nation *p = w->Nations.get(w->PlayerID);
    Epitaph *ep = BuildEpitaph(w, p);
    hr("=", 78);
    outln(Style.Gold(sfmt("  THE CHRONICLE CONCLUDES — YEAR %ld", ep->Year)));
    outln(scat("  ", Style.Bold(ep->Title)));
    hr("-", 78);
    outln(scat("  ", ep->Verdict));
    outln("\n  At your accession and at the close:");
    for (i = 0; i < ep->Rows.len(); i++) {
        const EpitaphRow &r = ep->Rows[i];
        outf("   * %s: %s then, %s now\n", r.Label, r.Then, r.Now);
    }
    if (ep->Moments.len() > 0) {
        outln("\n  What the chronicle remembers:");
        for (i = 0; i < ep->Moments.len(); i++) {
            Str m = ep->Moments[i];
            outln(scat("   * ", m));
        }
    }
    hr("=", 78);
}

// PORT-NOTE: the key returned is the caller's own string (an option's key, or current), never
// a temporary made here.
Str CLI::pickOption(Str title, List<optionChoice> options, Str current) {
    outf("\n  Select %s:\n", title);
    for (int i = 0; i < options.len(); i++) {
        const optionChoice &opt = options[i];
        Str mark = "";
        if (seq(opt.key, current)) {
            mark = Style.Green(" (current)");
        }
        if (Verbose) {
            outf("  [%d] %s%s\n", i + 1, opt.desc, mark);
        } else {
            outf("  [%d] %s%s\n", i + 1, opt.key, mark);
        }
    }
    Int idx = PickIndex(sfmt("Choice (1-%d, Enter to keep): ", options.len()), options.len());
    if (idx >= 0) {
        return options[(int)idx].key;
    }
    return current;
}

void CLI::printResult(bool ok, Str msg) {
    if (ok) {
        outln(Style.Green(msg));
    } else {
        outln(Style.Red(msg));
    }
}
