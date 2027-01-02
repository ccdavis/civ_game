/* CoCo 3 MMU Overlay 1 ($4000-$9FFF, banks $2A..$2C): Year Engine & Battle UI */
#include "c3_hw.h"
#include "k_sim.h"
#include "k_ui.h"
#include "k_ov.h"


static void add_note(YearSummary *sum, const char *s) {
    if (sum->note_cnt < MAX_NOTES) k_strcpy(sum->notes[sum->note_cnt++], s, 72);
}

static void resolve_campaign_battle(Campaign *c, const SimCallbacks *cb, YearSummary *sum) {
    Nation *atk = &g_world.nations[c->attacker];
    Nation *dfn = &g_world.nations[c->defender];
    u8 p_atk = (u8)(c->attacker == g_world.player_id);
    u8 p_dfn = (u8)(c->defender == g_world.player_id);
    u8 interactive = (u8)(p_atk || p_dfn);

    s32 dfn_t = sim_home_troops(c->defender);
    if (p_dfn && cb && cb->on_militia) {
        s32 max_m = (s32)dfn->total_pop * 25L;
        if (max_m > 4000L) max_m = 4000L;
        dfn_t += cb->on_militia(c->attacker, max_m);
    }

    BattleCtx ctx;
    ctx.attacker = c->attacker;
    ctx.defender = c->defender;
    ctx.terrain = (c->objective == OBJ_NAVAL_RAID) ? TER_COASTAL :
                  (c->objective == OBJ_BESIEGE) ? TER_SIEGE : (u8)(rng_next() % 4);
    ctx.weather = (u8)(rng_next() % 3);
    ctx.obj = c->objective;
    ctx.atk_troops = c->troops;
    ctx.dfn_troops = dfn_t;
    ctx.atk_morale = (s16)(650 + atk->training / 4);
    ctx.dfn_morale = (s16)(680 + dfn->training / 4 + (ctx.terrain == TER_SIEGE ? dfn->forts / 5 : 0));
    ctx.player_is_atk = p_atk;
    ctx.player_leads = (u8)((p_atk && c->ruler_leads) || p_dfn);

    s32 init_a = ctx.atk_troops, init_d = ctx.dfn_troops;
    u8 rd;
    for (rd = 1; rd <= 4; ++rd) {
        if (ctx.atk_troops < 150 || ctx.dfn_troops < 150 || ctx.atk_morale < 180 || ctx.dfn_morale < 180)
            break;
        u8 at = (u8)(rng_next() % 5);
        u8 dt = (u8)(rng_next() % 5);
        if (interactive && cb && cb->on_battle_tactic) {
            u8 rec = (ctx.terrain == TER_SIEGE || ctx.terrain == TER_PASS) ? TAC_SHIELD :
                     (atk->fast_cav > 800L && p_atk) ? TAC_FLANK_CAV : TAC_PHALANX;
            u8 pick = cb->on_battle_tactic(&ctx, rd, rec, "Matches terrain and troop morale.");
            if (p_atk) at = pick; else dt = pick;
        }
        if (at == TAC_WITHDRAW) { ctx.atk_morale = 100; break; }
        if (dt == TAC_WITHDRAW) { ctx.dfn_morale = 100; break; }

        s32 pwr_a = (ctx.atk_troops / 10L) * (s32)(60 + atk->training / 15 + atk->gen_skill * 4);
        s32 pwr_d = (ctx.dfn_troops / 10L) * (s32)(64 + dfn->training / 15 + dfn->gen_skill * 4);
        if (at == TAC_FLANK_CAV && dt == TAC_SKIRMISH) pwr_a += pwr_a / 4;
        if (dt == TAC_SHIELD && at == TAC_PHALANX)     pwr_d += pwr_d / 5;
        if (at == TAC_CHARIOT)                         pwr_a += pwr_a / 4;
        pwr_a += (pwr_a * (s32)rng_range(-12, 15)) / 100L;

        RoundRep rep;
        rep.round_num = rd;
        rep.atk_tac = at; rep.dfn_tac = dt;
        rep.atk_mor_was = ctx.atk_morale;
        rep.dfn_mor_was = ctx.dfn_morale;
        rep.atk_cas = (pwr_d > 0) ? (ctx.atk_troops / 9L + (pwr_d > pwr_a ? ctx.atk_troops / 10L : 0L)) : 50L;
        rep.dfn_cas = (pwr_a > 0) ? (ctx.dfn_troops / 9L + (pwr_a > pwr_d ? ctx.dfn_troops / 10L : 0L)) : 50L;
        if (rep.atk_cas > ctx.atk_troops) rep.atk_cas = ctx.atk_troops;
        if (rep.dfn_cas > ctx.dfn_troops) rep.dfn_cas = ctx.dfn_troops;
        ctx.atk_troops -= rep.atk_cas;
        ctx.dfn_troops -= rep.dfn_cas;
        if (pwr_a > pwr_d) {
            rep.edge = 1;
            ctx.dfn_morale -= 160;
            ctx.atk_morale -= 45;
        } else {
            rep.edge = -1;
            ctx.atk_morale -= 165;
            ctx.dfn_morale -= 45;
        }
        rep.atk_mor = ctx.atk_morale;
        rep.dfn_mor = ctx.dfn_morale;
        if (interactive && cb && cb->on_battle_round) cb->on_battle_round(&ctx, &rep);
    }

    s32 loss_a = init_a - ctx.atk_troops;
    s32 loss_d = init_d - ctx.dfn_troops;
    atk->troops = (atk->troops > loss_a) ? (atk->troops - loss_a) : 0L;
    dfn->troops = (dfn->troops > loss_d) ? (dfn->troops - loss_d) : 0L;
    c->troops = ctx.atk_troops;

    u8 won_atk = (u8)((ctx.atk_troops > 0 && ctx.atk_morale >= ctx.dfn_morale) || ctx.dfn_troops == 0);
    BattleRes res;
    res.won_atk = won_atk;
    res.overwhelming = (u8)((won_atk && loss_d > loss_a * 2) || (!won_atk && loss_a > loss_d * 2));
    res.rounds = (u8)((rd > 4) ? 4 : rd);
    res.atk_init = init_a; res.atk_loss = loss_a;
    res.dfn_init = init_d; res.dfn_loss = loss_d;

    if (won_atk) {
        g_world.mil_pris[c->attacker][c->defender] += (s16)(loss_d / 30L);
        if (c->objective == OBJ_RAID || c->objective == OBJ_NAVAL_RAID) {
            s16 loot = (dfn->treasury > 550) ? 550 : (s16)(dfn->treasury / 2);
            dfn->treasury -= loot; atk->treasury += loot;
            k_strcpy(res.summary, NAT_SHORT[c->attacker], 76);
            k_strcat(res.summary, (c->objective == OBJ_NAVAL_RAID) ? " raided coast of " : " raided ", 76);
            k_strcat(res.summary, NAT_SHORT[c->defender], 76);
            c->active = 0;
        } else if (c->objective == OBJ_SUBJUGATE) {
            g_world.tribute_overlord[c->defender] = c->attacker;
            g_world.tribute_amt[c->defender] = 450;
            g_world.at_war[c->attacker] &= (u8)~(1 << c->defender);
            g_world.at_war[c->defender] &= (u8)~(1 << c->attacker);
            g_world.truce[c->attacker][c->defender] = 6;
            g_world.truce[c->defender][c->attacker] = 6;
            k_strcpy(res.summary, NAT_SHORT[c->defender], 76);
            k_strcat(res.summary, " bent the knee as tributary to ", 76);
            k_strcat(res.summary, NAT_SHORT[c->attacker], 76);
            c->active = 0;
        } else {
            /* Transfer a province! */
            u8 pi, took = 0;
            for (pi = 0; pi < PROV_COUNT; ++pi) {
                if (g_world.prov_owner[pi] == c->defender) {
                    g_world.prov_owner[pi] = c->attacker;
                    atk->provinces++; dfn->provinces--;
                    took = 1;
                    break;
                }
            }
            if (took && dfn->provinces == 0) {
                dfn->alive = 0; dfn->conquered_by = c->attacker;
                if (c->defender == g_world.player_id) g_world.game_over = 1;
                k_strcpy(res.summary, NAT_SHORT[c->defender], 76);
                k_strcat(res.summary, " fell to ", 76);
                k_strcat(res.summary, NAT_SHORT[c->attacker], 76);
            } else {
                k_strcpy(res.summary, NAT_SHORT[c->attacker], 76);
                k_strcat(res.summary, " seized a province from ", 76);
                k_strcat(res.summary, NAT_SHORT[c->defender], 76);
            }
            c->active = 0;
        }
        atk->prestige = clamp16((s16)(atk->prestige + 50), 0, 1000);
        if (c->ruler_leads) { atk->ruler_in_cap = 1; atk->ruler_camp_idx = 255; }
    } else {
        g_world.mil_pris[c->defender][c->attacker] += (s16)(loss_a / 30L);
        k_strcpy(res.summary, NAT_SHORT[c->defender], 76);
        k_strcat(res.summary, " repulsed the host of ", 76);
        k_strcat(res.summary, NAT_SHORT[c->attacker], 76);
        if (c->troops < 300 || !won_atk) {
            c->active = 0;
            if (c->ruler_leads) { atk->ruler_in_cap = 1; atk->ruler_camp_idx = 255; }
        }
    }
    sim_add_chron(res.summary);
    if (interactive) {
        add_note(sum, res.summary);
        if (cb && cb->on_battle_end) cb->on_battle_end(&ctx, &res);
    }
}

