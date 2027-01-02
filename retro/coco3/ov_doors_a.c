/* CoCo 3 MMU Overlay 2 ($4000-$9FFF, banks $2D..$2F): Major Screens & Council Hall */
#include "c3_hw.h"
#include "k_sim.h"
#include "k_ui.h"
#include "k_ov.h"

static const u8 MAP_NAT_COL[NAT_COUNT] = { 7, 8, 9, 10, 11, 12, 13 };

static const char *nat_desc_str(u8 i) {
    switch (i) {
        case 0: return "Island sea-league of skilled mariners, philosophers, and wealthy shipyards.";
        case 1: return "Disciplined civic republic of citizen-legions, paved roads, and aqueducts.";
        case 2: return "Austere highland warrior kingdom forged by iron discipline and mountain passes.";
        case 3: return "Vast eastern empire of golden satrapies, horse archers, and monumental works.";
        case 4: return "Maritime trade metropolis rich in purple dye, mercenaries, and war fleets.";
        case 5: return "Northern timber frontier of sturdy yeomen, foresters, and nimble skirmishers.";
        default: return "River-delta granary kingdom uniting ancient learning with pike phalanxes.";
    }
}
static const char *doc_str_txt(u8 i) {
    switch (i) {
        case 0: return "Strong fleets & coastal raids; nimble skirmishers";
        case 1: return "High morale, disciplined shield wall & steady logistics";
        case 2: return "Unmatched heavy infantry shock & mountain defense";
        case 3: return "Huge levy pool, superior cavalry & combined arms";
        case 4: return "Powerful war fleets & mercenary flexibility";
        case 5: return "Cheap upkeep, strong terrain ambush in hills/woods";
        default: return "Devastating pike-and-cavalry hammer & anvil";
    }
}
static const char *doc_weak_txt(u8 i) {
    switch (i) {
        case 0: return "Modest heavy infantry in pitched inland battles";
        case 1: return "Expensive upkeep; slow to recover after major defeats";
        case 2: return "Small manpower pool; vulnerable to prolonged attrition";
        case 3: return "Lower morale under shock; heavy imperial complexity";
        case 4: return "Relies on full treasury; lower native troop cohesion";
        case 5: return "Lower training ceiling in open-field set-piece fights";
        default: return "Costly reforms and vulnerable if flanked in rough hills";
    }
}

u8 scr_title(u8 *sel) {
    ui_begin_scene(GFX_TITLE, 0);
    ui_text_center(14, "KALYRIA: CHRONICLES OF THE LONG DESCENT", COL_GOLD);
    ui_text_center(26, "Tandy Color Computer 3 (512K)  --  GIME 32-Color + 640px 225-Line Split", COL_AQUA);
    ui_hline(32, UI_W - 33, 37, COL_GOLD);

    menu_init(&g_menu, *sel);
    menu_add_btn(&g_menu, 32,  44, 272, '1', "[1] Begin a New Chronicle", COL_IVORY);
    menu_add_btn(&g_menu, 32,  62, 272, '2', "[2] Load a Saved Chronicle", COL_IVORY);
    menu_add_btn(&g_menu, 32,  80, 272, '3', "[3] View Map of Kalyria", COL_AQUA);
    menu_add_btn(&g_menu, 336, 44, 272, 's', g_snd_mode ? "[S] Sound: CoCo 6-Bit DAC" : "[S] Sound: Mute", COL_AQUA);
    menu_add_btn(&g_menu, 336, 62, 272, 'a', "[A] 32-Color Fresco Gallery", COL_AQUA);
    menu_add_btn(&g_menu, 336, 80, 272, 'q', "[Q] Halt System", COL_GOLD);

    ui_foot_bar("[Arrows] Select   [Enter] Confirm   [1-3/S/A/Q] Shortcut");
    u8 ch = menu_run(&g_menu, "");
    *sel = g_menu.sel;
    return ch;
}

