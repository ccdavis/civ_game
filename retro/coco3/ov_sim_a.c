/* CoCo 3 MMU Overlay 0 ($4000-$9FFF, banks $27..$29): Setup, Reports, Player Actions */
#include "c3_hw.h"
#include "k_sim.h"
#include "k_ov.h"

static const u8 INIT_PROV_OWNER[PROV_COUNT] = {
    0,0,0,0,           /* 0..3:   Thalassos (4) */
    5,5,5,5,           /* 4..7:   Veldria (4) */
    1,1,1,1,1,         /* 8..12:  Orestia (5) */
    2,2,2,2,           /* 13..16: Kratos (4) */
    6,6,6,6,           /* 17..20: Solyma (4) */
    3,3,3,3,3,3,       /* 21..26: Ardasha (6) */
    4,4,4,4            /* 27..30: Qart-Melqart (4) */
};

void sim_init_nation(u8 nid, Nation *n) {
    static const u8  ST_PROV[7]   = { 4, 5, 4, 6, 4, 4, 4 };
    static const u8  ST_COAST[7]  = { 1, 1, 1, 1, 1, 1, 1 };
    static const s16 ST_TREAS[7]  = { 3400, 2400, 1200, 4300, 4100, 1300, 2800 };
    static const s16 ST_GRAIN[7]  = { 1100, 1400, 950, 1850, 1200, 1300, 1750 };
    static const s16 ST_POP[7]    = { 148, 176, 124, 230, 158, 124, 140 };
    static const s32 ST_ARMY[7]   = { 4500L, 6500L, 8200L, 10500L, 7000L, 4200L, 5000L };
    static const s16 ST_FLEET[7]  = { 65, 22, 10, 30, 60, 12, 18 };
    static const s16 ST_CAP[7]    = { 660, 560, 400, 920, 720, 320, 800 };
    static const s16 ST_STAB[7]   = { 720, 740, 780, 680, 690, 750, 710 };
    static const s16 ST_TRN[7]    = { 620, 740, 880, 680, 640, 580, 720 };
    static const s16 ST_SOIL[7]   = { 640, 780, 540, 820, 600, 740, 880 };
    static const s16 ST_FOR[7]    = { 580, 660, 620, 560, 480, 900, 520 };
    static const s16 ST_MINE[7]   = { 660, 680, 740, 780, 640, 620, 600 };
    static const u8  ST_TAX[7]    = { 1, 1, 1, 2, 1, 0, 1 };
    u8 i;

    u8 *p = (u8 *)n;
    u16 sz = sizeof(Nation);
    while (sz--) *p++ = 0;

    n->alive = 1;
    n->coastal = ST_COAST[nid];
    n->provinces = ST_PROV[nid];
    n->conquered_by = NAT_NONE;
    n->doctrine = nid;
    n->reform_target = DOC_NONE;
    n->service_term = (nid == 2) ? 1 : 0;
    n->granaries = (u8)(ST_PROV[nid] + 2);
    n->ruler_in_cap = 1;
    n->ruler_camp_idx = 255;

    n->tax_level = ST_TAX[nid];
    n->land_policy = (nid == 3) ? 3 : 1;
    n->slavery_policy = (nid == 5) ? 0 : 1;
    n->coin_policy = 0;
    n->cap_stance = 1;
    n->works_focus = 0;
    n->captive_policy = 0;
    n->tech_patron = 1;

    n->treasury = ST_TREAS[nid];
    n->grain = ST_GRAIN[nid];
    n->grain_cap = (s16)((s16)n->granaries * 350);
    n->total_pop = ST_POP[nid];
    n->stability = ST_STAB[nid];
    n->prestige = (s16)(ST_CAP[nid] - 100);
    if (n->prestige < 300) n->prestige = 300;
    n->slave_unrest = (nid == 2 || nid == 3) ? (s16)240 : (s16)120;
    n->capital = ST_CAP[nid];
    n->soil = ST_SOIL[nid];
    n->forests = ST_FOR[nid];
    n->mines = ST_MINE[nid];
    for (i = 0; i < 4; ++i) n->works[i] = (s16)(ST_CAP[nid] * 8 / 10);

    n->troops = ST_ARMY[nid];
    n->fast_cav = (nid == 3 || nid == 6) ? 1200L : 400L;
    n->chariots = (nid == 3) ? 12 : 0;
    n->fleet = ST_FLEET[nid];
    n->training = ST_TRN[nid];
    n->forts = (s16)(500 + nid * 30);
    n->gen_idx = (u8)(nid % 5);
    n->gen_skill = (u8)(6 + (nid % 3));
    n->gen_loyalty = 750;
    n->dep_idx = (u8)((nid + 2) % 5);
    n->dep_skill = 7;
    n->dep_loyalty = 780;

    n->tech_focus = (u8)(1 + (nid & 3));
    for (i = 0; i < 4; ++i) { n->tech_lv[i] = 1; n->tech_prog[i] = 200; }
    if (nid == 0 || nid == 6) n->tech_lv[3] = 2;
    if (nid == 1) n->tech_lv[2] = 2;

    n->state_rel = nid;
    n->rel_policy = 1;
    n->rel_inf = 620;
    n->rel_sat = 660;
    n->rel_net = 640;
    n->great_temples = (nid == 3 || nid == 6) ? 2 : 1;
    for (i = 0; i < REL_COUNT; ++i) n->faith_share[i] = (i == nid) ? 76 : 4;
}