void sim_capture_start(u8 nid, YearSummary *sum) {
    const Nation *n = &g_world.nations[nid];
    sum->year = g_world.year;
    sum->old_treas = n->treasury;
    sum->old_grain = n->grain;
    sum->old_pop = n->total_pop;
    sum->old_cap = n->capital;
    sum->old_stab = n->stability;
    sum->old_troops = n->troops;
    sum->old_collapse = n->collapse_stage;
    sum->old_tech_sum = (u8)(n->tech_lv[0] + n->tech_lv[1] + n->tech_lv[2] + n->tech_lv[3]);
    sum->note_cnt = 0;
    sum->climate_msg[0] = 0;
}

void sim_advance_year(const SimCallbacks *cb, YearSummary *sum) {
    u8 i, j;
    u8 pid = g_world.player_id;

    /* Season 0: Spring -- Climate & AI Decisions */
    if (cb && cb->on_season) cb->on_season(0, "SPRING: Harvest Forecasts & Council Orders");
    {
        s16 r = rng_range(0, 99);
        if (r < 20)      { g_world.climate_phase = 0; k_strcpy(sum->climate_msg, "Abundant spring rains promise a rich harvest.", 68); }
        else if (r < 72) { g_world.climate_phase = 1; k_strcpy(sum->climate_msg, "Seasonal skies; harvests stand near normal.", 68); }
        else if (r < 90) { g_world.climate_phase = 2; k_strcpy(sum->climate_msg, "Dry winds parched the upland terraces.", 68); }
        else             { g_world.climate_phase = 3; k_strcpy(sum->climate_msg, "Severe Mediterranean drought grips the peninsula!", 68); }
    }

    /* Simple AI turns for rival nations */
    for (i = 0; i < NAT_COUNT; ++i) {
        if (i == pid || !g_world.nations[i].alive) continue;
        Nation *ai = &g_world.nations[i];
        char dummy[76];
        if (ai->troops < 3500L && ai->treasury > 500) ov_sim_recruit_troops(i, 800L, dummy);
        if (ai->treasury > 1500 && ai->works[0] < 750) { ai->treasury -= 500; ai->works[0] += 60; }
        /* Occasional AI trade envoy to player! */
        if (i == (u8)((g_world.year + 3) % NAT_COUNT) && !sim_at_war(pid, i) &&
            !sim_has_trade(pid, i) && g_world.relations[pid][i] >= -15 && cb && cb->on_envoy) {
            char tbuf[68];
            k_strcpy(tbuf, "Envoys of ", 68); k_strcat(tbuf, NAT_SHORT[i], 68);
            k_strcat(tbuf, " propose a Mediterranean Trade Pact.", 68);
            if (cb->on_envoy(i, 1, "FOREIGN TRADE ENVOY", tbuf)) {
                g_world.trade_pact[pid] |= (u8)(1 << i);
                g_world.trade_pact[i] |= (u8)(1 << pid);
                k_strcpy(tbuf, "Signed a Trade Pact with envoys of ", 68);
                k_strcat(tbuf, NAT_SHORT[i], 68);
                add_note(sum, tbuf);
                sim_add_chron(tbuf);
            }
        }
    }

    /* Season 1: Summer -- Campaigns & Battles */
    if (cb && cb->on_season) cb->on_season(1, "SUMMER: Armies March & Fleets Sail");
    for (i = 0; i < MAX_CAMPS; ++i) {
        if (!g_world.camps[i].active) continue;
        resolve_campaign_battle(&g_world.camps[i], cb, sum);
    }

    /* Season 2: Autumn -- Harvest, Taxes, Greer Maintenance & Ecology */
    if (cb && cb->on_season) cb->on_season(2, "AUTUMN: Harvest, Coinage & Public Works");
    for (i = 0; i < NAT_COUNT; ++i) {
        Nation *n = &g_world.nations[i];
        if (!n->alive) continue;
        GreerReport gr;
        GrainReport gb;
        ov_sim_greer_report(i, &gr);
        ov_sim_grain_report(i, &gb);

        /* Grain */
        n->grain = clamp16((s16)(n->grain + gb.net), 0, n->grain_cap);
        if (n->grain == 0 && gb.net < 0) {
            n->total_pop = clamp16((s16)(n->total_pop - 5), 20, 900);
            n->stability = clamp16((s16)(n->stability - 80), 0, 1000);
            if (i == pid) {
                add_note(sum, "FAMINE! Empty granaries starved the countryside (-8 stab).");
                sim_add_chron("Famine struck the countryside.");
            }
        } else {
            s16 grow = (gb.net > 100) ? 2 : 1;
            n->total_pop = clamp16((s16)(n->total_pop + grow), 20, 900);
        }

        /* Treasury & Taxes */
        s16 tax_m = (n->tax_level == 0) ? (s16)75 : (n->tax_level == 1) ? (s16)100 : (n->tax_level == 2) ? (s16)128 : (s16)155;
        s16 rev = (s16)((s32)gr.prod * (s32)tax_m / 240L);
        s16 exp = (s16)(gr.m_mil / 2 + sim_patron_cost(n) / 10 + (s16)n->provinces * 12);
        n->treasury = clamp16((s16)(n->treasury + rev - exp), 0, 30000);
        if (n->tax_level >= 2) n->stability = clamp16((s16)(n->stability - (s16)(n->tax_level * 12)), 0, 1000);

        /* Tributes */
        if (g_world.tribute_overlord[i] != NAT_NONE) {
            u8 ov = g_world.tribute_overlord[i];
            s16 pay = (n->treasury > g_world.tribute_amt[i]) ? g_world.tribute_amt[i] : n->treasury;
            n->treasury -= pay;
            if (g_world.nations[ov].alive) g_world.nations[ov].treasury += pay;
        }

        /* Greer Civic Capital Surplus / Collapse */
        if (gr.surplus >= 0) {
            s16 dcap = (n->cap_stance == 0) ? 45 : (n->cap_stance == 1) ? 25 : 10;
            n->capital = clamp16((s16)(n->capital + dcap), 0, 1400);
            if (n->collapse_stage > 0 && gr.surplus > 80) n->collapse_stage--;
        } else {
            n->capital = clamp16((s16)(n->capital - 40), 50, 1400);
            n->maint_debt = clamp16((s16)(n->maint_debt + 40), 0, 2000);
            if (n->maint_debt > 120 && n->collapse_stage < 4) {
                n->collapse_stage++;
                if (i == pid) {
                    add_note(sum, "Civic maintenance deficit deepened structural decline!");
                    sim_add_chron("Structural decline deepened across the realm.");
                }
            }
        }

        /* Gentle ecological depletion */
        if (n->cap_stance == 0) {
            n->soil = clamp16((s16)(n->soil - 6), 150, 1000);
            n->forests = clamp16((s16)(n->forests - 8), 100, 1000);
        } else if (n->cap_stance == 2) {
            n->soil = clamp16((s16)(n->soil + 5), 150, 1000);
            n->forests = clamp16((s16)(n->forests + 5), 100, 1000);
        }

        /* Short-term service muster-out */
        if (n->service_term == 0 && n->troops > 2000L && !sim_any_war(i)) {
            s32 out = n->troops / 4L;
            n->troops -= out;
            if (i == pid) {
                char mb[72], nb[14];
                fmt_comma(nb, out);
                k_strcpy(mb, "MUSTERED OUT: ", 72);
                k_strcat(mb, nb, 72);
                k_strcat(mb, " soldiers finished 4-yr service.", 72);
                add_note(sum, mb);
            }
        }

        /* Scholarship & Tech */
        if (n->tech_focus >= 1 && n->tech_focus <= 4) {
            u8 tf = (u8)(n->tech_focus - 1);
            s16 gain = (n->tech_patron == 0) ? (s16)90 : (n->tech_patron == 1) ? (s16)180 : (s16)300;
            n->tech_prog[tf] += gain;
            if (n->tech_prog[tf] >= 1000) {
                n->tech_prog[tf] -= 1000;
                n->tech_lv[tf]++;
                if (i == pid) {
                    char tb[72];
                    k_strcpy(tb, "BREAKTHROUGH! Scholars advanced ", 72);
                    k_strcat(tb, TECH_NAME[n->tech_focus], 72);
                    k_strcat(tb, "!", 72);
                    add_note(sum, tb);
                    sim_add_chron(tb);
                }
            }
        }

        /* Military Reform tick */
        if (n->reform_target != DOC_NONE) {
            if (n->reform_years > 1) n->reform_years--;
            else {
                n->doctrine = n->reform_target;
                n->reform_target = DOC_NONE;
                n->reform_years = 0;
                if (i == pid) {
                    add_note(sum, "Military doctrine reform completed!");
                    sim_add_chron("Military doctrine reform completed.");
                }
            }
        }

        /* Temple satisfaction & occasional petition */
        if (n->rel_sat >= 600) {
            n->rel_net = clamp16((s16)(n->rel_net + 15), 0, 1000);
            if (i == pid && (g_world.year % 2) == 1)
                add_note(sum, "Temple works: priesthood enlarged local sanctuaries.");
        }
        if (i == pid && !n->has_petition && (g_world.year % 4) == 2) {
            n->has_petition = 1;
            n->pet_accepted = 0;
            n->pet_kind = 1;
            n->pet_target = (u8)((pid + 2) % NAT_COUNT);
            n->pet_years = 5;
            add_note(sum, "The High Priesthood has submitted a petition in the Temple.");
        }
    }

    /* Season 3: Winter -- Truces & Year Increment */
    if (cb && cb->on_season) cb->on_season(3, "WINTER: Truces & Year-End Reckoning");
    for (i = 0; i < NAT_COUNT; ++i)
        for (j = 0; j < NAT_COUNT; ++j)
            if (g_world.truce[i][j] > 0) g_world.truce[i][j]--;

    g_world.turn_actions = 0;
    g_world.gifts_sent = 0;
    g_world.year++;
    if (!g_world.endless && g_world.year > g_world.max_years) g_world.game_over = 1;
}

