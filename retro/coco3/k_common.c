/* Kalyria CoCo 3 Resident Kernel Common Module ($A000-$FDFF, banks $3D..$3F) */
#include "c3_hw.h"
#include "k_sim.h"
#include "k_ui.h"
#include "k_ov.h"

YearSummary g_ysum;
StMenu g_menu;
u8 g_battle_art;
static char g_page_title[80];
static s16  g_page_row;

/* Kalyria: Chronicles of the Long Descent -- CoCo 3 6809 C Simulation Core */

World g_world;

/* ---- Static Game Metadata ---- */
const char *NAT_NAME[NAT_COUNT] = {
    "Maritime League of Thalassos",
    "Republic of Orestia",
    "Kingdom of Kratos",
    "Golden Satrapy of Ardasha",
    "Mercantile City of Qart-Melqart",
    "Freeholds of Veldria",
    "Kingdom of Solyma"
};
const char *NAT_SHORT[NAT_COUNT] = {
    "Thalassos", "Orestia", "Kratos", "Ardasha", "Qart-Melqart", "Veldria", "Solyma"
};
const char *NAT_TAG[NAT_COUNT] = { "THA", "ORE", "KRA", "ARD", "QAR", "VEL", "SOL" };
const char *NAT_CAP[NAT_COUNT] = {
    "Thalassa", "Orestia", "Kratos", "Susa-Ardasha", "Qart-Melqart", "Veldria", "Solyma"
};
const char *NAT_CURR[NAT_COUNT] = {
    "drachmae", "denarii", "obols", "darics", "shekels", "marks", "talents"
};

const char *DOC_NAME[DOC_COUNT] = {
    "Athenian Maritime", "Roman Civic Legion", "Spartan Hoplite",
    "Persian Imperial Host", "Carthaginian Mercenary", "Frontier Levy", "Macedonian Phalanx"
};
const char *DOC_SHORT[DOC_COUNT] = {
    "Athenian", "Roman", "Spartan", "Persian", "Carthaginian", "Frontier", "Macedonian"
};

const char *REL_NAME[REL_COUNT] = {
    "Sea-Lords", "Civic Pantheon", "Hero Cults",
    "Eternal Flame", "Temple of Melqart", "Grove Spirits", "Solar Canon"
};
const char *REL_SHORT[REL_COUNT] = {
    "Sea-Lords", "Civic Pantheon", "Hero Cults",
    "Eternal Flame", "Melqart", "Grove Spirits", "Solar Canon"
};

const char *OBJ_NAME[5] = {
    "Raid Frontier", "Conquer Province", "Besiege Capital", "Subjugate Realm", "Raid by Sea"
};
const char *TAC_NAME[8] = {
    "Advance Heavy Line", "Flanking Cavalry", "Skirmish & Volley", "Defensive Shield Wall",
    "Feigned Retreat", "Orderly Withdrawal", "Terrain Ambush", "Chariot Shock"
};
const char *TER_NAME[6] = { "Open Plain", "Hills", "Mountain Pass", "River Ford", "Coastal Landing", "Walled Siege" };
const char *TAX_NAME[4] = { "Low", "Moderate", "Heavy", "Punitive" };
const char *LAND_NAME[5] = { "Freeholders", "Small Farms", "Mixed", "Noble Estates", "Latifundia" };
const char *SLAVE_NAME[3] = { "Abolished", "Regulated", "Unrestricted" };
const char *COIN_NAME[3] = { "Sound Coin", "Mild Debase", "Heavy Debase" };
const char *STANCE_NAME[3] = { "Expand", "Maintain", "Conserve" };
const char *FOCUS_NAME[5] = { "Balanced", "Roads", "Canals", "Aqueducts", "Harbors" };
const char *CAPTIVE_NAME[4] = { "Ransom", "Hold 2yr", "Enslave", "Release" };
const char *TECH_NAME[5] = { "Paused", "Agronomy", "Mechanics", "Civic", "Philosophy" };
const char *PATRON_NAME[3] = { "Minimal", "Modest", "Lavish" };
const char *RELPOL_NAME[3] = { "Tolerant", "Patronized", "Enforced" };
const char *SUPPLY_NAME[3] = { "Depot Wagons", "Forage", "Tight Rations" };
const char *COVERT_NAME[8] = {
    "Sabotage Forts", "Burn Granaries", "Stir Unrest", "Bribe Officers",
    "Undermine Ally", "Steal Scrolls", "Fifth Column", "Strike Temples"
};
const s16 COVERT_COST[8] = { 450, 500, 450, 550, 400, 350, 750, 500 }; /* tenths */
const s16 DOC_REF_COST[DOC_COUNT] = { 1600, 2200, 2400, 1800, 1700, 1200, 2100 };
const u8  DOC_REF_YRS[DOC_COUNT]  = { 3, 4, 5, 4, 3, 2, 4 };
const char *GEN_NAMES[5] = { "Themistokles", "Scipio", "Leonidas", "Artaphernes", "Hamilcar" };
const char *DEP_NAMES[5] = { "Perikles", "Cato", "Chilon", "Mardonios", "Hanno" };

