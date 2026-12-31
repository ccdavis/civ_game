// dump.cpp - writes and reads a world as JSON with the Go game's field names (its save format).
// Written by tools/mkdump.py from the JSON tags kept in types.h; do not edit by hand.
#include "save.h"
#if defined(KALYRIA_EXTSTR)
#include "strpool.h"
#endif

LOCAL void put(FILE *f, Str s) {
    fputc('"', f);
    for (const unsigned char *p = (const unsigned char *)s; *p; p++) {
        if (*p == '"' || *p == '\\') {
            fputc('\\', f);
            fputc(*p, f);
        } else if (*p < 0x20) {
            fprintf(f, "\\u%04x", (unsigned)*p);
        } else {
            fputc(*p, f);
        }
    }
    fputc('"', f);
}
LOCAL void put(FILE *f, Int v) { fprintf(f, "%ld", v); }
LOCAL void put(FILE *f, real v) { fprintf(f, "%.17g", v); }
LOCAL void put(FILE *f, bool v) { fputs(v ? "true" : "false", f); }
LOCAL void put(FILE *f, i64 v) {
    char buf[24];
    int i = 23;
    buf[i] = 0;
    bool neg = v < 0;
    u64 u = neg ? (u64)0 - (u64)v : (u64)v;
    do {
        buf[--i] = (char)('0' + (int)(u % 10));
        u /= 10;
    } while (u != 0);
    if (neg) buf[--i] = '-';
    fputs(buf + i, f);
}
LOCAL void put(FILE *f, const NationPair &p) {
    fputc('[', f);
    put(f, p.a);
    fputc(',', f);
    put(f, p.b);
    fputc(']', f);
}
LOCAL void put(FILE *f, const ChronicleLog &c) {
    fputc('[', f);
    for (int i = 0; i < c.len(); i++) {
        if (i) fputc(',', f);
        put(f, c[i]);
    }
    fputc(']', f);
}

LOCAL void put(FILE *f, const Nation &v);
LOCAL void put(FILE *f, const TempleState &v);
LOCAL void put(FILE *f, const ReligiousRequest &v);
LOCAL void put(FILE *f, const PolicyState &v);
LOCAL void put(FILE *f, const TechState &v);
LOCAL void put(FILE *f, const GreerState &v);
LOCAL void put(FILE *f, const CaptiveCohort &v);
LOCAL void put(FILE *f, const Deputy &v);
LOCAL void put(FILE *f, const General &v);
LOCAL void put(FILE *f, const WarDesign &v);
LOCAL void put(FILE *f, const TroopCohort &v);
LOCAL void put(FILE *f, const WorldState &v);
LOCAL void put(FILE *f, const ReturningArmy &v);
LOCAL void put(FILE *f, const Campaign &v);
LOCAL void put(FILE *f, const Tribute &v);

// A null pointer prints as null, as Go prints a nil pointer.
template <class T> void putPtr(FILE *f, const T *p) {
    if (!p)
        fputs("null", f);
    else
        put(f, *p);
}
template <class T, int N> void put(FILE *f, const FixedVec<T, N> &v) {
    fputc('[', f);
    for (int i = 0; i < v.len(); i++) {
        if (i) fputc(',', f);
        put(f, v[i]);
    }
    fputc(']', f);
}
template <class T> void put(FILE *f, const HeapVec<T> &v) {
    fputc('[', f);
    for (int i = 0; i < v.len(); i++) {
        if (i) fputc(',', f);
        put(f, v[i]);
    }
    fputc(']', f);
}
LOCAL void putCampaigns(FILE *f, const HeapVec<Campaign *> &v) {
    fputc('[', f);
    for (int i = 0; i < v.len(); i++) {
        if (i) fputc(',', f);
        put(f, *v[i]);
    }
    fputc(']', f);
}
template <class V> void put(FILE *f, const NationMap<V> &m) {
    fputc('{', f);
    bool first = true;
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!m.hasAt(i)) continue;
        if (!first) fputc(',', f);
        first = false;
        put(f, NationOrder[i]);
        fputc(':', f);
        put(f, m.vals[i]);
    }
    fputc('}', f);
}
template <class V> void put(FILE *f, const NationMatrix<V> &m) {
    fputc('{', f);
    bool first = true;
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!m.hasRowAt(i)) continue;
        if (!first) fputc(',', f);
        first = false;
        put(f, NationOrder[i]);
        fputc(':', f);
        put(f, m.rows[i]);
    }
    fputc('}', f);
}
template <class V, int N> void putMap(FILE *f, const SMap<V, N> &m) {
    fputc('{', f);
    for (int i = 0; i < m.len(); i++) {
        if (i) fputc(',', f);
        put(f, m.keys[i]);
        fputc(':', f);
        put(f, m.vals[i]);
    }
    fputc('}', f);
}
LOCAL void put(FILE *f, const NationTable &t) {
    fputc('{', f);
    bool first = true;
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!t.slots[i]) continue;
        if (!first) fputc(',', f);
        first = false;
        put(f, NationOrder[i]);
        fputc(':', f);
        put(f, *t.slots[i]);
    }
    fputc('}', f);
}

