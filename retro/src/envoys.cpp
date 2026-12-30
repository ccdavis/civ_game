// envoys.cpp - translation of internal/game/envoys.go.
#include "api.h"

// What computer-run realms do with their envoys and agents.
//
// They have the same tools as the player, at the same prices and odds: gifts, trade pacts,
// alliances, ransom of captives, and the six covert operations. How they use them depends on
// their character:
//
//   - Guile (the Cunning trait) decides how readily a realm plots. A cunning realm that means to
//     attack a neighbour first spends a year or two preparing in secret: it turns the neighbour's
//     allies against it, or weakens its walls, fleet, army or public order. A plain-dealing realm
//     simply declares war. In wartime the cunning keep their agents busy; the blunt seldom do.
//   - Friendliness decides how readily a realm gives gifts: to buy off a stronger neighbour it
//     fears, to warm a realm it wants as a partner, or to keep a friend.
//   - Industriousness decides how keenly it seeks trade pacts.
//   - The most cunning also meddle in peacetime, stirring trouble in whichever rival is strongest.
//
// Anything a realm proposes to the player arrives as an EnvoyProposal, with its wording written
// here, so that the terminal and the browser put exactly the same question.

// PORT-NOTE: envoyTrace is a test hook and is not translated. trace, which calls it, is kept as
// an empty function so that other files that call it still link; the calls to it in this file
// are dropped.
void trace(Str kind, Str actorID, Str targetID) {
    (void)kind;
    (void)actorID;
    (void)targetID;
}

bool askEnvoy(EnvoyPromptFn prompt, EnvoyProposal p) {
    // PORT-NOTE: the test-hook call trace("propose:"+p.Kind, p.FromID, "") is dropped.
    if (prompt == 0) {
        return true;
    }
    return prompt(p);
}

// defaultGuile is each realm's Cunning, used for new worlds and for saves made before the trait existed.
Int defaultGuile(Str nationID) {
    if (seq(nationID, "thalassos")) return 7;    // merchant republic: subtle, well informed
    if (seq(nationID, "orestia")) return 5;      // pragmatic
    if (seq(nationID, "kratos")) return 3;       // soldiers, not schemers
    if (seq(nationID, "ardasha")) return 8;      // imperial gold and intrigue
    if (seq(nationID, "qart_melqart")) return 9; // plutocrats who would rather buy a victory than fight for one
    if (seq(nationID, "veldria")) return 2;      // plain-dealing clans
    if (seq(nationID, "solyma")) return 4;       // priests who persuade rather than plot
    return 0;
}

// PORT-NOTE: slices.Contains(world.TurnActionsUsed, key). FixedVec<Str, N> has no text search,
// so this helper loops with seq.
LOCAL bool envoys_turnActionUsed(WorldState *world, Str key) {
    for (int i = 0; i < world->TurnActionsUsed.len(); i++) {
        if (seq(world->TurnActionsUsed[i], key)) {
            return true;
        }
    }
    return false;
}

// SendGift delivers a diplomatic gift from one realm to another and returns the gain in goodwill
// and the new relation. The rules are the same for every realm.
void SendGift(WorldState *world, Nation *from, Nation *to, Int *gain, Int *newRel) {
    from->Treasury -= giftCost;
    // PORT-NOTE: Go folds the constant expression giftCost * 0.8 exactly, to 32.
    to->Treasury += 32.0;
    if (world->AtWar(from->ID, to->ID)) {
        *gain = 4 + to->Friendliness / 4;
    } else {
        *gain = 14 + to->Friendliness / 2;
    }
    *newRel = world->AdjustRelation(from->ID, to->ID, *gain);
}

bool Nation::envoyMayAsk(Str key, Int year) { return year >= EnvoyMemory.get(key); }

void Nation::envoyRemember(Str key, Int untilYear) {
    if (EnvoyMemory.isNil()) {
        EnvoyMemory.make();
    }
    EnvoyMemory.set(key, untilYear);
}

bool canSpend(Nation *n, real cost) { return n->Treasury >= cost + envoyReserve; }

// attemptWords says what a plot was meant to do, for when the plotters are caught before doing it.
// PORT-NOTE: the Go map is a file-local function; an absent key gives "", as the Go map does.
LOCAL Str attemptWords(Str opID) {
    if (seq(opID, "sabotage_forts")) return "bring down the walls";
    if (seq(opID, "sabotage_fleet")) return "burn the dockyards";
    if (seq(opID, "sabotage_barracks")) return "poison the army's stores";
    if (seq(opID, "sabotage_infra")) return "wreck the canals and granaries";
    if (seq(opID, "foment_unrest")) return "stir up riots";
    if (seq(opID, "undermine_alliance")) return "turn its friends against it";
    if (seq(opID, "spread_faith")) return "preach their faith";
    if (seq(opID, "strike_temples")) return "burn the temples and seize priests";
    return "";
}