static void cb_season(u8 season, const char *stage) {
    c3_set_layout(LAYOUT_ART);
    c3_draw_sundial(season, g_world.year, stage);
    ui_top_bar(1);
    ui_pane_clear();
    ui_text_center(36, "THE WHEEL OF THE YEAR TURNS...", COL_GOLD);
    ui_text_center(54, stage, COL_AQUA);
    ui_foot_bar("Simulating Year...");
    c3_present();
    if (!g_script_active) c3_delay_vbls(18);
}

static u8 cb_envoy(u8 from_nat, u8 kind, const char *title, const char *text) {
    (void)from_nat; (void)kind;
    sfx_envoy();
    ui_begin_scene(GFX_SCENE_ENVOYS, 1);
    ui_text(8, 12, title, COL_GOLD);
    ui_wrap_text(8, 25, UI_COLS, 2, text, COL_IVORY);
    c3_present();
    return (u8)(ui_ask("Accept this envoy's proposal?", 0, 0) == 'y');
}

static u8 cb_battle_tactic(const BattleCtx *ctx, u8 round, u8 rec_tac, const char *reason) {
    g_battle_art = (u8)(GFX_BATTLE_BASE + (ctx->terrain % 6));
    if (round == 1) sfx_battle();
    ui_begin_scene(g_battle_art, 1);
    char h1[80], nb[12];
    k_strcpy(h1, "BATTLE ROUND ", 80); fmt_int(nb, round); k_strcat(h1, nb, 80);
    k_strcat(h1, " | ", 80); k_strcat(h1, NAT_SHORT[ctx->attacker], 80);
    k_strcat(h1, " (", 80); fmt_comma(nb, ctx->atk_troops); k_strcat(h1, nb, 80);
    k_strcat(h1, ") vs ", 80); k_strcat(h1, NAT_SHORT[ctx->defender], 80);
    k_strcat(h1, " (", 80); fmt_comma(nb, ctx->dfn_troops); k_strcat(h1, nb, 80);
    k_strcat(h1, ") | ", 80); k_strcat(h1, TER_NAME[ctx->terrain], 80);
    ui_text(8, 12, h1, COL_GOLD);

    k_strcpy(h1, "Counsel: ", 80); k_strcat(h1, TAC_NAME[rec_tac], 80);
    k_strcat(h1, " -- ", 80); k_strcat(h1, reason, 80);
    ui_text(8, 23, h1, COL_AQUA);
    u8 i, cnt = (g_world.nations[g_world.player_id].chariots > 0) ? 7 : 6;
    menu_init(&g_menu, (rec_tac < cnt) ? rec_tac : 0);
    for (i = 0; i < cnt; ++i) {
        u8 tid = (i == 6) ? TAC_CHARIOT : i;
        char lb[38];
        fmt_int(nb, (s32)(i + 1)); k_strcpy(lb, "[", 38); k_strcat(lb, nb, 38); k_strcat(lb, "] ", 38);
        k_strcat(lb, TAC_NAME[tid], 38);
        menu_add(&g_menu, (s16)(8 + (i / 4) * 316), (s16)(36 + (i % 4) * 13), 306, (u8)('1' + i), lb, COL_IVORY);
    }
    ui_foot_bar("[Arrows/1-7] Choose Tactic   [Enter] Execute");
    u8 ch = menu_run(&g_menu, "");
    if (ch >= '1' && (u8)(ch - '1') < cnt) {
        u8 idx = (u8)(ch - '1');
        return (idx == 6) ? TAC_CHARIOT : idx;
    }
    return rec_tac;
}

