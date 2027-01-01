/* Kalyria CoCo 3 80-Column 225-Line Split-Screen UI Framework */
#ifndef K_UI_H
#define K_UI_H

#include "c3_hw.h"
#include "k_sim.h"

#define MAX_MENU_ITEMS 13
#define UI_COLS        78

typedef struct {
    s16 x, y, w, h;
    u8  hotkey;
    u8  fg;
    u8  framed;
    char text[48];
} MenuItem;

typedef struct {
    u8 count;
    u8 sel;
    MenuItem items[MAX_MENU_ITEMS];
} StMenu;

extern StMenu g_menu;
extern u8 g_battle_art;
u8 ui_city_art(u8 nid);

void ui_top_bar(u8 show_nation);
void ui_title_bar(const char *title);
void ui_foot_bar(const char *hints);
void ui_pane_clear(void);
void ui_begin_scene(u8 art_id, u8 show_nation);
void ui_toast(u8 ok, const char *msg);
void ui_notice(u8 ok, const char *msg);

void menu_init(StMenu *m, u8 init_sel);
void menu_add(StMenu *m, s16 x, s16 y, s16 w, u8 key, const char *txt, u8 fg);
void menu_add_btn(StMenu *m, s16 x, s16 y, s16 w, u8 key, const char *txt, u8 fg);
void menu_draw_all(const StMenu *m);
u8   menu_find_spatial(const StMenu *m, u8 dir);
u8   menu_run(StMenu *m, const char *extra_keys);

u8   ui_prompt_str(const char *prompt, const char *def_val, char *out_s, u8 max_len);
u8   ui_prompt_num(const char *prompt, s32 *val);
u8   ui_ask(const char *prompt, u8 default_no, u8 can_esc);
u8   ui_confirm(const char *prompt);

void page_begin(const char *title);
void page_ln(const char *s, u8 col);
void page_wrap(const char *s, u8 col);
void page_end(const char *foot_msg);

/* Major Screens */
u8   scr_title(u8 *sel);
u8   scr_setup_new(u32 seed);
u8   scr_show_map(u8 in_game, u8 in_camp, u8 *envoy_nat);
void scr_show_ledger(void);
u8   scr_show_briefing(void);
void scr_show_chronicle(void);
void scr_show_gallery(void);
u8   scr_save_menu(void);
u8   scr_load_menu(void);
u8   scr_save_load_modal(void);
u8   scr_leave_game(void);

/* 5 Council Doors */
void door_steward(void);
void door_works(void);
void door_captives(void);
void door_scholars(void);
void door_marshal(void);
void door_envoys(u8 direct_tgt);
void door_temple(void);

#endif