/* ---- String & Formatting Helpers ---- */

u16 k_strlen(const char *s) {
    u16 n = 0;
    while (s[n]) n++;
    return n;
}

void k_strcpy(char *dst, const char *src, u16 max_len) {
    u16 i = 0;
    if (max_len == 0) return;
    while (src[i] && i + 1 < max_len) { dst[i] = src[i]; i++; }
    dst[i] = 0;
}

void k_strcat(char *dst, const char *src, u16 max_len) {
    u16 i = k_strlen(dst);
    u16 j = 0;
    while (src[j] && i + 1 < max_len) { dst[i++] = src[j++]; }
    dst[i] = 0;
}

void fmt_int(char *out, s32 v) {
    char tmp[14];
    u8 p = 0, neg = 0, i = 0;
    if (v < 0) { neg = 1; v = -v; }
    if (v == 0) { out[0] = '0'; out[1] = 0; return; }
    while (v > 0 && p < 12) {
        tmp[p++] = (char)('0' + (v % 10L));
        v /= 10L;
    }
    if (neg) out[i++] = '-';
    while (p > 0) out[i++] = tmp[--p];
    out[i] = 0;
}

void fmt_comma(char *out, s32 v) {
    char raw[14];
    fmt_int(raw, v);
    u8 len = (u8)k_strlen(raw);
    u8 start = (raw[0] == '-') ? 1 : 0;
    u8 digs = (u8)(len - start);
    u8 oi = 0, i;
    if (start) out[oi++] = '-';
    for (i = 0; i < digs; ++i) {
        if (i > 0 && ((digs - i) % 3) == 0) out[oi++] = ',';
        out[oi++] = raw[start + i];
    }
    out[oi] = 0;
}

void fmt_fx0(char *out, s16 fx) {
    s16 v = (fx >= 0) ? (s16)((fx + 5) / 10) : (s16)((fx - 5) / 10);
    fmt_int(out, (s32)v);
}

void fmt_fx1(char *out, s16 fx) {
    u8 neg = 0;
    if (fx < 0) { neg = 1; fx = -fx; }
    s16 w = (s16)(fx / 10);
    s16 d = (s16)(fx % 10);
    char b[10];
    fmt_int(b, (s32)w);
    u8 i = 0;
    if (neg) out[i++] = '-';
    out[i] = 0;
    k_strcat(out, b, 16);
    i = (u8)k_strlen(out);
    out[i++] = '.';
    out[i++] = (char)('0' + d);
    out[i] = 0;
}

void fmt_sfx1(char *out, s16 fx) {
    if (fx >= 0) { out[0] = '+'; fmt_fx1(out + 1, fx); }
    else fmt_fx1(out, fx);
}

void fmt_pop(char *out, s16 pop10) {
    /* pop10 = 148 means 1.48M; 95 means 950k */
    if (pop10 >= 100) {
        s16 m = (s16)(pop10 / 100);
        s16 r = (s16)(pop10 % 100);
        fmt_int(out, (s32)m);
        u8 i = (u8)k_strlen(out);
        out[i++] = '.';
        out[i++] = (char)('0' + (r / 10));
        out[i++] = (char)('0' + (r % 10));
        out[i++] = 'M';
        out[i] = 0;
    } else {
        fmt_int(out, (s32)pop10 * 10L);
        k_strcat(out, "k", 12);
    }
}

void fmt_signed(char *out, s32 v) {
    if (v >= 0) { out[0] = '+'; fmt_int(out + 1, v); }
    else fmt_int(out, v);
}

u8 parse_long(const char *s, s32 *out) {
    s32 v = 0;
    u8 got = 0;
    while (*s == ' ') s++;
    while (*s >= '0' && *s <= '9') {
        v = v * 10L + (s32)(*s - '0');
        got = 1;
        s++;
    }
    if (!got) return 0;
    *out = v;
    return 1;
}