static void cb_battle_round(const BattleCtx *ctx, const RoundRep *rep) {
    ui_begin_scene(g_battle_art, 1);
    char l1[80], nb[12];
    k_strcpy(l1, "FIELD DISPATCH -- ROUND ", 80); fmt_int(nb, rep->round_num); k_strcat(l1, nb, 80);
    k_strcat(l1, " | ", 80); k_strcat(l1, TAC_NAME[rep->atk_tac], 80);
    k_strcat(l1, " vs ", 80); k_strcat(l1, TAC_NAME[rep->dfn_tac], 80);
    ui_text(8, 14, l1, COL_GOLD);

    k_strcpy(l1, NAT_SHORT[ctx->attacker], 80); k_strcat(l1, " left:", 80); fmt_comma(nb, ctx->atk_troops); k_strcat(l1, nb, 80);
    k_strcat(l1, " (slain ", 80); fmt_comma(nb, rep->atk_cas); k_strcat(l1, nb, 80);
    k_strcat(l1, ", mor ", 80); fmt_fx0(nb, rep->atk_mor); k_strcat(l1, nb, 80); k_strcat(l1, ")", 80);
    ui_text(8, 32, l1, COL_IVORY);

    k_strcpy(l1, NAT_SHORT[ctx->defender], 80); k_strcat(l1, " left:", 80); fmt_comma(nb, ctx->dfn_troops); k_strcat(l1, nb, 80);
    k_strcat(l1, " (slain ", 80); fmt_comma(nb, rep->dfn_cas); k_strcat(l1, nb, 80);
    k_strcat(l1, ", mor ", 80); fmt_fx0(nb, rep->dfn_mor); k_strcat(l1, nb, 80); k_strcat(l1, ")", 80);
    ui_text(8, 46, l1, COL_IVORY);

    ui_text_center(68, (rep->edge > 0) ? "Momentum favors the Attackers!" : "Momentum favors the Defenders!", COL_AQUA);
    ui_foot_bar("[Any key] Continue Battle");
    c3_present();
    (void)c3_wait_key();
}

