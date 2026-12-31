// cli_menus1.cpp - translation of the second part of internal/cli/cli.go (printBanner through
// menuReligion): the year's banner, the field camp and capital council menus, and the domestic,
// works, captives, technology and religion submenus.
#include "cli.h"

// PORT-NOTE: slices.Contains(w.TurnActionsUsed, key). A FixedVec<Str, N> has no text search, so
// this is the loop with seq that the README asks for, written once for this file.
LOCAL bool menus1_turnActionUsed(WorldState *w, Str key) {
    for (int i = 0; i < w->TurnActionsUsed.len(); i++) {
        if (seq(w->TurnActionsUsed[i], key)) {
            return true;
        }
    }
    return false;
}

void CLI::printBanner(WorldState *w, Nation *p) {
    hr("=", 78);
    GreerState g = p->Greer;
    StrList stageNames = strList(
        Style.Green("Prosperous / Stable"),
        Style.Gold("Overextended"),
        Style.Red("MAINTENANCE CRISIS"),
        Style.Red("IMPERIAL DECLINE I"),
        Style.Red("IMPERIAL DECLINE II"),
        Style.Red("DEEP CONTRACTION"),
        (Str)0);
    Str stageTxt = stageNames[(int)imin(g.CollapseStage, stageNames.len() - 1)];

    Str locTxt = "";
    if (seq(p->RulerLocation, "capital")) {
        locTxt = Style.Green(sfmt("In Capital (%s)", p->Capital));
    } else if (seq(p->RulerLocation, "returning")) {
        locTxt = Style.Gold("On Return Road to Capital (Deputy Governing)");
    } else {
        locTxt = Style.Red(sfmt("On Campaign [%s] (Deputy Governing %s)", p->RulerLocation, p->Capital));
    }

    outf("  %s | %s | Climate: %s | Weather: %s\n",
        Style.Gold(sfmt("YEAR %ld", w->Year)), Style.Bold(p->Name), Style.Cyan(w->ClimatePhase), p->LastWeather);
    outf("  Ruler: %s\n", locTxt);

    real displayGrainNet = p->LastGrainNet;
    if (goAbs(displayGrainNet) <= 0.5) { // half rounds to zero, and would show as "-0"
        displayGrainNet = 0;
    }
    real displayCoinNet = p->LastCoinNet;
    if (goAbs(displayCoinNet) <= 0.5) {
        displayCoinNet = 0;
    }
    Str grainStr = sfmt("%.0f/%.0fk (%+.0f/yr)", p->GrainStores, p->GranaryCapacity(), displayGrainNet);
    if (p->GrainStores < 25.0 || p->LastGrainNet < -5.0) {
        grainStr = Style.Red(grainStr);
    } else if (p->LastGrainNet < 0) {
        grainStr = Style.Gold(grainStr);
    }
    outf("  Treasury: %s (%+.0f/yr, Purity %.0f%%) | Grain: %s\n",
        Style.Gold(sfmt("%.0f %s", p->Treasury, p->CurrencyName)), displayCoinNet, p->CoinPurity * 100, grainStr);
    outf("  Pop: %s [Farmers %s | Urban %s | Slaves %s (%.0f%%)] | Estates: %.0f%% | Monetized: %.0f%%\n",
        FormatPopK(p->TotalPopulation()), FormatPopK(p->Smallholders), FormatPopK(p->UrbanFree), FormatPopK(p->Slaves), p->SlaveRatio() * 100, p->EstateShare * 100, p->Monetization * 100);
    real displaySurplus = g.LastSurplus;
    if (goAbs(displaySurplus) < 0.05) {
        displaySurplus = 0;
    }
    outf("  Civic Balance: Capital %.1f | Output %.1f vs Maint %.1f (%+.1f) -> %s\n",
        g.Capital, g.LastProduction, g.LastMaintenance, displaySurplus, stageTxt);
    outf("  Ecology: Soil %.0f | Forests %.0f | Mines %.0f | Stability %.0f | Slave Unrest %.0f | Prestige %.0f\n",
        g.SoilFertility, g.Forests, g.MineReserves, p->Stability, p->SlaveUnrest, p->Prestige);

    const MilitaryDoctrine &doc = Doctrines(p->DoctrineID);
    Str reformStr = "";
    if (!sempty(p->ReformTargetID)) {
        reformStr = sfmt(" [Reforming -> %s (%ldy)]", Doctrines(p->ReformTargetID).ID, p->ReformYearsLeft);
    }
    StrList enemies = w->EnemiesOf(p->ID);
    Str warStr = "";
    if (enemies.len() > 0) {
        StrList warNames;
        warNames.resize(enemies.len());
        for (int i = 0; i < enemies.len(); i++) {
            Str e = enemies[i];
            warNames[i] = w->Nations.get(e)->ShortName;
        }
        warStr = Style.Red(scat(" | AT WAR: ", sjoin(warNames, ", ")));
    }
    Str docShort = strimSpace(ssplit(doc.Name, "(")[0]);
    Str svcTag = "4yr";
    if (seq(p->ServiceTerm, "career")) {
        svcTag = "25yr";
    }
    Str vetTag = "";
    {
        real vb = p->VeteranCombatBonus();
        if (vb >= 0.01) {
            vetTag = sfmt(", Vet +%.0f%%", vb * 100);
        }
    }
    outf("  Military: %s troops (%s, Train %.0f%s) | %ld %s | Forts %.0f | %s%s%s\n",
        FormatComma(p->StandingTroops), svcTag, p->ArmyTraining, vetTag, p->Fleet, Pluralize(p->Fleet, "ship", "ships"), p->Fortifications, docShort, reformStr, warStr);
    if (p->MilitiaTroops > 0) {
        outln(Style.Green(sfmt("  Home Militia Active: %s (1-year emergency defense; stands down at year's end)", FormatComma(p->MilitiaTroops))));
    }
    Int heldMil = 0;
    real heldCiv = 0;
    p->HeldPrisonerCounts(&heldMil, &heldCiv);
    if (heldMil > 0 || heldCiv > 0.01) {
        real pCoin = 0;
        real pGrain = 0;
        p->PrisonerUpkeep(&pCoin, &pGrain);
        outln(Style.Dim(sfmt("  Held Prisoners: %s soldiers & %.1fk civ (Upkeep: %.0f %s & %.1fk grain/yr; Policy: %s)",
            FormatComma(heldMil), heldCiv, pCoin, p->CurrencyName, pGrain, p->Policy.CaptivePolicy)));
    }
    if (HasReligion(p->Religion.StateReligionID)) {
        const ReligionSpec &relSpec = Religions(p->Religion.StateReligionID);
        Str reqTag = "";
        if (p->Religion.PendingRequest != 0) {
            reqTag = scat(" ", Style.Gold("[PRIESTHOOD APPEAL PENDING]"));
        }
        outf("  Religion: %s (%.0f%%) | Priesthood Inf %.0f, Sat %.0f | Temples %.0f (Wealth %.0f)%s\n",
            relSpec.ShortName, p->Religion.StateFaithShare() * 100, p->Religion.PriesthoodInfluence,
            p->Religion.PriesthoodSatisfaction, p->Religion.TempleNetwork, p->Religion.TempleWealth, reqTag);
    }
    hr("-", 78);
}