LOCAL void put(FILE *f, const Nation &v) {
    fputc('{', f);
    fputs("\"id\":", f);
    put(f, v.ID);
    fputs(",\"name\":", f);
    put(f, v.Name);
    fputs(",\"short_name\":", f);
    put(f, v.ShortName);
    fputs(",\"capital\":", f);
    put(f, v.Capital);
    fputs(",\"region_desc\":", f);
    put(f, v.RegionDesc);
    fputs(",\"society_desc\":", f);
    put(f, v.SocietyDesc);
    fputs(",\"currency_name\":", f);
    put(f, v.CurrencyName);
    fputs(",\"is_coastal\":", f);
    put(f, v.IsCoastal);
    fputs(",\"is_island\":", f);
    put(f, v.IsIsland);
    fputs(",\"attractiveness\":", f);
    put(f, v.Attractiveness);
    fputs(",\"friendliness\":", f);
    put(f, v.Friendliness);
    fputs(",\"warlikeness\":", f);
    put(f, v.Warlikeness);
    fputs(",\"industriousness\":", f);
    put(f, v.Industriousness);
    fputs(",\"guile\":", f);
    put(f, v.Guile);
    fputs(",\"repair_fund\":", f);
    put(f, v.RepairFund);
    fputs(",\"smallholders\":", f);
    put(f, v.Smallholders);
    fputs(",\"urban_free\":", f);
    put(f, v.UrbanFree);
    fputs(",\"slaves\":", f);
    put(f, v.Slaves);
    fputs(",\"estate_share\":", f);
    put(f, v.EstateShare);
    fputs(",\"monetization\":", f);
    put(f, v.Monetization);
    fputs(",\"treasury\":", f);
    put(f, v.Treasury);
    fputs(",\"coin_purity\":", f);
    put(f, v.CoinPurity);
    fputs(",\"grain_stores\":", f);
    put(f, v.GrainStores);
    fputs(",\"granaries\":", f);
    put(f, v.Granaries);
    fputs(",\"grain_sold_this_year\":", f);
    put(f, v.GrainSoldThisYear);
    fputs(",\"provinces\":", f);
    put(f, v.Provinces);
    fputs(",\"doctrine_id\":", f);
    put(f, v.DoctrineID);
    fputs(",\"service_term\":", f);
    put(f, v.ServiceTerm);
    fputs(",\"standing_troops\":", f);
    put(f, v.StandingTroops);
    fputs(",\"troop_cohorts\":", f);
    put(f, v.TroopCohorts);
    fputs(",\"short_term_raised_this_year\":", f);
    put(f, v.ShortTermRaisedThisYear);
    fputs(",\"last_short_term_mustered\":", f);
    put(f, v.LastShortTermMustered);
    fputs(",\"last_career_retired\":", f);
    put(f, v.LastCareerRetired);
    fputs(",\"militia_troops\":", f);
    put(f, v.MilitiaTroops);
    fputs(",\"militia_initial_this_year\":", f);
    put(f, v.MilitiaInitialThisYear);
    fputs(",\"militia_raised_this_year\":", f);
    put(f, v.MilitiaRaisedThisYear);
    fputs(",\"fast_cavalry\":", f);
    put(f, v.FastCavalry);
    fputs(",\"chariots\":", f);
    put(f, v.Chariots);
    fputs(",\"fleet\":", f);
    put(f, v.Fleet);
    fputs(",\"army_training\":", f);
    put(f, v.ArmyTraining);
    fputs(",\"failed_attacks\":", f);
    put(f, v.FailedAttacks);
    fputs(",\"peace_refused_until\":", f);
    put(f, v.PeaceRefusedUntil);
    fputs(",\"design\":", f);
    putPtr(f, v.Design);
    fputs(",\"envoy_memory\":", f);
    putMap(f, v.EnvoyMemory);
    fputs(",\"fortifications\":", f);
    put(f, v.Fortifications);
    fputs(",\"general\":", f);
    put(f, v.General);
    fputs(",\"deputy\":", f);
    put(f, v.Deputy);
    fputs(",\"reform_target_id\":", f);
    if (v.ReformTargetID[0] == 0)
        fputs("null", f);
    else
        put(f, v.ReformTargetID);
    fputs(",\"reform_years_left\":", f);
    put(f, v.ReformYearsLeft);
    fputs(",\"stability\":", f);
    put(f, v.Stability);
    fputs(",\"slave_unrest\":", f);
    put(f, v.SlaveUnrest);
    fputs(",\"assimilation_unrest\":", f);
    put(f, v.AssimilationUnrest);
    fputs(",\"prestige\":", f);
    put(f, v.Prestige);
    fputs(",\"captives\":", f);
    put(f, v.Captives);
    fputs(",\"greer\":", f);
    put(f, v.Greer);
    fputs(",\"tech\":", f);
    put(f, v.Tech);
    fputs(",\"policy\":", f);
    put(f, v.Policy);
    fputs(",\"religion\":", f);
    put(f, v.Religion);
    fputs(",\"ruler_location\":", f);
    put(f, v.RulerLocation);
    fputs(",\"alive\":", f);
    put(f, v.Alive);
    fputs(",\"conquered_by\":", f);
    put(f, v.ConqueredBy);
    fputs(",\"last_coin_net\":", f);
    put(f, v.LastCoinNet);
    fputs(",\"last_grain_net\":", f);
    put(f, v.LastGrainNet);
    fputs(",\"last_births_k\":", f);
    put(f, v.LastBirthsK);
    fputs(",\"last_deaths_k\":", f);
    put(f, v.LastDeathsK);
    fputs(",\"battle_deaths_this_year_k\":", f);
    put(f, v.BattleDeathsThisYearK);
    fputs(",\"last_weather\":", f);
    put(f, v.LastWeather);
    fputs(",\"plague_cooldown\":", f);
    put(f, v.PlagueCooldown);
    fputc('}', f);
}

LOCAL void put(FILE *f, const TempleState &v) {
    fputc('{', f);
    fputs("\"state_religion_id\":", f);
    put(f, v.StateReligionID);
    fputs(",\"faith_shares\":", f);
    putMap(f, v.FaithShares);
    fputs(",\"priesthood_name\":", f);
    put(f, v.PriesthoodName);
    fputs(",\"priesthood_influence\":", f);
    put(f, v.PriesthoodInfluence);
    fputs(",\"priesthood_satisfaction\":", f);
    put(f, v.PriesthoodSatisfaction);
    fputs(",\"temple_wealth\":", f);
    put(f, v.TempleWealth);
    fputs(",\"temple_network\":", f);
    put(f, v.TempleNetwork);
    fputs(",\"great_temples\":", f);
    put(f, v.GreatTemples);
    fputs(",\"policy\":", f);
    put(f, v.Policy);
    fputs(",\"rites_held_this_year\":", f);
    put(f, v.RitesHeldThisYear);
    fputs(",\"last_popular_offerings\":", f);
    put(f, v.LastPopularOfferings);
    fputs(",\"pending_request\":", f);
    putPtr(f, v.PendingRequest);
    fputc('}', f);
}

LOCAL void put(FILE *f, const ReligiousRequest &v) {
    fputc('{', f);
    fputs("\"kind\":", f);
    put(f, v.Kind);
    fputs(",\"title\":", f);
    put(f, v.Title);
    fputs(",\"description\":", f);
    put(f, v.Description);
    fputs(",\"target_nation_id\":", f);
    put(f, v.TargetNationID);
    fputs(",\"coin_cost\":", f);
    put(f, v.CoinCost);
    fputs(",\"timber_cost\":", f);
    put(f, v.TimberCost);
    fputs(",\"years_left\":", f);
    put(f, v.YearsLeft);
    fputs(",\"accepted\":", f);
    put(f, v.Accepted);
    fputc('}', f);
}