static void cb_battle_end(const BattleCtx *ctx, const BattleRes *res) {
    u8 p_won = (u8)((ctx->player_is_atk && res->won_atk) || (!ctx->player_is_atk && !res->won_atk));
    if (p_won) sfx_victory(); else sfx_defeat();
    ui_begin_scene(g_battle_art, 1);
    ui_text_center(14, p_won ? "VICTORY ON THE FIELD!" : "DEFEAT ON THE FIELD", p_won ? COL_AQUA : COL_GOLD);
    ui_wrap_text(8, 30, UI_COLS, 2, res->summary, COL_IVORY);
    char l1[80], nb[12];
    k_strcpy(l1, NAT_SHORT[ctx->attacker], 80); k_strcat(l1, " lost ", 80); fmt_comma(nb, res->atk_loss); k_strcat(l1, nb, 80);
    k_strcat(l1, "   |   ", 80); k_strcat(l1, NAT_SHORT[ctx->defender], 80); k_strcat(l1, " lost ", 80);
    fmt_comma(nb, res->dfn_loss); k_strcat(l1, nb, 80);
    ui_text_center(58, l1, COL_IVORY);
    ui_foot_bar("[Any key] Continue Campaign Season");
    c3_present();
    (void)c3_wait_key();
}

static s32 cb_militia(u8 atk, s32 max_troops) {
    sfx_battle();
    ui_begin_scene(GFX_SCENE_MUSTER, 1);
    char l1[76], nb[12];
    k_strcpy(l1, "EMERGENCY MILITIA vs ", 76); k_strcat(l1, NAT_SHORT[atk], 76);
    k_strcat(l1, " (up to ", 76); fmt_comma(nb, max_troops); k_strcat(l1, nb, 76); k_strcat(l1, " citizens)", 76);
    ui_text(8, 16, l1, COL_GOLD);
    c3_present();
    if (ui_ask("Raise emergency citizen militia for defense?", 0, 0) == 'y') return max_troops;
    return 0;
}