// ---------------------------------------------------------------------------
// Capital Council Menu vs Field Camp Menu
// ---------------------------------------------------------------------------

// The closure printReturnMenu of fieldCampMenu.
LOCAL void fieldCampMenu_printReturnMenu(CLI *c) {
    c->outln("  You are traveling back toward your capital. Your deputy manages domestic affairs this year.");
    c->outln("  [1] View Reference Map");
    c->outln("  [2] View Realm & Economic Ledger");
    c->outln("  [0] Continue March Home & Advance Year");
    c->outln("  [3] Read the Chronicle");
    c->outln("  [7] Save / Load Game");
    c->outln("  [t] Return to the Title Screen");
    c->outln("  [q] Quit Game");
}

// The closure printCampMenu of fieldCampMenu.
LOCAL void fieldCampMenu_printCampMenu(CLI *c, Nation *p, Campaign *camp, Nation *dfn) {
    real supLevel = camp->SupplyLevel;
    if (supLevel <= 0) {
        supLevel = 100.0;
    }
    Str supMode = camp->SupplyMode;
    if (!seq(supMode, "depot") && !seq(supMode, "forage")) {
        supMode = "depot";
    }
    Str mountedCamp = "";
    if (camp->CavalryCommitted > 0) {
        mountedCamp = scat(mountedCamp, sfmt(", %s cav", FormatComma(camp->CavalryCommitted)));
    }
    if (camp->ChariotsCommitted > 0) {
        mountedCamp = scat(mountedCamp, sfmt(", %ld %s", camp->ChariotsCommitted, Pluralize(camp->ChariotsCommitted, "chariot", "chariots")));
    }
    c->outf("  Active Campaign %s: %s troops%s vs %s (%s, progress %.0f%%, Supply %.0f%% [%s]).\n",
        camp->ID, FormatComma(camp->TroopsCommitted), mountedCamp, dfn->ShortName, FormatObjective(camp->Objective), camp->Progress, supLevel, supMode);
    c->outln("  [1] Stay with the Army & Press the Campaign (you command Round 1 of battles)");
    c->outf("  [2] Ride Home to %s (leave army to %s; govern directly next year)\n", p->Capital, camp->GeneralName);
    c->outln("  [3] Recall Entire Campaign & March Home");
    c->outln("  [s] Set Provisions Stance (Depot Wagons vs Forage Countryside)");
    c->outln("  [4] View Reference Map");
    c->outln("  [5] View Realm & Economic Ledger");
    c->outln("  [6] Read the Chronicle");
    c->outln("  [7] Save / Load Game");
    c->outln("  [t] Return to the Title Screen");
    c->outln("  [q] Quit Game");
}

// fieldCampMenu takes the orders of a ruler away from the capital. It returns "advance", "reload" after
// a save was loaded, "title" or "quit".
Str CLI::fieldCampMenu(WorldState *w, Nation *p) {
    Campaign *camp = 0;
    for (int i = 0; i < w->Campaigns.len(); i++) {
        Campaign *cp = w->Campaigns[i];
        if (seq(cp->ID, p->RulerLocation)) {
            camp = cp;
            break;
        }
    }
    outln(scat("\n  ", Style.Gold("FIELD CAMP ORDERS (You are away from the capital)")));
    if (camp == 0) {
        fieldCampMenu_printReturnMenu(this);
        for (;;) {
            TmpScope scope;
            Str choice = slower(Ask("Return march choice: "));
            if (seq(choice, "0") || seq(choice, "")) {
                return "advance";
            } else if (seq(choice, "1")) {
                outln(RenderASCIIMap(w));
                fieldCampMenu_printReturnMenu(this);
            } else if (seq(choice, "2")) {
                showLedger(w, p);
                fieldCampMenu_printReturnMenu(this);
            } else if (seq(choice, "3")) {
                showChronicle(w);
                fieldCampMenu_printReturnMenu(this);
            } else if (seq(choice, "7")) {
                if (saveOrLoadSubmenu(w)) {
                    return "reload";
                }
                fieldCampMenu_printReturnMenu(this);
            } else if (seq(choice, "q") || seq(choice, "t")) {
                return leave(w, choice);
            }
        }
    }

    Nation *dfn = w->Nations.get(camp->DefenderID);
    fieldCampMenu_printCampMenu(this, p, camp, dfn);
    for (;;) {
        TmpScope scope;
        Str choice = slower(Ask("Camp choice: "));
        if (seq(choice, "1") || seq(choice, "")) {
            return "advance";
        } else if (seq(choice, "2")) {
            camp->RulerPresent = false;
            if (camp->DistanceYears <= 1) {
                p->RulerLocation = "capital";
            } else {
                p->RulerLocation = "returning";
            }
            outln(Style.Green(sfmt("You hand field command to %s and ride for %s.", camp->GeneralName, p->Capital)));
            return "advance";
        } else if (seq(choice, "3")) {
            w->RecallCampaign(camp);
            if (camp->DistanceYears <= 1) {
                p->RulerLocation = "capital";
            } else {
                p->RulerLocation = "returning";
            }
            outln(Style.Gold("Bugles sound the recall! The host turns homeward."));
            return "advance";
        } else if (seq(choice, "b")) {
            OkMsg res = BreakNavalBlockade(p, w);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "s")) {
            Str curMode = camp->SupplyMode;
            if (!seq(curMode, "depot") && !seq(curMode, "forage")) {
                curMode = "depot";
            }
            List<optionChoice> options;
            options.push(optionChoice("depot", "Depot Wagons & Transports — draw rations and silver from home magazines for steady campaigning and faster sieges."));
            options.push(optionChoice("forage", "Forage Countryside — live off enemy fields to spare home grain and silver, slowing sieges, raising camp sickness, and ravaging enemy soil."));
            Str chosen = pickOption("Campaign Supply Stance", options, curMode);
            OkMsg res = SetCampaignSupplyMode(w, camp->ID, chosen);
            printResult(res.ok, res.msg);
            fieldCampMenu_printCampMenu(this, p, camp, dfn);
        } else if (seq(choice, "4")) {
            outln(RenderASCIIMap(w));
            fieldCampMenu_printCampMenu(this, p, camp, dfn);
        } else if (seq(choice, "5")) {
            showLedger(w, p);
            fieldCampMenu_printCampMenu(this, p, camp, dfn);
        } else if (seq(choice, "6")) {
            showChronicle(w);
            fieldCampMenu_printCampMenu(this, p, camp, dfn);
        } else if (seq(choice, "7")) {
            if (saveOrLoadSubmenu(w)) {
                return "reload";
            }
            fieldCampMenu_printCampMenu(this, p, camp, dfn);
        } else if (seq(choice, "q") || seq(choice, "t")) {
            return leave(w, choice);
        }
    }
}