LOCAL void put(FILE *f, const PolicyState &v) {
    fputc('{', f);
    fputs("\"tax_level\":", f);
    put(f, v.TaxLevel);
    fputs(",\"land_policy\":", f);
    put(f, v.LandPolicy);
    fputs(",\"capital_stance\":", f);
    put(f, v.CapitalStance);
    fputs(",\"works_focus\":", f);
    put(f, v.WorksFocus);
    fputs(",\"tech_patronage\":", f);
    put(f, v.TechPatronage);
    fputs(",\"slavery_policy\":", f);
    put(f, v.SlaveryPolicy);
    fputs(",\"coin_policy\":", f);
    put(f, v.CoinPolicy);
    fputs(",\"captive_policy\":", f);
    put(f, v.CaptivePolicy);
    fputc('}', f);
}

LOCAL void put(FILE *f, const TechState &v) {
    fputc('{', f);
    fputs("\"agronomy\":", f);
    put(f, v.Agronomy);
    fputs(",\"agronomy_progress\":", f);
    put(f, v.AgronomyProgress);
    fputs(",\"mechanics\":", f);
    put(f, v.Mechanics);
    fputs(",\"mechanics_progress\":", f);
    put(f, v.MechanicsProgress);
    fputs(",\"civic\":", f);
    put(f, v.Civic);
    fputs(",\"civic_progress\":", f);
    put(f, v.CivicProgress);
    fputs(",\"philosophy\":", f);
    put(f, v.Philosophy);
    fputs(",\"philosophy_progress\":", f);
    put(f, v.PhilosophyProgress);
    fputs(",\"focus\":", f);
    put(f, v.Focus);
    fputc('}', f);
}

LOCAL void put(FILE *f, const GreerState &v) {
    fputc('{', f);
    fputs("\"soil_fertility\":", f);
    put(f, v.SoilFertility);
    fputs(",\"forests\":", f);
    put(f, v.Forests);
    fputs(",\"mine_reserves\":", f);
    put(f, v.MineReserves);
    fputs(",\"virgin_land\":", f);
    put(f, v.VirginLand);
    fputs(",\"capital\":", f);
    put(f, v.Capital);
    fputs(",\"roads\":", f);
    put(f, v.Roads);
    fputs(",\"canals\":", f);
    put(f, v.Canals);
    fputs(",\"aqueducts\":", f);
    put(f, v.Aqueducts);
    fputs(",\"harbors\":", f);
    put(f, v.Harbors);
    fputs(",\"waste\":", f);
    put(f, v.Waste);
    fputs(",\"peak_capital\":", f);
    put(f, v.Peak);
    fputs(",\"last_capital\":", f);
    put(f, v.LastCapital);
    fputs(",\"last_production\":", f);
    put(f, v.LastProduction);
    fputs(",\"last_maintenance\":", f);
    put(f, v.LastMaintenance);
    fputs(",\"last_surplus\":", f);
    put(f, v.LastSurplus);
    fputs(",\"crisis_type\":", f);
    put(f, v.CrisisType);
    fputs(",\"collapse_stage\":", f);
    put(f, v.CollapseStage);
    fputs(",\"crisis_streak\":", f);
    put(f, v.CrisisStreak);
    fputc('}', f);
}

LOCAL void put(FILE *f, const CaptiveCohort &v) {
    fputc('{', f);
    fputs("\"origin_id\":", f);
    put(f, v.OriginID);
    fputs(",\"kind\":", f);
    put(f, v.Kind);
    fputs(",\"status\":", f);
    put(f, v.Status);
    fputs(",\"count\":", f);
    put(f, v.Count);
    fputs(",\"amount_k\":", f);
    put(f, v.AmountK);
    fputs(",\"years_held\":", f);
    put(f, v.YearsHeld);
    fputs(",\"foreign_restive_years\":", f);
    put(f, v.ForeignRestiveYears);
    fputc('}', f);
}

LOCAL void put(FILE *f, const Deputy &v) {
    fputc('{', f);
    fputs("\"name\":", f);
    put(f, v.Name);
    fputs(",\"competence\":", f);
    put(f, v.Competence);
    fputs(",\"loyalty\":", f);
    put(f, v.Loyalty);
    fputs(",\"years_in_post\":", f);
    put(f, v.YearsInPost);
    fputs(",\"title\":", f);
    put(f, v.Title);
    fputs(",\"personality\":", f);
    put(f, v.Personality);
    fputc('}', f);
}

LOCAL void put(FILE *f, const General &v) {
    fputc('{', f);
    fputs("\"name\":", f);
    put(f, v.Name);
    fputs(",\"competence\":", f);
    put(f, v.Competence);
    fputs(",\"loyalty\":", f);
    put(f, v.Loyalty);
    fputs(",\"years_in_post\":", f);
    put(f, v.YearsInPost);
    fputs(",\"trait\":", f);
    put(f, v.Trait);
    fputs(",\"battles_won\":", f);
    put(f, v.BattlesWon);
    fputs(",\"battles_lost\":", f);
    put(f, v.BattlesLost);
    fputc('}', f);
}

LOCAL void put(FILE *f, const WarDesign &v) {
    fputc('{', f);
    fputs("\"target_id\":", f);
    put(f, v.TargetID);
    fputs(",\"since\":", f);
    put(f, v.Since);
    fputs(",\"ready_in\":", f);
    put(f, v.ReadyIn);
    fputc('}', f);
}

LOCAL void put(FILE *f, const TroopCohort &v) {
    fputc('{', f);
    fputs("\"count\":", f);
    put(f, v.Count);
    fputs(",\"term\":", f);
    put(f, v.Term);
    fputs(",\"years_served\":", f);
    put(f, v.YearsServed);
    fputc('}', f);
}