// covertNote tells what the world learns of a covert operation by a computer-run realm.
// It returns "" when nobody notices anything.
Str covertNote(WorldState *world, Nation *actor, Nation *target, CovertResult res, real seized) {
    bool onPlayer = seq(target->ID, world->PlayerID);
    Str where = target->ShortName;
    if (seq(res.OpID, "spread_faith")) {
        // Preachers are no secret: their faith names them, though not always who paid their passage.
        Str faith = FaithWords(actor->Religion.StateReligionID);
        if (res.Succeeded && res.Discovered) {
            return sfmt("MISSION: Preachers of %s, sent by %s, won converts in %s before they were expelled: %.0f in every hundred there now follow that faith.",
                        faith, actor->ShortName, where, target->Religion.FaithShares.get(actor->Religion.StateReligionID) * 100);
        } else if (res.Succeeded) {
            return sfmt("MISSION: Preachers of %s won converts in %s: %.0f in every hundred there now follow that faith.",
                        faith, where, target->Religion.FaithShares.get(actor->Religion.StateReligionID) * 100);
        } else if (res.Discovered) {
            return sfmt("MISSION: Preachers of %s, sent by %s, were arrested in %s and expelled before they could win a following.", faith, actor->ShortName, where);
        }
        return "";
    }
    if (res.Succeeded && res.Discovered) {
        return sfmt("SABOTAGE: Agents of %s were caught in %s, but too late: %s.", actor->ShortName, where, res.Effect);
    } else if (res.Succeeded) {
        return sfmt("SABOTAGE: %s. No one knows who was behind it.", scat(supper(ssub(res.Effect, 0, 1)), sfrom(res.Effect, 1)));
    } else if (res.Discovered) {
        if (onPlayer && seized >= 1) {
            return sfmt("SABOTAGE: Agents of %s were caught in %s before they could %s. Their bribe money, %.0f in coin, was seized.",
                        actor->ShortName, where, attemptWords(res.OpID), seized);
        }
        return sfmt("SABOTAGE: Agents of %s were caught in %s before they could %s.", actor->ShortName, where, attemptWords(res.OpID));
    }
    return "";
}

// aiCovert has a computer-run realm mount one covert operation. It returns what the world learns
// of it (nothing, if it failed unseen), followed by whatever an exposed plot led to: a pact or
// alliance torn up, a war declared in retaliation, allies joining that war.
void aiCovert(WorldState *world, Nation *actor, Nation *target, Str opID, Str thirdID, RNG *rng, StrList *out1, bool *out2) {
    CovertOpSpec spec = CovertOps(opID);
    bool ok = HasCovertOp(opID);
    if (!ok || !canSpend(actor, spec.Cost)) {
        *out1 = StrList();
        *out2 = false;
        return;
    }
    real before = target->Treasury;
    CovertResult res = RunCovertOperationBy(world, actor->ID, target->ID, opID, rng, thirdID);
    if (!res.Attempted) {
        *out1 = StrList();
        *out2 = false;
        return;
    }
    // PORT-NOTE: the test-hook call trace("covert:"+opID, actor.ID, target.ID) is dropped.
    StrList notes;
    Str note = covertNote(world, actor, target, res, target->Treasury - before);
    if (!seq(note, "")) {
        notes.push(note);
    }
    notes.append(res.Fallout);
    *out1 = notes;
    *out2 = true;
}

