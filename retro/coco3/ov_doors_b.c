/* CoCo 3 MMU Overlay 3 ($4000-$9FFF, banks $3A..$3C): 5 Council Doors */
#include "c3_hw.h"
#include "k_sim.h"
#include "k_ui.h"
#include "k_ov.h"

static void report_msg(u8 *last_ok, char *last_msg, u8 ok, const char *msg) {
    if (ok) sfx_click();
    *last_ok = ok;
    k_strcpy(last_msg, msg, 76);
}

/* ---- Door 1: Steward, Public Works & Captives ---- */

void door_works(void) {
    u8 pid = g_world.player_id;
    Nation *p = &g_world.nations[pid];
    char last_msg[76], msg[76];
    u8 last_ok = 1, sel = 0;
    last_msg[0] = 0;

    for (;;) {
        GreerReport gr;
        ov_sim_greer_report(pid, &gr);
        ui_begin_scene(ui_city_art(pid), 1);

        char h1[80], h2[80], b1[12];
        k_strcpy(h1, "PUBLIC WORKS | Out:", 80); fmt_fx1(b1, gr.prod); k_strcat(h1, b1, 80);
        k_strcat(h1, " Maint:", 80); fmt_fx1(b1, gr.maint); k_strcat(h1, b1, 80);
        k_strcat(h1, " Net:", 80); fmt_sfx1(b1, gr.surplus); k_strcat(h1, b1, 80);
        ui_text(8, 12, h1, COL_GOLD);

        k_strcpy(h2, "Roads:", 80); fmt_fx0(b1, p->works[0]); k_strcat(h2, b1, 80);
        k_strcat(h2, "  Canals:", 80); fmt_fx0(b1, p->works[1]); k_strcat(h2, b1, 80);
        k_strcat(h2, "  Aqueducts:", 80); fmt_fx0(b1, p->works[2]); k_strcat(h2, b1, 80);
        k_strcat(h2, "  Harbors:", 80); fmt_fx0(b1, p->works[3]); k_strcat(h2, b1, 80);
        ui_text(8, 23, h2, COL_AQUA);
        menu_init(&g_menu, sel);
        char l1[62], l2[62], l4[62];
        k_strcpy(l1, "[1] Capital Stance: ", 62); k_strcat(l1, STANCE_NAME[p->cap_stance], 62);
        k_strcpy(l2, "[2] Works Focus:    ", 62); k_strcat(l2, FOCUS_NAME[p->works_focus], 62);
        k_strcpy(l4, "[4] Fund Repairs (", 62); fmt_fx0(b1, sim_repairs_cost(p)); k_strcat(l4, b1, 62);
        k_strcat(l4, "c)", 62);
        if (g_world.turn_actions & TA_REPAIRS) k_strcat(l4, " (done)", 62);

        menu_add(&g_menu, 8, 36, 624, '1', l1, COL_AQUA);
        menu_add(&g_menu, 8, 48, 624, '2', l2, COL_AQUA);
        menu_add(&g_menu, 8, 60, 624, '3', (g_world.turn_actions & TA_WORK_COMM) ? "[3] Commission Major Work (done)" : "[3] Commission Major Public Work (55c)", COL_IVORY);
        menu_add(&g_menu, 8, 72, 624, '4', l4, COL_IVORY);
        if (last_msg[0]) ui_toast(last_ok, last_msg);
        ui_foot_bar("[Arrows/1-4] Select   [Enter] Order   [Esc] Back to Steward");

        u8 ch = menu_run(&g_menu, "0q");
        sel = g_menu.sel;
        if (ch == '0' || ch == KEY_ESC || ch == 'q') break;
        if (ch == '1') { p->cap_stance = (u8)((p->cap_stance + 1) % 3); report_msg(&last_ok, last_msg, 1, STANCE_NAME[p->cap_stance]); }
        else if (ch == '2') { p->works_focus = (u8)((p->works_focus + 1) % 5); report_msg(&last_ok, last_msg, 1, FOCUS_NAME[p->works_focus]); }
        else if (ch == '3') {
            c3_copy_front_to_back();
            ui_pane_clear();
            ui_text(8, 14, "COMMISSION MAJOR PUBLIC WORK (55c, 1 per year):", COL_GOLD);
            menu_init(&g_menu, 0);
            menu_add(&g_menu, 8, 28, 624, '1', "[1] Roads      -- boosts dues & army muster", COL_IVORY);
            menu_add(&g_menu, 8, 42, 624, '2', "[2] Canals     -- boosts harvest & irrigation", COL_IVORY);
            menu_add(&g_menu, 8, 56, 624, '3', "[3] Aqueducts  -- shields cities from plague", COL_IVORY);
            menu_add(&g_menu, 8, 70, 624, '4', "[4] Harbors    -- expands sea trade & fleet", COL_IVORY);
            ui_foot_bar("[Arrows/1-4] Pick   [Esc] Cancel");
            ch = menu_run(&g_menu, "");
            if (ch >= '1' && ch <= '4') {
                u8 ok = ov_sim_commission_work(pid, (u8)(ch - '1'), msg);
                report_msg(&last_ok, last_msg, ok, msg);
            }
        } else if (ch == '4') {
            u8 ok = ov_sim_pay_repairs(pid, msg);
            report_msg(&last_ok, last_msg, ok, msg);
        }
    }
}