u8 scr_setup_new(u32 seed) {
    u8 nat_sel = 1; /* Default Orestia */
    Nation tmp;
    u8 i;

    for (;;) {
        ov_sim_init_nation(nat_sel, &tmp);
        ui_begin_scene((u8)(GFX_CITY_GOOD + nat_sel), 0);
        char hdr[76];
        k_strcpy(hdr, "CHOOSE YOUR REALM -- ", 76); k_strcat(hdr, NAT_NAME[nat_sel], 76);
        ui_title_bar(hdr);

        menu_init(&g_menu, nat_sel);
        for (i = 0; i < NAT_COUNT; ++i) {
            char lb[28], nb[4];
            fmt_int(nb, (s32)(i + 1));
            k_strcpy(lb, "[", 28); k_strcat(lb, nb, 28); k_strcat(lb, "] ", 28);
            k_strcat(lb, NAT_SHORT[i], 28);
            menu_add(&g_menu, (s16)(8 + (i / 4) * 156), (s16)(18 + (i % 4) * 17), 150, (u8)('1' + i), lb, COL_IVORY);
        }

        ui_frame_rect(326, 14, 631, 96, COL_GOLD);
        ui_text(336, 18, NAT_NAME[nat_sel], COL_GOLD);
        char st[48], b1[12], b2[12];
        fmt_int(b1, (s32)tmp.provinces); fmt_pop(b2, tmp.total_pop);
        k_strcpy(st, "Cap:", 48); k_strcat(st, NAT_CAP[nat_sel], 48);
        k_strcat(st, " Prv:", 48); k_strcat(st, b1, 48);
        k_strcat(st, " Pop:", 48); k_strcat(st, b2, 48);
        ui_text(336, 30, st, COL_AQUA);
        ui_wrap_text(336, 44, 36, 5, nat_desc_str(nat_sel), COL_IVORY);
        ui_foot_bar("[Arrows/1-7] Preview Realm   [Enter] Choose   [Esc] Back");
        menu_draw_all(&g_menu);
        c3_present();

        u8 ch = c3_wait_key();
        if (ch == KEY_UP || ch == KEY_DOWN || ch == KEY_LEFT || ch == KEY_RIGHT)
            nat_sel = menu_find_spatial(&g_menu, ch);
        else if (ch >= '1' && ch <= '7') {
            u8 pick = (u8)(ch - '1');
            if (pick == nat_sel) break;
            nat_sel = pick;
        } else if (ch == KEY_ENTER || ch == ' ') break;
        else if (ch == KEY_ESC) return 0;
    }

    u8 doc_sel = nat_sel;
    for (;;) {
        ui_begin_scene(GFX_SCENE_MUSTER, 0);
        char hdr[76];
        k_strcpy(hdr, "MILITARY DOCTRINE FOR ", 76); k_strcat(hdr, NAT_SHORT[nat_sel], 76);
        ui_title_bar(hdr);

        menu_init(&g_menu, doc_sel);
        for (i = 0; i < DOC_COUNT; ++i) {
            char lb[28], nb[4];
            fmt_int(nb, (s32)(i + 1));
            k_strcpy(lb, "[", 28); k_strcat(lb, nb, 28); k_strcat(lb, "] ", 28);
            k_strcat(lb, DOC_SHORT[i], 28);
            menu_add(&g_menu, (s16)(8 + (i / 4) * 156), (s16)(18 + (i % 4) * 17), 150, (u8)('1' + i), lb, COL_IVORY);
        }

        ui_frame_rect(326, 14, 631, 96, COL_GOLD);
        ui_text(336, 18, DOC_NAME[doc_sel], COL_GOLD);
        ui_text(336, 29, (doc_sel == nat_sel) ? "(Native Doctrine)" : "(Custom Starting Doctrine)", COL_AQUA);
        u8 used = ui_wrap_text(336, 42, 36, 3, doc_str_txt(doc_sel), COL_IVORY);
        ui_wrap_text(336, (s16)(44 + used * 9), 36, 3, doc_weak_txt(doc_sel), COL_GOLD);
        ui_foot_bar("[Arrows/1-7] Preview Doctrine   [Enter] Begin Chronicle   [Esc] Back");
        menu_draw_all(&g_menu);
        c3_present();

        u8 ch = c3_wait_key();
        if (ch == KEY_UP || ch == KEY_DOWN || ch == KEY_LEFT || ch == KEY_RIGHT)
            doc_sel = menu_find_spatial(&g_menu, ch);
        else if (ch >= '1' && ch <= '7') {
            u8 pick = (u8)(ch - '1');
            if (pick == doc_sel) break;
            doc_sel = pick;
        } else if (ch == KEY_ENTER || ch == ' ') break;
        else if (ch == KEY_ESC) return 0;
    }

    ov_sim_new_world(nat_sel, doc_sel, seed ? seed : (u32)(42UL + nat_sel * 131UL + doc_sel * 17UL));
    sfx_new_year();
    return 1;
}