void sim_new_world(u8 player_id, u8 doctrine, u32 seed) {
    u8 i, j;
    u8 *p = (u8 *)&g_world;
    u16 sz = sizeof(World);
    while (sz--) *p++ = 0;

    g_world.magic = 0x4B335752UL;
    g_world.year = 1;
    g_world.max_years = 50;
    g_world.player_id = player_id;
    g_world.rng_state = seed ? seed : 42UL;
    g_world.climate_phase = 1;

    for (i = 0; i < PROV_COUNT; ++i) g_world.prov_owner[i] = INIT_PROV_OWNER[i];
    for (i = 0; i < NAT_COUNT; ++i) {
        sim_init_nation(i, &g_world.nations[i]);
        g_world.tribute_overlord[i] = NAT_NONE;
        for (j = 0; j < NAT_COUNT; ++j) {
            if (i == j) g_world.relations[i][j] = 0;
            else g_world.relations[i][j] = (s8)rng_range(-22, 18);
        }
    }
    g_world.nations[player_id].doctrine = doctrine;
    /* Starting trade pacts */
    g_world.trade_pact[0] |= (1 << 4); g_world.trade_pact[4] |= (1 << 0);
    g_world.trade_pact[1] |= (1 << 6); g_world.trade_pact[6] |= (1 << 1);

    g_world.chron_disk_cnt = 0;
    char msg[68];
    k_strcpy(msg, "A new ruler ascends in ", 68);
    k_strcat(msg, NAT_SHORT[player_id], 68);
    k_strcat(msg, ".", 68);
    sim_add_chron(msg);
}

/* ---- Queries ---- */

void sim_greer_report(u8 nid, GreerReport *r) {
    const Nation *n = &g_world.nations[nid];
    s16 avg_w = (s16)((n->works[0] + n->works[1] + n->works[2] + n->works[3]) / 4);
    r->out_agri  = (s16)((s32)n->total_pop * (s32)n->soil / 340L + (s16)n->tech_lv[0] * 35);
    r->out_craft = (s16)((s32)n->total_pop * 12L / 10L + (s16)n->tech_lv[1] * 30);
    r->out_cap   = (s16)(avg_w * 6 / 10 + (s16)n->provinces * 25);
    r->out_trade = (s16)((s16)sim_trade_count(nid) * 95 + n->works[3] / 12);
    r->prod = (s16)(r->out_agri + r->out_craft + r->out_cap + r->out_trade);

    s16 depl = (s16)((3000 - (n->soil + n->forests + n->mines)) / 10);
    if (depl < 0) depl = 0;
    r->dep_pct = depl;

    r->m_base = (s16)((s32)n->capital * 68L / 100L);
    r->m_comp = (s16)((s32)n->capital * (s32)n->capital / 5600L + (s16)n->provinces * 18);
    r->m_mil  = (s16)(n->troops / 45L + (s16)n->fleet * 2);
    r->maint  = (s16)(r->m_base + r->m_comp + r->m_mil + (s32)(r->m_base) * depl / 1000L);
    r->surplus = (s16)(r->prod - r->maint);
}

void sim_grain_report(u8 nid, GrainReport *r) {
    const Nation *n = &g_world.nations[nid];
    s16 clim = (g_world.climate_phase == 0) ? 115 : (g_world.climate_phase == 1) ? 100 :
               (g_world.climate_phase == 2) ? 84 : 68;
    s32 h = ((s32)n->provinces * 420L + (s32)n->works[1] * 12L / 10L) * (s32)n->soil / 780L;
    h = h * (s32)clim / 100L;
    h += (s32)n->tech_lv[0] * 120L;
    r->harvest = (s16)h;
    r->trade_in = (s16)((s16)sim_trade_count(nid) * 80 + (n->coastal ? n->works[3] / 10 : 0));
    r->need = (s16)((s32)n->total_pop * 11L + n->troops / 28L);
    r->net = (s16)(r->harvest + r->trade_in - r->need);
}

void sim_blockade_info(u8 nid, BlockadeInfo *b) {
    u8 i;
    b->blockader = NAT_NONE;
    b->severity_pct = 0;
    b->ships_needed = 0;
    if (!g_world.nations[nid].coastal) return;
    s16 my_f = sim_home_fleet(nid);
    for (i = 0; i < NAT_COUNT; ++i) {
        if (sim_at_war(nid, i) && g_world.nations[i].alive) {
            s16 ef = sim_home_fleet(i);
            if (ef > my_f + 12) {
                u8 sev = (u8)clamp16((s16)((ef - my_f) * 2), 15, 85);
                if (sev > b->severity_pct) {
                    b->blockader = i;
                    b->severity_pct = sev;
                    b->ships_needed = (s16)(ef * 8 / 10);
                }
            }
        }
    }
}

/* ---- Player Actions ---- */

u8 sim_commission_work(u8 nid, u8 kind, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (g_world.turn_actions & TA_WORK_COMM) { k_strcpy(msg, "Already commissioned a public work this year.", 76); return 0; }
    s16 cost = 550;
    if (n->treasury < cost) { k_strcpy(msg, "Not enough coin (need 55c).", 76); return 0; }
    n->treasury -= cost;
    n->works[kind & 3] = clamp16((s16)(n->works[kind & 3] + 95), 0, 1000);
    n->capital = clamp16((s16)(n->capital + 45), 0, 1400);
    n->prestige = clamp16((s16)(n->prestige + 25), 0, 1000);
    g_world.turn_actions |= TA_WORK_COMM;
    k_strcpy(msg, "Public work commissioned (+9.5 work, +4.5 civic capital).", 76);
    return 1;
}

u8 sim_pay_repairs(u8 nid, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (g_world.turn_actions & TA_REPAIRS) { k_strcpy(msg, "Already funded major repairs this year.", 76); return 0; }
    s16 cost = sim_repairs_cost(n);
    if (n->treasury < cost) { k_strcpy(msg, "Insufficient treasury for repairs.", 76); return 0; }
    n->treasury -= cost;
    n->maint_debt = (n->maint_debt > 80) ? (s16)(n->maint_debt - 80) : 0;
    n->stability = clamp16((s16)(n->stability + 25), 0, 1000);
    u8 i;
    for (i = 0; i < 4; ++i) n->works[i] = clamp16((s16)(n->works[i] + 25), 0, 1000);
    g_world.turn_actions |= TA_REPAIRS;
    k_strcpy(msg, "Civic works repaired and maintenance burden eased.", 76);
    return 1;
}