void door_captives(void) {
    u8 pid = g_world.player_id;
    Nation *p = &g_world.nations[pid];
    char last_msg[76], msg[76];
    u8 last_ok = 1, sel = 0, i;
    last_msg[0] = 0;

    for (;;) {
        s32 held = 0;
        for (i = 0; i < NAT_COUNT; ++i) held += (s32)g_world.mil_pris[pid][i] * 10L;
        ui_begin_scene(ui_city_art(pid), 1);

        char h1[80], b1[14];
        k_strcpy(h1, "WAR CAPTIVES & SLAVERY | Policy: ", 80); k_strcat(h1, CAPTIVE_NAME[p->captive_policy], 80);
        ui_text(8, 12, h1, COL_GOLD);
        k_strcpy(h1, "Held Prisoners: ", 80); fmt_comma(b1, held); k_strcat(h1, b1, 80);
        k_strcat(h1, "   Foreign Slaves: ", 80); fmt_fx1(b1, p->held_slaves); k_strcat(h1, b1, 80);
        k_strcat(h1, "k   Unrest: ", 80); fmt_fx0(b1, p->slave_unrest); k_strcat(h1, b1, 80);
        ui_text(8, 24, h1, COL_AQUA);
        menu_init(&g_menu, sel);
        menu_add_btn(&g_menu, 8,   40, 304, '1', "[1] Cycle Captive Policy", COL_AQUA);
        menu_add_btn(&g_menu, 8,   60, 304, '2', "[2] Enslave Held Prisoners", COL_IVORY);
        menu_add_btn(&g_menu, 326, 40, 304, '3', "[3] Free Held Prisoners", COL_IVORY);
        menu_add_btn(&g_menu, 326, 60, 304, '4', "[4] Manumit Foreign Slaves", COL_IVORY);
        if (last_msg[0]) ui_toast(last_ok, last_msg);
        ui_foot_bar("[Arrows/1-4] Select   [Enter] Order   [Esc] Back to Steward");

        u8 ch = menu_run(&g_menu, "0q");
        sel = g_menu.sel;
        if (ch == '0' || ch == KEY_ESC || ch == 'q') break;
        if (ch == '1') { p->captive_policy = (u8)((p->captive_policy + 1) % 4); report_msg(&last_ok, last_msg, 1, CAPTIVE_NAME[p->captive_policy]); }
        else if (ch >= '2' && ch <= '4') {
            u8 ok = ov_sim_captive_action(pid, (u8)(ch - '1'), msg);
            report_msg(&last_ok, last_msg, ok, msg);
        }
    }
}

void door_steward(void) {
    u8 pid = g_world.player_id;
    Nation *p = &g_world.nations[pid];
    char last_msg[76], msg[76];
    u8 last_ok = 1, sel = 0;
    last_msg[0] = 0;

    for (;;) {
        GrainReport gb;
        ov_sim_grain_report(pid, &gb);
        ui_begin_scene(ui_city_art(pid), 1);

        char h1[80], b1[14];
        k_strcpy(h1, "STEWARD | Grain:", 80); fmt_fx0(b1, p->grain); k_strcat(h1, b1, 80);
        k_strcat(h1, "/", 80); fmt_fx0(b1, p->grain_cap); k_strcat(h1, b1, 80);
        k_strcat(h1, "k (net ", 80); fmt_sfx1(b1, gb.net); k_strcat(h1, b1, 80);
        k_strcat(h1, "k/yr) Stores:", 80); fmt_int(b1, (s32)p->granaries); k_strcat(h1, b1, 80);
        k_strcat(h1, "/12", 80);
        ui_text(8, 12, h1, COL_GOLD);

        char l1[40], l2[40], l4[40], l5[40], l6[40], l7[40];
        k_strcpy(l1, "[1] Tax:     ", 40); k_strcat(l1, TAX_NAME[p->tax_level], 40);
        k_strcpy(l2, "[2] Land:    ", 40); k_strcat(l2, LAND_NAME[p->land_policy], 40);
        k_strcpy(l4, "[4] Slavery: ", 40); k_strcat(l4, SLAVE_NAME[p->slavery_policy], 40);
        k_strcpy(l5, "[5] Coinage: ", 40); k_strcat(l5, COIN_NAME[p->coin_policy], 40);
        k_strcpy(l6, "[6] Grain Market (", 40); fmt_fx1(b1, sim_grain_price(p)); k_strcat(l6, b1, 40); k_strcat(l6, "c/k)", 40);
        k_strcpy(l7, "[7] Build Granary (", 40); fmt_fx0(b1, sim_granary_cost(p)); k_strcat(l7, b1, 40); k_strcat(l7, "c)", 40);
        menu_init(&g_menu, sel);
        menu_add(&g_menu, 8,   25, 306, '1', l1, COL_IVORY);
        menu_add(&g_menu, 8,   37, 306, '2', l2, COL_IVORY);
        menu_add(&g_menu, 8,   49, 306, '3', "[3] Public Works & Repairs...", COL_AQUA);
        menu_add(&g_menu, 8,   61, 306, '4', l4, COL_IVORY);
        menu_add(&g_menu, 8,   73, 306, '5', l5, COL_IVORY);
        menu_add(&g_menu, 326, 25, 306, '6', l6, COL_IVORY);
        menu_add(&g_menu, 326, 37, 306, '7', (g_world.turn_actions & TA_GRANARY) ? "[7] Build Granary (done)" : (const char *)l7, COL_IVORY);
        menu_add(&g_menu, 326, 49, 306, '8', (g_world.turn_actions & TA_AGRI) ? "[8] Invest Agri (done)" : "[8] Invest Agri (50c)", COL_AQUA);
        menu_add(&g_menu, 326, 61, 306, '9', (g_world.turn_actions & TA_FESTIVAL) ? "[9] Hold Festival (done)" : "[9] Hold Festival (35c)", COL_IVORY);
        menu_add(&g_menu, 326, 73, 306, 'c', "[C] War Captives & Slavery...", COL_IVORY);
        if (last_msg[0]) ui_toast(last_ok, last_msg);
        ui_foot_bar("[Arrows/1-9/C] Select   [Enter] Order   [Esc] Council Hall");

        u8 ch = menu_run(&g_menu, "0q");
        sel = g_menu.sel;
        if (ch == '0' || ch == KEY_ESC || ch == 'q') break;
        if (ch == '1') { p->tax_level = (u8)((p->tax_level + 1) % 4); report_msg(&last_ok, last_msg, 1, TAX_NAME[p->tax_level]); }
        else if (ch == '2') { p->land_policy = (u8)((p->land_policy + 1) % 5); report_msg(&last_ok, last_msg, 1, LAND_NAME[p->land_policy]); }
        else if (ch == '3') door_works();
        else if (ch == '4') { p->slavery_policy = (u8)((p->slavery_policy + 1) % 3); report_msg(&last_ok, last_msg, 1, SLAVE_NAME[p->slavery_policy]); }
        else if (ch == '5') { p->coin_policy = (u8)((p->coin_policy + 1) % 3); report_msg(&last_ok, last_msg, 1, COIN_NAME[p->coin_policy]); }
        else if (ch == '6') {
            s32 v;
            c3_copy_front_to_back();
            ui_pane_clear();
            ui_text_center(20, "MEDITERRANEAN GRAIN MARKET", COL_GOLD);
            menu_init(&g_menu, 0);
            menu_add_btn(&g_menu, 128, 44, 168, '1', "[1] Buy Grain", COL_AQUA);
            menu_add_btn(&g_menu, 344, 44, 168, '2', "[2] Sell Grain", COL_IVORY);
            ui_foot_bar("[Arrows/1-2] Choose   [Esc] Cancel");
            ch = menu_run(&g_menu, "");
            if (ch == '1' && ui_prompt_num("Buy how many thousand grain (e.g. 20)?", &v)) {
                if (v > 3000L) v = 3000L;
                report_msg(&last_ok, last_msg, ov_sim_buy_grain(pid, (s16)(v * 10L), msg), msg);
            } else if (ch == '2' && ui_prompt_num("Sell how many thousand grain (e.g. 20)?", &v)) {
                if (v > 3000L) v = 3000L;
                report_msg(&last_ok, last_msg, ov_sim_sell_grain(pid, (s16)(v * 10L), msg), msg);
            }
        }
        else if (ch == '7') report_msg(&last_ok, last_msg, ov_sim_build_granary(pid, msg), msg);
        else if (ch == '8') report_msg(&last_ok, last_msg, ov_sim_invest_agri(pid, msg), msg);
        else if (ch == '9') report_msg(&last_ok, last_msg, ov_sim_hold_festival(pid, msg), msg);
        else if (ch == 'c') door_captives();
    }
}