u8 scr_show_map(u8 in_game, u8 in_camp, u8 *envoy_nat) {
    u8 i;
    u8 pid = in_game ? g_world.player_id : NAT_NONE;
    if (envoy_nat) *envoy_nat = NAT_NONE;

    c3_set_layout(LAYOUT_MAP);
    if (in_game) {
        c3_draw_dynamic_map(g_world.prov_owner, MAP_NAT_COL);
    } else {
        static const u8 PREVIEW_OWN[PROV_COUNT] = {
            0,0,0,0, 5,5,5,5, 1,1,1,1,1, 2,2,2,2, 6,6,6,6, 3,3,3,3,3,3, 4,4,4,4
        };
        c3_draw_dynamic_map(PREVIEW_OWN, MAP_NAT_COL);
    }

    /* Active campaign directional arrows */
    if (in_game) {
        for (i = 0; i < MAX_CAMPS; ++i) {
            if (!g_world.camps[i].active) continue;
            u8 a = g_world.camps[i].attacker, d = g_world.camps[i].defender;
            u8 col = (a == pid || d == pid) ? 8 : 6;
            c3_art_arrow((s16)MAP_CAP_X[a], (s16)MAP_CAP_Y[a],
                         (s16)MAP_CAP_X[d], (s16)MAP_CAP_Y[d], col);
        }
    }

    /* Capital dots & shadowed 3-letter tags */
    for (i = 0; i < NAT_COUNT; ++i) {
        if (in_game && !g_world.nations[i].alive) continue;
        s16 cx = (s16)MAP_CAP_X[i], cy = (s16)MAP_CAP_Y[i];
        c3_art_dot(cx, cy, (i == pid) ? 3 : 2, 7, (i == pid) ? 8 : 4);
        c3_art_text((s16)(cx - 9),  (s16)(cy - 10), NAT_TAG[i], 4);
        c3_art_text((s16)(cx - 10), (s16)(cy - 11), NAT_TAG[i], (i == pid) ? 6 : 7);
    }

    /* 640x65 Med-Res Dashboard below map */
    ui_clear(COL_BG);
    ui_top_bar(in_game);
    if (!in_game) {
        ui_text_center(16, "THE SEVEN REALMS OF KALYRIA  --  CoCo 3 16-Color Cartography", COL_GOLD);
        ui_text_center(30, "1:THA   2:ORE   3:KRA   4:ARD   5:QAR   6:VEL   7:SOL", COL_AQUA);
        ui_foot_bar("[Any key] Return to Title");
        c3_present();
        (void)c3_wait_key();
        return 'h';
    }

    ui_text(8, 12, "REALMS (Press 1-7 for Direct Envoys):", COL_GOLD);
    for (i = 0; i < NAT_COUNT; ++i) {
        s16 rx = (s16)(8 + (s16)i * 88);
        char rb[16], nb[4];
        if (g_world.nations[i].alive) {
            fmt_int(nb, (s32)(i + 1));
            k_strcpy(rb, nb, 16); k_strcat(rb, ":", 16); k_strcat(rb, NAT_TAG[i], 16);
            k_strcat(rb, "(", 16);
            fmt_int(nb, (s32)g_world.nations[i].provinces); k_strcat(rb, nb, 16);
            k_strcat(rb, ")", 16);
            u8 col = (i == pid) ? COL_GOLD : sim_at_war(pid, i) ? COL_AQUA : COL_IVORY;
            ui_text(rx, 23, rb, col);
        } else {
            k_strcpy(rb, NAT_TAG[i], 16); k_strcat(rb, " --", 16);
            ui_text(rx, 23, rb, COL_AQUA);
        }
    }
    menu_init(&g_menu, 0);
    if (in_camp) {
        menu_add_btn(&g_menu, 8,   36, 296, 'h', "[Enter] Return to Field Camp", COL_AQUA);
        menu_add_btn(&g_menu, 336, 36, 296, '0', "[0] Advance Year", COL_GOLD);
        ui_foot_bar("[Enter] Field Camp   [0] End Year   [Esc] Back");
    } else {
        menu_add_btn(&g_menu, 8,   36, 198, 'h', "[Enter] Council Hall", COL_AQUA);
        menu_add_btn(&g_menu, 218, 36, 198, 'b', "[B] Spring Briefing", COL_IVORY);
        menu_add_btn(&g_menu, 428, 36, 204, '0', "[0] End Year & Sim", COL_GOLD);
        ui_foot_bar("[Enter] Council Hall   [1-7] Envoys   [B] Briefing   [0] End Year");
    }

    u8 ch = menu_run(&g_menu, "12345670hb");
    if (!in_camp && ch >= '1' && ch <= '7') {
        u8 pick = (u8)(ch - '1');
        if (pick != pid && g_world.nations[pick].alive) {
            if (envoy_nat) *envoy_nat = pick;
            return 'e';
        }
        return 'h';
    }
    if (ch == KEY_ESC) return 'h';
    return ch;
}

/* ---- Full-Page Ledger, Briefing, Chronicle, Gallery, Save/Load ---- */

static void pad_r(char *dst, const char *s, u8 w) {
    u8 i = 0;
    while (s[i] && i < w) { dst[i] = s[i]; i++; }
    while (i < w) dst[i++] = ' ';
    dst[i] = 0;
}

static void pad_l(char *dst, const char *s, u8 w) {
    u8 len = (u8)k_strlen(s), i = 0, j = 0;
    u8 pad = (len < w) ? (u8)(w - len) : 0;
    while (i < pad) dst[i++] = ' ';
    while (s[j] && i < w) dst[i++] = s[j++];
    dst[i] = 0;
}