// leave offers to save and says where the player goes: "title" for t, "quit" for anything else.
Str CLI::leave(WorldState *w, Str choice) {
    Str question = "Save before quitting? (y/n): ";
    if (seq(choice, "t")) {
        question = "Save before leaving for the title screen? (y/n): ";
    }
    if (seq(slower(Ask(question)), "y")) {
        saveMenu(w);
    }
    if (seq(choice, "t")) {
        return "title";
    }
    return "quit";
}

// capitalCouncilMenu takes the year's orders. It returns the same words as fieldCampMenu.
Str CLI::capitalCouncilMenu(WorldState *w, Nation *p) {
    for (;;) {
        TmpScope scope;
        Str relTag = "";
        if (p->Religion.PendingRequest != 0) {
            relTag = scat(relTag, scat(" ", Style.Gold("[REQUEST PENDING]")));
        }
        {
            Int captiveP = w->TotalCapturedPriestsOf(p->ID);
            if (captiveP > 0) {
                relTag = scat(relTag, scat(" ", Style.Red(sfmt("[%ld %s CAPTIVE]", captiveP, supper(Pluralize(captiveP, "priest", "priests"))))));
            }
        }
        // PORT-NOTE: Go joins these pieces with +; here they are joined by sfmt, the unbroken runs
        // of literals being written as adjacent literals.
        outln(sfmt("%s%s%s%s%s",
            "\n  ", Style.Bold("ANNUAL COUNCIL MENU"),
            "\n"
            "  [1] Domestic Policy & Civic Stewardship (Taxes, Land, Infrastructure, Slavery, Coin)\n"
            "  [2] Technology & Invention Patronage\n"
            "  [3] Military, Fleet, Campaigns & Doctrine Reform\n"
            "  [4] Diplomacy & Foreign Realms\n"
            "  [5] View Reference Map (ASCII & SVG)\n"
            "  [6] Detailed Realm & Economic Ledger\n"
            "  [7] Save / Load Game\n"
            "  [8] Religion, Temples & Priesthood",
            relTag,
#if defined(KALYRIA_CHECK)
            "\n"
            "  [9] Read the Chronicle\n"
            "  [b] Hear the Spring Briefing Again\n"
            "  [c] Look Out Over the City\n"
            "  [0] End Year & Play Out Consequences\n"
            "  [t] Return to the Title Screen\n"
            "  [q] Quit Game"));
#else
            "\n"
            "  [9] Read the Chronicle\n"
            "  [b] Hear the Spring Briefing Again\n"
            "  [c] Look Out Over the City\n"
            "  [v] Text Detail: Brief / Verbose\n"
            "  [0] End Year & Play Out Consequences\n"
            "  [t] Return to the Title Screen\n"
            "  [q] Quit Game"));
#endif
        Str choice = slower(Ask("Council order: "));
        if (seq(choice, "0")) {
            return "advance";
        } else if (seq(choice, "1")) {
            menuDomestic(w, p);
        } else if (seq(choice, "2")) {
            menuTech(p);
        } else if (seq(choice, "3")) {
            menuMilitary(w, p);
        } else if (seq(choice, "4")) {
            menuDiplomacy(w, p);
        } else if (seq(choice, "5")) {
            outln(RenderASCIIMap(w));
            // PORT-NOTE: the Go game also writes an SVG map here and says where it was saved; the
            // port has no SVG map, so both the call and its message are dropped.
        } else if (seq(choice, "6")) {
            showLedger(w, p);
        } else if (seq(choice, "7")) {
            if (saveOrLoadSubmenu(w)) {
                return "reload";
            }
        } else if (seq(choice, "8")) {
            menuReligion(w, p);
        } else if (seq(choice, "9")) {
            showChronicle(w);
        } else if (seq(choice, "b")) {
            printBriefing(w, p);
        } else if (seq(choice, "c")) {
            describe(CityWords(w, p));
#if !defined(KALYRIA_CHECK)
        } else if (seq(choice, "v")) {
            Verbose = !Verbose;
            printResult(true, sfmt("Text detail switched to %s.", Verbose ? "Verbose" : "Brief"));
#endif
        } else if (seq(choice, "q") || seq(choice, "t")) {
            return leave(w, choice);
        }
    }
}

// ---------------------------------------------------------------------------
// Submenus
// ---------------------------------------------------------------------------

// PORT-NOTE: Go declares the type optionChoice here; it is in cli.h, where pickOption's
// declaration needs it.