/* ---- Door 2: The Scholars ---- */

void door_scholars(void) {
    u8 pid = g_world.player_id;
    Nation *p = &g_world.nations[pid];
    char last_msg[76];
    u8 last_ok = 1, sel = 0;
    last_msg[0] = 0;

    for (;;) {
        ui_begin_scene(GFX_SCENE_SCHOLAR, 1);
        ui_text(8, 12, "THE SCHOLARS  --  Invention, Learning & Royal Patronage", COL_GOLD);

        char r1[80], r2[80], b1[12];
        k_strcpy(r1, "Agronomy  Lv.", 80); fmt_int(b1, p->tech_lv[0]); k_strcat(r1, b1, 80);
        k_strcat(r1, " (", 80); fmt_fx0(b1, p->tech_prog[0]); k_strcat(r1, b1, 80);
        k_strcat(r1, "%)    Mechanics  Lv.", 80); fmt_int(b1, p->tech_lv[1]); k_strcat(r1, b1, 80);
        k_strcat(r1, " (", 80); fmt_fx0(b1, p->tech_prog[1]); k_strcat(r1, b1, 80); k_strcat(r1, "%)", 80);
        ui_text(8, 25, r1, COL_IVORY);

        k_strcpy(r2, "Civic     Lv.", 80); fmt_int(b1, p->tech_lv[2]); k_strcat(r2, b1, 80);
        k_strcat(r2, " (", 80); fmt_fx0(b1, p->tech_prog[2]); k_strcat(r2, b1, 80);
        k_strcat(r2, "%)    Philosophy Lv.", 80); fmt_int(b1, p->tech_lv[3]); k_strcat(r2, b1, 80);
        k_strcat(r2, " (", 80); fmt_fx0(b1, p->tech_prog[3]); k_strcat(r2, b1, 80); k_strcat(r2, "%)", 80);
        ui_text(8, 36, r2, COL_IVORY);

        char l1[62], l2[62];
        k_strcpy(l1, "[1] Research Focus: ", 62); k_strcat(l1, TECH_NAME[p->tech_focus], 62);
        k_strcpy(l2, "[2] Patronage:      ", 62); k_strcat(l2, PATRON_NAME[p->tech_patron], 62);
        k_strcat(l2, " (", 62); fmt_fx0(b1, sim_patron_cost(p)); k_strcat(l2, b1, 62); k_strcat(l2, "c/yr)", 62);
        menu_init(&g_menu, sel);
        menu_add_btn(&g_menu, 8, 52, 624, '1', l1, COL_AQUA);
        menu_add_btn(&g_menu, 8, 70, 624, '2', l2, COL_AQUA);
        if (last_msg[0]) ui_toast(last_ok, last_msg);
        ui_foot_bar("[Arrows/1-2] Cycle   [Esc] Council Hall");

        u8 ch = menu_run(&g_menu, "0q");
        sel = g_menu.sel;
        if (ch == '0' || ch == KEY_ESC || ch == 'q') break;
        if (ch == '1') { p->tech_focus = (u8)((p->tech_focus + 1) % 5); report_msg(&last_ok, last_msg, 1, TECH_NAME[p->tech_focus]); }
        else if (ch == '2') { p->tech_patron = (u8)((p->tech_patron + 1) % 3); report_msg(&last_ok, last_msg, 1, PATRON_NAME[p->tech_patron]); }
    }
}