void scr_show_ledger(void) {
    u8 pid = g_world.player_id;
    const Nation *p = &g_world.nations[pid];
    GreerReport gr;
    GrainReport gb;
    ov_sim_greer_report(pid, &gr);
    ov_sim_grain_report(pid, &gb);

    char line[80], b1[16], b2[16], b3[16];
    k_strcpy(line, "REALM & ECONOMIC LEDGER -- Year ", 80);
    fmt_int(b1, (s32)g_world.year); k_strcat(line, b1, 80);
    page_begin(line);

    page_ln("CIVIC OUTPUT vs MAINTENANCE:", COL_GOLD);
    k_strcpy(line, "  Output: ", 80); fmt_fx1(b1, gr.prod); k_strcat(line, b1, 80);
    k_strcat(line, "  (Agri ", 80); fmt_fx1(b1, gr.out_agri); k_strcat(line, b1, 80);
    k_strcat(line, " | Craft ", 80); fmt_fx1(b1, gr.out_craft); k_strcat(line, b1, 80);
    k_strcat(line, " | Works ", 80); fmt_fx1(b1, gr.out_cap); k_strcat(line, b1, 80);
    k_strcat(line, " | Trade ", 80); fmt_fx1(b1, gr.out_trade); k_strcat(line, b1, 80);
    k_strcat(line, ")", 80); page_ln(line, COL_IVORY);

    k_strcpy(line, "  Maint:  ", 80); fmt_fx1(b1, gr.maint); k_strcat(line, b1, 80);
    k_strcat(line, "  (Base ", 80); fmt_fx1(b1, gr.m_base); k_strcat(line, b1, 80);
    k_strcat(line, " | Comp ", 80); fmt_fx1(b1, gr.m_comp); k_strcat(line, b1, 80);
    k_strcat(line, " | Mil ", 80); fmt_fx1(b1, gr.m_mil); k_strcat(line, b1, 80);
    k_strcat(line, ")", 80); page_ln(line, COL_IVORY);

    k_strcpy(line, "  Net:    ", 80); fmt_sfx1(b1, gr.surplus); k_strcat(line, b1, 80);
    k_strcat(line, "  |  Resource Depletion: +", 80); fmt_fx1(b1, gr.dep_pct); k_strcat(line, b1, 80);
    k_strcat(line, "%", 80); page_ln(line, COL_AQUA);

    page_ln("GRAIN & ECOLOGY:", COL_GOLD);
    k_strcpy(line, "  Harvest ", 80); fmt_fx1(b1, gb.harvest); k_strcat(line, b1, 80);
    k_strcat(line, "k + Trade ", 80); fmt_sfx1(b1, gb.trade_in); k_strcat(line, b1, 80);
    k_strcat(line, "k - Need ", 80); fmt_fx1(b1, gb.need); k_strcat(line, b1, 80);
    k_strcat(line, "k = ", 80); fmt_sfx1(b1, gb.net); k_strcat(line, b1, 80);
    k_strcat(line, "k/yr", 80); page_ln(line, COL_IVORY);

    k_strcpy(line, "  Soil:", 80); fmt_fx0(b1, p->soil); k_strcat(line, b1, 80);
    k_strcat(line, "  Forests:", 80); fmt_fx0(b1, p->forests); k_strcat(line, b1, 80);
    k_strcat(line, "  Mines:", 80); fmt_fx0(b1, p->mines); k_strcat(line, b1, 80);
    k_strcat(line, "  Unrest:", 80); fmt_fx0(b1, p->slave_unrest); k_strcat(line, b1, 80);
    k_strcat(line, "  Prestige:", 80); fmt_fx0(b1, p->prestige); k_strcat(line, b1, 80);
    page_ln(line, COL_AQUA);

    page_ln("WORLD COMPARISON:", COL_GOLD);
    page_ln("  Realm            Prov    Pop     Coin     Army  Fleet   Cap   Rel", COL_AQUA);
    u8 i;
    for (i = 0; i < NAT_COUNT; ++i) {
        const Nation *n = &g_world.nations[i];
        pad_r(b1, NAT_SHORT[i], 16);
        k_strcpy(line, "  ", 80); k_strcat(line, b1, 80);
        if (!n->alive) {
            k_strcat(line, "  [CONQUERED]", 80);
            page_ln(line, COL_AQUA);
            continue;
        }
        fmt_int(b2, (s32)n->provinces); pad_l(b3, b2, 4); k_strcat(line, b3, 80); k_strcat(line, "  ", 80);
        fmt_pop(b2, n->total_pop);      pad_l(b3, b2, 6); k_strcat(line, b3, 80); k_strcat(line, "  ", 80);
        fmt_fx0(b2, n->treasury);       pad_l(b3, b2, 7); k_strcat(line, b3, 80); k_strcat(line, "  ", 80);
        fmt_comma(b2, n->troops);       pad_l(b3, b2, 7); k_strcat(line, b3, 80); k_strcat(line, "  ", 80);
        fmt_int(b2, (s32)n->fleet);     pad_l(b3, b2, 5); k_strcat(line, b3, 80); k_strcat(line, "  ", 80);
        fmt_fx0(b2, n->capital);        pad_l(b3, b2, 4); k_strcat(line, b3, 80); k_strcat(line, "  ", 80);
        fmt_signed(b2, (s32)g_world.relations[pid][i]); pad_l(b3, b2, 4); k_strcat(line, b3, 80);
        page_ln(line, (i == pid) ? COL_GOLD : COL_IVORY);
    }
    page_end("[Any key] Return");
}