void CLI::menuDomestic(WorldState *w, Nation *p) {
    PolicyState *pol = &p->Policy;
    for (;;) {
        TmpScope scope;
        GrainBalance gb = EstimateGrainBalance(p, w, 1.0, -1.0);
        Str netStr = Style.Green(sfmt("%+.1fk/yr", gb.Net));
        if (gb.Net < 0) {
            netStr = Style.Red(sfmt("%+.1fk/yr", gb.Net));
        }
        outln(scat("\n  ", Style.Gold("DOMESTIC POLICY, FOOD & CIVIC STEWARDSHIP")));
        Str weatherHint = "";
        if (!seq(p->LastWeather, "") && !seq(p->LastWeather, "Normal")) {
            weatherHint = sfmt(" [normal weather; last yr: %s]", p->LastWeather);
        }
        Str prisStr = "";
        if (gb.PrisonerNeed >= 0.05) {
            prisStr = sfmt(" - Prisoners %.1fk", gb.PrisonerNeed);
        }
        outf("  Est. Grain/yr: Harvest +%.1fk | Trade/Sea %+.1fk - Pop %.1fk - Army %.1fk%s = %s (Stores: %.0f/%.0fk)%s\n",
            gb.Harvest, gb.TradeInflow, gb.PopNeed, gb.ArmyNeed, prisStr, netStr, p->GrainStores, p->GranaryCapacity(), weatherHint);
        if (goRound(gb.WarDisruptionPct) >= 1) {
            outln(Style.Gold(sfmt("    (War & mobilization currently disrupt domestic harvests by -%.0f%%.)", goRound(gb.WarDisruptionPct))));
        }
        if (gb.Net < 0 || p->GrainStores < 30.0) {
            outln(Style.Dim("    Food levers: Buy Grain [6], Invest in Farmlands [7], sign Trade Pacts with surplus realms, research Agronomy, end wars, or disband excess troops."));
        } else if (p->GrainStores >= p->GranaryCapacity() * 0.88 && gb.Net >= 15.0) {
            outln(Style.Dim("    Surplus levers: Sell Excess Grain [10], Build Public Granaries [11], trade with hungry realms, or shift labor in Land & Farms [2] (fallow_restoration / urban_crafts)."));
        }
        Str agDone = "";
        if (menus1_turnActionUsed(w, "ag_invest")) {
            agDone = Style.Dim(" (done this yr)");
        }
        Str festDone = "";
        if (menus1_turnActionUsed(w, "festival")) {
            festDone = Style.Dim(" (done this yr)");
        }
        Str granDone = "";
        if (menus1_turnActionUsed(w, "build_granaries")) {
            granDone = Style.Dim(" (done this yr)");
        }
        WorksReport works = ReportOnWorks(w, p);
        Str worksNote = "upkeep covered";
        if (seq(works.Tone, "warn")) {
            worksNote = "upkeep tight";
        } else if (seq(works.Tone, "bad")) {
            worksNote = "falling into ruin";
        }
        Str focusTag = "";
        if (!seq(pol->WorksFocus, "") && !seq(pol->WorksFocus, "balanced")) {
            focusTag = scat(", focus: ", pol->WorksFocus);
        }
        outf("  [1] Tax Level:        %s  (low / moderate / heavy / punitive)\n", Style.Bold(pol->TaxLevel));
        outf("  [2] Land & Farms:     %s  (favor_smallholders / balanced / favor_estates / fallow_restoration / urban_crafts)\n", Style.Bold(pol->LandPolicy));
        outf("  [3] Roads & Works:    %s  (%s%s; Stance, Focus, Repairs & Major Works)\n", Style.Bold(pol->CapitalStance), worksNote, focusTag);
        outf("  [4] Slavery Policy:   %s  (expand_slavery / status_quo / restrict_manumit)\n", Style.Bold(pol->SlaveryPolicy));
        outf("  [5] Coinage Standard: %s  (sound_coin / mild_debase / heavy_debase)\n", Style.Bold(pol->CoinPolicy));
        outf("  [6] Buy Grain Shipments (market import; have %.0f %s)\n", p->Treasury, p->CurrencyName);
        outf("  [7] Invest in Farmlands & Irrigation (50 coin, 2 timber -> +6 soil & farm plots; 1/yr)%s\n", agDone);
        outf("  [8] Hold Civic Festivals & Relief (55 coin, 12k grain -> +8 Stability, -4 Unrest; 1/yr)%s\n", festDone);
        outf("  [9] Captives & Prisoners (Policy: %s; Enslave / Free Eligible)\n", Style.Bold(pol->CaptivePolicy));
        outf("  [10] Sell Excess Grain (unload surplus for coin; have %.0fk stored)\n", p->GrainStores);
        outf("  [11] Build Public Granaries (%.0f coin, %.1f timber -> +%.0fk storage apart from works; %ld/%ld built; 1/yr)%s\n",
            GranaryBuildCoin, GranaryBuildTimber, GranaryStoragePerComplex, p->Granaries, MaxDedicatedGranaries, granDone);
        outln("  [0] Back to Council");

        Str choice = slower(Ask("Change policy: "));
        if (seq(choice, "0") || seq(choice, "") || seq(choice, "q")) {
            return;
        } else if (seq(choice, "1")) {
            List<optionChoice> options;
            options.push(optionChoice("low", "Low Taxes — steadies the commons and spares smallholders from debt, though revenue is modest."));
            options.push(optionChoice("moderate", "Moderate Taxes — a steady balance between revenue and civic quiet."));
            options.push(optionChoice("heavy", "Heavy Taxes — swells the treasury, though indebted smallholders sell their plots to the great estates."));
            options.push(optionChoice("punitive", "Punitive Taxes — wrings coin from the land at the cost of bitter unrest, worn soil, and encroaching estates."));
            pol->TaxLevel = pickOption("Tax Level", options, pol->TaxLevel);
        } else if (seq(choice, "2")) {
            List<optionChoice> options;
            options.push(optionChoice("favor_smallholders", "Favor Smallholders — shields freeholding farmers, the citizen levy, and the topsoil."));
            options.push(optionChoice("balanced", "Balanced — allows freeholding villages and senatorial estates to stand side by side."));
            options.push(optionChoice("favor_estates", "Favor Large Estates — yields more grain and tax in the short run, while wearing down the soil and swallowing small farms."));
            options.push(optionChoice("fallow_restoration", "Fallow & Soil Restoration — reduces this year's harvest by 15%, while restoring tired soil and sparing the woodlands."));
            options.push(optionChoice("urban_crafts", "Charter Towns & Workshops — shifts surplus farmers into urban crafts, lifting coin and scholarship while trimming excess harvests."));
            pol->LandPolicy = pickOption("Land & Agriculture Policy", options, pol->LandPolicy);
        } else if (seq(choice, "3")) {
            menuWorks(w, p);
        } else if (seq(choice, "4")) {
            List<optionChoice> options;
            options.push(optionChoice("expand_slavery", "Expand Slavery — furnishes cheap labor for the estates, while breeding servile unrest and slowing invention."));
            options.push(optionChoice("status_quo", "Status Quo — uphold the customary laws of bondage."));
            options.push(optionChoice("restrict_manumit", "Restrict & Manumit — admits bondmen into the free commons, easing unrest and aiding scholarship while displeasing grandees."));
            pol->SlaveryPolicy = pickOption("Slavery Policy", options, pol->SlaveryPolicy);
        } else if (seq(choice, "5")) {
            List<optionChoice> options;
            options.push(optionChoice("sound_coin", "Sound Coinage — upholds the trust of merchants and hired troops while slowly restoring purity."));
            options.push(optionChoice("mild_debase", "Mild Debasement — mints 18% extra coin for pressing needs, lowering purity by 4%."));
            options.push(optionChoice("heavy_debase", "Heavy Debasement — floods the treasury (+36% coin, -9% purity), shaking commerce and mercenary loyalty."));
            pol->CoinPolicy = pickOption("Coinage Standard", options, pol->CoinPolicy);
        } else if (seq(choice, "6")) {
            real pricePerK = GrainPrice(p, w);
            Str blockHint = "";
            {
                real sev = 0;
                Str bID = "";
                NavalBlockadeSeverity(p, w, &sev, &bID);
                if (p->IsIsland && sev >= 0.55 && w->Nations.get(bID) != 0) {
                    blockHint = sfmt(" [blockaded by %s: max 25k once/yr]", w->Nations.get(bID)->ShortName);
                }
            }
            Str raw = Ask(sfmt("Buy how much grain in thousands (e.g. 20, 40; price %.2f %s/k%s)? ", pricePerK, p->CurrencyName, blockHint));
            real amt = 0;
            if (!parseFloatStrict(raw, &amt)) {
                continue;
            }
            OkMsg res = BuyGrain(p, w, amt);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "7")) {
            OkMsg res = InvestInAgriculture(p, w);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "8")) {
            OkMsg res = HoldCivicFestival(p, w);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "9")) {
            menuCaptives(w, p);
        } else if (seq(choice, "10")) {
            {
                Str note = GrainMarketNote(p, w);
                if (!seq(note, "")) {
                    outln(Style.Gold(scat("  ", note)));
                }
            }
            real sellAmt = 0;
            real p20 = 0;
            real avg20 = 0;
            real endFactor = 0;
            QuoteGrainSale(p, w, 20.0, &sellAmt, &p20, &avg20, &endFactor);
            Str raw = Ask(sfmt("Sell how much grain in thousands (e.g. 20, 40, 80; 20k fetches ~%.0f %s [%.2f/k])? ", p20, p->CurrencyName, avg20));
            real amt = 0;
            if (!parseFloatStrict(raw, &amt)) {
                continue;
            }
            OkMsg res = SellGrain(p, w, amt);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "11")) {
            OkMsg res = BuildGranaries(p, w);
            printResult(res.ok, res.msg);
        }
    }
}