/* ---- Year-End Summary, Endgame, Realm Menu & Council Hall ---- */

static void show_year_summary(const YearSummary *sum) {
    u8 pid = g_world.player_id;
    const Nation *p = &g_world.nations[pid];
    if (p->collapse_stage > sum->old_collapse || !p->alive) sfx_calamity();
    else sfx_new_year();

    char hdr[76], line[80], b1[14], b2[14], b3[14];
    fmt_int(b1, (s32)sum->year);
    k_strcpy(hdr, "YEAR ", 76); k_strcat(hdr, b1, 76);
    k_strcat(hdr, " CHRONICLE -- ", 76); k_strcat(hdr, NAT_NAME[pid], 76);
    page_begin(hdr);

    if (sum->climate_msg[0]) page_wrap(sum->climate_msg, COL_AQUA);
    page_ln("THE YEAR'S RECKONING:", COL_GOLD);

    fmt_fx0(b1, sum->old_treas); fmt_fx0(b2, p->treasury); fmt_sfx1(b3, (s16)(p->treasury - sum->old_treas));
    k_strcpy(line, "  Treasury:   ", 80); k_strcat(line, b1, 80); k_strcat(line, " -> ", 80); k_strcat(line, b2, 80);
    k_strcat(line, " (", 80); k_strcat(line, b3, 80); k_strcat(line, ")   Grain: ", 80);
    fmt_fx0(b1, p->grain); k_strcat(line, b1, 80); k_strcat(line, "k (", 80);
    fmt_sfx1(b1, (s16)(p->grain - sum->old_grain)); k_strcat(line, b1, 80); k_strcat(line, "k)", 80);
    page_ln(line, COL_IVORY);

    fmt_pop(b1, p->total_pop); fmt_fx1(b2, p->capital); fmt_sfx1(b3, (s16)(p->capital - sum->old_cap));
    k_strcpy(line, "  Population: ", 80); k_strcat(line, b1, 80); k_strcat(line, "   Civic Cap: ", 80);
    k_strcat(line, b2, 80); k_strcat(line, " (", 80); k_strcat(line, b3, 80); k_strcat(line, ")", 80);
    page_ln(line, COL_IVORY);

    fmt_fx0(b1, p->stability); fmt_sfx1(b2, (s16)(p->stability - sum->old_stab)); fmt_comma(b3, p->troops);
    k_strcpy(line, "  Stability:  ", 80); k_strcat(line, b1, 80); k_strcat(line, " (", 80);
    k_strcat(line, b2, 80); k_strcat(line, ")   Army: ", 80); k_strcat(line, b3, 80);
    page_ln(line, COL_IVORY);

    if (sum->note_cnt > 0) {
        page_ln("REALM & WORLD EVENTS:", COL_GOLD);
        u8 i;
        for (i = 0; i < sum->note_cnt; ++i) {
            k_strcpy(line, "- ", 80); k_strcat(line, sum->notes[i], 80);
            page_wrap(line, COL_IVORY);
        }
    }
    char ft[48];
    fmt_int(b1, (s32)g_world.year);
    k_strcpy(ft, "[Any key] Enter Spring of Year ", 48); k_strcat(ft, b1, 48);
    page_end(p->alive ? (const char *)ft : "[Any key] The realm has fallen");
}