/* ---- Deterministic 32-bit PRNG ---- */

u16 rng_next(void) {
    g_world.rng_state = g_world.rng_state * 1664525UL + 1013904223UL;
    return (u16)((g_world.rng_state >> 16) & 0x7FFF);
}

s16 rng_range(s16 lo, s16 hi) {
    if (hi <= lo) return lo;
    return (s16)(lo + (s16)(rng_next() % (u16)(hi - lo + 1)));
}

s16 clamp16(s16 v, s16 lo, s16 hi) {
    if (v < lo) return lo;
    if (v > hi) return hi;
    return v;
}

/* ---- Initialization ---- */


void sim_add_chron(const char *txt) {
    char line[64];
    char yb[8];
    fmt_int(yb, (s32)g_world.year);
    k_strcpy(line, "Yr ", 64);
    k_strcat(line, yb, 64);
    k_strcat(line, ": ", 64);
    k_strcat(line, txt, 64);
    u8 slot = (u8)((g_world.chron_head + g_world.chron_count) % MAX_CHRON);
    if (g_world.chron_count < MAX_CHRON) g_world.chron_count++;
    else g_world.chron_head = (u8)((g_world.chron_head + 1) % MAX_CHRON);
    k_strcpy(g_world.chron[slot], line, 64);
    u8 dc = g_world.chron_disk_cnt;
    if (dc < 224) {
        u16 lba = (u16)(210u + (dc >> 2));
        u8 off = (u8)((dc & 3) << 6);
        if (off) c3_d1_sec(lba, 0);
        k_strcpy((char *)(g_sec_buf + off), line, 64);
        if (c3_d1_sec(lba, 1)) g_world.chron_disk_cnt = (u8)(dc + 1);
    }
}



u8 sim_at_war(u8 a, u8 b)    { return (u8)((g_world.at_war[a] & (1 << b)) != 0); }
u8 sim_any_war(u8 a)         { return (u8)(g_world.at_war[a] != 0); }
u8 sim_allied(u8 a, u8 b)    { return (u8)((g_world.allied[a] & (1 << b)) != 0); }
u8 sim_has_trade(u8 a, u8 b) { return (u8)((g_world.trade_pact[a] & (1 << b)) != 0); }

u8 sim_war_count(u8 a) {
    u8 c = 0, i;
    for (i = 0; i < NAT_COUNT; ++i) if (sim_at_war(a, i)) c++;
    return c;
}
u8 sim_trade_count(u8 a) {
    u8 c = 0, i;
    for (i = 0; i < NAT_COUNT; ++i) if (sim_has_trade(a, i)) c++;
    return c;
}

s32 sim_home_troops(u8 nid) {
    s32 abroad = 0;
    u8 i;
    for (i = 0; i < MAX_CAMPS; ++i)
        if (g_world.camps[i].active && g_world.camps[i].attacker == nid)
            abroad += g_world.camps[i].troops;
    s32 h = g_world.nations[nid].troops - abroad;
    return (h < 0) ? 0L : h;
}

s16 sim_home_fleet(u8 nid) {
    s16 abroad = 0;
    u8 i;
    for (i = 0; i < MAX_CAMPS; ++i)
        if (g_world.camps[i].active && g_world.camps[i].attacker == nid)
            abroad += g_world.camps[i].fleet;
    s16 h = (s16)(g_world.nations[nid].fleet - abroad);
    return (h < 0) ? 0 : h;
}

s32 sim_max_levy(const Nation *n) {
    s32 base = (s32)n->total_pop * 110L;
    if (n->doctrine == 3) base += base / 4;
    if (n->doctrine == 2) base -= base / 5;
    return base;
}

s16 sim_grain_price(const Nation *n) {
    s16 p = 18; /* 1.8 coin per k */
    if (g_world.climate_phase == 2) p += 5;
    if (g_world.climate_phase == 3) p += 12;
    if (n->grain < 500) p += 6;
    if (n->grain > 1800) p -= 3;
    return clamp16(p, 10, 45);
}

s16 sim_granary_cost(const Nation *n) {
    s16 c = 450;
    if (n->forests < 400) c += 150;
    return c;
}

s16 sim_repairs_cost(const Nation *n) {
    s16 c = (s16)(250 + n->capital / 5);
    return clamp16(c, 250, 700);
}

s16 sim_temple_cost(const Nation *n) {
    return (s16)(750 + (s16)n->great_temples * 200);
}

s16 sim_patron_cost(const Nation *n) {
    if (n->tech_patron == 0) return 100;
    if (n->tech_patron == 1) return 300;
    return 650;
}