u8 sim_buy_grain(u8 nid, s16 amt10, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (amt10 <= 0) { k_strcpy(msg, "Enter a positive amount.", 76); return 0; }
    s16 space = (s16)(n->grain_cap - n->grain);
    if (amt10 > space) amt10 = space;
    if (amt10 <= 0) { k_strcpy(msg, "Granaries are already full.", 76); return 0; }
    s16 cost = (s16)((s32)amt10 * (s32)sim_grain_price(n) / 10L);
    if (n->treasury < cost) { k_strcpy(msg, "Not enough coin for that grain purchase.", 76); return 0; }
    n->treasury -= cost;
    n->grain += amt10;
    k_strcpy(msg, "Purchased grain for the royal granaries.", 76);
    return 1;
}

u8 sim_sell_grain(u8 nid, s16 amt10, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (amt10 <= 0 || amt10 > n->grain) { k_strcpy(msg, "Not enough grain in store.", 76); return 0; }
    s16 price = (s16)(sim_grain_price(n) * 8 / 10);
    s16 gain = (s16)((s32)amt10 * (s32)price / 10L);
    n->grain -= amt10;
    n->treasury += gain;
    k_strcpy(msg, "Sold surplus grain on the Mediterranean market.", 76);
    return 1;
}

u8 sim_build_granary(u8 nid, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (g_world.turn_actions & TA_GRANARY) { k_strcpy(msg, "Already built a granary this year.", 76); return 0; }
    if (n->granaries >= 12) { k_strcpy(msg, "Maximum 12 granaries already built.", 76); return 0; }
    s16 cost = sim_granary_cost(n);
    if (n->treasury < cost) { k_strcpy(msg, "Insufficient coin to build a granary.", 76); return 0; }
    n->treasury -= cost;
    n->granaries++;
    n->grain_cap = (s16)((s16)n->granaries * 350);
    g_world.turn_actions |= TA_GRANARY;
    k_strcpy(msg, "New royal granary raised (+35k grain capacity).", 76);
    return 1;
}

u8 sim_invest_agri(u8 nid, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (g_world.turn_actions & TA_AGRI) { k_strcpy(msg, "Already invested in agriculture this year.", 76); return 0; }
    if (n->treasury < 500) { k_strcpy(msg, "Need 50c to invest in agriculture.", 76); return 0; }
    n->treasury -= 500;
    n->soil = clamp16((s16)(n->soil + 55), 0, 1000);
    n->works[1] = clamp16((s16)(n->works[1] + 30), 0, 1000);
    g_world.turn_actions |= TA_AGRI;
    k_strcpy(msg, "Terracing and irrigation improved (+5.5 soil fertility).", 76);
    return 1;
}

u8 sim_hold_festival(u8 nid, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (g_world.turn_actions & TA_FESTIVAL) { k_strcpy(msg, "Already held a civic festival this year.", 76); return 0; }
    if (n->treasury < 350) { k_strcpy(msg, "Need 35c to hold a civic festival.", 76); return 0; }
    n->treasury -= 350;
    n->stability = clamp16((s16)(n->stability + 65), 0, 1000);
    n->prestige = clamp16((s16)(n->prestige + 15), 0, 1000);
    g_world.turn_actions |= TA_FESTIVAL;
    k_strcpy(msg, "Civic games and festival lifted spirits (+6.5 stability).", 76);
    return 1;
}

u8 sim_captive_action(u8 nid, u8 act, char *msg) {
    Nation *n = &g_world.nations[nid];
    u8 i;
    s32 tot_p = 0;
    for (i = 0; i < NAT_COUNT; ++i) tot_p += (s32)g_world.mil_pris[nid][i] * 10L;
    if (act == 1) {
        if (tot_p <= 0) { k_strcpy(msg, "We hold no war prisoners.", 76); return 0; }
        for (i = 0; i < NAT_COUNT; ++i) g_world.mil_pris[nid][i] = 0;
        n->held_slaves += (s16)(tot_p / 100L + 5);
        n->slave_unrest = clamp16((s16)(n->slave_unrest + 80), 0, 1000);
        k_strcpy(msg, "Prisoners pressed into state labor (+unrest).", 76);
        return 1;
    } else if (act == 2) {
        if (tot_p <= 0) { k_strcpy(msg, "No prisoners held to free.", 76); return 0; }
        for (i = 0; i < NAT_COUNT; ++i) {
            if (g_world.mil_pris[nid][i] > 0) {
                g_world.nations[i].troops += (s32)g_world.mil_pris[nid][i] * 10L;
                g_world.relations[nid][i] = (s8)clamp16((s16)(g_world.relations[nid][i] + 8), -100, 100);
                g_world.mil_pris[nid][i] = 0;
            }
        }
        n->prestige = clamp16((s16)(n->prestige + 20), 0, 1000);
        k_strcpy(msg, "War prisoners freed homeward (+relations, +prestige).", 76);
        return 1;
    } else {
        if (n->held_slaves <= 0) { k_strcpy(msg, "No foreign slaves eligible for manumission.", 76); return 0; }
        n->held_slaves /= 2;
        n->slave_unrest = clamp16((s16)(n->slave_unrest - 120), 0, 1000);
        n->stability = clamp16((s16)(n->stability + 30), 0, 1000);
        k_strcpy(msg, "Foreign slaves manumitted (-12 unrest, +3 stability).", 76);
        return 1;
    }
}

/* ---- Military Actions ---- */

u8 sim_recruit_troops(u8 nid, s32 cnt, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (cnt < 200) { k_strcpy(msg, "Minimum muster is 200 soldiers.", 76); return 0; }
    s32 max_add = sim_max_levy(n) - n->troops;
    if (cnt > max_add) { k_strcpy(msg, "Exceeds available citizen levy pool.", 76); return 0; }
    s16 cost = (s16)(cnt * (n->service_term ? 24L : 16L) / 100L);
    s16 gr   = (s16)(cnt / 25L);
    if (n->treasury < cost) { k_strcpy(msg, "Insufficient treasury for muster.", 76); return 0; }
    if (n->grain < gr)      { k_strcpy(msg, "Insufficient granary stores for muster.", 76); return 0; }
    n->treasury -= cost;
    n->grain -= gr;
    n->troops += cnt;
    n->training = clamp16((s16)(n->training - (s16)(cnt / 120L)), 250, 1000);
    k_strcpy(msg, "Fresh soldiers mustered into the royal host.", 76);
    return 1;
}