static u8 show_endgame(void) {
    u8 pid = g_world.player_id;
    const Nation *p = &g_world.nations[pid];
    if (p->alive) sfx_victory(); else sfx_defeat();
    page_begin("THE CHRONICLE CONCLUDES");
    page_ln(p->alive ? "EPITAPH: THE ENDURING STEWARD" : "EPITAPH: THE LAST RULER", COL_GOLD);
    char line[76], b1[12];
    k_strcpy(line, NAT_NAME[pid], 76);
    k_strcat(line, p->alive ? " endured with " : " fell with ", 76);
    fmt_int(b1, (s32)p->provinces); k_strcat(line, b1, 76); k_strcat(line, " provinces, ", 76);
    fmt_pop(b1, p->total_pop); k_strcat(line, b1, 76); k_strcat(line, " people, Prestige ", 76);
    fmt_fx0(b1, p->prestige); k_strcat(line, b1, 76);
    page_wrap(line, COL_AQUA);

    /* Reconstruct key moments across the entire reign from Drive 1 log (or RAM fallback) */
    u16 tot = (g_world.chron_disk_cnt > 0) ? (u16)g_world.chron_disk_cnt : (u16)g_world.chron_count;
    if (tot > 0) {
        page_ln("WHAT THE CHRONICLE REMEMBERS:", COL_GOLD);
        u16 show_n = (tot <= 6u) ? tot : 6u;
        s16 prev = -1;
        u16 k;
        char cbuf[64];
        for (k = 0; k < show_n; ++k) {
            u16 idx = (show_n == 1u) ? (u16)(tot - 1u) : (u16)((u32)k * (u32)(tot - 1u) / (u32)(show_n - 1u));
            if ((s16)idx <= prev) continue;
            prev = (s16)idx;
            if (g_world.chron_disk_cnt > 0 && c3_d1_sec((u16)(210u + (idx >> 2)), 0)) {
                k_strcpy(cbuf, (const char *)(g_sec_buf + ((idx & 3u) << 6)), 64);
                if (cbuf[0]) {
                    k_strcpy(line, "* ", 76); k_strcat(line, cbuf, 76);
                    page_wrap(line, COL_IVORY);
                }
            } else if (idx < (u16)g_world.chron_count) {
                u8 rslot = (u8)((g_world.chron_head + (u8)idx) % MAX_CHRON);
                k_strcpy(line, "* ", 76); k_strcat(line, g_world.chron[rslot], 76);
                page_wrap(line, COL_IVORY);
            }
        }
    }
    if (p->alive) { c3_present(); return ui_confirm("Continue ruling in Endless Mode?"); }
    page_end("[Any key] Return to Title");
    return 0;
}

/* Returns: 0=stay, 1=advance, 2=title, 3=quit, 4=reload, 5=map */


u16 ov_entry(u8 fn_id) {
    (void)fn_id;
    if (g_ov.u8a == 1) {
        return show_endgame();
    }
    SimCallbacks cb;
    cb.on_season = cb_season;
    cb.on_envoy = cb_envoy;
    cb.on_battle_tactic = cb_battle_tactic;
    cb.on_battle_round = cb_battle_round;
    cb.on_battle_end = cb_battle_end;
    cb.on_militia = cb_militia;
    sim_capture_start(g_world.player_id, &g_ysum);
    sim_advance_year(&cb, &g_ysum);
    show_year_summary(&g_ysum);
    return 0;
}