u8 ui_city_art(u8 nid) {
    if (g_world.nations[nid].collapse_stage >= 3) return (u8)(GFX_CITY_RUIN + nid);
    return (u8)(GFX_CITY_GOOD + nid);
}

static u8 to_lower(u8 ch) {
    if (ch >= 'A' && ch <= 'Z') return (u8)(ch + 32);
    return ch;
}

void ui_top_bar(u8 show_nation) {
    ui_fill_rect(0, 0, UI_W - 1, 8, COL_BG);
    ui_hline(0, UI_W - 1, 9, COL_GOLD);
    if (!show_nation) {
        ui_text_center(1, "KALYRIA: CHRONICLES OF THE LONG DESCENT  (CoCo 3 32-Color + 640px)", COL_GOLD);
        return;
    }
    const Nation *p = &g_world.nations[g_world.player_id];
    char line[80], nb[16];
    k_strcpy(line, "YEAR ", 80);
    fmt_int(nb, (s32)g_world.year); k_strcat(line, nb, 80);
    k_strcat(line, " | ", 80);
    k_strcat(line, NAT_SHORT[g_world.player_id], 80);
    k_strcat(line, " | Gold:", 80);
    fmt_fx0(nb, p->treasury); k_strcat(line, nb, 80);
    k_strcat(line, " Grain:", 80);
    fmt_fx0(nb, p->grain); k_strcat(line, nb, 80);
    k_strcat(line, "k Army:", 80);
    fmt_comma(nb, p->troops); k_strcat(line, nb, 80);
    k_strcat(line, " Stab:", 80);
    fmt_fx0(nb, p->stability); k_strcat(line, nb, 80);
    k_strcat(line, " Prv:", 80);
    fmt_int(nb, (s32)p->provinces); k_strcat(line, nb, 80);
    u8 col = (p->collapse_stage >= 2 || p->grain < 300 || p->treasury < 400) ? COL_GOLD : COL_IVORY;
    ui_text(8, 1, line, col);
}

void ui_title_bar(const char *title) {
    ui_fill_rect(0, 0, UI_W - 1, 8, COL_BG);
    ui_hline(0, UI_W - 1, 9, COL_GOLD);
    ui_text_center(1, title, COL_GOLD);
}

void ui_foot_bar(const char *hints) {
    s16 fy = (s16)(c3_ui_height() - 11);
    ui_hline(0, UI_W - 1, (s16)(fy - 1), COL_GOLD);
    ui_fill_rect(0, fy, UI_W - 1, (s16)(c3_ui_height() - 1), COL_BG);
    ui_text_center((s16)(fy + 2), hints, COL_GOLD);
}

void ui_pane_clear(void) {
    s16 fy = (s16)(c3_ui_height() - 13);
    ui_fill_rect(0, 10, UI_W - 1, fy, COL_BG);
}

void ui_begin_scene(u8 art_id, u8 show_nation) {
    c3_set_layout(LAYOUT_ART);
    c3_draw_art(art_id);
    ui_top_bar(show_nation);
    ui_pane_clear();
}

void ui_toast(u8 ok, const char *msg) {
    s16 ty = (s16)(c3_ui_height() - 22);
    char buf[80];
    ui_fill_rect(0, ty, UI_W - 1, (s16)(ty + 8), COL_BG);
    k_strcpy(buf, ok ? "OK: " : "!!: ", 80);
    k_strcat(buf, msg, 79);
    ui_text(8, ty, buf, ok ? COL_AQUA : COL_GOLD);
}

void ui_notice(u8 ok, const char *msg) {
    s16 top = (g_layout == LAYOUT_PAGE) ? (s16)64 : (s16)16;
    s16 bot = (g_layout == LAYOUT_PAGE) ? (s16)148 : (s16)96;
    c3_copy_front_to_back();
    ui_fill_rect(28, top, UI_W - 29, bot, COL_BG);
    ui_frame_rect(28, top, UI_W - 29, bot, COL_GOLD);
    ui_wrap_text(40, (s16)(top + 8), 68, 7, msg, ok ? COL_IVORY : COL_GOLD);
    ui_foot_bar("[Any key] Continue");
    c3_present();
    (void)c3_wait_key();
}

/* ---- Spatial Arrow-Key + Hotkey Menu Widget (Double-Buffered!) ---- */

void menu_init(StMenu *m, u8 init_sel) {
    m->count = 0;
    m->sel = init_sel;
}