u8 sim_disband_troops(u8 nid, s32 cnt, char *msg) {
    Nation *n = &g_world.nations[nid];
    s32 avail = sim_home_troops(nid);
    if (cnt <= 0 || cnt > avail) { k_strcpy(msg, "Cannot disband more than home troops.", 76); return 0; }
    n->troops -= cnt;
    k_strcpy(msg, "Soldiers discharged back to their farms.", 76);
    return 1;
}

u8 sim_build_ships(u8 nid, s16 cnt, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (!n->coastal) { k_strcpy(msg, "Inland realms cannot build warships.", 76); return 0; }
    if (cnt <= 0 || cnt > 40) { k_strcpy(msg, "Build 1 to 40 warships at once.", 76); return 0; }
    s16 cost = (s16)(cnt * 140);
    if (n->treasury < cost) { k_strcpy(msg, "Need 14c per warship.", 76); return 0; }
    n->treasury -= cost;
    n->fleet += cnt;
    n->forests = clamp16((s16)(n->forests - cnt * 4), 0, 1000);
    k_strcpy(msg, "New triremes launched from the royal shipyards.", 76);
    return 1;
}

u8 sim_drill_army(u8 nid, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (g_world.turn_actions & TA_DRILL) { k_strcpy(msg, "Army already drilled this year.", 76); return 0; }
    if (n->treasury < 350) { k_strcpy(msg, "Need 35c to drill the army.", 76); return 0; }
    n->treasury -= 350;
    n->training = clamp16((s16)(n->training + 75), 0, 1000);
    g_world.turn_actions |= TA_DRILL;
    k_strcpy(msg, "Field maneuvers raised army training (+7.5).", 76);
    return 1;
}

u8 sim_fortify(u8 nid, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (g_world.turn_actions & TA_FORTS) { k_strcpy(msg, "Borders already fortified this year.", 76); return 0; }
    if (n->treasury < 550) { k_strcpy(msg, "Need 55c to fortify borders.", 76); return 0; }
    n->treasury -= 550;
    n->forts = clamp16((s16)(n->forts + 80), 0, 1000);
    g_world.turn_actions |= TA_FORTS;
    k_strcpy(msg, "Border citadels and walls strengthened (+8.0).", 76);
    return 1;
}

u8 sim_mounted_action(u8 nid, u8 act, s32 cnt, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (cnt <= 0) { k_strcpy(msg, "Enter a positive count.", 76); return 0; }
    if (act == 1) {
        s16 cost = (s16)(cnt * 32L / 100L);
        if (n->treasury < cost) { k_strcpy(msg, "Insufficient coin for fast cavalry.", 76); return 0; }
        n->treasury -= cost;
        n->fast_cav += cnt;
        n->troops += cnt;
        k_strcpy(msg, "Fast horsemen recruited into mounted wings.", 76);
        return 1;
    } else if (act == 2) {
        if (cnt > n->fast_cav) cnt = n->fast_cav;
        n->fast_cav -= cnt;
        n->troops -= cnt;
        if (n->troops < 0) n->troops = 0;
        k_strcpy(msg, "Cavalry squadrons disbanded.", 76);
        return 1;
    } else if (act == 3) {
        if (n->tech_lv[1] < 1) { k_strcpy(msg, "Requires Mechanics Lv.1.", 76); return 0; }
        s16 cost = (s16)(cnt * 160L);
        if (n->treasury < cost) { k_strcpy(msg, "Need 16c per war chariot.", 76); return 0; }
        n->treasury -= cost;
        n->chariots += (s16)cnt;
        k_strcpy(msg, "Bronze-rimmed war chariots built.", 76);
        return 1;
    } else {
        if ((s16)cnt > n->chariots) cnt = n->chariots;
        n->chariots -= (s16)cnt;
        k_strcpy(msg, "War chariots retired to the armory.", 76);
        return 1;
    }
}

u8 sim_start_reform(u8 nid, u8 target_doc, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (target_doc >= DOC_COUNT || target_doc == n->doctrine) {
        k_strcpy(msg, "Already following that military doctrine.", 76);
        return 0;
    }
    if (n->reform_target != DOC_NONE) { k_strcpy(msg, "A military reform is already underway.", 76); return 0; }
    s16 upf = (s16)(DOC_REF_COST[target_doc] / 4);
    if (n->treasury < upf) { k_strcpy(msg, "Insufficient coin for reform upfront cost.", 76); return 0; }
    n->treasury -= upf;
    n->reform_target = target_doc;
    n->reform_years = DOC_REF_YRS[target_doc];
    k_strcpy(msg, "Military reform begun toward ", 76);
    k_strcat(msg, DOC_SHORT[target_doc], 76);
    return 1;
}

u8 sim_officer_action(u8 nid, u8 act, u8 cand, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (act == 1 || act == 2) {
        if (n->treasury < 450) { k_strcpy(msg, "Need 45c to appoint a new officer.", 76); return 0; }
        n->treasury -= 450;
        if (act == 1) {
            n->gen_idx = (u8)(cand % 5);
            n->gen_skill = (u8)(6 + (cand % 4));
            n->gen_loyalty = 800;
            k_strcpy(msg, "Appointed General ", 76);
            k_strcat(msg, GEN_NAMES[n->gen_idx], 76);
        } else {
            n->dep_idx = (u8)(cand % 5);
            n->dep_skill = (u8)(6 + (cand % 4));
            n->dep_loyalty = 820;
            k_strcpy(msg, "Appointed Deputy ", 76);
            k_strcat(msg, DEP_NAMES[n->dep_idx], 76);
        }
        return 1;
    } else {
        if (n->treasury < 400) { k_strcpy(msg, "Need 40c to bestow royal honors.", 76); return 0; }
        n->treasury -= 400;
        if (act == 3) {
            n->gen_loyalty = clamp16((s16)(n->gen_loyalty + 180), 0, 1000);
            k_strcpy(msg, "General honored with lands and laurel (+18 loyalty).", 76);
        } else {
            n->dep_loyalty = clamp16((s16)(n->dep_loyalty + 180), 0, 1000);
            k_strcpy(msg, "Deputy honored before the council (+18 loyalty).", 76);
        }
        return 1;
    }
}