LOCAL void put(FILE *f, const WorldState &v) {
    fputc('{', f);
    fputs("\"year\":", f);
    put(f, v.Year);
    fputs(",\"max_years\":", f);
    put(f, v.MaxYears);
    fputs(",\"player_id\":", f);
    put(f, v.PlayerID);
    fputs(",\"ruler_name\":", f);
    put(f, v.RulerName);
    fputs(",\"climate_phase\":", f);
    put(f, v.ClimatePhase);
    fputs(",\"climate_years_left\":", f);
    put(f, v.ClimateYearsLeft);
    fputs(",\"nations\":", f);
    put(f, v.Nations);
    fputs(",\"relations\":", f);
    put(f, v.Relations);
    fputs(",\"wars\":", f);
    put(f, v.Wars);
    fputs(",\"trade_pacts\":", f);
    put(f, v.TradePacts);
    fputs(",\"alliances\":", f);
    put(f, v.Alliances);
    fputs(",\"tributes\":", f);
    put(f, v.Tributes);
    fputs(",\"truces\":", f);
    putMap(f, v.Truces);
    fputs(",\"undermined_alliances\":", f);
    putMap(f, v.UnderminedAlliances);
    fputs(",\"military_prisoners\":", f);
    put(f, v.MilitaryPrisoners);
    fputs(",\"civilian_captives\":", f);
    put(f, v.CivilianCaptives);
    fputs(",\"captured_priests\":", f);
    put(f, v.CapturedPriests);
    fputs(",\"province_owners\":", f);
    putMap(f, v.ProvinceOwners);
    fputs(",\"turn_actions_used\":", f);
    put(f, v.TurnActionsUsed);
    fputs(",\"campaigns\":", f);
    putCampaigns(f, v.Campaigns);
    fputs(",\"chronicle\":", f);
    put(f, v.Chronicle);
    fputs(",\"rng_seed\":", f);
    put(f, v.RNGSeed);
    fputs(",\"next_campaign_num\":", f);
    put(f, v.NextCampaignNum);
    fputs(",\"game_over\":", f);
    put(f, v.GameOver);
    fputs(",\"endless_mode\":", f);
    put(f, v.EndlessMode);
    fputs(",\"deputy_year\":", f);
    put(f, v.DeputyYear);
    fputs(",\"deputy_letter\":", f);
    put(f, v.DeputyLetter);
    fputs(",\"rules_version\":", f);
    put(f, v.RulesVersion);
    fputs(",\"returning_armies\":", f);
    put(f, v.ReturningArmies);
    fputc('}', f);
}

LOCAL void put(FILE *f, const ReturningArmy &v) {
    fputc('{', f);
    fputs("\"nation_id\":", f);
    put(f, v.NationID);
    fputs(",\"from\":", f);
    put(f, v.From);
    fputs(",\"troops\":", f);
    put(f, v.Troops);
    fputs(",\"cavalry\":", f);
    put(f, v.Cavalry);
    fputs(",\"chariots\":", f);
    put(f, v.Chariots);
    fputs(",\"fleet\":", f);
    put(f, v.Fleet);
    fputs(",\"years_left\":", f);
    put(f, v.YearsLeft);
    fputc('}', f);
}

LOCAL void put(FILE *f, const Campaign &v) {
    fputc('{', f);
    fputs("\"id\":", f);
    put(f, v.ID);
    fputs(",\"attacker_id\":", f);
    put(f, v.AttackerID);
    fputs(",\"defender_id\":", f);
    put(f, v.DefenderID);
    fputs(",\"objective\":", f);
    put(f, v.Objective);
    fputs(",\"troops_committed\":", f);
    put(f, v.TroopsCommitted);
    fputs(",\"cavalry_committed\":", f);
    put(f, v.CavalryCommitted);
    fputs(",\"chariots_committed\":", f);
    put(f, v.ChariotsCommitted);
    fputs(",\"fleet_committed\":", f);
    put(f, v.FleetCommitted);
    fputs(",\"distance_years\":", f);
    put(f, v.DistanceYears);
    fputs(",\"terrain\":", f);
    put(f, v.Terrain);
    fputs(",\"general_name\":", f);
    put(f, v.GeneralName);
    fputs(",\"ruler_present\":", f);
    put(f, v.RulerPresent);
    fputs(",\"turns_active\":", f);
    put(f, v.TurnsActive);
    fputs(",\"progress\":", f);
    put(f, v.Progress);
    fputs(",\"supply_level\":", f);
    put(f, v.SupplyLevel);
    fputs(",\"supply_mode\":", f);
    put(f, v.SupplyMode);
    fputs(",\"frontier\":", f);
    put(f, v.Frontier);
    fputs(",\"march_years_left\":", f);
    put(f, v.MarchYearsLeft);
    fputs(",\"years_away\":", f);
    put(f, v.YearsAway);
    fputs(",\"surprise_attack\":", f);
    put(f, v.SurpriseAttack);
    fputs(",\"dead_of_sickness\":", f);
    put(f, v.DeadOfSickness);
    fputs(",\"sick_this_year\":", f);
    put(f, v.SickThisYear);
    fputs(",\"transit_path\":", f);
    put(f, v.TransitPath);
    fputc('}', f);
}

LOCAL void put(FILE *f, const Tribute &v) {
    fputc('{', f);
    fputs("\"overlord\":", f);
    put(f, v.Overlord);
    fputs(",\"amount\":", f);
    put(f, v.Amount);
    fputc('}', f);
}

void DumpWorldJSON(WorldState *world, FILE *f) { put(f, *world); }

// ---------------------------------------------------------------------------------------------
// Reading. A null leaves the field as it is; an unknown name is skipped, as Go does.
// ---------------------------------------------------------------------------------------------

static char g_text[4096];        // the string being read
static char g_name[64];          // the field or key name being read
static WorldState *g_loading;    // the world being filled, for its campaign pool

// A string that names a realm becomes that realm's canonical id; any other is kept.
LOCAL Str lasting(const char *s) {
    Str k = nationKey(s);
    return k[0] ? k : keep(s);
}
LOCAL void get(JsonIn &in, Str &v) {
    if (!v) v = "";
    if (in.readNull()) return;
    in.readString(g_text, sizeof g_text);
    if (in.ok()) v = lasting(g_text);
}
LOCAL void get(JsonIn &in, Int &v) {
    if (in.readNull()) return;
    v = (Int)in.readNumber();
}
LOCAL void get(JsonIn &in, real &v) {
    if (in.readNull()) return;
    v = in.readNumber();
}
LOCAL void get(JsonIn &in, bool &v) {
    if (in.readNull()) return;
    v = in.readBool();
}
LOCAL void get(JsonIn &in, i64 &v) {
    if (in.readNull()) return;
    v = in.readInt64();
}
LOCAL void get(JsonIn &in, NationPair &p) {
    if (in.readNull()) return;
    in.expect('[');
    get(in, p.a);
    in.expect(',');
    get(in, p.b);
    in.expect(']');
}
LOCAL void get(JsonIn &in, ChronicleLog &c) {
    if (in.readNull()) return;
    in.expect('[');
    c.clear();
    if (in.eat(']')) return;
    do {
        in.readString(g_text, sizeof g_text);
        if (in.ok()) c.push(g_text);
    } while (in.ok() && in.eat(','));
    in.expect(']');
}