void CLI::menuWorks(WorldState *w, Nation *p) {
    PolicyState *pol = &p->Policy;
    for (;;) {
        TmpScope scope;
        WorksReport works = ReportOnWorks(w, p);
        printWorks(works);
        Str repDone = "";
        if (menus1_turnActionUsed(w, "repairs")) {
            repDone = Style.Dim(" (done this yr)");
        }
        Str commDone = "";
        if (menus1_turnActionUsed(w, "commission_work")) {
            commDone = Style.Dim(" (done this yr)");
        }
        outf("  [1] Works Stance: %s  (expand / maintain / retrench)\n", Style.Bold(pol->CapitalStance));
        outf("  [2] Direct Network Focus: %s  (balanced / roads / canals / aqueducts / harbors)\n", Style.Bold(pol->WorksFocus));
        outf("  [3] Pay for Repairs (%.0f coin. %s 1/yr)%s\n", works.RepairCoin, works.RepairNote, repDone);
        outf("  [4] Commission Major Public Work (Roads, Canals, Aqueducts, or Harbors; 1/yr)%s\n", commDone);
        outln("  [0] Back");

        Str choice = slower(Ask("Works order: "));
        if (seq(choice, "0") || seq(choice, "") || seq(choice, "q")) {
            return;
        } else if (seq(choice, "1")) {
            List<optionChoice> options;
            options.push(optionChoice("expand", scat("Build More — every new work adds to future upkeep. ", works.Stances.get("expand"))));
            options.push(optionChoice("maintain", scat("Keep What We Have — keep existing works in repair and build nothing new. ", works.Stances.get("maintain"))));
            options.push(optionChoice("retrench", scat("Let Some Go — relinquish lesser works each year to lighten upkeep. ", works.Stances.get("retrench"))));
            pol->CapitalStance = pickOption("Civic Infrastructure Stance", options, pol->CapitalStance);
        } else if (seq(choice, "2")) {
            Str harborFocusDesc = "Harbors, Granaries & Markets — build this network first when expanding, and spare it first when retrenching.";
            if (!p->IsCoastal) {
                harborFocusDesc = "Public Granaries & Markets — build this network first when expanding, and spare it first when retrenching.";
            }
            List<optionChoice> options;
            options.push(optionChoice("balanced", "Balanced — spread routine building or retrenchment evenly across all four public works networks."));
            options.push(optionChoice("roads", "Paved Roads & Bridges — build first when expanding, spare first when retrenching."));
            options.push(optionChoice("canals", "Irrigation Canals & Dikes — build first when expanding, spare first when retrenching."));
            options.push(optionChoice("aqueducts", "Aqueducts & Sewers — build first when expanding, spare first when retrenching."));
            options.push(optionChoice("harbors", harborFocusDesc));
            pol->WorksFocus = pickOption("Public Works Priority", options, pol->WorksFocus);
        } else if (seq(choice, "3")) {
            OkMsg res = PayForRepairs(p, w);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "4")) {
            menuCommissionWork(w, p);
        }
    }
}