// pickCovertOp chooses the operation that best serves an attack on target, or a war already
// being fought against it. It returns the operation and, for undermining, the friend to detach.
void pickCovertOp(WorldState *world, Nation *actor, Nation *target, RNG *rng, Str *opID, Str *thirdID) {
    // 1. An enemy with friends is isolated first.
    Str ally = "";
    Int allyTroops = -1;
    List<ThirdPartyTie> ties = EligibleThirdParties(world, actor->ID, target->ID);
    for (int i = 0; i < ties.len(); i++) {
        const ThirdPartyTie &tie = ties[i];
        if (!seq(tie.TieLabel, "ALLY") || world->AllianceStrain(target->ID, tie.NationID) > 0) {
            continue;
        }
        Int t = world->Nations.get(tie.NationID)->StandingTroops;
        if (t > allyTroops) {
            ally = tie.NationID;
            allyTroops = t;
        }
    }
    if (!seq(ally, "")) {
        *opID = "undermine_alliance";
        *thirdID = ally;
        return;
    }

    RouteInfo route = GetRouteInfo(actor->ID, target->ID);
    bool byWater = seq(route.Route, "sea") || seq(route.Terrain, "coastal") || route.NeedsSea;
    StrList options;
    if (byWater && target->IsCoastal && target->Fleet > 0 && (real)target->Fleet >= (real)actor->Fleet * 0.8) {
        options.push("sabotage_fleet");
        options.push("sabotage_fleet");
    }
    if (target->Fortifications >= 55.0) {
        options.push("sabotage_forts");
        options.push("sabotage_forts");
    }
    if ((real)target->StandingTroops >= (real)actor->StandingTroops * 0.8 || target->ArmyTraining > actor->ArmyTraining + 5) {
        options.push("sabotage_barracks");
        options.push("sabotage_barracks");
    }
    if (target->Stability <= 62.0) {
        options.push("foment_unrest");
        options.push("foment_unrest");
    }
    // A state that leans on its temples can be shaken through them.
    if (CovertOpAvailable(world, actor->ID, target->ID, "strike_temples").ok && target->Religion.PriesthoodInfluence >= 60.0) {
        options.push("strike_temples");
        options.push("strike_temples");
    }
    // A zealous faith sends preachers ahead of its armies, the more readily where they will be heard.
    if (CovertOpAvailable(world, actor->ID, target->ID, "spread_faith").ok && Religions(actor->Religion.StateReligionID).Zeal >= 0.5) {
        options.push("spread_faith");
        if (target->Religion.PriesthoodInfluence < 45.0) {
            options.push("spread_faith");
        }
    }
    options.push("foment_unrest");
    options.push("sabotage_infra");
    *opID = rngPick(rng, options);
    *thirdID = "";
}

// greatestThreat returns the neighbour a realm has most reason to fear, if any: clearly stronger,
// warlike, and no friend.
Nation *greatestThreat(WorldState *world, Nation *nation, StrList neighbors) {
    Nation *worst = 0;
    for (int i = 0; i < neighbors.len(); i++) {
        Str nb = neighbors[i];
        Nation *s = world->Nations.get(nb);
        if (world->IsAllied(nation->ID, nb) || world->AtWar(nation->ID, nb) || s->Warlikeness < 6) {
            continue;
        }
        if ((real)s->StandingTroops < (real)nation->StandingTroops * 1.4 || world->Relations.get(nation->ID, nb) > 5) {
            continue;
        }
        if (worst == 0 || s->StandingTroops > worst->StandingTroops) {
            worst = s;
        }
    }
    return worst;
}

// PORT-NOTE: Go's closure `done` inside runAIEnvoys; it reads the errands left.
LOCAL bool runAIEnvoys_done(Int errands) { return errands <= 0; }

// PORT-NOTE: Go's closure `isNeighbor` inside runAIEnvoys; it reads the list of neighbours.
LOCAL bool runAIEnvoys_isNeighbor(const StrList &neighbors, Str id) { return slContains(neighbors, id); }