u8 sim_break_blockade(u8 nid, char *msg) {
    Nation *n = &g_world.nations[nid];
    BlockadeInfo blk;
    sim_blockade_info(nid, &blk);
    if (blk.blockader == NAT_NONE) { k_strcpy(msg, "No hostile blockade to break.", 76); return 0; }
    Nation *foe = &g_world.nations[blk.blockader];
    if (n->fleet * 10 + rng_range(0, 120) >= foe->fleet * 8) {
        s16 loss = (s16)(foe->fleet / 3 + 3);
        foe->fleet = (foe->fleet > loss) ? (s16)(foe->fleet - loss) : 0;
        n->fleet = (n->fleet > 4) ? (s16)(n->fleet - 4) : 0;
        n->prestige = clamp16((s16)(n->prestige + 40), 0, 1000);
        k_strcpy(msg, "Harbor sortie smashed the enemy blockade!", 76);
        return 1;
    } else {
        n->fleet = (n->fleet > 6) ? (s16)(n->fleet - 6) : 0;
        k_strcpy(msg, "Sortie repulsed with losses; blockade holds.", 76);
        return 0;
    }
}

u8 sim_launch_campaign(u8 nid, u8 tgt, u8 obj, s32 troops, s16 fleet, u8 ruler_goes, char *msg) {
    if (tgt >= NAT_COUNT || tgt == nid || !g_world.nations[tgt].alive) {
        k_strcpy(msg, "Invalid target realm.", 76); return 0;
    }
    if (!sim_at_war(nid, tgt) && g_world.truce[nid][tgt] > 0) {
        k_strcpy(msg, "Bound by a sworn truce with that realm.", 76); return 0;
    }
    if (troops < 300 || troops > sim_home_troops(nid)) {
        k_strcpy(msg, "Need 300 to available home troops.", 76); return 0;
    }
    if (obj == OBJ_NAVAL_RAID && (!g_world.nations[nid].coastal || !g_world.nations[tgt].coastal)) {
        k_strcpy(msg, "Raid by Sea requires coastal realms.", 76); return 0;
    }
    if (obj == OBJ_NAVAL_RAID && (fleet < 6 || fleet > sim_home_fleet(nid))) {
        k_strcpy(msg, "Raid by Sea requires at least 6 available warships.", 76); return 0;
    }
    u8 slot = 255, i;
    for (i = 0; i < MAX_CAMPS; ++i) if (!g_world.camps[i].active) { slot = i; break; }
    if (slot == 255) { k_strcpy(msg, "Too many active campaigns across Kalyria.", 76); return 0; }

    Campaign *c = &g_world.camps[slot];
    c->active = 1;
    c->attacker = nid;
    c->defender = tgt;
    c->objective = obj;
    c->supply_mode = 0;
    c->ruler_leads = ruler_goes;
    c->march_years = 0;
    c->troops = troops;
    c->fleet = fleet;
    c->progress = 0;
    c->supply = 900;
    c->fever_dead = 0;

    if (ruler_goes) {
        g_world.nations[nid].ruler_in_cap = 0;
        g_world.nations[nid].ruler_camp_idx = slot;
    }
    g_world.at_war[nid] |= (u8)(1 << tgt);
    g_world.at_war[tgt] |= (u8)(1 << nid);
    g_world.trade_pact[nid] &= (u8)~(1 << tgt);
    g_world.trade_pact[tgt] &= (u8)~(1 << nid);
    g_world.allied[nid] &= (u8)~(1 << tgt);
    g_world.allied[tgt] &= (u8)~(1 << nid);
    g_world.relations[nid][tgt] = -80;
    g_world.relations[tgt][nid] = -80;

    k_strcpy(msg, "Host dispatched against ", 76);
    k_strcat(msg, NAT_SHORT[tgt], 76);
    k_strcat(msg, " (", 76);
    k_strcat(msg, OBJ_NAME[obj], 76);
    k_strcat(msg, ").", 76);
    return 1;
}

u8 sim_recall_campaign(u8 camp_idx, char *msg) {
    if (camp_idx >= MAX_CAMPS || !g_world.camps[camp_idx].active) {
        k_strcpy(msg, "No such active campaign.", 76); return 0;
    }
    Campaign *c = &g_world.camps[camp_idx];
    if (c->ruler_leads) {
        g_world.nations[c->attacker].ruler_in_cap = 1;
        g_world.nations[c->attacker].ruler_camp_idx = 255;
    }
    c->active = 0;
    k_strcpy(msg, "Host recalled home.", 76);
    return 1;
}

/* ---- Diplomacy, Covert Ops & Temple ---- */