void CLI::menuCommissionWork(WorldState *w, Nation *p) {
    outln(scat("\n  ", Style.Gold("COMMISSION MAJOR PUBLIC WORK (1/yr)")));
    Str harborTitle = "Harbors, Granaries & Markets";
    if (!p->IsCoastal) {
        harborTitle = "Public Granaries & Market Halls";
    }
    WorkCommissionQuote qRoads;
    bool okRoads = false;
    QuoteCommissionPublicWork(p, w, "roads", &qRoads, &okRoads);
    WorkCommissionQuote qCanals;
    bool okCanals = false;
    QuoteCommissionPublicWork(p, w, "canals", &qCanals, &okCanals);
    WorkCommissionQuote qAq;
    bool okAq = false;
    QuoteCommissionPublicWork(p, w, "aqueducts", &qAq, &okAq);
    WorkCommissionQuote qHarb;
    bool okHarb = false;
    QuoteCommissionPublicWork(p, w, "harbors", &qHarb, &okHarb);
    outf("  [1] Paved Roads & Bridges         (%s -> +4.5 Roads, +0.5 Prestige; boosts rural/mine taxes & overland trade)\n", qRoads.CostText);
    outf("  [2] Irrigation Canals & Dikes     (%s -> +4.5 Canals, +2.5 Soil, +0.5 Prestige; boosts harvests & cushions drought/floods)\n", qCanals.CostText);
    outf("  [3] Aqueducts, Cisterns & Sewers  (%s -> +5.0 Aqueducts, +1.2 Prestige; costly upkeep, wards off urban plague)\n", qAq.CostText);
    outf("  [4] %-29s (%s -> +4.5 Harbors, +0.5 Prestige; expands granaries, trade & cheaper imports)\n", harborTitle, qHarb.CostText);
    outln("  [0] Cancel");
    Str choice = slower(Ask("Commission which work: "));
    if (seq(choice, "1")) {
        OkMsg res = CommissionPublicWork(p, w, "roads");
        printResult(res.ok, res.msg);
    } else if (seq(choice, "2")) {
        OkMsg res = CommissionPublicWork(p, w, "canals");
        printResult(res.ok, res.msg);
    } else if (seq(choice, "3")) {
        OkMsg res = CommissionPublicWork(p, w, "aqueducts");
        printResult(res.ok, res.msg);
    } else if (seq(choice, "4")) {
        OkMsg res = CommissionPublicWork(p, w, "harbors");
        printResult(res.ok, res.msg);
    }
}

// printWorks says how the roads and buildings stand, what weighs on them and what would help.
void CLI::printWorks(WorksReport r) {
    outln(scat("\n  ", Style.Gold("ROADS & PUBLIC WORKS")));
    outln(toned(r.Tone, scat("  ", r.State)));
    outln(scat("  ", r.Weighs));
    if (r.Networks.len() > 0) {
        outln("  Public works networks:");
        for (int i = 0; i < r.Networks.len(); i++) {
            const WorksNetworkItem &net = r.Networks[i];
            outf("   - %s (%.1f): %s\n", net.Name, net.Extent, net.Note);
        }
    }
    if (r.Help.len() > 0) {
        outln("  What would help most:");
        for (int i = 0; i < r.Help.len(); i++) {
            const WorksHelp &h = r.Help[i];
            outf("   * %s Helps %s.\n", h.Text, h.Size);
        }
    }
}

void CLI::menuCaptives(WorldState *w, Nation *p) {
    PolicyState *pol = &p->Policy;
    for (;;) {
        TmpScope scope;
        Int heldMil = 0;
        real heldCiv = 0;
        p->HeldPrisonerCounts(&heldMil, &heldCiv);
        Int eligMil = 0;
        real eligCiv = 0;
        p->EligiblePrisonerCounts(&eligMil, &eligCiv);
        real pCoin = 0;
        real pGrain = 0;
        p->PrisonerUpkeep(&pCoin, &pGrain);
        real forSlavesK = 0;
        real restiveK = 0;
        real eligSlavesK = 0;
        p->ForeignSlaveCounts(&forSlavesK, &restiveK, &eligSlavesK);

        outln(scat("\n  ", Style.Gold("WAR CAPTIVES, PRISONER CAMPS & FOREIGN SLAVES")));
        outf("  Captive Policy on Capture: %s  (enslave / hold_prisoners)\n", Style.Bold(pol->CaptivePolicy));
        outf("  Held Prisoners: %s soldiers & %.1fk civ | Upkeep: %.0f %s & %.1fk grain/yr | Eligible to free (>=%ldy): %s mil, %.1fk civ\n",
            FormatComma(heldMil), heldCiv, pCoin, p->CurrencyName, pGrain, MinPrisonerFreeYears, FormatComma(eligMil), eligCiv);
        outf("  Foreign Slaves: %.1fk total (Restive: %.1fk) | Eligible to manumit (>=%ldy, needs restrict_manumit): %.1fk\n",
            forSlavesK, restiveK, MinSlaveManumitYears, eligSlavesK);
        outln(Style.Dim("  Note: War captives cannot be enrolled as citizens at once: hold them 2+ years in camp or 3+ years in bondage first, and expect brief unrest upon manumission."));
        outln("  [1] Change Captive Policy (enslave on capture vs hold in prisoner camps)");
        outln("  [2] Enslave Held Prisoners (ends camp upkeep; swells Slaves & adds 4-yr foreign restiveness)");
        outln("  [3] Free Eligible Prisoners into Citizens (held >= 2 yrs; adds assimilation unrest)");
        outln("  [4] Manumit Eligible Foreign Slaves into Citizens (held >= 3 yrs; requires Restrict & Manumit)");
        outln("  [0] Back");

        Str choice = slower(Ask("Captives choice: "));
        if (seq(choice, "0") || seq(choice, "") || seq(choice, "q")) {
            return;
        } else if (seq(choice, "1")) {
            List<optionChoice> options;
            options.push(optionChoice("enslave", "Enslave Captives — spares camp upkeep and swells estate labor, at the cost of four years of servile restiveness."));
            options.push(optionChoice("hold_prisoners", "Hold as Prisoners — requires annual coin and grain for camps, avoiding slave unrest and keeping captives for ransom, exchange, or release after two years."));
            pol->CaptivePolicy = pickOption("Captive Disposition Policy", options, pol->CaptivePolicy);
        } else if (seq(choice, "2")) {
            OkMsg res = EnslavePrisonersAction(w, p->ID);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "3")) {
            OkMsg res = FreeEligiblePrisonersAction(w, p->ID);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "4")) {
            OkMsg res = ManumitForeignSlavesAction(w, p->ID);
            printResult(res.ok, res.msg);
        }
    }
}