LOCAL void get(JsonIn &in, Nation &v);
LOCAL void get(JsonIn &in, TempleState &v);
LOCAL void get(JsonIn &in, ReligiousRequest &v);
LOCAL void get(JsonIn &in, PolicyState &v);
LOCAL void get(JsonIn &in, TechState &v);
LOCAL void get(JsonIn &in, GreerState &v);
LOCAL void get(JsonIn &in, CaptiveCohort &v);
LOCAL void get(JsonIn &in, Deputy &v);
LOCAL void get(JsonIn &in, General &v);
LOCAL void get(JsonIn &in, WarDesign &v);
LOCAL void get(JsonIn &in, TroopCohort &v);
LOCAL void get(JsonIn &in, WorldState &v);
LOCAL void get(JsonIn &in, ReturningArmy &v);
LOCAL void get(JsonIn &in, Campaign &v);
LOCAL void get(JsonIn &in, Tribute &v);

template <class T, int N> void get(JsonIn &in, FixedVec<T, N> &v) {
    if (in.readNull()) return;
    in.expect('[');
    v.clear();
    if (in.eat(']')) return;
    do {
        T item = T();
        get(in, item);
        if (in.ok() && !v.full()) v.push(item);
    } while (in.ok() && in.eat(','));
    in.expect(']');
}
template <class T> void get(JsonIn &in, HeapVec<T> &v) {
    if (in.readNull()) return;
    in.expect('[');
    v.clear();
    if (in.eat(']')) return;
    do {
        T item = T();
        get(in, item);
        if (in.ok()) v.push(item);
    } while (in.ok() && in.eat(','));
    in.expect(']');
}
LOCAL void getCampaigns(JsonIn &in, HeapVec<Campaign *> &v) {
    if (in.readNull()) return;
    in.expect('[');
    v.clear();
    if (in.eat(']')) return;
    do {
        if (in.readNull()) continue;
        Campaign *c = g_loading->allocCampaign();
        get(in, *c);
        v.push(c);
    } while (in.ok() && in.eat(','));
    in.expect(']');
}
template <class V> void get(JsonIn &in, NationMap<V> &m) {
    if (in.readNull()) return;
    in.expect('{');
    m.make();
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        Str id = nationKey(g_name);
        if (id[0] == 0) {
            in.skipValue();
            continue;
        }
        get(in, m.at(id));
    } while (in.ok() && in.eat(','));
    in.expect('}');
}
template <class V> void get(JsonIn &in, NationMatrix<V> &m) {
    if (in.readNull()) return;
    in.expect('{');
    m.make();
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        Str id = nationKey(g_name);
        if (id[0] == 0) {
            in.skipValue();
            continue;
        }
        get(in, m.row(id));
    } while (in.ok() && in.eat(','));
    in.expect('}');
}
template <class V, int N> void getMap(JsonIn &in, SMap<V, N> &m) {
    if (in.readNull()) return;
    in.expect('{');
    m.make();
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (m.len() >= N && !m.has(g_name)) {
            in.skipValue();
            continue;
        }
        Str key = lasting(g_name);
        get(in, m.at(key));
    } while (in.ok() && in.eat(','));
    in.expect('}');
}
LOCAL void get(JsonIn &in, NationTable &t) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        Str id = nationKey(g_name);
        if (id[0] == 0 || in.readNull()) {
            if (id[0] == 0) in.skipValue();
            continue;
        }
        get(in, *t.add(id));
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, Nation &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "id") == 0) {
            get(in, v.ID);
        } else if (strcmp(g_name, "name") == 0) {
            get(in, v.Name);
        } else if (strcmp(g_name, "short_name") == 0) {
            get(in, v.ShortName);
        } else if (strcmp(g_name, "capital") == 0) {
            get(in, v.Capital);
        } else if (strcmp(g_name, "region_desc") == 0) {
            get(in, v.RegionDesc);
        } else if (strcmp(g_name, "society_desc") == 0) {
            get(in, v.SocietyDesc);
        } else if (strcmp(g_name, "currency_name") == 0) {
            get(in, v.CurrencyName);
        } else if (strcmp(g_name, "is_coastal") == 0) {
            get(in, v.IsCoastal);
        } else if (strcmp(g_name, "is_island") == 0) {
            get(in, v.IsIsland);
        } else if (strcmp(g_name, "attractiveness") == 0) {
            get(in, v.Attractiveness);
        } else if (strcmp(g_name, "friendliness") == 0) {
            get(in, v.Friendliness);
        } else if (strcmp(g_name, "warlikeness") == 0) {
            get(in, v.Warlikeness);
        } else if (strcmp(g_name, "industriousness") == 0) {
            get(in, v.Industriousness);
        } else if (strcmp(g_name, "guile") == 0) {
            get(in, v.Guile);
        } else if (strcmp(g_name, "repair_fund") == 0) {
            get(in, v.RepairFund);
        } else if (strcmp(g_name, "smallholders") == 0) {
            get(in, v.Smallholders);
        } else if (strcmp(g_name, "urban_free") == 0) {
            get(in, v.UrbanFree);
        } else if (strcmp(g_name, "slaves") == 0) {
            get(in, v.Slaves);
        } else if (strcmp(g_name, "estate_share") == 0) {
            get(in, v.EstateShare);
        } else if (strcmp(g_name, "monetization") == 0) {
            get(in, v.Monetization);
        } else if (strcmp(g_name, "treasury") == 0) {
            get(in, v.Treasury);
        } else if (strcmp(g_name, "coin_purity") == 0) {
            get(in, v.CoinPurity);
        } else if (strcmp(g_name, "grain_stores") == 0) {
            get(in, v.GrainStores);
        } else if (strcmp(g_name, "granaries") == 0) {
            get(in, v.Granaries);
        } else if (strcmp(g_name, "grain_sold_this_year") == 0) {
            get(in, v.GrainSoldThisYear);
        } else if (strcmp(g_name, "provinces") == 0) {
            get(in, v.Provinces);
        } else if (strcmp(g_name, "doctrine_id") == 0) {
            get(in, v.DoctrineID);
        } else if (strcmp(g_name, "service_term") == 0) {
            get(in, v.ServiceTerm);
        } else if (strcmp(g_name, "standing_troops") == 0) {
            get(in, v.StandingTroops);
        } else if (strcmp(g_name, "troop_cohorts") == 0) {
            get(in, v.TroopCohorts);
        } else if (strcmp(g_name, "short_term_raised_this_year") == 0) {
            get(in, v.ShortTermRaisedThisYear);
        } else if (strcmp(g_name, "last_short_term_mustered") == 0) {
            get(in, v.LastShortTermMustered);
        } else if (strcmp(g_name, "last_career_retired") == 0) {
            get(in, v.LastCareerRetired);
        } else if (strcmp(g_name, "militia_troops") == 0) {
            get(in, v.MilitiaTroops);
        } else if (strcmp(g_name, "militia_initial_this_year") == 0) {
            get(in, v.MilitiaInitialThisYear);
        } else if (strcmp(g_name, "militia_raised_this_year") == 0) {
            get(in, v.MilitiaRaisedThisYear);
        } else if (strcmp(g_name, "fast_cavalry") == 0) {
            get(in, v.FastCavalry);
        } else if (strcmp(g_name, "chariots") == 0) {
            get(in, v.Chariots);
        } else if (strcmp(g_name, "fleet") == 0) {
            get(in, v.Fleet);
        } else if (strcmp(g_name, "army_training") == 0) {
            get(in, v.ArmyTraining);
        } else if (strcmp(g_name, "failed_attacks") == 0) {
            get(in, v.FailedAttacks);
        } else if (strcmp(g_name, "peace_refused_until") == 0) {
            get(in, v.PeaceRefusedUntil);
        } else if (strcmp(g_name, "design") == 0) {
            if (in.readNull()) {
                v.Design = 0;
            } else {
                get(in, v.DesignStore);
                v.Design = &v.DesignStore;
            }
        } else if (strcmp(g_name, "envoy_memory") == 0) {
            getMap(in, v.EnvoyMemory);
        } else if (strcmp(g_name, "fortifications") == 0) {
            get(in, v.Fortifications);
        } else if (strcmp(g_name, "general") == 0) {
            get(in, v.General);
        } else if (strcmp(g_name, "deputy") == 0) {
            get(in, v.Deputy);
        } else if (strcmp(g_name, "reform_target_id") == 0) {
            if (in.readNull())
                v.ReformTargetID = "";
            else
                get(in, v.ReformTargetID);
        } else if (strcmp(g_name, "reform_years_left") == 0) {
            get(in, v.ReformYearsLeft);
        } else if (strcmp(g_name, "stability") == 0) {
            get(in, v.Stability);
        } else if (strcmp(g_name, "slave_unrest") == 0) {
            get(in, v.SlaveUnrest);
        } else if (strcmp(g_name, "assimilation_unrest") == 0) {
            get(in, v.AssimilationUnrest);
        } else if (strcmp(g_name, "prestige") == 0) {
            get(in, v.Prestige);
        } else if (strcmp(g_name, "captives") == 0) {
            get(in, v.Captives);
        } else if (strcmp(g_name, "greer") == 0) {
            get(in, v.Greer);
        } else if (strcmp(g_name, "tech") == 0) {
            get(in, v.Tech);
        } else if (strcmp(g_name, "policy") == 0) {
            get(in, v.Policy);
        } else if (strcmp(g_name, "religion") == 0) {
            get(in, v.Religion);
        } else if (strcmp(g_name, "ruler_location") == 0) {
            get(in, v.RulerLocation);
        } else if (strcmp(g_name, "alive") == 0) {
            get(in, v.Alive);
        } else if (strcmp(g_name, "conquered_by") == 0) {
            get(in, v.ConqueredBy);
        } else if (strcmp(g_name, "last_coin_net") == 0) {
            get(in, v.LastCoinNet);
        } else if (strcmp(g_name, "last_grain_net") == 0) {
            get(in, v.LastGrainNet);
        } else if (strcmp(g_name, "last_births_k") == 0) {
            get(in, v.LastBirthsK);
        } else if (strcmp(g_name, "last_deaths_k") == 0) {
            get(in, v.LastDeathsK);
        } else if (strcmp(g_name, "battle_deaths_this_year_k") == 0) {
            get(in, v.BattleDeathsThisYearK);
        } else if (strcmp(g_name, "last_weather") == 0) {
            get(in, v.LastWeather);
        } else if (strcmp(g_name, "plague_cooldown") == 0) {
            get(in, v.PlagueCooldown);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, TempleState &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "state_religion_id") == 0) {
            get(in, v.StateReligionID);
        } else if (strcmp(g_name, "faith_shares") == 0) {
            getMap(in, v.FaithShares);
        } else if (strcmp(g_name, "priesthood_name") == 0) {
            get(in, v.PriesthoodName);
        } else if (strcmp(g_name, "priesthood_influence") == 0) {
            get(in, v.PriesthoodInfluence);
        } else if (strcmp(g_name, "priesthood_satisfaction") == 0) {
            get(in, v.PriesthoodSatisfaction);
        } else if (strcmp(g_name, "temple_wealth") == 0) {
            get(in, v.TempleWealth);
        } else if (strcmp(g_name, "temple_network") == 0) {
            get(in, v.TempleNetwork);
        } else if (strcmp(g_name, "great_temples") == 0) {
            get(in, v.GreatTemples);
        } else if (strcmp(g_name, "policy") == 0) {
            get(in, v.Policy);
        } else if (strcmp(g_name, "rites_held_this_year") == 0) {
            get(in, v.RitesHeldThisYear);
        } else if (strcmp(g_name, "last_popular_offerings") == 0) {
            get(in, v.LastPopularOfferings);
        } else if (strcmp(g_name, "pending_request") == 0) {
            if (in.readNull()) {
                v.PendingRequest = 0;
            } else {
                get(in, v.PendingStore);
                v.PendingRequest = &v.PendingStore;
            }
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, ReligiousRequest &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "kind") == 0) {
            get(in, v.Kind);
        } else if (strcmp(g_name, "title") == 0) {
            get(in, v.Title);
        } else if (strcmp(g_name, "description") == 0) {
            get(in, v.Description);
        } else if (strcmp(g_name, "target_nation_id") == 0) {
            get(in, v.TargetNationID);
        } else if (strcmp(g_name, "coin_cost") == 0) {
            get(in, v.CoinCost);
        } else if (strcmp(g_name, "timber_cost") == 0) {
            get(in, v.TimberCost);
        } else if (strcmp(g_name, "years_left") == 0) {
            get(in, v.YearsLeft);
        } else if (strcmp(g_name, "accepted") == 0) {
            get(in, v.Accepted);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, PolicyState &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "tax_level") == 0) {
            get(in, v.TaxLevel);
        } else if (strcmp(g_name, "land_policy") == 0) {
            get(in, v.LandPolicy);
        } else if (strcmp(g_name, "capital_stance") == 0) {
            get(in, v.CapitalStance);
        } else if (strcmp(g_name, "works_focus") == 0) {
            get(in, v.WorksFocus);
        } else if (strcmp(g_name, "tech_patronage") == 0) {
            get(in, v.TechPatronage);
        } else if (strcmp(g_name, "slavery_policy") == 0) {
            get(in, v.SlaveryPolicy);
        } else if (strcmp(g_name, "coin_policy") == 0) {
            get(in, v.CoinPolicy);
        } else if (strcmp(g_name, "captive_policy") == 0) {
            get(in, v.CaptivePolicy);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, TechState &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "agronomy") == 0) {
            get(in, v.Agronomy);
        } else if (strcmp(g_name, "agronomy_progress") == 0) {
            get(in, v.AgronomyProgress);
        } else if (strcmp(g_name, "mechanics") == 0) {
            get(in, v.Mechanics);
        } else if (strcmp(g_name, "mechanics_progress") == 0) {
            get(in, v.MechanicsProgress);
        } else if (strcmp(g_name, "civic") == 0) {
            get(in, v.Civic);
        } else if (strcmp(g_name, "civic_progress") == 0) {
            get(in, v.CivicProgress);
        } else if (strcmp(g_name, "philosophy") == 0) {
            get(in, v.Philosophy);
        } else if (strcmp(g_name, "philosophy_progress") == 0) {
            get(in, v.PhilosophyProgress);
        } else if (strcmp(g_name, "focus") == 0) {
            get(in, v.Focus);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, GreerState &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "soil_fertility") == 0) {
            get(in, v.SoilFertility);
        } else if (strcmp(g_name, "forests") == 0) {
            get(in, v.Forests);
        } else if (strcmp(g_name, "mine_reserves") == 0) {
            get(in, v.MineReserves);
        } else if (strcmp(g_name, "virgin_land") == 0) {
            get(in, v.VirginLand);
        } else if (strcmp(g_name, "capital") == 0) {
            get(in, v.Capital);
        } else if (strcmp(g_name, "roads") == 0) {
            get(in, v.Roads);
        } else if (strcmp(g_name, "canals") == 0) {
            get(in, v.Canals);
        } else if (strcmp(g_name, "aqueducts") == 0) {
            get(in, v.Aqueducts);
        } else if (strcmp(g_name, "harbors") == 0) {
            get(in, v.Harbors);
        } else if (strcmp(g_name, "waste") == 0) {
            get(in, v.Waste);
        } else if (strcmp(g_name, "peak_capital") == 0) {
            get(in, v.Peak);
        } else if (strcmp(g_name, "last_capital") == 0) {
            get(in, v.LastCapital);
        } else if (strcmp(g_name, "last_production") == 0) {
            get(in, v.LastProduction);
        } else if (strcmp(g_name, "last_maintenance") == 0) {
            get(in, v.LastMaintenance);
        } else if (strcmp(g_name, "last_surplus") == 0) {
            get(in, v.LastSurplus);
        } else if (strcmp(g_name, "crisis_type") == 0) {
            get(in, v.CrisisType);
        } else if (strcmp(g_name, "collapse_stage") == 0) {
            get(in, v.CollapseStage);
        } else if (strcmp(g_name, "crisis_streak") == 0) {
            get(in, v.CrisisStreak);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, CaptiveCohort &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "origin_id") == 0) {
            get(in, v.OriginID);
        } else if (strcmp(g_name, "kind") == 0) {
            get(in, v.Kind);
        } else if (strcmp(g_name, "status") == 0) {
            get(in, v.Status);
        } else if (strcmp(g_name, "count") == 0) {
            get(in, v.Count);
        } else if (strcmp(g_name, "amount_k") == 0) {
            get(in, v.AmountK);
        } else if (strcmp(g_name, "years_held") == 0) {
            get(in, v.YearsHeld);
        } else if (strcmp(g_name, "foreign_restive_years") == 0) {
            get(in, v.ForeignRestiveYears);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, Deputy &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "name") == 0) {
            get(in, v.Name);
        } else if (strcmp(g_name, "competence") == 0) {
            get(in, v.Competence);
        } else if (strcmp(g_name, "loyalty") == 0) {
            get(in, v.Loyalty);
        } else if (strcmp(g_name, "years_in_post") == 0) {
            get(in, v.YearsInPost);
        } else if (strcmp(g_name, "title") == 0) {
            get(in, v.Title);
        } else if (strcmp(g_name, "personality") == 0) {
            get(in, v.Personality);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, General &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "name") == 0) {
            get(in, v.Name);
        } else if (strcmp(g_name, "competence") == 0) {
            get(in, v.Competence);
        } else if (strcmp(g_name, "loyalty") == 0) {
            get(in, v.Loyalty);
        } else if (strcmp(g_name, "years_in_post") == 0) {
            get(in, v.YearsInPost);
        } else if (strcmp(g_name, "trait") == 0) {
            get(in, v.Trait);
        } else if (strcmp(g_name, "battles_won") == 0) {
            get(in, v.BattlesWon);
        } else if (strcmp(g_name, "battles_lost") == 0) {
            get(in, v.BattlesLost);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, WarDesign &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "target_id") == 0) {
            get(in, v.TargetID);
        } else if (strcmp(g_name, "since") == 0) {
            get(in, v.Since);
        } else if (strcmp(g_name, "ready_in") == 0) {
            get(in, v.ReadyIn);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, TroopCohort &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "count") == 0) {
            get(in, v.Count);
        } else if (strcmp(g_name, "term") == 0) {
            get(in, v.Term);
        } else if (strcmp(g_name, "years_served") == 0) {
            get(in, v.YearsServed);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, WorldState &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "year") == 0) {
            get(in, v.Year);
        } else if (strcmp(g_name, "max_years") == 0) {
            get(in, v.MaxYears);
        } else if (strcmp(g_name, "player_id") == 0) {
            get(in, v.PlayerID);
        } else if (strcmp(g_name, "ruler_name") == 0) {
            get(in, v.RulerName);
        } else if (strcmp(g_name, "climate_phase") == 0) {
            get(in, v.ClimatePhase);
        } else if (strcmp(g_name, "climate_years_left") == 0) {
            get(in, v.ClimateYearsLeft);
        } else if (strcmp(g_name, "nations") == 0) {
            get(in, v.Nations);
        } else if (strcmp(g_name, "relations") == 0) {
            get(in, v.Relations);
        } else if (strcmp(g_name, "wars") == 0) {
            get(in, v.Wars);
        } else if (strcmp(g_name, "trade_pacts") == 0) {
            get(in, v.TradePacts);
        } else if (strcmp(g_name, "alliances") == 0) {
            get(in, v.Alliances);
        } else if (strcmp(g_name, "tributes") == 0) {
            get(in, v.Tributes);
        } else if (strcmp(g_name, "truces") == 0) {
            getMap(in, v.Truces);
        } else if (strcmp(g_name, "undermined_alliances") == 0) {
            getMap(in, v.UnderminedAlliances);
        } else if (strcmp(g_name, "military_prisoners") == 0) {
            get(in, v.MilitaryPrisoners);
        } else if (strcmp(g_name, "civilian_captives") == 0) {
            get(in, v.CivilianCaptives);
        } else if (strcmp(g_name, "captured_priests") == 0) {
            get(in, v.CapturedPriests);
        } else if (strcmp(g_name, "province_owners") == 0) {
            getMap(in, v.ProvinceOwners);
        } else if (strcmp(g_name, "turn_actions_used") == 0) {
            get(in, v.TurnActionsUsed);
        } else if (strcmp(g_name, "campaigns") == 0) {
            getCampaigns(in, v.Campaigns);
        } else if (strcmp(g_name, "chronicle") == 0) {
            get(in, v.Chronicle);
        } else if (strcmp(g_name, "rng_seed") == 0) {
            get(in, v.RNGSeed);
        } else if (strcmp(g_name, "next_campaign_num") == 0) {
            get(in, v.NextCampaignNum);
        } else if (strcmp(g_name, "game_over") == 0) {
            get(in, v.GameOver);
        } else if (strcmp(g_name, "endless_mode") == 0) {
            get(in, v.EndlessMode);
        } else if (strcmp(g_name, "deputy_year") == 0) {
            get(in, v.DeputyYear);
        } else if (strcmp(g_name, "deputy_letter") == 0) {
            get(in, v.DeputyLetter);
        } else if (strcmp(g_name, "rules_version") == 0) {
            get(in, v.RulesVersion);
        } else if (strcmp(g_name, "returning_armies") == 0) {
            get(in, v.ReturningArmies);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, ReturningArmy &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "nation_id") == 0) {
            get(in, v.NationID);
        } else if (strcmp(g_name, "from") == 0) {
            get(in, v.From);
        } else if (strcmp(g_name, "troops") == 0) {
            get(in, v.Troops);
        } else if (strcmp(g_name, "cavalry") == 0) {
            get(in, v.Cavalry);
        } else if (strcmp(g_name, "chariots") == 0) {
            get(in, v.Chariots);
        } else if (strcmp(g_name, "fleet") == 0) {
            get(in, v.Fleet);
        } else if (strcmp(g_name, "years_left") == 0) {
            get(in, v.YearsLeft);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, Campaign &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "id") == 0) {
            get(in, v.ID);
        } else if (strcmp(g_name, "attacker_id") == 0) {
            get(in, v.AttackerID);
        } else if (strcmp(g_name, "defender_id") == 0) {
            get(in, v.DefenderID);
        } else if (strcmp(g_name, "objective") == 0) {
            get(in, v.Objective);
        } else if (strcmp(g_name, "troops_committed") == 0) {
            get(in, v.TroopsCommitted);
        } else if (strcmp(g_name, "cavalry_committed") == 0) {
            get(in, v.CavalryCommitted);
        } else if (strcmp(g_name, "chariots_committed") == 0) {
            get(in, v.ChariotsCommitted);
        } else if (strcmp(g_name, "fleet_committed") == 0) {
            get(in, v.FleetCommitted);
        } else if (strcmp(g_name, "distance_years") == 0) {
            get(in, v.DistanceYears);
        } else if (strcmp(g_name, "terrain") == 0) {
            get(in, v.Terrain);
        } else if (strcmp(g_name, "general_name") == 0) {
            get(in, v.GeneralName);
        } else if (strcmp(g_name, "ruler_present") == 0) {
            get(in, v.RulerPresent);
        } else if (strcmp(g_name, "turns_active") == 0) {
            get(in, v.TurnsActive);
        } else if (strcmp(g_name, "progress") == 0) {
            get(in, v.Progress);
        } else if (strcmp(g_name, "supply_level") == 0) {
            get(in, v.SupplyLevel);
        } else if (strcmp(g_name, "supply_mode") == 0) {
            get(in, v.SupplyMode);
        } else if (strcmp(g_name, "frontier") == 0) {
            get(in, v.Frontier);
        } else if (strcmp(g_name, "march_years_left") == 0) {
            get(in, v.MarchYearsLeft);
        } else if (strcmp(g_name, "years_away") == 0) {
            get(in, v.YearsAway);
        } else if (strcmp(g_name, "surprise_attack") == 0) {
            get(in, v.SurpriseAttack);
        } else if (strcmp(g_name, "dead_of_sickness") == 0) {
            get(in, v.DeadOfSickness);
        } else if (strcmp(g_name, "sick_this_year") == 0) {
            get(in, v.SickThisYear);
        } else if (strcmp(g_name, "transit_path") == 0) {
            get(in, v.TransitPath);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

LOCAL void get(JsonIn &in, Tribute &v) {
    if (in.readNull()) return;
    in.expect('{');
    if (in.eat('}')) return;
    do {
        in.readString(g_name, sizeof g_name);
        in.expect(':');
        if (strcmp(g_name, "overlord") == 0) {
            get(in, v.Overlord);
        } else if (strcmp(g_name, "amount") == 0) {
            get(in, v.Amount);
        } else {
            in.skipValue();
        }
    } while (in.ok() && in.eat(','));
    in.expect('}');
}

bool ReadWorldJSON(WorldState *world, FILE *f, Str *err) {
    JsonIn in;
    in.init(f);
    g_loading = world;
    get(in, *world);
    g_loading = 0;
    *err = in.err;
    return in.ok();
}