void menu_add(StMenu *m, s16 x, s16 y, s16 w, u8 key, const char *txt, u8 fg) {
    if (m->count >= MAX_MENU_ITEMS) return;
    MenuItem *it = &m->items[m->count++];
    it->x = x; it->y = y; it->w = w; it->h = 10;
    it->hotkey = to_lower(key);
    it->fg = fg;
    it->framed = 0;
    k_strcpy(it->text, txt, 48);
}

void menu_add_btn(StMenu *m, s16 x, s16 y, s16 w, u8 key, const char *txt, u8 fg) {
    menu_add(m, x, y, w, key, txt, fg);
    if (m->count > 0) {
        m->items[m->count - 1].framed = 1;
        m->items[m->count - 1].h = 13;
    }
}

static void menu_draw_item(const StMenu *m, u8 idx, u8 hi) {
    if (idx >= m->count) return;
    const MenuItem *it = &m->items[idx];
    s16 tx = (s16)((it->x + 6) & ~3);
    if (it->framed) {
        if (hi) {
            ui_fill_rect(it->x, it->y, (s16)(it->x + it->w - 1), (s16)(it->y + it->h - 1), COL_GOLD);
            ui_text_bg(tx, (s16)(it->y + 3), it->text, COL_BG, COL_GOLD);
        } else {
            ui_fill_rect(it->x, it->y, (s16)(it->x + it->w - 1), (s16)(it->y + it->h - 1), COL_BG);
            ui_frame_rect(it->x, it->y, (s16)(it->x + it->w - 1), (s16)(it->y + it->h - 1), COL_GOLD);
            ui_text(tx, (s16)(it->y + 3), it->text, it->fg);
        }
    } else {
        char buf[64];
        if (hi) {
            ui_fill_rect(it->x, it->y, (s16)(it->x + it->w - 1), (s16)(it->y + it->h - 1), COL_GOLD);
            buf[0] = '>'; k_strcpy(buf + 1, it->text, 48);
            ui_text_bg(tx, (s16)(it->y + 1), buf, COL_BG, COL_GOLD);
        } else {
            ui_fill_rect(it->x, it->y, (s16)(it->x + it->w - 1), (s16)(it->y + it->h - 1), COL_BG);
            buf[0] = ' '; k_strcpy(buf + 1, it->text, 48);
            ui_text(tx, (s16)(it->y + 1), buf, it->fg);
        }
    }
}

void menu_draw_all(const StMenu *m) {
    u8 i;
    for (i = 0; i < m->count; ++i) menu_draw_item(m, i, (u8)(i == m->sel));
}

u8 menu_find_spatial(const StMenu *m, u8 dir) {
    if (m->count <= 1) return m->sel;
    const MenuItem *cur = &m->items[m->sel];
    s16 curL = cur->x, curR = (s16)(cur->x + cur->w);
    s16 cx = (s16)(curL + (cur->w >> 1)), cy = (s16)(cur->y + (cur->h >> 1));
    s8 best = -1;
    s32 best_sc = 1000000L;
    u8 i;
    for (i = 0; i < m->count; ++i) {
        if (i == m->sel) continue;
        const MenuItem *it = &m->items[i];
        s16 itL = it->x, itR = (s16)(it->x + it->w);
        s16 ix = (s16)(itL + (it->w >> 1)), iy = (s16)(it->y + (it->h >> 1));
        s16 dx = ix - cx, dy = iy - cy;
        s16 adx = (dx < 0) ? -dx : dx;
        s16 ady = (dy < 0) ? -dy : dy;
        u8 ok = 0;
        s32 sc = 0;
        if (dir == KEY_UP && dy < -3 && (adx < 80 || (itL < curR && itR > curL))) {
            ok = 1; sc = (s32)(-dy) * 4L + adx;
        } else if (dir == KEY_DOWN && dy > 3 && (adx < 80 || (itL < curR && itR > curL))) {
            ok = 1; sc = (s32)dy * 4L + adx;
        } else if (dir == KEY_LEFT && dx < -24) {
            ok = 1; sc = (s32)(-dx) + (s32)ady * 6L;
        } else if (dir == KEY_RIGHT && dx > 24) {
            ok = 1; sc = (s32)dx + (s32)ady * 6L;
        }
        if (ok && sc < best_sc) { best_sc = sc; best = (s8)i; }
    }
    if (best >= 0) return (u8)best;
    if (dir == KEY_UP || dir == KEY_LEFT) return (u8)((m->sel + m->count - 1) % m->count);
    return (u8)((m->sel + 1) % m->count);
}