/* ---- Door 3: The Marshal (including Subjugate Realm & Raid by Sea!) ---- */

static u8 pick_target_nation(u8 art_id, const char *title, u8 *tgt_out) {
    u8 pid = g_world.player_id;
    u8 tgts[7], cnt = 0, i;
    ui_begin_scene(art_id, 1);
    ui_text(8, 12, title, COL_GOLD);
    menu_init(&g_menu, 0);
    for (i = 0; i < NAT_COUNT; ++i) {
        if (i == pid || !g_world.nations[i].alive) continue;
        tgts[cnt] = i;
        char lb[48], nb[10];
        fmt_int(nb, (s32)(cnt + 1));
        k_strcpy(lb, "[", 48); k_strcat(lb, nb, 48); k_strcat(lb, "] ", 48);
        k_strcat(lb, NAT_SHORT[i], 48);
        k_strcat(lb, " R:", 48); fmt_signed(nb, (s32)g_world.relations[pid][i]); k_strcat(lb, nb, 48);
        if (sim_at_war(pid, i)) k_strcat(lb, " [WAR]", 48);
        else if (sim_allied(pid, i)) k_strcat(lb, " [ALY]", 48);
        else if (sim_has_trade(pid, i)) k_strcat(lb, " [TRD]", 48);
        menu_add(&g_menu, (s16)(8 + (cnt / 3) * 316), (s16)(28 + (cnt % 3) * 18), 308, (u8)('1' + cnt), lb, COL_IVORY);
        cnt++;
    }
    ui_foot_bar("[Arrows/1-6] Select Realm   [Enter] Pick   [Esc] Cancel");
    u8 ch = menu_run(&g_menu, "0q");
    if (ch >= '1' && (u8)(ch - '1') < cnt) { *tgt_out = tgts[ch - '1']; return 1; }
    return 0;
}

static void launch_campaign_flow(u8 *last_ok, char *last_msg) {
    u8 pid = g_world.player_id;
    u8 tgt;
    char msg[76];
    s32 avail_t = sim_home_troops(pid);
    if (avail_t < 300) { report_msg(last_ok, last_msg, 0, "Need at least 300 home troops."); return; }

    if (!pick_target_nation(GFX_SCENE_MARCH, "LAUNCH CAMPAIGN -- Select Target Realm:", &tgt)) return;
    c3_copy_front_to_back();
    ui_pane_clear();
    char h1[68];
    k_strcpy(h1, "CAMPAIGN OBJECTIVE vs ", 68); k_strcat(h1, NAT_NAME[tgt], 68);
    ui_text(8, 12, h1, COL_GOLD);
    menu_init(&g_menu, 0);
    menu_add_btn(&g_menu, 8,   28, 304, '1', "[1] Raid Frontier (plunder)", COL_IVORY);
    menu_add_btn(&g_menu, 8,   48, 304, '2', "[2] Conquer Border Province", COL_IVORY);
    menu_add_btn(&g_menu, 8,   68, 304, '3', "[3] Besiege Enemy Capital", COL_IVORY);
    menu_add_btn(&g_menu, 326, 28, 304, '4', "[4] Subjugate Realm (tribute)", COL_IVORY);
    menu_add_btn(&g_menu, 326, 48, 304, '5', "[5] Raid by Sea (coastal strike)", COL_AQUA);
    ui_foot_bar("[Arrows/1-5] Select Objective   [Enter] Pick   [Esc] Cancel");
    u8 ch = menu_run(&g_menu, "");
    if (ch < '1' || ch > '5') return;
    u8 obj = (u8)(ch - '1');

    s32 troops = 0, ships = 0;
    char pr[64], nb[12];
    k_strcpy(pr, "Commit troops (300-", 64); fmt_comma(nb, avail_t); k_strcat(pr, nb, 64); k_strcat(pr, "):", 64);
    if (!ui_prompt_num(pr, &troops)) return;
    if (obj == OBJ_NAVAL_RAID) {
        s16 af = sim_home_fleet(pid);
        k_strcpy(pr, "Commit warships (6-", 64); fmt_int(nb, (s32)af); k_strcat(pr, nb, 64); k_strcat(pr, "):", 64);
        if (!ui_prompt_num(pr, &ships)) return;
    }
    ch = ui_ask("Lead this host personally as Ruler?", 0, 1);
    if (ch == KEY_ESC) return;
    u8 ok = ov_sim_launch_campaign(pid, tgt, obj, troops, (s16)ships, (u8)(ch == 'y'), msg);
    report_msg(last_ok, last_msg, ok, msg);
}