u8 sim_diplomacy(u8 nid, u8 tgt, u8 act, s16 offer_coin, char *msg) {
    Nation *n = &g_world.nations[nid];
    Nation *t = &g_world.nations[tgt];
    if (act == 1) { /* Gift */
        if (g_world.gifts_sent & (1 << tgt)) { k_strcpy(msg, "Already sent a gift this year.", 76); return 0; }
        if (n->treasury < 450) { k_strcpy(msg, "Need 45c to send diplomatic gifts.", 76); return 0; }
        n->treasury -= 450; t->treasury += 300;
        g_world.gifts_sent |= (u8)(1 << tgt);
        g_world.relations[nid][tgt] = (s8)clamp16((s16)(g_world.relations[nid][tgt] + 14), -100, 100);
        g_world.relations[tgt][nid] = g_world.relations[nid][tgt];
        k_strcpy(msg, "Gifts welcomed warmly (+14 relations).", 76);
        return 1;
    } else if (act == 2) { /* Trade */
        if (sim_at_war(nid, tgt)) { k_strcpy(msg, "Cannot trade while at war.", 76); return 0; }
        if (sim_has_trade(nid, tgt)) { k_strcpy(msg, "Trade pact already in force.", 76); return 0; }
        if (g_world.relations[nid][tgt] < -10) { k_strcpy(msg, "Relations too cool for trade (-10 min).", 76); return 0; }
        g_world.trade_pact[nid] |= (u8)(1 << tgt); g_world.trade_pact[tgt] |= (u8)(1 << nid);
        g_world.relations[nid][tgt] = (s8)clamp16((s16)(g_world.relations[nid][tgt] + 8), -100, 100);
        g_world.relations[tgt][nid] = g_world.relations[nid][tgt];
        k_strcpy(msg, "Trade pact sealed with ", 76); k_strcat(msg, NAT_SHORT[tgt], 76);
        if (nid == g_world.player_id) sim_add_chron(msg);
        return 1;
    } else if (act == 3) { /* Alliance */
        if (sim_at_war(nid, tgt)) { k_strcpy(msg, "Cannot ally while at war.", 76); return 0; }
        if (sim_allied(nid, tgt)) { k_strcpy(msg, "Already allied.", 76); return 0; }
        if (g_world.relations[nid][tgt] < 25) { k_strcpy(msg, "Need +25 relations for an alliance.", 76); return 0; }
        g_world.allied[nid] |= (u8)(1 << tgt); g_world.allied[tgt] |= (u8)(1 << nid);
        k_strcpy(msg, "Sworn alliance forged with ", 76); k_strcat(msg, NAT_SHORT[tgt], 76);
        if (nid == g_world.player_id) sim_add_chron(msg);
        return 1;
    } else if (act == 4 || act == 8) { /* Peace */
        if (!sim_at_war(nid, tgt)) { k_strcpy(msg, "Not at war with that realm.", 76); return 0; }
        if (act == 4) {
            if (offer_coin > n->treasury) { k_strcpy(msg, "Insufficient coin for indemnity.", 76); return 0; }
            if (n->troops + (s32)offer_coin * 8L < t->troops * 7L / 10L) {
                k_strcpy(msg, "They refuse peace; offer coin or win in the field.", 76); return 0;
            }
            n->treasury -= offer_coin; t->treasury += offer_coin;
        } else {
            if (n->troops < t->troops * 13L / 10L) { k_strcpy(msg, "They reject our indemnity demand.", 76); return 0; }
            s16 dem = (t->treasury > 500) ? 500 : t->treasury;
            t->treasury -= dem; n->treasury += dem;
        }
        g_world.at_war[nid] &= (u8)~(1 << tgt); g_world.at_war[tgt] &= (u8)~(1 << nid);
        g_world.truce[nid][tgt] = 5; g_world.truce[tgt][nid] = 5;
        g_world.relations[nid][tgt] = -15; g_world.relations[tgt][nid] = -15;
        u8 i;
        for (i = 0; i < MAX_CAMPS; ++i) {
            if (g_world.camps[i].active &&
                ((g_world.camps[i].attacker == nid && g_world.camps[i].defender == tgt) ||
                 (g_world.camps[i].attacker == tgt && g_world.camps[i].defender == nid))) {
                sim_recall_campaign(i, msg);
            }
        }
        k_strcpy(msg, "Peace treaty & 5-year truce signed with ", 76);
        k_strcat(msg, NAT_SHORT[tgt], 76);
        if (nid == g_world.player_id) sim_add_chron(msg);
        return 1;
    } else if (act == 5) { /* Declare War */
        if (sim_at_war(nid, tgt)) { k_strcpy(msg, "Already at war.", 76); return 0; }
        if (g_world.truce[nid][tgt] > 0) { k_strcpy(msg, "Truce still holds.", 76); return 0; }
        g_world.at_war[nid] |= (u8)(1 << tgt); g_world.at_war[tgt] |= (u8)(1 << nid);
        g_world.trade_pact[nid] &= (u8)~(1 << tgt); g_world.trade_pact[tgt] &= (u8)~(1 << nid);
        g_world.allied[nid] &= (u8)~(1 << tgt); g_world.allied[tgt] &= (u8)~(1 << nid);
        g_world.relations[nid][tgt] = -85; g_world.relations[tgt][nid] = -85;
        k_strcpy(msg, "War declared upon ", 76); k_strcat(msg, NAT_SHORT[tgt], 76);
        if (nid == g_world.player_id) sim_add_chron(msg);
        return 1;
    } else { /* Break pact (6=trade, 7=ally) */
        if (act == 6) {
            if (!sim_has_trade(nid, tgt)) { k_strcpy(msg, "No trade pact to end.", 76); return 0; }
            g_world.trade_pact[nid] &= (u8)~(1 << tgt); g_world.trade_pact[tgt] &= (u8)~(1 << nid);
            k_strcpy(msg, "Trade pact dissolved.", 76);
        } else {
            if (!sim_allied(nid, tgt)) { k_strcpy(msg, "No alliance to end.", 76); return 0; }
            g_world.allied[nid] &= (u8)~(1 << tgt); g_world.allied[tgt] &= (u8)~(1 << nid);
            k_strcpy(msg, "Alliance ended.", 76);
        }
        g_world.relations[nid][tgt] = (s8)clamp16((s16)(g_world.relations[nid][tgt] - 18), -100, 100);
        g_world.relations[tgt][nid] = g_world.relations[nid][tgt];
        return 1;
    }
}