u8 menu_run(StMenu *m, const char *extra_keys) {
    if (m->count == 0) { c3_present(); return to_lower(c3_wait_key()); }
    if (m->sel >= m->count) m->sel = 0;
    menu_draw_all(m);
    c3_present();

    for (;;) {
        u8 ch = c3_wait_key();
        if (ch == KEY_UP || ch == KEY_DOWN || ch == KEY_LEFT || ch == KEY_RIGHT) {
            u8 ns = menu_find_spatial(m, ch);
            if (ns != m->sel) {
                u8 os = m->sel;
                m->sel = ns;
                /* Draw ONLY the 2 changed items directly on front buffer (~2ms, ZERO 40KB copy!) */
                c3_draw_to_front(1);
                menu_draw_item(m, os, 0);
                menu_draw_item(m, ns, 1);
                c3_draw_to_front(0);
            }
        } else if (ch == KEY_ENTER || ch == ' ') {
            return m->items[m->sel].hotkey;
        } else if (ch == KEY_ESC) {
            return KEY_ESC;
        } else {
            u8 lc = to_lower(ch);
            u8 i;
            for (i = 0; i < m->count; ++i) {
                if (m->items[i].hotkey == lc) {
                    m->sel = i;
                    return lc;
                }
            }
            if (extra_keys) {
                const char *p = extra_keys;
                while (*p) { if ((u8)*p == lc) return lc; p++; }
            }
        }
    }
}

/* ---- Prompts & Confirmations ---- */

u8 ui_prompt_str(const char *prompt, const char *def_val, char *out_s, u8 max_len) {
    char buf[44];
    u8 len = 0;
    if (def_val) { k_strcpy(buf, def_val, 42); len = (u8)k_strlen(buf); }
    else buf[0] = 0;

    s16 top = (g_layout == LAYOUT_PAGE) ? (s16)140 : (s16)28;
    s16 bot = (s16)(top + 48);
    c3_copy_front_to_back();
    ui_fill_rect(32, top, UI_W - 33, bot, COL_BG);
    ui_frame_rect(32, top, UI_W - 33, bot, COL_GOLD);
    ui_text(44, (s16)(top + 6), prompt, COL_GOLD);
    ui_frame_rect(44, (s16)(top + 20), UI_W - 45, (s16)(top + 36), COL_AQUA);
    ui_foot_bar("[Type] Input   [Enter] Accept   [Esc/Break] Cancel");
    {
        char show[46];
        k_strcpy(show, buf, 44);
        k_strcat(show, "_", 45);
        ui_text(52, (s16)(top + 24), show, COL_IVORY);
    }
    c3_present();

    for (;;) {
        u8 ch = c3_wait_key();
        if (ch == KEY_ESC) return 0;
        if (ch == KEY_ENTER) { k_strcpy(out_s, buf, max_len); return 1; }
        u8 dirty = 0;
        if (ch == KEY_BKSP || ch == KEY_LEFT) { if (len > 0) { buf[--len] = 0; dirty = 1; } }
        else if (ch >= ' ' && ch <= '~' && len + 1 < max_len && len < 36) {
            buf[len++] = (char)ch; buf[len] = 0; dirty = 1;
        }
        if (dirty) {
            char show[46];
            k_strcpy(show, buf, 44);
            k_strcat(show, "_", 45);
            c3_draw_to_front(1);
            ui_fill_rect(48, (s16)(top + 22), UI_W - 49, (s16)(top + 34), COL_BG);
            ui_text(52, (s16)(top + 24), show, COL_IVORY);
            c3_draw_to_front(0);
        }
    }
}

u8 ui_prompt_num(const char *prompt, s32 *val) {
    char s[20];
    if (!ui_prompt_str(prompt, "", s, 18)) return 0;
    return parse_long(s, val);
}

u8 ui_ask(const char *prompt, u8 default_no, u8 can_esc) {
    StMenu m;
    s16 top = (g_layout == LAYOUT_PAGE) ? (s16)140 : (s16)48;
    s16 bot = (s16)(top + 44);
    c3_copy_front_to_back();
    ui_fill_rect(36, top, UI_W - 37, bot, COL_BG);
    ui_frame_rect(36, top, UI_W - 37, bot, COL_GOLD);
    ui_text_center((s16)(top + 6), prompt, COL_GOLD);
    menu_init(&m, default_no ? 1 : 0);
    menu_add_btn(&m, 160, (s16)(top + 22), 136, 'y', "[Y] Yes", COL_AQUA);
    menu_add_btn(&m, 344, (s16)(top + 22), 136, 'n', "[N] No", COL_IVORY);
    ui_foot_bar(can_esc ? "[Arrows/Y/N] Choose   [Esc] Cancel" : "[Arrows/Y/N] Choose   [Enter] Confirm");
    for (;;) {
        u8 ch = menu_run(&m, "");
        if (ch == 'y' || ch == 'n') return ch;
        if (can_esc && ch == KEY_ESC) return KEY_ESC;
    }
}