void door_marshal(void) {
    u8 pid = g_world.player_id;
    Nation *p = &g_world.nations[pid];
    char last_msg[76], msg[76];
    u8 last_ok = 1, sel = 0;
    last_msg[0] = 0;

    for (;;) {
        BlockadeInfo blk;
        ov_sim_blockade_info(pid, &blk);
        ui_begin_scene(GFX_SCENE_MUSTER, 1);

        char h1[80], h2[80], b1[14];
        k_strcpy(h1, "MARSHAL -- ", 80); k_strcat(h1, DOC_SHORT[p->doctrine], 80);
        k_strcat(h1, p->service_term ? " (25y)" : " (4y)", 80);
        k_strcat(h1, " | Home:", 80); fmt_comma(b1, sim_home_troops(pid)); k_strcat(h1, b1, 80);
        k_strcat(h1, " Trn:", 80); fmt_fx0(b1, p->training); k_strcat(h1, b1, 80);
        k_strcat(h1, " Flt:", 80); fmt_int(b1, (s32)p->fleet); k_strcat(h1, b1, 80);
        k_strcat(h1, " Frt:", 80); fmt_fx0(b1, p->forts); k_strcat(h1, b1, 80);
        ui_text(8, 12, h1, COL_GOLD);

        if (blk.severity_pct >= 15) {
            k_strcpy(h2, "! BLOCKADED by ", 80); k_strcat(h2, NAT_SHORT[blk.blockader], 80);
            k_strcat(h2, " -> Press [B] to Sortie!", 80);
            ui_text(8, 23, h2, COL_GOLD);
        } else {
            k_strcpy(h2, "General: ", 80); k_strcat(h2, GEN_NAMES[p->gen_idx], 80);
            k_strcat(h2, " (Skill ", 80); fmt_int(b1, p->gen_skill); k_strcat(h2, b1, 80);
            k_strcat(h2, ", Loy ", 80); fmt_fx0(b1, p->gen_loyalty); k_strcat(h2, b1, 80);
            k_strcat(h2, ") | Cav:", 80); fmt_comma(b1, p->fast_cav); k_strcat(h2, b1, 80);
            k_strcat(h2, " Char:", 80); fmt_int(b1, p->chariots); k_strcat(h2, b1, 80);
            ui_text(8, 23, h2, COL_AQUA);
        }
        menu_init(&g_menu, sel);
        menu_add(&g_menu, 8,   36, 198, '1', "[1] Recruit Troops", COL_IVORY);
        menu_add(&g_menu, 8,   48, 198, '2', "[2] Disband Troops", COL_IVORY);
        menu_add(&g_menu, 8,   60, 198, '3', "[3] Build Warships", COL_IVORY);
        menu_add(&g_menu, 8,   72, 198, '9', p->service_term ? "[9] Term: 25-yr" : "[9] Term: 4-yr", COL_AQUA);
        menu_add(&g_menu, 214, 36, 202, '4', "[4] Drill / Fortify", COL_IVORY);
        menu_add(&g_menu, 214, 48, 202, '5', "[5] Launch Campaign", COL_GOLD);
        menu_add(&g_menu, 214, 60, 202, '6', "[6] Military Reform", COL_IVORY);
        if (blk.severity_pct >= 15) menu_add(&g_menu, 214, 72, 202, 'b', "[B] Break Blockade!", COL_GOLD);
        menu_add(&g_menu, 424, 36, 206, '7', "[7] Officers & Honors", COL_IVORY);
        menu_add(&g_menu, 424, 48, 206, '8', "[8] Armies Abroad", COL_IVORY);
        menu_add(&g_menu, 424, 60, 206, 'm', "[M] Mounted Arms...", COL_AQUA);
        if (last_msg[0]) ui_toast(last_ok, last_msg);
        ui_foot_bar("[Arrows] Select   [Enter] Order   [Esc] Council Hall");

        u8 ch = menu_run(&g_menu, "9b0q");
        sel = g_menu.sel;
        if (ch == '0' || ch == KEY_ESC || ch == 'q') break;
        s32 v;
        if (ch == '1' && ui_prompt_num("Recruit how many troops (min 200)?", &v))
            report_msg(&last_ok, last_msg, ov_sim_recruit_troops(pid, v, msg), msg);
        else if (ch == '2' && ui_prompt_num("Disband how many home troops?", &v))
            report_msg(&last_ok, last_msg, ov_sim_disband_troops(pid, v, msg), msg);
        else if (ch == '3' && ui_prompt_num("Build how many warships (14c ea)?", &v)) {
            if (v > 100L) v = 100L;
            report_msg(&last_ok, last_msg, ov_sim_build_ships(pid, (s16)v, msg), msg);
        }
        else if (ch == '4') {
            c3_copy_front_to_back(); ui_pane_clear();
            ui_text_center(20, "TRAINING & FORTIFICATIONS", COL_GOLD);
            menu_init(&g_menu, 0);
            menu_add_btn(&g_menu, 64,  44, 240, '1', "[1] Drill Army (35c)", COL_IVORY);
            menu_add_btn(&g_menu, 336, 44, 240, '2', "[2] Fortify Borders (55c)", COL_IVORY);
            ui_foot_bar("[Arrows/1-2] Choose   [Esc] Cancel");
            ch = menu_run(&g_menu, "");
            if (ch == '1') report_msg(&last_ok, last_msg, ov_sim_drill_army(pid, msg), msg);
            else if (ch == '2') report_msg(&last_ok, last_msg, ov_sim_fortify(pid, msg), msg);
        }
        else if (ch == '5') launch_campaign_flow(&last_ok, last_msg);
        else if (ch == '6') {
            u8 i;
            c3_copy_front_to_back(); ui_pane_clear();
            ui_text(8, 12, "REFORM TOWARD WHICH MILITARY DOCTRINE?", COL_GOLD);
            menu_init(&g_menu, 0);
            for (i = 0; i < DOC_COUNT; ++i) {
                char lb[40], nb[8];
                fmt_int(nb, (s32)(i + 1)); k_strcpy(lb, "[", 40); k_strcat(lb, nb, 40); k_strcat(lb, "] ", 40);
                k_strcat(lb, DOC_SHORT[i], 40); k_strcat(lb, " ", 40);
                fmt_fx0(nb, DOC_REF_COST[i]); k_strcat(lb, nb, 40); k_strcat(lb, "c", 40);
                menu_add(&g_menu, (s16)(8 + (i / 4) * 316), (s16)(26 + (i % 4) * 14), 306, (u8)('1' + i), lb, COL_IVORY);
            }
            ui_foot_bar("[Arrows/1-7] Pick   [Esc] Cancel");
            ch = menu_run(&g_menu, "");
            if (ch >= '1' && ch <= '7') report_msg(&last_ok, last_msg, ov_sim_start_reform(pid, (u8)(ch - '1'), msg), msg);
        }
        else if (ch == '7') {
            c3_copy_front_to_back(); ui_pane_clear();
            ui_text(8, 14, "OFFICERS & ROYAL HONORS:", COL_GOLD);
            menu_init(&g_menu, 0);
            menu_add_btn(&g_menu, 8,   34, 304, '1', "[1] Appoint General (45c)", COL_IVORY);
            menu_add_btn(&g_menu, 8,   54, 304, '2', "[2] Appoint Deputy  (45c)", COL_IVORY);
            menu_add_btn(&g_menu, 326, 34, 304, '3', "[3] Honor General (40c)", COL_AQUA);
            menu_add_btn(&g_menu, 326, 54, 304, '4', "[4] Honor Deputy  (40c)", COL_AQUA);
            ui_foot_bar("[Arrows/1-4] Choose   [Esc] Cancel");
            ch = menu_run(&g_menu, "");
            if (ch >= '1' && ch <= '4') report_msg(&last_ok, last_msg, ov_sim_officer_action(pid, (u8)(ch - '0'), (u8)((g_world.year + ch) % 5), msg), msg);
        }
        else if (ch == '8') {
            u8 i, cnt = 0, cidx[MAX_CAMPS];
            c3_copy_front_to_back(); ui_pane_clear();
            ui_text(8, 12, "OUR ARMIES ABROAD:", COL_GOLD);
            menu_init(&g_menu, 0);
            for (i = 0; i < MAX_CAMPS; ++i) {
                if (g_world.camps[i].active && g_world.camps[i].attacker == pid && cnt < 5) {
                    cidx[cnt] = i;
                    char lb[60], nb[12];
                    fmt_int(nb, (s32)(cnt + 1)); k_strcpy(lb, "[", 60); k_strcat(lb, nb, 60); k_strcat(lb, "] vs ", 60);
                    k_strcat(lb, NAT_SHORT[g_world.camps[i].defender], 60); k_strcat(lb, " ", 60);
                    fmt_comma(nb, g_world.camps[i].troops); k_strcat(lb, nb, 60);
                    k_strcat(lb, " (", 60); k_strcat(lb, OBJ_NAME[g_world.camps[i].objective], 60); k_strcat(lb, ")", 60);
                    menu_add(&g_menu, 8, (s16)(26 + cnt * 13), 624, (u8)('1' + cnt), lb, COL_IVORY);
                    cnt++;
                }
            }
            if (cnt == 0) report_msg(&last_ok, last_msg, 0, "No armies currently abroad.");
            else {
                ui_foot_bar("[1-5] Recall Host   [Esc] Cancel");
                ch = menu_run(&g_menu, "");
                if (ch >= '1' && (u8)(ch - '1') < cnt && ui_confirm("Recall this host home?"))
                    report_msg(&last_ok, last_msg, ov_sim_recall_campaign(cidx[ch - '1'], msg), msg);
            }
        }
        else if (ch == '9') { p->service_term ^= 1; report_msg(&last_ok, last_msg, 1, p->service_term ? "Switched to 25-yr Career Army." : "Switched to 4-yr Citizen Levy."); }
        else if (ch == 'm') {
            c3_copy_front_to_back(); ui_pane_clear();
            ui_text(8, 12, "MOUNTED ARMS -- Fast Cavalry & War Chariots:", COL_GOLD);
            menu_init(&g_menu, 0);
            menu_add_btn(&g_menu, 8,   34, 304, '1', "[1] Recruit Fast Cavalry", COL_IVORY);
            menu_add_btn(&g_menu, 8,   54, 304, '2', "[2] Disband Fast Cavalry", COL_IVORY);
            menu_add_btn(&g_menu, 326, 34, 304, '3', "[3] Build War Chariots (16c)", COL_IVORY);
            menu_add_btn(&g_menu, 326, 54, 304, '4', "[4] Retire War Chariots", COL_IVORY);
            ui_foot_bar("[Arrows/1-4] Choose   [Esc] Cancel");
            ch = menu_run(&g_menu, "");
            if (ch >= '1' && ch <= '4' && ui_prompt_num("Enter count:", &v))
                report_msg(&last_ok, last_msg, ov_sim_mounted_action(pid, (u8)(ch - '0'), v, msg), msg);
        }
        else if (ch == 'b') report_msg(&last_ok, last_msg, ov_sim_break_blockade(pid, msg), msg);
    }
}