u8 sim_covert_op(u8 nid, u8 tgt, u8 op, char *msg) {
    Nation *n = &g_world.nations[nid];
    Nation *t = &g_world.nations[tgt];
    if (g_world.turn_actions & TA_COVERT) { k_strcpy(msg, "Agents already acted this year.", 76); return 0; }
    s16 cost = COVERT_COST[op & 7];
    if (n->treasury < cost) { k_strcpy(msg, "Insufficient coin for covert operation.", 76); return 0; }
    n->treasury -= cost;
    g_world.turn_actions |= TA_COVERT;
    u8 ok = (u8)(rng_range(1, 100) <= (s16)(52 + (s16)n->tech_lv[2] * 6));
    if (!ok) {
        g_world.relations[nid][tgt] = (s8)clamp16((s16)(g_world.relations[nid][tgt] - 20), -100, 100);
        g_world.relations[tgt][nid] = g_world.relations[nid][tgt];
        k_strcpy(msg, "Agents uncovered! Relations damaged (-20).", 76);
        return 0;
    }
    if (op == 0) t->forts = clamp16((s16)(t->forts - 120), 0, 1000);
    else if (op == 1) t->grain = clamp16((s16)(t->grain - 280), 0, t->grain_cap);
    else if (op == 2) t->stability = clamp16((s16)(t->stability - 90), 0, 1000);
    else if (op == 3) t->gen_loyalty = clamp16((s16)(t->gen_loyalty - 180), 0, 1000);
    else if (op == 4) { g_world.allied[tgt] = 0; }
    else if (op == 5) { if (n->tech_focus >= 1) n->tech_prog[n->tech_focus - 1] += 220; }
    else if (op == 6) t->forts = clamp16((s16)(t->forts - 180), 0, 1000);
    else t->rel_sat = clamp16((s16)(t->rel_sat - 140), 0, 1000);
    k_strcpy(msg, "Covert mission succeeded: ", 76);
    k_strcat(msg, COVERT_NAME[op & 7], 76);
    return 1;
}

u8 sim_prisoner_exch(u8 nid, u8 tgt, u8 mode, char *msg) {
    s16 ours   = g_world.mil_pris[tgt][nid];
    s16 theirs = g_world.mil_pris[nid][tgt];
    Nation *n = &g_world.nations[nid];
    Nation *t = &g_world.nations[tgt];
    if (mode == 0) {
        s16 sw = (ours < theirs) ? ours : theirs;
        if (sw <= 0) { k_strcpy(msg, "Both sides need captives to swap.", 76); return 0; }
        g_world.mil_pris[tgt][nid] -= sw; g_world.mil_pris[nid][tgt] -= sw;
        n->troops += (s32)sw * 10L; t->troops += (s32)sw * 10L;
        k_strcpy(msg, "Prisoners exchanged cleanly.", 76); return 1;
    } else if (mode == 1) {
        if (ours <= 0) { k_strcpy(msg, "They hold none of our soldiers.", 76); return 0; }
        s16 cost = (s16)(ours * 6 + 100);
        if (n->treasury < cost) { k_strcpy(msg, "Not enough coin to ransom our troops.", 76); return 0; }
        n->treasury -= cost; t->treasury += cost;
        n->troops += (s32)ours * 10L; g_world.mil_pris[tgt][nid] = 0;
        k_strcpy(msg, "Bought back our captive soldiers.", 76); return 1;
    } else {
        if (theirs <= 0) { k_strcpy(msg, "We hold none of their soldiers.", 76); return 0; }
        s16 gain = (s16)(theirs * 5 + 80);
        if (t->treasury < gain) gain = t->treasury;
        t->treasury -= gain; n->treasury += gain;
        t->troops += (s32)theirs * 10L; g_world.mil_pris[nid][tgt] = 0;
        k_strcpy(msg, "Ransomed enemy captives for coin.", 76); return 1;
    }
}

u8 sim_temple_action(u8 nid, u8 act, u8 arg, char *msg) {
    Nation *n = &g_world.nations[nid];
    if (act == 1) { /* Cycle policy */
        n->rel_policy = (u8)((n->rel_policy + 1) % 3);
        k_strcpy(msg, "Religious policy -> ", 76); k_strcat(msg, RELPOL_NAME[n->rel_policy], 76);
        return 1;
    } else if (act == 2) { /* Donate */
        if (g_world.turn_actions & TA_DONATE) { k_strcpy(msg, "Already donated this year.", 76); return 0; }
        if (n->treasury < 400) { k_strcpy(msg, "Need 40c to donate to temples.", 76); return 0; }
        n->treasury -= 400;
        n->rel_sat = clamp16((s16)(n->rel_sat + 95), 0, 1000);
        n->rel_net = clamp16((s16)(n->rel_net + 35), 0, 1000);
        g_world.turn_actions |= TA_DONATE;
        k_strcpy(msg, "Temples enriched (+9.5 satisfaction).", 76); return 1;
    } else if (act == 3) { /* Great temple */
        if (g_world.turn_actions & TA_TEMPLE) { k_strcpy(msg, "Already sponsored a temple this year.", 76); return 0; }
        s16 cost = sim_temple_cost(n);
        if (n->treasury < cost) { k_strcpy(msg, "Insufficient coin for Great Temple.", 76); return 0; }
        n->treasury -= cost;
        n->great_temples++;
        n->prestige = clamp16((s16)(n->prestige + 60), 0, 1000);
        n->rel_sat = clamp16((s16)(n->rel_sat + 120), 0, 1000);
        g_world.turn_actions |= TA_TEMPLE;
        k_strcpy(msg, "A Great Temple rises to the heavens (+6 prestige)!", 76); return 1;
    } else if (act == 4) { /* Sacred rites */
        if (g_world.turn_actions & TA_RITES) { k_strcpy(msg, "Already held sacred rites this year.", 76); return 0; }
        if (n->treasury < 300) { k_strcpy(msg, "Need 30c for sacred rites.", 76); return 0; }
        n->treasury -= 300;
        n->stability = clamp16((s16)(n->stability + 50), 0, 1000);
        n->rel_sat = clamp16((s16)(n->rel_sat + 60), 0, 1000);
        g_world.turn_actions |= TA_RITES;
        k_strcpy(msg, "Sacred rites blessed the realm (+5 stability).", 76); return 1;
    } else if (act == 5) { /* Missionaries */
        if (g_world.turn_actions & TA_MISSION) { k_strcpy(msg, "Missionaries already sent this year.", 76); return 0; }
        if (n->faith_share[n->state_rel] >= 96) { k_strcpy(msg, "The realm is already united in faith.", 76); return 0; }
        if (n->treasury < 400) { k_strcpy(msg, "Need 40c to fund missionaries.", 76); return 0; }
        n->treasury -= 400;
        n->faith_share[n->state_rel] = (u8)((n->faith_share[n->state_rel] + 6 > 100) ? 100 : (n->faith_share[n->state_rel] + 6));
        g_world.turn_actions |= TA_MISSION;
        k_strcpy(msg, "Missionaries spread the state faith (+6%).", 76); return 1;
    } else if (act == 6) { /* Answer petition (arg=1 accept, 0 refuse) */
        if (!n->has_petition || n->pet_accepted) { k_strcpy(msg, "No pending petition.", 76); return 0; }
        if (arg) {
            n->pet_accepted = 1;
            n->rel_sat = clamp16((s16)(n->rel_sat + 110), 0, 1000);
            k_strcpy(msg, "Sworn vow accepted before the priesthood.", 76);
        } else {
            n->has_petition = 0;
            n->rel_sat = clamp16((s16)(n->rel_sat - 110), 0, 1000);
            k_strcpy(msg, "Priesthood petition declined (-11 satisfaction).", 76);
        }
        return 1;
    } else { /* Adopt state faith */
        if (arg >= REL_COUNT || arg == n->state_rel) { k_strcpy(msg, "Already state faith.", 76); return 0; }
        n->state_rel = arg;
        n->stability = clamp16((s16)(n->stability - 120), 0, 1000);
        n->rel_sat = 600;
        k_strcpy(msg, "Adopted ", 76); k_strcat(msg, REL_SHORT[arg], 76);
        if (nid == g_world.player_id) sim_add_chron(msg);
        return 1;
    }
}