u8 ui_confirm(const char *prompt) {
    return (u8)(ui_ask(prompt, 1, 1) == 'y');
}

/* ---- Full-Screen 80-Column x 20-Row Paginated Reader (LAYOUT_PAGE: 640x225!) ---- */

void page_begin(const char *title) {
    c3_set_layout(LAYOUT_PAGE);
    ui_clear(COL_BG);
    ui_top_bar(1);
    k_strcpy(g_page_title, title, 76);
    ui_text(8, 13, g_page_title, COL_GOLD);
    ui_hline(8, UI_W - 9, 22, COL_GOLD);
    g_page_row = 26;
}

static void page_next_break(void) {
    ui_foot_bar("[Any key] Next Page...");
    c3_present();
    (void)c3_wait_key();
    ui_clear(COL_BG);
    ui_top_bar(1);
    ui_text(8, 13, g_page_title, COL_GOLD);
    ui_hline(8, UI_W - 9, 22, COL_GOLD);
    g_page_row = 26;
}

void page_ln(const char *s, u8 col) {
    if (g_page_row > 200) page_next_break();
    if (s[0]) ui_text(8, (s16)g_page_row, s, col);
    g_page_row += 9;
}

void page_wrap(const char *s, u8 col) {
    char seg[80];
    u16 len = k_strlen(s), pos = 0;
    if (len == 0) { page_ln("", col); return; }
    while (pos < len) {
        while (pos < len && s[pos] == ' ') pos++;
        if (pos >= len) break;
        u16 cut = pos + UI_COLS;
        if (cut >= len) cut = len;
        else {
            u16 i = cut;
            while (i > pos && s[i] != ' ') i--;
            if (i > pos) cut = i;
        }
        u16 n = cut - pos; if (n > 78) n = 78;
        u16 k; for (k = 0; k < n; ++k) seg[k] = s[pos + k];
        seg[n] = 0;
        page_ln(seg, col);
        pos = cut;
    }
}

void page_end(const char *foot_msg) {
    ui_foot_bar(foot_msg);
    c3_present();
    (void)c3_wait_key();
}

/* ---- Title Screen, New Game Setup & Live Dynamic Map ---- */