/* ---- Door 4: The Envoys ---- */

void door_envoys(u8 direct_tgt) {
    u8 pid = g_world.player_id;
    u8 tgt = direct_tgt;
    char last_msg[76], msg[76];
    u8 last_ok = 1;
    last_msg[0] = 0;

    for (;;) {
        if (tgt == NAT_NONE) {
            if (!pick_target_nation(GFX_SCENE_ENVOYS, "THE ENVOYS -- Choose Foreign Realm:", &tgt)) break;
        }
        u8 sel = 0;
        for (;;) {
            ui_begin_scene(GFX_SCENE_ENVOYS, 1);
            char h1[80], nb[10];
            k_strcpy(h1, "ENVOYS TO ", 80); k_strcat(h1, NAT_NAME[tgt], 80);
            k_strcat(h1, " | Rel:", 80); fmt_signed(nb, (s32)g_world.relations[pid][tgt]); k_strcat(h1, nb, 80);
            if (sim_at_war(pid, tgt)) k_strcat(h1, " [WAR]", 80);
            else if (sim_allied(pid, tgt)) k_strcat(h1, " [ALLY]", 80);
            else if (sim_has_trade(pid, tgt)) k_strcat(h1, " [TRADE]", 80);
            ui_text(8, 12, h1, COL_GOLD);

            k_strcpy(h1, "Army:", 80); fmt_comma(nb, g_world.nations[tgt].troops); k_strcat(h1, nb, 80);
            k_strcat(h1, "  Fleet:", 80); fmt_int(nb, g_world.nations[tgt].fleet); k_strcat(h1, nb, 80);
            k_strcat(h1, "  Prov:", 80); fmt_int(nb, g_world.nations[tgt].provinces); k_strcat(h1, nb, 80);
            k_strcat(h1, "  Doc:", 80); k_strcat(h1, DOC_SHORT[g_world.nations[tgt].doctrine], 80);
            ui_text(8, 23, h1, COL_AQUA);
            menu_init(&g_menu, sel);
            menu_add(&g_menu, 8,   36, 306, '1', (g_world.gifts_sent & (1 << tgt)) ? "[1] Send Gift (done)" : "[1] Send Gift (45c)", COL_IVORY);
            menu_add(&g_menu, 8,   48, 306, '2', "[2] Propose Trade Pact", COL_IVORY);
            menu_add(&g_menu, 8,   60, 306, '3', "[3] Propose Alliance", COL_AQUA);
            menu_add(&g_menu, 8,   72, 306, '4', "[4] Peace Negotiations...", COL_AQUA);
            menu_add(&g_menu, 326, 36, 306, '5', "[5] Declare War", COL_GOLD);
            menu_add(&g_menu, 326, 48, 306, '6', "[6] End Trade / Alliance", COL_IVORY);
            menu_add(&g_menu, 326, 60, 306, '7', "[7] Covert Operations...", COL_AQUA);
            menu_add(&g_menu, 326, 72, 306, '8', "[8] Prisoner Exchange...", COL_AQUA);
            if (last_msg[0]) ui_toast(last_ok, last_msg);
            ui_foot_bar("[Arrows/1-8] Select   [Enter] Order   [Esc] Back");

            u8 ch = menu_run(&g_menu, "0q");
            sel = g_menu.sel;
            if (ch == '0' || ch == KEY_ESC || ch == 'q') break;
            if (ch >= '1' && ch <= '3') report_msg(&last_ok, last_msg, ov_sim_diplomacy(pid, tgt, (u8)(ch - '0'), 0, msg), msg);
            else if (ch == '4') {
                s32 offer = 0;
                if (ui_prompt_num("Offer peace indemnity coin (0 = white peace):", &offer)) {
                    if (offer > 3000L) offer = 3000L;
                    report_msg(&last_ok, last_msg, ov_sim_diplomacy(pid, tgt, 4, (s16)(offer * 10L), msg), msg);
                }
            }
            else if (ch == '5') {
                if (ui_confirm("Declare war on this realm?"))
                    report_msg(&last_ok, last_msg, ov_sim_diplomacy(pid, tgt, 5, 0, msg), msg);
            }
            else if (ch == '6') {
                u8 act = sim_allied(pid, tgt) ? 7 : 6;
                report_msg(&last_ok, last_msg, ov_sim_diplomacy(pid, tgt, act, 0, msg), msg);
            }
            else if (ch == '7') {
                u8 op;
                c3_copy_front_to_back(); ui_pane_clear();
                ui_text(8, 12, "COVERT OPERATIONS (1 per year):", COL_GOLD);
                menu_init(&g_menu, 0);
                for (op = 0; op < 8; ++op) {
                    char lb[42], cb[8];
                    fmt_int(cb, (s32)(op + 1)); k_strcpy(lb, "[", 42); k_strcat(lb, cb, 42); k_strcat(lb, "] ", 42);
                    k_strcat(lb, COVERT_NAME[op], 42); k_strcat(lb, " (", 42);
                    fmt_fx0(cb, COVERT_COST[op]); k_strcat(lb, cb, 42); k_strcat(lb, "c)", 42);
                    menu_add(&g_menu, (s16)(8 + (op / 4) * 316), (s16)(26 + (op % 4) * 14), 306, (u8)('1' + op), lb, COL_IVORY);
                }
                ui_foot_bar("[Arrows/1-8] Launch   [Esc] Cancel");
                ch = menu_run(&g_menu, "");
                if (ch >= '1' && ch <= '8') report_msg(&last_ok, last_msg, ov_sim_covert_op(pid, tgt, (u8)(ch - '1'), msg), msg);
            }
            else if (ch == '8') {
                c3_copy_front_to_back(); ui_pane_clear();
                ui_text_center(20, "WAR CAPTIVE EXCHANGE", COL_GOLD);
                menu_init(&g_menu, 0);
                menu_add_btn(&g_menu, 28,  44, 180, '1', "[1] Swap Captives", COL_IVORY);
                menu_add_btn(&g_menu, 224, 44, 188, '2', "[2] Buy Back Ours", COL_IVORY);
                menu_add_btn(&g_menu, 428, 44, 184, '3', "[3] Ransom Theirs", COL_IVORY);
                ui_foot_bar("[Arrows/1-3] Choose   [Esc] Cancel");
                ch = menu_run(&g_menu, "");
                if (ch >= '1' && ch <= '3') report_msg(&last_ok, last_msg, ov_sim_prisoner_exch(pid, tgt, (u8)(ch - '1'), msg), msg);
            }
        }
        if (direct_tgt != NAT_NONE) break;
        tgt = NAT_NONE;
        last_msg[0] = 0;
    }
}