void CLI::menuTech(Nation *p) {
    TechState *t = &p->Tech;
    PolicyState *pol = &p->Policy;
    for (;;) {
        TmpScope scope;
        real slaveDragPct = Clamp((p->SlaveRatio() - 0.15) * 95.0, 0.0, 52.0);
        Str dragStr = "0%";
        if (goRound(slaveDragPct) >= 1) {
            dragStr = sfmt("-%.0f%%", goRound(slaveDragPct));
            if (slaveDragPct > 15) {
                dragStr = Style.Red(dragStr);
            }
        }
        outf("\n  %s  (Treasury: %.0f %s)\n", Style.Gold("TECHNOLOGY & INVENTION PATRONAGE"), p->Treasury, p->CurrencyName);
        outf("  Agronomy Lv.%ld (%.0f%%) | Mechanics Lv.%ld (%.0f%%) | Civic Lv.%ld (%.0f%%) | Philosophy Lv.%ld (%.0f%%)\n",
            t->Agronomy, t->AgronomyProgress, t->Mechanics, t->MechanicsProgress, t->Civic, t->CivicProgress, t->Philosophy, t->PhilosophyProgress);
        outf("  Current Focus: %s | Patronage: %s | Slave-Economy Drag: %s\n",
            Style.Bold(t->Focus), Style.Bold(pol->TechPatronage), dragStr);
        if (p->SlaveRatio() > 0.30 && p->EstateShare > 0.40) {
            outln(Style.Dim("  Note: High slavery & estate dominance slow adoption and may spark unrest under generous patronage."));
        }
        if (HasReligion(p->Religion.StateReligionID)) {
            const ReligionSpec &relSpec = Religions(p->Religion.StateReligionID);
            real relMult = 0;
            Str relNote = "";
            ReligiousTechModifier(p, t->Focus, &relMult, &relNote);
            if (seq(relSpec.ScholarRelation, "unified")) {
                Str bonusTxt = "";
                if (relMult > 1.005) {
                    bonusTxt = sfmt(" — active bonus: +%.0f%% speed on %s", (relMult - 1.0) * 100, t->Focus);
                }
                outln(Style.Green(sfmt("  Temple-Scholars: %s unites priests and scholars%s.", p->Religion.PriesthoodName, bonusTxt)));
            } else if (seq(relSpec.ScholarRelation, "conflict") && relSpec.OpposesMedicine) {
                Str dragTxt = "opposes secular Philosophy & Medicine (clinics undercut temple healing offerings)";
                if (seq(t->Focus, "philosophy") && goRound((1.0 - relMult) * 100) >= 1) {
                    dragTxt = sfmt("active drag: -%.0f%% speed on Philosophy/Medicine (restrain priesthood to ease)", goRound((1.0 - relMult) * 100));
                }
                outln(Style.Gold(sfmt("  Priest-Scholar Friction (%s): %s.", p->Religion.PriesthoodName, dragTxt)));
            }
        }
        outln("  [1] Change Research Focus");
        outln("  [2] Change Patronage Level (none / modest / generous)");
        outln("  [0] Back to Council");
        Str choice = slower(Ask("Tech choice: "));
        if (seq(choice, "0") || seq(choice, "") || seq(choice, "q")) {
            return;
        } else if (seq(choice, "1")) {
            List<optionChoice> options;
            options.push(optionChoice("agronomy", "Agronomy — iron shares, fallow rotation, and irrigation (improves harvests and soil recovery)."));
            options.push(optionChoice("mechanics", "Mechanics & Craft — watermills, cranes, torsion engines, and metallurgy (raises craft output and eases upkeep)."));
            options.push(optionChoice("civic", "Civic & Finance — land surveys, public granaries, coinage, and post-roads (quickens commerce and trims upkeep)."));
            options.push(optionChoice("philosophy", "Natural Philosophy & Medicine — clinics, aqueduct sanitation, and celestial navigation (blunts pestilence and camp fever)."));
            options.push(optionChoice("none", "None — suspend royal patronage of the academies."));
            t->Focus = pickOption("Research Focus", options, t->Focus);
        } else if (seq(choice, "2")) {
            List<optionChoice> options;
            options.push(optionChoice("none", sfmt("None (%.0f coin/yr) — only tiny organic drift.", PatronageCosts("none"))));
            options.push(optionChoice("modest", sfmt("Modest (%.0f coin/yr) — steady slow progress, minimal social friction.", PatronageCosts("modest"))));
            options.push(optionChoice("generous", sfmt("Generous (%.0f coin/yr) — fastest progress; risks estate/labor friction in slave societies.", PatronageCosts("generous"))));
            pol->TechPatronage = pickOption("Patronage Level", options, pol->TechPatronage);
        }
    }
}