/* ---- Clean Cross-Overlay Shims (Resident -> 24KB MMU Overlay Window $4000-$9FFF) ---- */
void ov_sim_init_nation(u8 nid, void *n) {
    g_ov.u8a = nid; g_ov.ptr1 = n;
    ov_call(OV_SIM_A, FN_SIM_INIT_NATION);
}
void ov_sim_new_world(u8 player_id, u8 doctrine, u32 seed) {
    g_ov.u8a = player_id; g_ov.u8b = doctrine; g_ov.u32a = seed;
    ov_call(OV_SIM_A, FN_SIM_NEW_WORLD);
}
void ov_sim_greer_report(u8 nid, void *rep) {
    g_ov.u8a = nid; g_ov.ptr1 = rep;
    ov_call(OV_SIM_A, FN_SIM_GREER_REPORT);
}
void ov_sim_grain_report(u8 nid, void *rep) {
    g_ov.u8a = nid; g_ov.ptr1 = rep;
    ov_call(OV_SIM_A, FN_SIM_GRAIN_REPORT);
}
void ov_sim_blockade_info(u8 nid, void *blk) {
    g_ov.u8a = nid; g_ov.ptr1 = blk;
    ov_call(OV_SIM_A, FN_SIM_BLOCKADE_INFO);
}
u8 ov_sim_commission_work(u8 nid, u8 kind, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = kind; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_COMM_WORK);
}
u8 ov_sim_pay_repairs(u8 nid, char *msg) {
    g_ov.u8a = nid; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_PAY_REPAIRS);
}
u8 ov_sim_buy_grain(u8 nid, s16 amt10, char *msg) {
    g_ov.u8a = nid; g_ov.s16a = amt10; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_BUY_GRAIN);
}
u8 ov_sim_sell_grain(u8 nid, s16 amt10, char *msg) {
    g_ov.u8a = nid; g_ov.s16a = amt10; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_SELL_GRAIN);
}
u8 ov_sim_build_granary(u8 nid, char *msg) {
    g_ov.u8a = nid; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_BUILD_GRANARY);
}
u8 ov_sim_invest_agri(u8 nid, char *msg) {
    g_ov.u8a = nid; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_INVEST_AGRI);
}
u8 ov_sim_hold_festival(u8 nid, char *msg) {
    g_ov.u8a = nid; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_HOLD_FESTIVAL);
}
u8 ov_sim_captive_action(u8 nid, u8 act, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = act; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_CAPTIVE_ACT);
}
u8 ov_sim_recruit_troops(u8 nid, s32 cnt, char *msg) {
    g_ov.u8a = nid; g_ov.s32a = cnt; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_RECRUIT);
}
u8 ov_sim_disband_troops(u8 nid, s32 cnt, char *msg) {
    g_ov.u8a = nid; g_ov.s32a = cnt; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_DISBAND);
}
u8 ov_sim_build_ships(u8 nid, s16 cnt, char *msg) {
    g_ov.u8a = nid; g_ov.s16a = cnt; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_BUILD_SHIPS);
}
u8 ov_sim_drill_army(u8 nid, char *msg) {
    g_ov.u8a = nid; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_DRILL);
}
u8 ov_sim_fortify(u8 nid, char *msg) {
    g_ov.u8a = nid; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_FORTIFY);
}
u8 ov_sim_mounted_action(u8 nid, u8 act, s32 cnt, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = act; g_ov.s32a = cnt; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_MOUNTED);
}
u8 ov_sim_start_reform(u8 nid, u8 target_doc, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = target_doc; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_REFORM);
}
u8 ov_sim_officer_action(u8 nid, u8 act, u8 cand, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = act; g_ov.u8c = cand; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_OFFICER);
}
u8 ov_sim_break_blockade(u8 nid, char *msg) {
    g_ov.u8a = nid; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_BREAK_BLK);
}
u8 ov_sim_launch_campaign(u8 nid, u8 tgt, u8 obj, s32 troops, s16 fleet, u8 ruler_goes, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = tgt; g_ov.u8c = obj; g_ov.u8d = ruler_goes;
    g_ov.s32a = troops; g_ov.s16a = fleet; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_LAUNCH_CAMP);
}
u8 ov_sim_recall_campaign(u8 camp_idx, char *msg) {
    g_ov.u8a = camp_idx; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_RECALL_CAMP);
}
u8 ov_sim_diplomacy(u8 nid, u8 tgt, u8 act, s16 offer_coin, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = tgt; g_ov.u8c = act; g_ov.s16a = offer_coin; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_DIPLOMACY);
}
u8 ov_sim_covert_op(u8 nid, u8 tgt, u8 op, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = tgt; g_ov.u8c = op; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_COVERT);
}
u8 ov_sim_prisoner_exch(u8 nid, u8 tgt, u8 mode, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = tgt; g_ov.u8c = mode; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_PRISONER);
}
u8 ov_sim_temple_action(u8 nid, u8 act, u8 arg, char *msg) {
    g_ov.u8a = nid; g_ov.u8b = act; g_ov.u8c = arg; g_ov.ptr1 = msg;
    return (u8)ov_call(OV_SIM_A, FN_SIM_TEMPLE);
}

void ov_run_end_year(void) {
    g_ov.u8a = 0;
    ov_call(OV_SIM_B, FN_RUN_END_YEAR);
}

void ov_door_steward(void)  { ov_call(OV_DOORS_B, FN_DOOR_STEWARD); }
void ov_door_works(void)    { ov_call(OV_DOORS_B, FN_DOOR_WORKS); }
void ov_door_captives(void) { ov_call(OV_DOORS_B, FN_DOOR_CAPTIVES); }
void ov_door_scholars(void) { ov_call(OV_DOORS_B, FN_DOOR_SCHOLARS); }
void ov_door_marshal(void)  { ov_call(OV_DOORS_B, FN_DOOR_MARSHAL); }
void ov_door_envoys(u8 tgt) { g_ov.u8a = tgt; ov_call(OV_DOORS_B, FN_DOOR_ENVOYS); }
void ov_door_temple(void)   { ov_call(OV_DOORS_B, FN_DOOR_TEMPLE); }

int main(void) {
    c3_init();
    ov_call(OV_DOORS_A, FN_APP_MAIN_LOOP);
    return 0;
}