/* ---- Door 5: The Temple ---- */

void door_temple(void) {
    u8 pid = g_world.player_id;
    Nation *p = &g_world.nations[pid];
    char last_msg[76], msg[76];
    u8 last_ok = 1, sel = 0;
    last_msg[0] = 0;

    for (;;) {
        ui_begin_scene(ui_city_art(pid), 1);
        char h1[80], b1[12];
        k_strcpy(h1, "THE TEMPLE | ", 80); k_strcat(h1, REL_NAME[p->state_rel], 80);
        k_strcat(h1, " (", 80); fmt_int(b1, p->faith_share[p->state_rel]); k_strcat(h1, b1, 80);
        k_strcat(h1, "%) Sat:", 80); fmt_fx0(b1, p->rel_sat); k_strcat(h1, b1, 80);
        k_strcat(h1, " GT:", 80); fmt_int(b1, p->great_temples); k_strcat(h1, b1, 80);
        ui_text(8, 12, h1, COL_GOLD);

        if (p->has_petition && !p->pet_accepted)
            ui_text(8, 23, "PETITION AWAITING REPLY: High Priesthood requests sacred vow!", COL_GOLD);
        else
            ui_text(8, 23, "Temples guide civic morale, festivals, and sacred legitimacy.", COL_AQUA);

        char l1[40], l3[40];
        k_strcpy(l1, "[1] Policy: ", 40); k_strcat(l1, RELPOL_NAME[p->rel_policy], 40);
        k_strcpy(l3, "[3] Great Temple (", 40); fmt_fx0(b1, sim_temple_cost(p)); k_strcat(l3, b1, 40); k_strcat(l3, "c)", 40);
        menu_init(&g_menu, sel);
        menu_add(&g_menu, 8,   36, 306, '1', l1, COL_AQUA);
        menu_add(&g_menu, 8,   48, 306, '2', "[2] Donate to Temples (40c)", COL_IVORY);
        menu_add(&g_menu, 8,   60, 306, '3', l3, COL_IVORY);
        menu_add(&g_menu, 8,   72, 306, '7', "[7] Adopt New State Faith...", COL_IVORY);
        menu_add(&g_menu, 326, 36, 306, '4', "[4] Hold Sacred Rites (30c)", COL_IVORY);
        menu_add(&g_menu, 326, 48, 306, '5', "[5] Send Missionaries (40c)", COL_IVORY);
        menu_add(&g_menu, 326, 60, 306, '6', "[6] Answer Priesthood Petition", COL_GOLD);
        if (last_msg[0]) ui_toast(last_ok, last_msg);
        ui_foot_bar("[Arrows/1-7] Select   [Enter] Order   [Esc] Council Hall");

        u8 ch = menu_run(&g_menu, "70q");
        sel = g_menu.sel;
        if (ch == '0' || ch == KEY_ESC || ch == 'q') break;
        if (ch >= '1' && ch <= '5') report_msg(&last_ok, last_msg, ov_sim_temple_action(pid, (u8)(ch - '0'), 0, msg), msg);
        else if (ch == '6') {
            if (!p->has_petition || p->pet_accepted) report_msg(&last_ok, last_msg, 0, "No pending petition.");
            else {
                u8 ans = ui_ask("Grant the High Priesthood's sacred petition?", 0, 1);
                if (ans != KEY_ESC) report_msg(&last_ok, last_msg, ov_sim_temple_action(pid, 6, (u8)(ans == 'y'), msg), msg);
            }
        }
        else if (ch == '7') {
            u8 i;
            c3_copy_front_to_back(); ui_pane_clear();
            ui_text(8, 12, "ADOPT STATE FAITH (-12 Stability):", COL_GOLD);
            menu_init(&g_menu, 0);
            for (i = 0; i < REL_COUNT; ++i) {
                char lb[38], nb[6];
                fmt_int(nb, (s32)(i + 1)); k_strcpy(lb, "[", 38); k_strcat(lb, nb, 38); k_strcat(lb, "] ", 38);
                k_strcat(lb, REL_SHORT[i], 38);
                menu_add(&g_menu, (s16)(8 + (i / 4) * 316), (s16)(26 + (i % 4) * 14), 306, (u8)('1' + i), lb, COL_IVORY);
            }
            ui_foot_bar("[Arrows/1-7] Adopt   [Esc] Cancel");
            ch = menu_run(&g_menu, "");
            if (ch >= '1' && ch <= '7') report_msg(&last_ok, last_msg, ov_sim_temple_action(pid, 7, (u8)(ch - '1'), msg), msg);
        }
    }
}

/* ---- Simulation Callbacks (Sundial, Envoys, Interactive Battles) ---- */



u16 ov_entry(u8 fn_id) {
    switch (fn_id) {
        case FN_DOOR_STEWARD:  door_steward(); break;
        case FN_DOOR_WORKS:    door_works(); break;
        case FN_DOOR_CAPTIVES: door_captives(); break;
        case FN_DOOR_SCHOLARS: door_scholars(); break;
        case FN_DOOR_MARSHAL:  door_marshal(); break;
        case FN_DOOR_ENVOYS:   door_envoys(g_ov.u8a); break;
        case FN_DOOR_TEMPLE:   door_temple(); break;
    }
    return 0;
}