u8 scr_show_briefing(void) {
    u8 pid = g_world.player_id;
    const Nation *p = &g_world.nations[pid];
    GreerReport gr;
    GrainReport gb;
    BlockadeInfo blk;
    u8 acts[10], cnt, sel = 0;

    for (;;) {
        ov_sim_greer_report(pid, &gr);
        ov_sim_grain_report(pid, &gb);
        ov_sim_blockade_info(pid, &blk);

        c3_set_layout(LAYOUT_PAGE);
        ui_clear(COL_BG);
        ui_top_bar(1);
        char hdr[76], nb[8];
        fmt_int(nb, (s32)g_world.year);
        k_strcpy(hdr, "YEAR ", 76); k_strcat(hdr, nb, 76);
        k_strcat(hdr, " SPRING BRIEFING -- Deputy ", 76);
        k_strcat(hdr, DEP_NAMES[p->dep_idx], 76);
        ui_text(12, 14, hdr, COL_GOLD);
        ui_hline(12, UI_W - 13, 23, COL_GOLD);

        menu_init(&g_menu, sel);
        cnt = 0;
        s16 y = 30;
        if (p->troops == 0) {
            acts[cnt] = 4; menu_add(&g_menu, 12, y, 616, (u8)('1' + cnt), "[!] No soldiers! Recruit -> Marshal", COL_GOLD); cnt++; y += 14;
        }
        if (gr.surplus < 0) {
            acts[cnt] = 1; menu_add(&g_menu, 12, y, 616, (u8)('1' + cnt), "[!] Maintenance crisis -> Public Works", COL_GOLD); cnt++; y += 14;
        }
        if (p->grain < 300 || gb.net < -80) {
            acts[cnt] = 2; menu_add(&g_menu, 12, y, 616, (u8)('1' + cnt), "[!] Granaries falling -> The Steward", COL_GOLD); cnt++; y += 14;
        }
        if (p->treasury < 400) {
            acts[cnt] = 2; menu_add(&g_menu, 12, y, 616, (u8)('1' + cnt), "[*] Treasury running low -> The Steward", COL_GOLD); cnt++; y += 14;
        }
        if (p->stability < 480) {
            acts[cnt] = 2; menu_add(&g_menu, 12, y, 616, (u8)('1' + cnt), "[!] Stability fragile -> Hold Festival", COL_GOLD); cnt++; y += 14;
        }
        if (sim_any_war(pid)) {
            acts[cnt] = 4; menu_add(&g_menu, 12, y, 616, (u8)('1' + cnt), "[!] Realm AT WAR! Review armies -> Marshal", COL_GOLD); cnt++; y += 14;
        }
        if (blk.severity_pct >= 15) {
            acts[cnt] = 4; menu_add(&g_menu, 12, y, 616, (u8)('1' + cnt), "[!] Naval blockade active -> Sortie at Marshal", COL_GOLD); cnt++; y += 14;
        }
        if (p->has_petition && !p->pet_accepted) {
            acts[cnt] = 5; menu_add(&g_menu, 12, y, 616, (u8)('1' + cnt), "[*] Priesthood petition awaits -> The Temple", COL_AQUA); cnt++; y += 14;
        }
        if (cnt == 0) {
            ui_text(12, 38, "* The realm stands in fair order; granaries, treasury,", COL_AQUA);
            ui_text(12, 50, "  public works, and borders are steady this spring.", COL_AQUA);
            y = 80;
        } else {
            y += 12;
        }
        if (y > 184) y = 184;
        menu_add_btn(&g_menu, 12,  y, 296, 'h', "[H] Enter the Council Hall", COL_AQUA);
        menu_add_btn(&g_menu, 332, y, 296, 'm', "[M] View Live Map of Kalyria", COL_IVORY);
        ui_foot_bar("[Arrows] Select   [Enter] Open   [H/Esc] Council Hall");

        u8 ch = menu_run(&g_menu, "0");
        sel = g_menu.sel;
        if (ch == KEY_ESC || ch == 'h' || ch == '0') return 'h';
        if (ch == 'm') return 'm';
        if (ch >= '1' && (u8)(ch - '1') < cnt) {
            u8 act = acts[ch - '1'];
            if (act == 1) ov_door_works();
            else if (act == 2) ov_door_steward();
            else if (act == 4) ov_door_marshal();
            else if (act == 5) ov_door_temple();
            sel = 0;
        }
    }
}

static void chron_copy_slot(u8 slot, u16 count, u8 to_slot) {
    if (slot >= 6 || count == 0) return;
    if (count > 224u) count = 224u;
    u16 nsecs = (u16)((count + 3u) >> 2);
    if (nsecs > 56u) nsecs = 56u;
    u16 src = to_slot ? 210u : (u16)(266u + (u16)slot * 56u);
    u16 dst = to_slot ? (u16)(266u + (u16)slot * 56u) : 210u;
    u16 s;
    for (s = 0; s < nsecs; ++s) {
        if (!c3_d1_sec((u16)(src + s), 0)) break;
        if (!c3_d1_sec((u16)(dst + s), 1)) break;
    }
}

void scr_show_chronicle(void) {
    page_begin("CHRONICLE OF KALYRIA (newest first)");
    if (g_world.chron_disk_cnt > 0) {
        s16 k;
        char cbuf[64], line[74];
        for (k = (s16)g_world.chron_disk_cnt - 1; k >= 0; --k) {
            if (c3_d1_sec((u16)(210u + ((u16)k >> 2)), 0)) {
                k_strcpy(cbuf, (const char *)(g_sec_buf + (((u16)k & 3u) << 6)), 64);
                if (cbuf[0]) {
                    k_strcpy(line, "* ", 74);
                    k_strcat(line, cbuf, 74);
                    page_wrap(line, COL_IVORY);
                }
            }
        }
    } else if (g_world.chron_count == 0) {
        page_ln("The chronicle is yet unwritten.", COL_AQUA);
    } else {
        s16 k;
        for (k = (s16)g_world.chron_count - 1; k >= 0; --k) {
            u8 idx = (u8)((g_world.chron_head + (u8)k) % MAX_CHRON);
            char line[74];
            k_strcpy(line, "* ", 74);
            k_strcat(line, g_world.chron[idx], 74);
            page_wrap(line, COL_IVORY);
        }
    }
    page_end("[Any key] Return");
}

void scr_show_gallery(void) {
    static const char *GALLERY_TTL[13] = {
        "Royal Capital Panorama", "The Royal Army Muster", "Host on the March",
        "Foreign Envoys in Council", "Scholars at Study", "The Field Command Camp",
        "Battle on the Open Plain", "Skirmish in the Hills", "Defense of the Pass",
        "Battle at the River Ford", "Amphibious Coastal Landing", "Siege of the Walled City",
        "Kalyria: Title Banner"
    };
    static const u8 GALLERY_ID[13] = {
        GFX_CITY_GOOD + 1, GFX_SCENE_MUSTER, GFX_SCENE_MARCH, GFX_SCENE_ENVOYS,
        GFX_SCENE_SCHOLAR, GFX_SCENE_CAMP, GFX_BATTLE_BASE, GFX_BATTLE_BASE + 1,
        GFX_BATTLE_BASE + 2, GFX_BATTLE_BASE + 3, GFX_BATTLE_BASE + 4, GFX_BATTLE_BASE + 5,
        GFX_TITLE
    };
    u8 idx = 0;
    for (;;) {
        ui_begin_scene(GALLERY_ID[idx], 0);
        ui_text_center(28, GALLERY_TTL[idx], COL_GOLD);
        char sub[64], nb[6];
        k_strcpy(sub, "CoCo 3 32-Color Split-Band Fresco  (", 64);
        fmt_int(nb, (s32)(idx + 1)); k_strcat(sub, nb, 64);
        k_strcat(sub, " of 13)", 64);
        ui_text_center(48, sub, COL_AQUA);
        ui_foot_bar("[Left/Right] Browse Frescoes   [Esc] Back");
        c3_present();
        u8 ch = c3_wait_key();
        if (ch == KEY_LEFT) idx = (u8)((idx + 12) % 13);
        else if (ch == KEY_RIGHT || ch == ' ' || ch == KEY_ENTER) idx = (u8)((idx + 1) % 13);
        else if (ch == KEY_ESC || ch == 'q' || ch == '0') break;
    }
}