/* ---- Tactical Battle Resolution & Annual Simulation ---- */


u16 ov_entry(u8 fn_id) {
    switch (fn_id) {
        case FN_SIM_NEW_WORLD:     sim_new_world(g_ov.u8a, g_ov.u8b, g_ov.u32a); return 0;
        case FN_SIM_GREER_REPORT:  sim_greer_report(g_ov.u8a, (GreerReport *)g_ov.ptr1); return 0;
        case FN_SIM_GRAIN_REPORT:  sim_grain_report(g_ov.u8a, (GrainReport *)g_ov.ptr1); return 0;
        case FN_SIM_BLOCKADE_INFO: sim_blockade_info(g_ov.u8a, (BlockadeInfo *)g_ov.ptr1); return 0;
        case FN_SIM_COMM_WORK:     return sim_commission_work(g_ov.u8a, g_ov.u8b, (char *)g_ov.ptr1);
        case FN_SIM_PAY_REPAIRS:   return sim_pay_repairs(g_ov.u8a, (char *)g_ov.ptr1);
        case FN_SIM_BUY_GRAIN:     return sim_buy_grain(g_ov.u8a, g_ov.s16a, (char *)g_ov.ptr1);
        case FN_SIM_SELL_GRAIN:    return sim_sell_grain(g_ov.u8a, g_ov.s16a, (char *)g_ov.ptr1);
        case FN_SIM_BUILD_GRANARY: return sim_build_granary(g_ov.u8a, (char *)g_ov.ptr1);
        case FN_SIM_INVEST_AGRI:   return sim_invest_agri(g_ov.u8a, (char *)g_ov.ptr1);
        case FN_SIM_HOLD_FESTIVAL: return sim_hold_festival(g_ov.u8a, (char *)g_ov.ptr1);
        case FN_SIM_CAPTIVE_ACT:   return sim_captive_action(g_ov.u8a, g_ov.u8b, (char *)g_ov.ptr1);
        case FN_SIM_RECRUIT:       return sim_recruit_troops(g_ov.u8a, g_ov.s32a, (char *)g_ov.ptr1);
        case FN_SIM_DISBAND:       return sim_disband_troops(g_ov.u8a, g_ov.s32a, (char *)g_ov.ptr1);
        case FN_SIM_BUILD_SHIPS:   return sim_build_ships(g_ov.u8a, g_ov.s16a, (char *)g_ov.ptr1);
        case FN_SIM_DRILL:         return sim_drill_army(g_ov.u8a, (char *)g_ov.ptr1);
        case FN_SIM_FORTIFY:       return sim_fortify(g_ov.u8a, (char *)g_ov.ptr1);
        case FN_SIM_MOUNTED:       return sim_mounted_action(g_ov.u8a, g_ov.u8b, g_ov.s32a, (char *)g_ov.ptr1);
        case FN_SIM_REFORM:        return sim_start_reform(g_ov.u8a, g_ov.u8b, (char *)g_ov.ptr1);
        case FN_SIM_OFFICER:       return sim_officer_action(g_ov.u8a, g_ov.u8b, g_ov.u8c, (char *)g_ov.ptr1);
        case FN_SIM_BREAK_BLK:     return sim_break_blockade(g_ov.u8a, (char *)g_ov.ptr1);
        case FN_SIM_LAUNCH_CAMP:   return sim_launch_campaign(g_ov.u8a, g_ov.u8b, g_ov.u8c, g_ov.s32a, g_ov.s16a, g_ov.u8d, (char *)g_ov.ptr1);
        case FN_SIM_RECALL_CAMP:   return sim_recall_campaign(g_ov.u8a, (char *)g_ov.ptr1);
        case FN_SIM_DIPLOMACY:     return sim_diplomacy(g_ov.u8a, g_ov.u8b, g_ov.u8c, g_ov.s16a, (char *)g_ov.ptr1);
        case FN_SIM_COVERT:        return sim_covert_op(g_ov.u8a, g_ov.u8b, g_ov.u8c, (char *)g_ov.ptr1);
        case FN_SIM_PRISONER:      return sim_prisoner_exch(g_ov.u8a, g_ov.u8b, g_ov.u8c, (char *)g_ov.ptr1);
        case FN_SIM_TEMPLE:        return sim_temple_action(g_ov.u8a, g_ov.u8b, g_ov.u8c, (char *)g_ov.ptr1);
        case FN_SIM_INIT_NATION:   sim_init_nation(g_ov.u8a, (Nation *)g_ov.ptr1); return 0;
        default: return 0;
    }
}