// runAIEnvoys carries out one realm's envoy work for the year: at most two or three errands,
// most pressing first. It returns lines for the year's news.
StrList runAIEnvoys(WorldState *world, Nation *nation, StrList neighbors, RNG *rng, EnvoyPromptFn prompt) {
    StrList notes;
    Nation *player = world->Nations.get(world->PlayerID);
    Int year = world->Year;
    Int errands = 2;
    if (nation->Guile >= 7 || nation->Friendliness >= 7) {
        errands = 3;
    }
    StrList enemies = world->EnemiesOf(nation->ID);

    // 1. Bring captives home from the player: pay ransom for soldiers, civilians and priests.
    if (player != 0 && player->Alive && nation->envoyMayAsk("ransom", year) && rng->Float64() < 0.45) {
        PrisonerExchangeEval ev = EvaluatePrisonerExchange(world, player->ID, nation->ID, "ransom_to_them");
        if (ev.Possible && ev.Accepted && ev.RansomCoin >= 8 &&
            !envoys_turnActionUsed(world, scat("exchange:", nation->ID))) {
            StrList parts;
            if (ev.MilToTarget > 0) {
                parts.push(sfmt("%s soldiers", FormatComma(ev.MilToTarget)));
            }
            if (ev.CivToTarget >= 0.05) {
                parts.push(sfmt("%.1fk civilians", ev.CivToTarget));
            }
            if (ev.PriestsToTarget > 0) {
                parts.push(sfmt("%ld %s", ev.PriestsToTarget, Pluralize(ev.PriestsToTarget, "priest", "priests")));
            }
            errands--;
            EnvoyProposal p;
            p.Kind = "ransom";
            p.FromID = nation->ID;
            p.Title = "An offer of ransom";
            p.Text = sfmt("Envoys from %s offer %.0f %s for the return of their people held by us: %s.", nation->Name, ev.RansomCoin, player->CurrencyName, sjoin(parts, ", "));
            p.Accept = "Take the ransom and release them";
            p.Refuse = "Keep the captives";
            bool accepted = askEnvoy(prompt, p);
            if (accepted) {
                if (PrisonerExchangeAction(world, nation->ID, "ransom_to_them", rng).ok) {
                    notes.push(sfmt("ENVOYS: %s paid %s %.0f %s in ransom for the return of its captives.", nation->ShortName, player->ShortName, ev.RansomCoin, player->CurrencyName));
                }
                nation->envoyRemember("ransom", year + 1);
            } else {
                nation->envoyRemember("ransom", year + 3);
                notes.push(sfmt("ENVOYS: %s offered a ransom for its captives, which %s refused.", nation->ShortName, player->ShortName));
            }
        }
    }

    // 2. Preparing an attack in secret, unless the victim has since become a sworn ally.
    {
        WarDesign *d = nation->Design;
        if (d != 0 && world->IsAllied(nation->ID, d->TargetID)) {
            nation->Design = 0;
        }
    }
    {
        WarDesign *d = nation->Design;
        if (d != 0 && !runAIEnvoys_done(errands)) {
            Nation *target = world->Nations.get(d->TargetID);
            if (target != 0 && target->Alive && !world->AtWar(nation->ID, target->ID)) {
                Str op;
                Str third;
                pickCovertOp(world, nation, target, rng, &op, &third);
                StrList told;
                bool did;
                aiCovert(world, nation, target, op, third, rng, &told, &did);
                if (did) {
                    errands--;
                    notes.append(told);
                }
                // Secure a flank: buy off one cool neighbour who is not the intended victim.
                if (!runAIEnvoys_done(errands) && nation->Friendliness >= 4 && canSpend(nation, giftCost)) {
                    for (int i = 0; i < neighbors.len(); i++) {
                        Str nb = neighbors[i];
                        if (seq(nb, target->ID) || world->AtWar(nation->ID, nb) || world->IsAllied(nation->ID, nb)) {
                            continue;
                        }
                        Int rel = world->Relations.get(nation->ID, nb);
                        if (rel < 0 && rel > -45 && rng->Float64() < 0.5) {
                            notes.push(giftNote(world, nation, world->Nations.get(nb)));
                            errands--;
                            break;
                        }
                    }
                }
            }
        }
    }

    // 3. Agents in wartime.
    if (enemies.len() > 0 && !runAIEnvoys_done(errands) && rng->Float64() < (real)nation->Guile * 0.07) {
        Nation *foe = 0;
        for (int i = 0; i < enemies.len(); i++) {
            Str e = enemies[i];
            Nation *n = world->Nations.get(e);
            if (n->Alive && (foe == 0 || n->StandingTroops > foe->StandingTroops)) {
                foe = n;
            }
        }
        if (foe != 0) {
            Str op;
            Str third;
            pickCovertOp(world, nation, foe, rng, &op, &third);
            StrList told;
            bool did;
            aiCovert(world, nation, foe, op, third, rng, &told, &did);
            if (did) {
                errands--;
                notes.append(told);
            }
        }
    }

    // 4. Fear: buy off a stronger, warlike neighbour, and look for a protector.
    {
        Nation *threat = greatestThreat(world, nation, neighbors);
        if (threat != 0 && !runAIEnvoys_done(errands)) {
            if (canSpend(nation, giftCost) && rng->Float64() < 0.20 + (real)nation->Friendliness * 0.05) {
                notes.push(giftNote(world, nation, threat));
                errands--;
            }
            if (!runAIEnvoys_done(errands) && player != 0 && player->Alive && !seq(player->ID, threat->ID) && runAIEnvoys_isNeighbor(neighbors, player->ID) &&
                !world->IsAllied(nation->ID, player->ID) && !world->AtWar(nation->ID, player->ID) &&
                world->Relations.get(nation->ID, player->ID) >= 30 && nation->envoyMayAsk("alliance", year) && rng->Float64() < 0.5) {
                errands--;
                notes.append(proposeAllianceToPlayer(world, nation, player, prompt,
                                                     sfmt(" They look with dread upon %s, whose host far outnumbers their own.", threat->ShortName)));
            }
        }
    }

    // 5. Trade: the industrious seek partners, and warm a prospect with gifts when it is nearly ready.
    if (!runAIEnvoys_done(errands) && nation->Industriousness >= 6 && world->TradePartnersOf(nation->ID).len() < 3 && enemies.len() == 0) {
        if (player != 0 && player->Alive && runAIEnvoys_isNeighbor(neighbors, player->ID) && !world->HasTradePact(nation->ID, player->ID) && !world->AtWar(nation->ID, player->ID) &&
            nation->envoyMayAsk("trade", year)) {
            Int rel = world->Relations.get(nation->ID, player->ID);
            if (rel >= 8 && rng->Float64() < 0.12 + (real)nation->Industriousness * 0.03) {
                errands--;
                notes.append(proposeTradeToPlayer(world, nation, player, prompt));
            } else if (rel >= -7 && rel < 8 && nation->Friendliness >= 5 && canSpend(nation, giftCost) && rng->Float64() < 0.25) {
                notes.push(giftNote(world, nation, player));
                errands--;
            }
        }
    }

    // 6. Friendship: a friendly realm that feels safe with us offers the player an alliance.
    if (!runAIEnvoys_done(errands) && nation->Friendliness >= 7 && player != 0 && player->Alive && runAIEnvoys_isNeighbor(neighbors, player->ID) &&
        !world->IsAllied(nation->ID, player->ID) && !world->AtWar(nation->ID, player->ID) && world->AlliesOf(nation->ID).len() < 2 &&
        world->Relations.get(nation->ID, player->ID) >= 40 && nation->envoyMayAsk("alliance", year) && rng->Float64() < 0.25) {
        errands--;
        notes.append(proposeAllianceToPlayer(world, nation, player, prompt, ""));
    }

    // 7. Keeping friends: gifts to an ally or trading partner whose warmth is fading.
    if (!runAIEnvoys_done(errands) && nation->Friendliness >= 7 && nation->Treasury > 220.0 && rng->Float64() < 0.18) {
        for (int i = 0; i < neighbors.len(); i++) {
            Str nb = neighbors[i];
            if ((world->IsAllied(nation->ID, nb) || world->HasTradePact(nation->ID, nb)) && world->Relations.get(nation->ID, nb) < 45) {
                notes.push(giftNote(world, nation, world->Nations.get(nb)));
                errands--;
                break;
            }
        }
    }

    // 8. Meddling: the most cunning stir trouble in the strongest rival even in peacetime.
    if (!runAIEnvoys_done(errands) && nation->Guile >= 8 && nation->Design == 0 && enemies.len() == 0 && nation->Treasury > 200.0 && rng->Float64() < 0.12) {
        Nation *rival = 0;
        for (int i = 0; i < neighbors.len(); i++) {
            Str nb = neighbors[i];
            Nation *n = world->Nations.get(nb);
            if (world->IsAllied(nation->ID, nb) || world->Relations.get(nation->ID, nb) > -10) {
                continue;
            }
            if (rival == 0 || n->StandingTroops > rival->StandingTroops) {
                rival = n;
            }
        }
        if (rival != 0) {
            Str op = "foment_unrest";
            Str third = "";
            List<ThirdPartyTie> ties = EligibleThirdParties(world, nation->ID, rival->ID);
            if (ties.len() > 0 && rng->Float64() < 0.5) {
                op = "undermine_alliance";
                third = ties[0].NationID;
            }
            StrList told;
            bool did;
            aiCovert(world, nation, rival, op, third, rng, &told, &did);
            if (did) {
                notes.append(told);
            }
        }
    }

    // 9. Mission: where the priests are strong and the faith travels well, they send preachers
    // abroad year after year: to the intended victim first, otherwise wherever they will be heard.
    {
        ReligionSpec faith = Religions(nation->Religion.StateReligionID);
        if (!runAIEnvoys_done(errands) && nation->Religion.PriesthoodInfluence >= 55.0 && faith.ConversionPower >= 0.7) {
            real chance = 0.04 + nation->Religion.PriesthoodInfluence / 800.0;
            if (faith.UrgesConquest) {
                chance += 0.04;
            }
            if (rng->Float64() < chance) {
                Nation *field = 0;
                real best = -1.0;
                for (int i = 0; i < neighbors.len(); i++) {
                    Str nb = neighbors[i];
                    Nation *n = world->Nations.get(nb);
                    if (world->IsAllied(nation->ID, nb)) {
                        continue;
                    }
                    if (!CovertOpAvailable(world, nation->ID, nb, "spread_faith").ok) {
                        continue;
                    }
                    real openness = 1.0 - n->Religion.PriesthoodInfluence / 100.0;
                    if (world->Relations.get(nation->ID, nb) < 0) {
                        openness += 0.3;
                    }
                    if (nation->Design != 0 && seq(nation->Design->TargetID, nb)) {
                        openness += 1.0;
                    }
                    if (openness > best) {
                        best = openness;
                        field = n;
                    }
                }
                if (field != 0) {
                    StrList told;
                    bool did;
                    aiCovert(world, nation, field, "spread_faith", "", rng, &told, &did);
                    if (did) {
                        notes.append(told);
                    }
                }
            }
        }
    }

    return notes;
}