u8 scr_save_menu(void) {
    u8 i;
    char nm[12];
    c3_set_layout(LAYOUT_PAGE);
    ui_clear(COL_BG);
    ui_title_bar("SAVE CHRONICLE TO DRIVE 1 (SAVES.DSK)");
    menu_init(&g_menu, 0);
    for (i = 0; i < 6; ++i) {
        char lb[40], nb[4];
        fmt_int(nb, (s32)(i + 1));
        k_strcpy(lb, "[", 40); k_strcat(lb, nb, 40); k_strcat(lb, "] Slot ", 40); k_strcat(lb, nb, 40);
        k_strcat(lb, ": ", 40);
        if (c3_slot_info(i, nm)) k_strcat(lb, nm, 40);
        else k_strcat(lb, "(Empty)", 40);
        menu_add_btn(&g_menu, 120, (s16)(32 + i * 24), 400, (u8)('1' + i), lb, COL_IVORY);
    }
    ui_foot_bar("[Arrows/1-6] Choose Save Slot   [Enter] Write   [Esc] Cancel");
    u8 ch = menu_run(&g_menu, "");
    if (ch < '1' || ch > '6') return 0;
    u8 slot = (u8)(ch - '1');
    char def_nm[12];
    k_strcpy(def_nm, "KAL", 12);
    def_nm[3] = (char)('1' + slot);
    def_nm[4] = 0;
    if (c3_save_slot(slot, def_nm, (const u8 *)&g_world, sizeof(World))) {
        chron_copy_slot(slot, g_world.chron_disk_cnt, 1);
        char okm[48];
        k_strcpy(okm, "Chronicle saved to Drive 1 slot ", 48);
        k_strcat(okm, def_nm, 48);
        ui_notice(1, okm);
        return 1;
    }
    ui_notice(0, "Failed to write save to Drive 1.");
    return 0;
}

u8 scr_load_menu(void) {
    u8 i, found = 0;
    char nm[12];
    c3_set_layout(LAYOUT_PAGE);
    ui_clear(COL_BG);
    ui_title_bar("LOAD CHRONICLE FROM DRIVE 1 (SAVES.DSK)");
    menu_init(&g_menu, 0);
    for (i = 0; i < 6; ++i) {
        if (c3_slot_info(i, nm)) {
            char lb[40], nb[4];
            fmt_int(nb, (s32)(i + 1));
            k_strcpy(lb, "[", 40); k_strcat(lb, nb, 40); k_strcat(lb, "] ", 40);
            k_strcat(lb, nm, 40);
            menu_add_btn(&g_menu, 120, (s16)(32 + found * 24), 400, (u8)('1' + i), lb, COL_IVORY);
            found++;
        }
    }
    if (found == 0) {
        ui_notice(0, "No saved chronicles found on Drive 1.");
        return 0;
    }
    ui_foot_bar("[Arrows/1-6] Select Save   [Enter] Load   [Esc] Cancel");
    u8 ch = menu_run(&g_menu, "");
    if (ch < '1' || ch > '6') return 0;
    u16 got = 0;
    u8 slot = (u8)(ch - '1');
    if (c3_load_slot(slot, (u8 *)&g_world, sizeof(World), &got) &&
        g_world.magic == 0x4B335752UL) {
        chron_copy_slot(slot, g_world.chron_disk_cnt, 0);
        return 1;
    }
    ui_notice(0, "Failed to load saved chronicle.");
    return 0;
}

u8 scr_save_load_modal(void) {
    s16 by = (g_layout == LAYOUT_PAGE) ? 72 : 28;
    c3_copy_front_to_back();
    ui_pane_clear();
    ui_text_center(by, "CHRONICLE ARCHIVES -- DRIVE 1 (SAVES.DSK)", COL_GOLD);
    menu_init(&g_menu, 0);
    menu_add_btn(&g_menu, 80,  (s16)(by + 22), 216, '1', "[1] Save Current Game", COL_AQUA);
    menu_add_btn(&g_menu, 344, (s16)(by + 22), 216, '2', "[2] Load Saved Game", COL_IVORY);
    ui_foot_bar("[Arrows/1-2] Choose   [Esc] Cancel");
    u8 ch = menu_run(&g_menu, "");
    if (ch == '1') { (void)scr_save_menu(); return 0; }
    if (ch == '2') return scr_load_menu();
    return 0;
}

u8 scr_leave_game(void) {
    u8 ch = ui_ask("Save this chronicle before leaving?", 0, 1);
    if (ch == KEY_ESC) return 0;
    if (ch == 'y' && !scr_save_menu()) return 0;
    return 1;
}

