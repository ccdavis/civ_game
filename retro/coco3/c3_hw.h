/* Tandy Color Computer 3 (512K) Hardware Abstraction Layer:
 * - GIME 225-line HSYNC Timer FIRQ Mid-Screen Resolution & Dual-Palette Split
 * - True Hardware Double Buffering ($FF9D/$FF9E VSYNC page flip)
 * - 6809 Stack-Blasting ($PSHU/$PULU) Screen Clears & Copies
 * - 512K MMU RAM-Cached KALYRIA.C3X 32-Color Fresco & Dynamic Map Renderer
 * - Direct CoCo 3 Keyboard Matrix Scanner + Automated QA Playscript
 * - Native WD1793 FDC Driver (Drive 0 Art Streaming + Drive 1 Save Slots)
 * - CoCo 3 6-Bit DAC Classical Audio ($FF20)
 */
#ifndef C3_HW_H
#define C3_HW_H

typedef unsigned char  u8;
typedef signed char    s8;
typedef unsigned short u16;
typedef signed short   s16;
typedef unsigned long  u32;
typedef signed long    s32;

/* Art IDs in KALYRIA.C3X (matches DOS/Amiga/Atari ST) */
#define GFX_TITLE          0
#define GFX_MAP            1
#define GFX_CITY_GOOD      2   /* +0..6 */
#define GFX_CITY_RUIN      9   /* +0..6 */
#define GFX_BATTLE_BASE   16   /* +0..5 */
#define GFX_SCENE_MUSTER  22
#define GFX_SCENE_MARCH   23
#define GFX_SCENE_ENVOYS  24
#define GFX_SCENE_SCHOLAR 25
#define GFX_SCENE_CAMP    26

/* Display Layouts (225 scanlines total! 160 bytes/scanline in both 320x16 and 640x4!) */
#define LAYOUT_ART   0   /* Y=0..111 320x32-color split + Y=112..224 640px 80-col UI (113px!) */
#define LAYOUT_MAP   1   /* Y=0..159 320x16-color map   + Y=160..224 640px 80-col UI (65px!)  */
#define LAYOUT_PAGE  2   /* Y=0..224 640px 80-col full-page reader (225px!)                   */

#define UI_W        640
#define UI_H_ART    113
#define UI_H_MAP     65
#define UI_H_PAGE   225

/* 4-color 640px UI logical palette indices */
#define COL_BG      0    /* Royal Navy in top/footer bars, Deep Aegean Night in body */
#define COL_IVORY   1    /* Sunlit Ivory ($3F) */
#define COL_GOLD    2    /* Classical Gold ($36) */
#define COL_AQUA    3    /* Bright Aqua ($1F) */

/* Special keys */
#define KEY_UP      1
#define KEY_DOWN    2
#define KEY_LEFT    3
#define KEY_RIGHT   4
#define KEY_BKSP    8
#define KEY_ENTER  13
#define KEY_ESC    27

/* Sound modes */
#define SND_NONE    0
#define SND_DAC     1

/* Dynamic map semantic codes */
#define MAP_SEA     31
#define MAP_BORDER  32
#define MAP_RIVER   33
#define MAP_GRID    34
#define MAP_FRAME   35
#define MAP_MTN     36
#define MAP_SHALLOW 37
#define MAP_STIPPLE 38

extern u8 g_layout;
extern u8 g_snd_mode;
extern u8 g_script_active;
extern u16 g_vbl_count;

/* Hardware init & double-buffer present */
void c3_init(void);
void c3_set_layout(u8 lay);
u16  c3_ui_height(void);
void c3_present(void);
void c3_draw_to_front(u8 en);
void c3_copy_front_to_back(void);
void c3_copy_art_front_to_back(void);
void c3_delay_vbls(u16 n);

/* 320px 4-bpp Art & Dynamic Map (renders into back buffer!) */
void c3_draw_art(u8 id);
void c3_draw_dynamic_map(const u8 *prov_owner, const u8 *nat_col);
void c3_art_pixel(s16 x, s16 y, u8 col);
void c3_art_line(s16 x0, s16 y0, s16 x1, s16 y1, u8 col);
void c3_art_arrow(s16 x0, s16 y0, s16 x1, s16 y1, u8 col);
void c3_art_fill_rect(s16 x0, s16 y0, s16 x1, s16 y1, u8 col);
void c3_art_dot(s16 cx, s16 cy, s16 r, u8 fill_col, u8 ring_col);
void c3_art_text(s16 x, s16 y, const char *s, u8 col);
void c3_draw_sundial(u8 season, s16 year_num, const char *stage_text);

/* 640px 2-bpp 80-Column UI Primitives (local Y: 0..c3_ui_height()-1, renders into back buffer!) */
void ui_clear(u8 bg);
void ui_fill_rect(s16 x0, s16 y0, s16 x1, s16 y1, u8 col);
void ui_frame_rect(s16 x0, s16 y0, s16 x1, s16 y1, u8 col);
void ui_hline(s16 x0, s16 x1, s16 y, u8 col);
void ui_text(s16 x, s16 y, const char *s, u8 fg);
void ui_text_bg(s16 x, s16 y, const char *s, u8 fg, u8 bg);
void ui_text_center(s16 y, const char *s, u8 fg);
u8   ui_wrap_text(s16 x, s16 y, u8 max_cols, u8 max_rows, const char *s, u8 fg);

/* Keyboard & Automated QA Playscript */
u8   c3_key_pending(void);
u8   c3_poll_key(void);
u8   c3_wait_key(void);
void c3_qa_mark(const char *tag);

/* Native WD1793 FDC Drive 1 Save Slots (6 slots x 8KB on SAVES.DSK) */
u8   c3_save_slot(u8 slot, const char *name, const u8 *buf, u16 len);
u8   c3_load_slot(u8 slot, u8 *buf, u16 max_len, u16 *out_len);
u8   c3_slot_info(u8 slot, char *name_out);
u8   c3_has_qa_script(u8 *load_slot_out);

/* Drive 1 raw sector helper (uses shared 256B g_sec_buf; LBA 210..601 = Chronicle Log) */
extern u8 g_sec_buf[256];
u8   c3_d1_sec(u16 lba, u8 wr);

/* CoCo 3 6-Bit DAC Audio ($FF20) */
void sfx_click(void);
void sfx_title(void);
void sfx_new_year(void);
void sfx_battle(void);
void sfx_victory(void);
void sfx_defeat(void);
void sfx_envoy(void);
void sfx_calamity(void);

/* Map capital pixel coords (320x160) */
extern const u16 MAP_CAP_X[7];
extern const u16 MAP_CAP_Y[7];

#endif