Str giftNote(WorldState *world, Nation *from, Nation *to) {
    Int gain;
    Int newRel;
    SendGift(world, from, to, &gain, &newRel);
    // PORT-NOTE: the test-hook call trace("gift", from.ID, to.ID) is dropped.
    if (seq(to->ID, world->PlayerID)) {
        // PORT-NOTE: Go folds the constant expression giftCost*0.8 exactly, to 32.
        return sfmt("ENVOYS: Envoys from %s brought gifts worth %.0f %s to %s, warming goodwill between our courts.",
                    from->ShortName, 32.0, to->CurrencyName, to->ShortName);
    }
    return sfmt("%s sent envoys with gifts to %s.", from->ShortName, to->ShortName);
}

StrList proposeTradeToPlayer(WorldState *world, Nation *nation, Nation *player, EnvoyPromptFn prompt) {
    EnvoyTradeReport tr = EvaluateTradeWith(world, player->ID, nation->ID);
    EnvoyProposal p;
    p.Kind = "trade";
    p.FromID = nation->ID;
    p.Title = "A proposal of trade";
    p.Text = sfmt("Envoys from %s propose a pact of trade. %s", nation->Name, tr.Summary);
    p.Accept = "Sign the trade pact";
    p.Refuse = "Decline";
    bool accepted = askEnvoy(prompt, p);
    if (accepted) {
        world->TradePacts.push(MakePair(nation->ID, player->ID));
        world->AdjustRelation(nation->ID, player->ID, 10);
        nation->envoyRemember("trade", world->Year + 1);
        return strList(sfmt("ENVOYS: %s and %s signed a trade pact at %s's proposal.", nation->ShortName, player->ShortName, nation->ShortName), (Str)0);
    }
    world->AdjustRelation(nation->ID, player->ID, -4);
    nation->envoyRemember("trade", world->Year + 4);
    return strList(sfmt("ENVOYS: %s proposed a trade pact, which %s declined.", nation->ShortName, player->ShortName), (Str)0);
}

StrList proposeAllianceToPlayer(WorldState *world, Nation *nation, Nation *player, EnvoyPromptFn prompt, Str why) {
    EnvoyProposal p;
    p.Kind = "alliance";
    p.FromID = nation->ID;
    p.Title = "A proposal of alliance";
    p.Text = sfmt("Envoys from %s propose a defensive alliance.%s Each realm would swear to take up arms should the other be attacked, keeping sworn peace with one another.", nation->Name, why);
    p.Accept = "Swear the alliance";
    p.Refuse = "Decline";
    bool accepted = askEnvoy(prompt, p);
    if (accepted) {
        world->Alliances.push(MakePair(nation->ID, player->ID));
        world->AdjustRelation(nation->ID, player->ID, 12);
        nation->envoyRemember("alliance", world->Year + 1);
        return strList(sfmt("ENVOYS: %s and %s swore a defensive alliance at %s's proposal.", nation->ShortName, player->ShortName, nation->ShortName), (Str)0);
    }
    world->AdjustRelation(nation->ID, player->ID, -6);
    nation->envoyRemember("alliance", world->Year + 5);
    return strList(sfmt("ENVOYS: %s proposed an alliance, which %s declined.", nation->ShortName, player->ShortName), (Str)0);
}