static u8 realm_menu(void) {
    u8 sel = 0;
    for (;;) {
        c3_set_layout(LAYOUT_PAGE);
        ui_clear(COL_BG);
        ui_top_bar(1);
        ui_text(16, 14, "REALM MENU", COL_GOLD);
        ui_hline(16, UI_W - 17, 23, COL_GOLD);

        menu_init(&g_menu, sel);
        menu_add(&g_menu, 24, 32,  592, 'm', "[M] Live 16-Color Map of Kalyria", COL_IVORY);
        menu_add(&g_menu, 24, 48,  592, 'l', "[L] Detailed Realm & Economic Ledger", COL_IVORY);
        menu_add(&g_menu, 24, 64,  592, 'b', "[B] Full Spring Briefing from Deputy", COL_IVORY);
        menu_add(&g_menu, 24, 80,  592, 'c', "[C] Read the Chronicle of Kalyria", COL_IVORY);
        menu_add(&g_menu, 24, 96,  592, 's', "[S] Save / Load Chronicle (Drive 1)", COL_AQUA);
        menu_add(&g_menu, 24, 112, 592, 'a', "[A] 32-Color Split-Band Fresco Art Gallery", COL_AQUA);
        menu_add(&g_menu, 24, 128, 592, 'p', g_snd_mode ? "[P] Sound: CoCo 6-Bit DAC (Toggle)" : "[P] Sound: Mute (Toggle)", COL_AQUA);
        menu_add(&g_menu, 24, 150, 592, '0', "[0] End Year & Play Out Consequences", COL_GOLD);
        menu_add(&g_menu, 24, 172, 592, 't', "[T] Return to Title Screen", COL_GOLD);
        menu_add(&g_menu, 24, 188, 592, 'q', "[Q] Halt System", COL_GOLD);
        ui_foot_bar("[Arrows] Select   [Enter] Open   [Esc] Back to Council Hall");

        u8 ch = menu_run(&g_menu, "");
        sel = g_menu.sel;
        if (ch == KEY_ESC) return 0;
        if (ch == 'm') return 5;
        if (ch == 'l') scr_show_ledger();
        else if (ch == 'b') { if (scr_show_briefing() == 'm') return 5; }
        else if (ch == 'c') scr_show_chronicle();
        else if (ch == 's') { if (scr_save_load_modal()) return 4; }
        else if (ch == 'a') scr_show_gallery();
        else if (ch == 'p') { g_snd_mode ^= 1; sfx_click(); }
        else if (ch == '0') return 1;
        else if (ch == 't' || ch == 'q') {
            if (!scr_leave_game()) continue;
            return (ch == 't') ? 2 : 3;
        }
    }
}