void CLI::menuReligion(WorldState *w, Nation *p) {
    for (;;) {
        TmpScope scope;
        TempleState *r = &p->Religion;
        const ReligionSpec &rel = Religions(r->StateReligionID);
        Str natureStr = "Polytheistic";
        if (rel.Monotheistic) {
            natureStr = "Monotheistic";
        }
        Str tolStr = "Tolerant of other faiths";
        if (rel.Intolerant) {
            tolStr = "Intolerant of rival faiths";
        }
        Str schStr = "Independent from scholars";
        if (seq(rel.ScholarRelation, "unified")) {
            schStr = "Priests & scholars are unified";
        } else if (seq(rel.ScholarRelation, "conflict")) {
            schStr = "Conflicts with secular medicine/philosophy";
        } else if (seq(rel.ScholarRelation, "traditionalist")) {
            schStr = "Traditionalist (skeptical of philosophy)";
        }

        Str policyLabel = r->Policy;
        if (seq(r->Policy, "patronize")) {
            policyLabel = sfmt("patronize (%.0f coin/yr stipend)", r->PatronizeAnnualCost());
        }
        outln(scat("\n  ", Style.Gold("RELIGION, TEMPLES & PRIESTHOOD")));
        outf("  State Faith: %s (%s; %s)\n", Style.Bold(rel.Name), natureStr, tolStr);
        outf("  %s\n", Style.Dim(rel.Description));
        outf("  Priesthood: %s | Policy: %s | %s\n", Style.Bold(r->PriesthoodName), Style.Bold(policyLabel), schStr);
        outf("  Influence: %.0f/100 | Satisfaction: %.0f/100 | Temple Network: %.0f/100 | Temple Wealth: %.0f (Offerings +%.1f/yr)\n",
            r->PriesthoodInfluence, r->PriesthoodSatisfaction, r->TempleNetwork, r->TempleWealth, r->LastPopularOfferings);
        outf("  Beliefs: Battle Fervor %.0f%% | Seasonal/Plague Belief %.0f%% | Faiths in Realm: %s\n",
            rel.BattleFervor * 100, rel.SeasonalBelief * 100, r->FormatFaithSummary());

        if (r->PendingRequest != 0) {
            ReligiousRequest *req = r->PendingRequest;
            if (req->Accepted) {
                outln(Style.Green(sfmt("  *** ACTIVE SACRED MANDATE (%ld yr left): %s [ACCEPTED] ***", req->YearsLeft, req->Title)));
            } else {
                outln(Style.Gold(sfmt("  *** PENDING PRIESTHOOD APPEAL (%ld yr left): %s ***", req->YearsLeft, req->Title)));
            }
            outln(scat("      ", req->Description));
        }
        {
            Int captiveP = w->TotalCapturedPriestsOf(p->ID);
            if (captiveP > 0) {
                StrList holders;
                for (int i = 0; i < NATION_COUNT; i++) {
                    Str nid = NationOrder[i];
                    Int cnt = w->GetCapturedPriests(nid, p->ID);
                    if (cnt > 0) {
                        holders.push(sfmt("%s (%ld)", w->Nations.get(nid)->ShortName, cnt));
                    }
                }
                outln(Style.Red(sfmt("  *** CAPTIVE PRIESTS ABROAD: %ld %s held by %s — priesthood grows unhappy every year until ransomed in [4] Diplomacy! ***",
                    captiveP, Pluralize(captiveP, "priest", "priests"), sjoin(holders, ", "))));
            }
        }

        Str donDone = "";
        Str projDone = "";
        Str riteDone = "";
        Str missDone = "";
        if (menus1_turnActionUsed(w, "temple_donate")) {
            donDone = Style.Dim(" (done this yr)");
        }
        if (menus1_turnActionUsed(w, "temple_project")) {
            projDone = Style.Dim(" (done this yr)");
        }
        if (r->RitesHeldThisYear || menus1_turnActionUsed(w, "sacred_rites")) {
            riteDone = Style.Dim(" (done this yr)");
        }
        if (menus1_turnActionUsed(w, "missionary")) {
            missDone = Style.Dim(" (done this yr)");
        }

        StrList adoptable;
        StrList faithIDs = r->OrderedFaithIDs();
        for (int i = 0; i < faithIDs.len(); i++) {
            Str rid = faithIDs[i];
            if (!seq(rid, r->StateReligionID) && r->FaithShares.get(rid) >= 0.30) {
                adoptable.push(rid);
            }
        }

        outf("  [1] Change Religious Policy (patronize / balanced / restrain)\n");
        if (r->PendingRequest != 0 && !r->PendingRequest->Accepted) {
            outln(Style.Gold("  [2] Answer Pending Priesthood Appeal (Accept / Decline)"));
        } else if (r->PendingRequest != 0 && r->PendingRequest->Accepted) {
            outln(Style.Green("  [2] Active Sacred Mandate (accepted — fulfill objective before expiry)"));
        } else {
            outln(Style.Dim("  [2] Answer Priesthood Appeal (none pending)"));
        }
        outf("  [3] Donate to Temples (35 coin -> +10 Satisfaction, +3 Stability; 1/yr)%s\n", donDone);
        outf("  [4] Sponsor Grand Temple Project (85 coin, 3 timber -> +10 Temples, +12 Sat, +4 Stab, +2 Cap; 1/yr)%s\n", projDone);
        outf("  [5] Perform Sacred Rites & Sacrifices (25 coin, 6k grain -> battle fervor & seasonal calm; 1/yr)%s\n", riteDone);
        outf("  [6] Sponsor Missionary Effort (45 coin -> slowly convert minorities to %s; 1/yr)%s\n", rel.ShortName, missDone);
        if (adoptable.len() > 0) {
            outln("  [7] Adopt Minority Faith as New State Religion (minority >= 30%; major upheaval!)");
        }
        outln("  [0] Back to Council");

        Str choice = slower(Ask("Religion order: "));
        if (seq(choice, "0") || seq(choice, "") || seq(choice, "q")) {
            return;
        } else if (seq(choice, "1")) {
            List<optionChoice> options;
            options.push(optionChoice("patronize", sfmt("Patronize Temples (%.0f coin/yr stipend) — strengthens Priesthood Satisfaction, Influence, and conversion.", r->PatronizeAnnualCost())));
            options.push(optionChoice("balanced", "Balanced Stewardship (0 coin/yr) — respectful custom without heavy royal stipends."));
            options.push(optionChoice("restrain", "Restrain Priesthood (0 coin/yr) — curbs priestly sway and opposition to physicians, at the cost of temple anger."));
            Str chosen = pickOption("Religious Policy", options, r->Policy);
            if (!seq(chosen, r->Policy)) {
                OkMsg res = SetReligiousPolicyAction(p, chosen);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "2")) {
            if (r->PendingRequest == 0) {
                outln(Style.Dim("  No priesthood appeal is pending."));
                continue;
            }
            if (r->PendingRequest->Accepted) {
                outln(Style.Green(sfmt("  Mandate '%s' is already accepted (%ld yr left).", r->PendingRequest->Title, r->PendingRequest->YearsLeft)));
                continue;
            }
            Str ans = slower(Ask(sfmt("Accept priesthood appeal '%s'? (y = accept / n = decline / 0 = decide later): ", r->PendingRequest->Title)));
            if (seq(ans, "y")) {
                OkMsg res = AnswerReligiousRequestAction(p, w, true);
                printResult(res.ok, res.msg);
            } else if (seq(ans, "n")) {
                OkMsg res = AnswerReligiousRequestAction(p, w, false);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "3")) {
            OkMsg res = DonateToTemplesAction(p, w);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "4")) {
            OkMsg res = SponsorTempleProjectAction(p, w);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "5")) {
            OkMsg res = HoldSacredRitesAction(p, w);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "6")) {
            RNG rngStore = ActionRNG(w, "religion");
            RNG *rng = &rngStore;
            OkMsg res = MissionaryEffortAction(p, w, rng);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "7")) {
            if (adoptable.len() == 0) {
                continue;
            }
            for (int i = 0; i < adoptable.len(); i++) {
                Str rid = adoptable[i];
                outf("  [%ld] %s (%.0f%% of realm)\n", (long)(i + 1), Religions(rid).Name, r->FaithShares.get(rid) * 100);
            }
            Int idx = PickIndex("Adopt which faith (or 0 to cancel)? ", adoptable.len());
            if (idx >= 0) {
                Str picked = adoptable[(int)idx];
                OkMsg res = AdoptStateReligionAction(p, w, picked);
                printResult(res.ok, res.msg);
            }
        }
    }
}