/* Returns: 1=advance, 2=title, 3=quit, 4=reload */
static u8 council_hall(u8 start_mode) {
    u8 pid = g_world.player_id;
    Nation *p = &g_world.nations[pid];
    u8 sel = 0, want_map = (u8)(start_mode == 1), want_brief = (u8)(start_mode == 2);

    for (;;) {
        if (want_brief) {
            want_brief = 0;
            if (scr_show_briefing() == 'm') want_map = 1;
        }
        if (want_map) {
            u8 enat = NAT_NONE;
            want_map = 0;
            u8 ma = scr_show_map(1, 0, &enat);
            if (ma == '0') return 1;
            if (ma == 'b') { want_brief = 1; continue; }
            if (ma == 'e' && enat != NAT_NONE) { ov_door_envoys(enat); want_map = 1; continue; }
        }

        GreerReport gr;
        ov_sim_greer_report(pid, &gr);
        ui_begin_scene(ui_city_art(pid), 1);

        char hl[78], b1[12];
        u8 hl_col = COL_AQUA;
        if (gr.surplus < 0) { k_strcpy(hl, "! Maintenance crisis -> Visit [1] Steward / Public Works", 78); hl_col = COL_GOLD; }
        else if (p->troops == 0) { k_strcpy(hl, "! No standing army! Muster troops at [3] Marshal", 78); hl_col = COL_GOLD; }
        else if (sim_any_war(pid)) { k_strcpy(hl, "! Realm AT WAR! Review forces at [3] Marshal & Live Map [M]", 78); hl_col = COL_GOLD; }
        else {
            k_strcpy(hl, "* Council Hall (Deputy ", 78); k_strcat(hl, DEP_NAMES[p->dep_idx], 78);
            k_strcat(hl, "): realm stands in fair order.", 78);
        }
        ui_text(8, 12, hl, hl_col);
        ui_hline(8, UI_W - 9, 22, COL_GOLD);

        char d1[60], d2[60], d3[60], d4[60], d5[60];
        k_strcpy(d1, "[1] Steward  -- ", 60); k_strcat(d1, TAX_NAME[p->tax_level], 60);
        k_strcat(d1, " tax (net ", 60); fmt_sfx1(b1, gr.surplus); k_strcat(d1, b1, 60); k_strcat(d1, ")", 60);

        k_strcpy(d2, "[2] Scholars -- ", 60); k_strcat(d2, TECH_NAME[p->tech_focus], 60);
        k_strcat(d2, " (", 60); k_strcat(d2, PATRON_NAME[p->tech_patron], 60); k_strcat(d2, ")", 60);

        k_strcpy(d3, "[3] Marshal  -- ", 60); fmt_comma(b1, p->troops); k_strcat(d3, b1, 60);
        k_strcat(d3, " troops, ", 60); fmt_int(b1, p->fleet); k_strcat(d3, b1, 60); k_strcat(d3, " ships", 60);

        if (sim_war_count(pid) > 0) {
            k_strcpy(d4, "[4] Envoys   -- AT WAR (", 60); fmt_int(b1, sim_war_count(pid)); k_strcat(d4, b1, 60); k_strcat(d4, ")", 60);
        } else {
            k_strcpy(d4, "[4] Envoys   -- Peace (", 60); fmt_int(b1, sim_trade_count(pid)); k_strcat(d4, b1, 60); k_strcat(d4, " trade)", 60);
        }

        k_strcpy(d5, "[5] Temple   -- ", 60); k_strcat(d5, REL_SHORT[p->state_rel], 60);
        k_strcat(d5, " (Sat ", 60); fmt_fx0(b1, p->rel_sat); k_strcat(d5, b1, 60); k_strcat(d5, ")", 60);
        menu_init(&g_menu, sel);
        menu_add(&g_menu, 8, 26, 476, '1', d1, COL_IVORY);
        menu_add(&g_menu, 8, 40, 476, '2', d2, COL_IVORY);
        menu_add(&g_menu, 8, 54, 476, '3', d3, COL_IVORY);
        menu_add(&g_menu, 8, 68, 476, '4', d4, COL_IVORY);
        menu_add(&g_menu, 8, 82, 476, '5', d5, COL_IVORY);
        menu_add_btn(&g_menu, 496, 28, 136, 'm', "[M] Live Map", COL_AQUA);
        menu_add_btn(&g_menu, 496, 52, 136, '6', "[6] Realm Menu", COL_IVORY);
        menu_add_btn(&g_menu, 496, 76, 136, '0', "[0] End Year", COL_GOLD);
        ui_foot_bar("[Arrows/1-5] Door   [M] Map   [6] Menu   [L] Ledger   [0] End Year");

        u8 ch = menu_run(&g_menu, "lbcastq");
        sel = g_menu.sel;
        if (ch == '0') return 1;
        if (ch == '1') ov_door_steward();
        else if (ch == '2') ov_door_scholars();
        else if (ch == '3') ov_door_marshal();
        else if (ch == '4') ov_door_envoys(NAT_NONE);
        else if (ch == '5') ov_door_temple();
        else if (ch == '6' || ch == KEY_ESC) {
            u8 r = realm_menu();
            if (r == 5) want_map = 1;
            else if (r >= 1 && r <= 4) return r;
        }
        else if (ch == 'm') want_map = 1;
        else if (ch == 'l') scr_show_ledger();
        else if (ch == 'b') want_brief = 1;
        else if (ch == 'c') scr_show_chronicle();
        else if (ch == 'a') scr_show_gallery();
        else if (ch == 's') { if (scr_save_load_modal()) return 4; }
        else if (ch == 't' || ch == 'q') {
            if (!scr_leave_game()) continue;
            return (ch == 't') ? 2 : 3;
        }
    }
}

static u8 game_loop(u8 start_on_map) {
    u8 mode = start_on_map ? 1 : 0;
    for (;;) {
        if (g_world.game_over) {
            g_ov.u8a = 1;
            if (!ov_call(OV_SIM_B, FN_RUN_END_YEAR)) return 2;
            g_world.endless = 1;
            g_world.game_over = 0;
            continue;
        }
        u8 res = council_hall(mode);
        mode = 0;
        if (res == 2 || res == 3) return res;
        if (res == 4) { mode = 1; continue; }

        ov_run_end_year();
        mode = 2; /* Spring Briefing on new year */
    }
}

static void app_main_loop(void) {

    /* If automated QA script requested auto-loading a Drive 1 save slot, do so! */
    u8 qa_slot = 0;
    if (c3_has_qa_script(&qa_slot) && qa_slot >= 1 && qa_slot <= 6) {
        u16 got = 0;
        if (c3_load_slot((u8)(qa_slot - 1), (u8 *)&g_world, sizeof(World), &got) &&
            g_world.magic == 0x4B335752UL) {
            (void)game_loop(1);
            c3_qa_mark("QA_DONE");
            for (;;) { c3_delay_vbls(60); }
        }
    }

    sfx_title();
    u8 title_sel = 0;
    for (;;) {
        u8 ch = scr_title(&title_sel);
        if (ch == '1') {
            if (scr_setup_new(g_script_active ? 42UL : 0UL)) {
                if (game_loop(1) == 3) break;
            }
        } else if (ch == '2') {
            if (scr_load_menu()) {
                if (game_loop(1) == 3) break;
            }
        } else if (ch == '3') {
            (void)scr_show_map(0, 0, 0);
        } else if (ch == 's') {
            g_snd_mode ^= 1;
            sfx_click();
        } else if (ch == 'a') {
            scr_show_gallery();
        } else if (ch == 'q' || ch == KEY_ESC) {
            break;
        }
    }

    c3_qa_mark("QA_DONE");
    ui_begin_scene(GFX_TITLE, 0);
    ui_text_center(42, "CHRONICLE CLOSED -- SAFE TO POWER OFF COCO 3", COL_GOLD);
    ui_foot_bar("Kalyria: Chronicles of the Long Descent (Tandy Color Computer 3)");
    c3_present();
    for (;;) { c3_delay_vbls(60); }
}


u16 ov_entry(u8 fn_id) {
    (void)fn_id;
    app_main_loop();
    return 0;
}
