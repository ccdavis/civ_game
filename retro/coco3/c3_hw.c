/* Tandy Color Computer 3 (512K) Hardware Driver:
 * GIME 225-line HSYNC Timer FIRQ Split-Screen, Hardware Double Buffering,
 * 6809 Stack-Blasting, 512K MMU RAM-Cached KALYRIA.C3X Decoder,
 * Direct Keyboard Matrix, Native WD1793 FDC Saves, and 6-Bit DAC Audio.
 */
#include "c3_hw.h"
#include "c3_font.h"
#include "k_ov.h"

/* Hardware I/O registers */
#define REG8(a)  (*((u8 *)(a)))
#define REG16(a) (*((u16 *)(a)))

#define MMU_WIN_A   REG8(0xFFA1)   /* $2000-$3FFF swappable 8KB window */
#define MMU_WIN_B   REG8(0xFFA2)   /* $4000-$5FFF (Overlay slot 0 -- ALWAYS save/restore!) */

/* Physical 512KB RAM Bank Allocation (64 x 8KB banks, $00..$3F) */
#define BANK_MAP_BASE   0x00   /* $00..$06: 56KB decoded 320x160 dynamic map */
#define BANK_LOW_RAM    0x07   /* $07: resident $0000-$1FFF (data + stack) */
#define BANK_C3X_BASE   0x08   /* $08..$26: 248KB (31 banks) dynamic C3X fresco cache */
#define BANK_C3X_END    0x27   /* exclusive upper bound ($27..$2F = Overlays 0..2) */
#define BANK_VRAM_A     0x30   /* $30..$34: 40KB Hardware Video Buffer A ($60000) */
#define BANK_VRAM_B     0x35   /* $35..$39: 40KB Hardware Video Buffer B ($6A000) */
/* $3A..$3C = Overlay 3, $3D..$3F = Resident Kernel ($A000-$FDFF) */

#define VOFF_BUF_A      0xC000 /* ($60000 >> 3) */
#define VOFF_BUF_B      0xD400 /* ($6A000 >> 3) */

/* CoCo 3 GIME 6-bit RGB UI Palette (bits 5..0 = R1 G1 B1 R0 G0 B0) */
#define RGB_NIGHT   0x01  /* Deep Aegean Night (0, 0, 85)     */
#define RGB_NAVY    0x09  /* Royal Navy Bar    (0, 0, 255 -> wait: 0x09=R0 G0 B3; 0x0B=R0 G1 B3 (0,85,255); use 0x08=R0 G0 B2 (0,0,170)!) */
#define RGB_BAR     0x08  /* Royal Navy Bar    (0, 0, 170)    */
#define RGB_IVORY   0x3F  /* Sunlit Ivory      (255,255,255)  */
#define RGB_GOLD    0x36  /* Classical Gold    (255,255,0)    */
#define RGB_AQUA    0x1F  /* Bright Aqua       (85,255,255)   */

/* Map capital pixel coordinates (320x160) */
const u16 MAP_CAP_X[7] = { 68, 147, 123, 232, 71, 122, 181 };
const u16 MAP_CAP_Y[7] = { 64,  63, 116,  66, 137, 26, 117 };

/* Public state (initialized explicitly in c3_init so rwdata == 0!) */
u8 g_layout;
u8 g_snd_mode;
u8 g_script_active;
u16 g_vbl_count;

/* Double-buffering & ISR shared state (lives in always-resident $0020-$1EFF!) */
static u8  g_back_buf;
static u8  g_back_bank;
static u8  g_draw_bank;
static u8  g_last_art_id;
static u16 g_ui_base_y;

u8  g_isr_layout;
u8  g_isr_stage;
u8  g_isr_flip;
u16 g_isr_voff;
u8  g_isr_next_lay;

u8 g_pal_top[16];
u8 g_pal_bot[16];
u8 g_next_pal_top[16];
u8 g_next_pal_bot[16];
static u8 g_map_pal[16];

/* Sundial 16-color GIME palette */
static const u8 SUNDIAL_PAL[16] = {
    0x01, 0x08, 0x09, 0x0B, 0x1B, 0x1F, 0x3F, 0x20,
    0x24, 0x26, 0x34, 0x36, 0x3E, 0x3F, 0x24, 0x12
};

/* KALYRIA.C3X directory & lazy 512KB RAM cache state */
#define MAX_C3X 28
typedef struct {
    u16 id;
    u16 w;
    u16 h;
    u8  flags;
    u8  split_y;
    u32 off;
    u32 len;
} C3xEntry;

static u16      g_c3x_start_lba;
static u8       g_c3x_count;
static C3xEntry g_c3x_dir[MAX_C3X];
static u8       g_c3x_cached[MAX_C3X];
static u8       g_c3x_bank[MAX_C3X];      /* allocated first bank in $08..$26 */
static u8       g_c3x_next_bank;
static u8       g_map_decoded;

/* Hardware MMU 24KB Overlay Dispatcher ($4000-$9FFF) */
OvArgs g_ov;
static u8 g_cur_ov;
static const u8 OV_FIRST_BANK[4] = { 0x27, 0x2A, 0x2D, 0x3A };

u16 ov_call(u8 ov_id, u8 fn_id) {
    u8 prev = g_cur_ov;
    u8 b = OV_FIRST_BANK[ov_id];
    u16 res;
    g_cur_ov = ov_id;
    REG8(0xFFA2) = b;
    REG8(0xFFA3) = (u8)(b + 1);
    REG8(0xFFA4) = (u8)(b + 2);
    res = ((u16 (*)(u8))0x4000)(fn_id);
    g_cur_ov = prev;
    if (prev < 4) {
        u8 pb = OV_FIRST_BANK[prev];
        REG8(0xFFA2) = pb;
        REG8(0xFFA3) = (u8)(pb + 1);
        REG8(0xFFA4) = (u8)(pb + 2);
    }
    return res;
}

/* Scratch 256-byte sector buffer */
u8 g_sec_buf[256];

/* QA Playscript buffer (loaded from Drive 1 Track 34 Sector 1 if "K3QA" present) */
static u8  g_qa_load_slot;
static u8  g_script_buf[256];
static u16 g_script_len;
static u16 g_script_pos;

/* Keyboard previous state (8 columns x 7 rows) for clean edge debounce */
static u8 g_kbd_prev[8];

/* ---- Precomputed 4x16 2-bpp lookup table (ZERO multiplies in draw_char_640!) ---- */
static const u8 NIB2B[4][16] = {
    { 0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00 },
    { 0x00,0x01,0x04,0x05,0x10,0x11,0x14,0x15,0x40,0x41,0x44,0x45,0x50,0x51,0x54,0x55 },
    { 0x00,0x02,0x08,0x0A,0x20,0x22,0x28,0x2A,0x80,0x82,0x88,0x8A,0xA0,0xA2,0xA8,0xAA },
    { 0x00,0x03,0x0C,0x0F,0x30,0x33,0x3C,0x3F,0xC0,0xC3,0xCC,0xCF,0xF0,0xF3,0xFC,0xFF }
};

/* ---- Fast 6809 Stack-Blasting & Memory Primitives ---- */

static void blast_zero_8k(u8 bank) {
    MMU_WIN_A = bank;
    asm {
        PSHS    U,Y,X,D
        LDU     #$4000
        LDD     #$0000
        LDX     #$0000
        LDY     #$0000
@bz1    PSHU    Y,X,D
        PSHU    Y,X,D
        PSHU    Y,X,D
        PSHU    Y,X,D
        CMPU    #$2018
        BHS     @bz1
@bz2    STD     ,--U
        CMPU    #$2000
        BHI     @bz2
        PULS    D,X,Y,U
    }
}

static void blast_copy_8k(u8 src_bank, u8 dst_bank) {
    u8 saved_b = MMU_WIN_B;
    MMU_WIN_A = src_bank;
    MMU_WIN_B = dst_bank;
    asm {
        PSHS    U,Y,X,D
        LDX     #$2000
        LDY     #$4000
@bc1    LDD     ,X++
        STD     ,Y++
        LDD     ,X++
        STD     ,Y++
        LDD     ,X++
        STD     ,Y++
        LDD     ,X++
        STD     ,Y++
        CMPX    #$4000
        BNE     @bc1
        PULS    D,X,Y,U
    }
    MMU_WIN_B = saved_b;
}

void c3_draw_to_front(u8 en) {
    if (en) g_draw_bank = (g_back_buf == 0) ? BANK_VRAM_B : BANK_VRAM_A;
    else    g_draw_bank = g_back_bank;
}

void c3_copy_front_to_back(void) {
    u8 src = (g_back_buf == 0) ? BANK_VRAM_B : BANK_VRAM_A;
    u8 dst = g_back_bank;
    u8 i;
    for (i = 0; i < 5; ++i) {
        blast_copy_8k((u8)(src + i), (u8)(dst + i));
    }
}

void c3_copy_art_front_to_back(void) {
    u8 src = (g_back_buf == 0) ? BANK_VRAM_B : BANK_VRAM_A;
    u8 dst = g_back_bank;
    blast_copy_8k(src, dst);
    blast_copy_8k((u8)(src + 1), (u8)(dst + 1));
    blast_copy_8k((u8)(src + 2), (u8)(dst + 2));
}

/* ---- Native RS-DOS WD1793 FDC Driver (Drive 0 = 720K DS/DD, Drive 1 = 160K SS/DD) ---- */

static u8 g_fdc_cur_trk[2];

static void fdc_delay(void) {
    asm {
        LDB     #6
@fd1    DECB
        BNE     @fd1
    }
}

static void fdc_wait(void) {
    fdc_delay();
    while (REG8(0xFF48) & 0x01) { }
}

static void fdc_select(u8 drv, u8 side) {
    u8 v = (drv == 0) ? 0x29 : 0x2A; /* Motor ON + Double Density + Drive 0/1 */
    if (side) v |= 0x40;
    REG8(0xFF40) = v;
}

static void fdc_motor_off(void) {
    REG8(0xFF40) = 0x00;
}

static void fdc_seek(u8 drv, u8 cyl, u8 side) {
    fdc_select(drv, side);
    if (g_fdc_cur_trk[drv] == 0xFF) {
        REG8(0xFF48) = 0xD0; /* Force interrupt */
        fdc_delay();
        REG8(0xFF48) = 0x00; /* Restore track 0 */
        fdc_wait();
        g_fdc_cur_trk[drv] = 0;
    }
    REG8(0xFF49) = g_fdc_cur_trk[drv];
    if (g_fdc_cur_trk[drv] != cyl) {
        REG8(0xFF4B) = cyl;
        REG8(0xFF48) = 0x18; /* Seek */
        fdc_wait();
        g_fdc_cur_trk[drv] = cyl;
    }
}

static u8 fdc_read_lba(u8 drv, u16 lba, u8 *dst) {
    u8 cyl, side, sec;
    if (drv == 0) {
        /* 720KB DS/DD: 36 sectors/cylinder (2 sides x 18 sec) */
        cyl  = (u8)(lba / 36);
        sec  = (u8)(lba % 36);
        side = (sec >= 18) ? 1 : 0;
        sec  = (u8)((sec % 18) + 1);
    } else {
        /* 160KB SS/DD: 18 sectors/track, side 0 */
        cyl  = (u8)(lba / 18);
        side = 0;
        sec  = (u8)((lba % 18) + 1);
    }
    /* Mask FIRQ during FDC byte transfer so we never miss a DRQ! */
    asm { ORCC #$40 }
    fdc_seek(drv, cyl, side);
    REG8(0xFF4A) = sec;
    REG8(0xFF48) = 0x80; /* Read Sector */
    fdc_delay();
    asm {
        LDX     dst
@frw    LDA     $FF48
        BITA    #$02
        BNE     @frb
        BITA    #$01
        BNE     @frw
        BRA     @frd
@frb    LDA     $FF4B
        STA     ,X+
        BRA     @frw
@frd
    }
    u8 st = REG8(0xFF48);
    asm { ANDCC #$BF }
    return (u8)((st & 0x1C) == 0);
}

static u8 fdc_write_lba(u8 drv, u16 lba, const u8 *src) {
    u8 cyl = (u8)(lba / 18);
    u8 sec = (u8)((lba % 18) + 1);
    asm { ORCC #$40 }
    fdc_seek(drv, cyl, 0);
    REG8(0xFF4A) = sec;
    REG8(0xFF48) = 0xA0; /* Write Sector */
    fdc_delay();
    asm {
        LDX     src
@fww    LDA     $FF48
        BITA    #$02
        BNE     @fwb
        BITA    #$01
        BNE     @fww
        BRA     @fwd
@fwb    LDA     ,X+
        STA     $FF4B
        BRA     @fww
@fwd
    }
    u8 st = REG8(0xFF48);
    fdc_motor_off();
    asm { ANDCC #$BF }
    return (u8)((st & 0x5C) == 0);
}

/* ---- GIME 225-Line HSYNC Timer FIRQ Raster-Split Handler ---- */

static asm void gime_firq_isr(void) {
    asm {
        PSHS    A,B,X,Y
        LDA     $FF93           ; Read & acknowledge GIME FIRQ source
        BITA    #$08            ; VBORD (end of active scanline 224)?
        LBNE    isr_on_vbord

        ; HSYNC Timer fired! Dispatch by layout & stage
        LDA     _g_isr_layout
        CMPA    #2
        LBEQ    isr_page_tmr
        CMPA    #1
        LBEQ    isr_map_tmr

        ; ---- LAYOUT_ART (0): S0=Y56 palBot, S1=Y112 640px+Bar, S2=Y121 Night, S3=Y213 Bar ----
        LDA     _g_isr_stage
        BEQ     isr_art_s0
        CMPA    #1
        BEQ     isr_art_s1
        CMPA    #2
        BEQ     isr_art_s2

        ; S3 (Y=213): Royal Navy footer bar
        LDA     #$08
        STA     $FFB0
        CLR     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_art_s0:
        ; Y=56: Swap to bottom 16-color palette (32 colors per fresco!)
        LDX     #_g_pal_bot
        LDY     #$FFB0
isr_apb LDD     ,X++
        STD     ,Y++
        CMPY    #$FFC0
        BNE     isr_apb
        LDA     #1
        STA     _g_isr_stage
        LDA     #53             ; +55 lines -> Y=111/112 (cleanly on bottom fresco rule!)
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_art_s1:
        ; Y=112: Mid-frame switch to 640x225x4 (80-col UI) + Royal Navy bar!
        LDA     #$7D
        STA     $FF99
        LDA     #$08            ; 0 = Royal Navy
        STA     $FFB0
        LDA     #$3F            ; 1 = Sunlit Ivory
        STA     $FFB1
        LDA     #$36            ; 2 = Classical Gold
        STA     $FFB2
        LDA     #$1F            ; 3 = Bright Aqua
        STA     $FFB3
        LDA     #2
        STA     _g_isr_stage
        LDA     #6              ; +8 lines -> Y=120/121 (cleanly on Gold divider rule!)
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_art_s2:
        ; Y=121: Deep Aegean Night UI body
        LDA     #$01
        STA     $FFB0
        LDA     #3
        STA     _g_isr_stage
        LDA     #91             ; +93 lines -> Y=213 (on bottom Gold rule!)
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_map_tmr:
        ; ---- LAYOUT_MAP (1): S0=Y160 640px+Bar, S1=Y169 Night, S2=Y213 Bar ----
        LDA     _g_isr_stage
        BEQ     isr_map_s0
        CMPA    #1
        BEQ     isr_map_s1
        LDA     #$08
        STA     $FFB0
        CLR     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_map_s0:
        LDA     #$7D
        STA     $FF99
        LDA     #$08
        STA     $FFB0
        LDA     #$3F
        STA     $FFB1
        LDA     #$36
        STA     $FFB2
        LDA     #$1F
        STA     $FFB3
        LDA     #1
        STA     _g_isr_stage
        LDA     #7              ; +9 lines -> Y=169
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_map_s1:
        LDA     #$01
        STA     $FFB0
        LDA     #2
        STA     _g_isr_stage
        LDA     #42             ; +44 lines -> Y=213
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_page_tmr:
        ; ---- LAYOUT_PAGE (2): S0=Y9 Night, S1=Y213 Bar ----
        LDA     _g_isr_stage
        BNE     isr_page_s1
        LDA     #$01
        STA     $FFB0
        LDA     #1
        STA     _g_isr_stage
        LDA     #203            ; +205 lines -> Y=213 (cleanly on bottom Gold rule!)
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_page_s1:
        LDA     #$08
        STA     $FFB0
        CLR     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_on_vbord:
        ; Increment 60Hz VBL counter
        LDD     _g_vbl_count
        ADDD    #1
        STD     _g_vbl_count

        ; Atomic Hardware Double-Buffer Flip + Palette/Layout commit on VSYNC!
        TST     _g_isr_flip
        BEQ     isr_no_flip
        CLR     _g_isr_flip
        LDD     _g_isr_voff
        STD     $FF9D           ; Flip GIME video base address atomically!
        LDA     _g_isr_next_lay
        STA     _g_isr_layout
        LDX     #_g_next_pal_top
        LDY     #_g_pal_top
isr_cp1 LDD     ,X++
        STD     ,Y++
        CMPY    #_g_pal_top+16
        BNE     isr_cp1
        LDX     #_g_next_pal_bot
        LDY     #_g_pal_bot
isr_cp2 LDD     ,X++
        STD     ,Y++
        CMPY    #_g_pal_bot+16
        BNE     isr_cp2
isr_no_flip:
        CLR     _g_isr_stage
        LDA     _g_isr_layout
        CMPA    #2
        BEQ     isr_vb_page

        ; LAYOUT_ART (0) or LAYOUT_MAP (1): Start top of frame in 320x225x16 + g_pal_top
        LDA     #$7E
        STA     $FF99
        LDX     #_g_pal_top
        LDY     #$FFB0
isr_vpt LDD     ,X++
        STD     ,Y++
        CMPY    #$FFC0
        BNE     isr_vpt

        LDA     _g_isr_layout
        CMPA    #1
        BEQ     isr_vb_map
        ; LAYOUT_ART: 33 blank/border + 56 = 89 lines to Y=56
        LDA     #89
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_vb_map:
        ; LAYOUT_MAP: 33 + 160 = 193 lines to Y=160
        LDA     #193
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI

isr_vb_page:
        ; LAYOUT_PAGE: Full 640x225x4 starting with Royal Navy status bar
        LDA     #$7D
        STA     $FF99
        LDA     #$08
        STA     $FFB0
        LDA     #$3F
        STA     $FFB1
        LDA     #$36
        STA     $FFB2
        LDA     #$1F
        STA     $FFB3
        LDA     #42             ; 33 + 9 = 42 lines to Y=9
        STA     $FF95
        CLR     $FF94
        PULS    A,B,X,Y
        RTI
    }
}

/* ---- C3X Directory Loader & Lazy 512K RAM Cache ---- */

static void c3x_load_dir(void) {
    u8 hdr[256];
    u8 i;
    g_c3x_start_lba = REG16(0x1FF8);
    g_c3x_count = 0;
    for (i = 0; i < MAX_C3X; ++i) g_c3x_cached[i] = 0;
    if (g_c3x_start_lba == 0) return;

    if (!fdc_read_lba(0, g_c3x_start_lba, hdr)) return;
    if (hdr[0] != 'K' || hdr[1] != 'C' || hdr[2] != '3' || hdr[3] != 'X') return;
    u16 cnt = ((u16)hdr[6] << 8) | hdr[7];
    if (cnt > MAX_C3X) cnt = MAX_C3X;

    /* Directory starts at byte 8 (16 bytes per entry, spans LBA+0 and LBA+1) */
    u16 pos = 8;
    u16 cur_lba = g_c3x_start_lba;
    for (i = 0; i < (u8)cnt; ++i) {
        u8 rec[16];
        u8 k;
        for (k = 0; k < 16; ++k) {
            if (pos >= 256) {
                cur_lba++;
                fdc_read_lba(0, cur_lba, hdr);
                pos = 0;
            }
            rec[k] = hdr[pos++];
        }
        g_c3x_dir[i].id      = ((u16)rec[0] << 8) | rec[1];
        g_c3x_dir[i].w       = ((u16)rec[2] << 8) | rec[3];
        g_c3x_dir[i].h       = ((u16)rec[4] << 8) | rec[5];
        g_c3x_dir[i].flags   = rec[6];
        g_c3x_dir[i].split_y = rec[7];
        g_c3x_dir[i].off     = ((u32)rec[8]  << 24) | ((u32)rec[9]  << 16) |
                               ((u32)rec[10] << 8)  | (u32)rec[11];
        g_c3x_dir[i].len     = ((u32)rec[12] << 24) | ((u32)rec[13] << 16) |
                               ((u32)rec[14] << 8)  | (u32)rec[15];
        g_c3x_count++;
    }
    fdc_motor_off();
}

static s8 c3x_find(u8 id) {
    u8 i;
    for (i = 0; i < g_c3x_count; ++i) {
        if ((u8)g_c3x_dir[i].id == id) return (s8)i;
    }
    return -1;
}

/* Stream an entry from Drive 0 into our dynamic 248KB RAM pool ($08..$26).
 * Entry byte 0 sits at bank g_c3x_bank[idx], offset (start_off & 0xFF). */
static void c3x_ensure_cached(u8 idx) {
    u8 i;
    if (g_c3x_cached[idx]) return;
    u32 start_off = g_c3x_dir[idx].off;
    u32 end_off   = start_off + g_c3x_dir[idx].len;
    u16 first_sec = (u16)(start_off >> 8);
    u16 last_sec  = (u16)((end_off - 1) >> 8);
    u16 nsec      = (u16)(last_sec - first_sec + 1);
    u8  nbanks    = (u8)((nsec + 31) >> 5);
    if ((u8)(g_c3x_next_bank + nbanks) > BANK_C3X_END) {
        /* Pool full (visited >24 frescoes): reset ring and reuse cleanly */
        for (i = 0; i < MAX_C3X; ++i) g_c3x_cached[i] = 0;
        g_c3x_next_bank = BANK_C3X_BASE;
    }
    u8 base = g_c3x_next_bank;
    /* Show non-intrusive floppy loading status in the visible footer bar on cache miss! */
    c3_draw_to_front(1);
    ui_fill_rect(0, (s16)(c3_ui_height() - 11), UI_W - 1, (s16)(c3_ui_height() - 1), COL_BG);
    ui_text_center((s16)(c3_ui_height() - 9), "Loading chronicle art from Drive 0...", COL_GOLD);
    c3_draw_to_front(0);
    u16 rel;
    for (rel = 0; rel < nsec; ++rel) {
        u8 bank = (u8)(base + (u8)(rel >> 5));
        u16 off = (u16)((rel & 31) << 8);
        MMU_WIN_A = bank;
        fdc_read_lba(0, (u16)(g_c3x_start_lba + first_sec + rel), (u8 *)(0x2000 + off));
    }
    fdc_motor_off();
    g_c3x_bank[idx] = base;
    g_c3x_cached[idx] = 1;
    g_c3x_next_bank = (u8)(base + nbanks);
}

/* Read 1 byte from a cached entry starting at base_bank + rel_pos */
static u8 c3x_read_byte(u8 base_bank, u16 rel_pos) {
    MMU_WIN_A = (u8)(base_bank + (u8)(rel_pos >> 13));
    return *((u8 *)(0x2000 + (u16)(rel_pos & 0x1FFF)));
}

/* Decode PackBits RLE from 512K RAM cache (Win A) straight into destination banks (Win B, saved/restored!) */
static void decode_packbits_to_banks(u8 src_base_bank, u16 src_pos, u16 src_end, u8 dst_base_bank, u16 total_bytes) {
    u8 saved_b = MMU_WIN_B;
    u8 cur_sbank = 0xFF, cur_dbank = 0xFF;
    u16 dpos = 0;
    while (dpos < total_bytes && src_pos < src_end) {
        u8 sb = (u8)(src_base_bank + (u8)(src_pos >> 13));
        if (sb != cur_sbank) { MMU_WIN_A = sb; cur_sbank = sb; }
        u8 cmd = *((u8 *)(0x2000 + (u16)(src_pos & 0x1FFF)));
        src_pos++;
        if (cmd & 0x80) {
            u16 cnt = (u16)(cmd & 0x7F) + 2;
            if (src_pos >= src_end) break;
            sb = (u8)(src_base_bank + (u8)(src_pos >> 13));
            if (sb != cur_sbank) { MMU_WIN_A = sb; cur_sbank = sb; }
            u8 val = *((u8 *)(0x2000 + (u16)(src_pos & 0x1FFF)));
            src_pos++;
            while (cnt && dpos < total_bytes) {
                u8 db = (u8)(dst_base_bank + (u8)(dpos >> 13));
                if (db != cur_dbank) { MMU_WIN_B = db; cur_dbank = db; }
                u16 boff = (u16)(dpos & 0x1FFF);
                u16 chunk = (u16)(0x2000 - boff);
                if (chunk > cnt) chunk = cnt;
                if (dpos + chunk > total_bytes) chunk = (u16)(total_bytes - dpos);
                u8 *dp = (u8 *)(0x4000 + boff);
                u16 k = chunk;
                while (k--) *dp++ = val;
                dpos += chunk;
                cnt -= chunk;
            }
        } else {
            u16 cnt = (u16)cmd + 1;
            while (cnt && dpos < total_bytes && src_pos < src_end) {
                sb = (u8)(src_base_bank + (u8)(src_pos >> 13));
                if (sb != cur_sbank) { MMU_WIN_A = sb; cur_sbank = sb; }
                u8 db = (u8)(dst_base_bank + (u8)(dpos >> 13));
                if (db != cur_dbank) { MMU_WIN_B = db; cur_dbank = db; }
                u16 soff = (u16)(src_pos & 0x1FFF);
                u16 boff = (u16)(dpos & 0x1FFF);
                u16 chunk = cnt;
                if (chunk > (u16)(0x2000 - soff)) chunk = (u16)(0x2000 - soff);
                if (chunk > (u16)(0x2000 - boff)) chunk = (u16)(0x2000 - boff);
                if (dpos + chunk > total_bytes) chunk = (u16)(total_bytes - dpos);
                u8 *sp = (u8 *)(0x2000 + soff);
                u8 *dp = (u8 *)(0x4000 + boff);
                u16 k = chunk;
                while (k--) *dp++ = *sp++;
                src_pos += chunk;
                dpos += chunk;
                cnt -= chunk;
            }
        }
    }
    MMU_WIN_B = saved_b;
}

/* ---- QA Playscript Check on Drive 1 Track 34 Sector 1 (LBA 612) ---- */

/* Drive 1 raw sector read/write into shared g_sec_buf (used by QA, slots & Chronicle Log) */
u8 c3_d1_sec(u16 lba, u8 wr) {
    u8 ok = wr ? fdc_write_lba(1, lba, g_sec_buf) : fdc_read_lba(1, lba, g_sec_buf);
    fdc_motor_off();
    return ok;
}

static void load_qa_script(void) {
    u8 i;
    g_script_active = 0;
    g_script_len = 0;
    g_script_pos = 0;
    g_qa_load_slot = 0;
    if (!c3_d1_sec(612, 0)) return;
    if (g_sec_buf[0] != 'K' || g_sec_buf[1] != '3' || g_sec_buf[2] != 'Q' || g_sec_buf[3] != 'A')
        return;
    g_qa_load_slot = g_sec_buf[4];
    for (i = 5; i < 255; ++i) {
        if (g_sec_buf[i] == 0) break;
        g_script_buf[g_script_len++] = g_sec_buf[i];
    }
    if (g_script_len > 0) {
        g_script_active = 1;
        g_snd_mode = SND_NONE; /* Mute during automated QA */
    }
}

u8 c3_has_qa_script(u8 *load_slot_out) {
    if (load_slot_out) *load_slot_out = g_qa_load_slot;
    return g_script_active;
}

void c3_qa_mark(const char *tag) {
    u8 i;
    if (!g_script_active) return;
    for (i = 0; i < 255; ++i) g_sec_buf[i] = 0;
    g_sec_buf[255] = 0;
    i = 0;
    while (tag[i] && i < 60) { g_sec_buf[i] = (u8)tag[i]; ++i; }
    c3_d1_sec(629, 1); /* Track 34 Sector 18 */
}

/* ---- Hardware Init & Double-Buffer Present ---- */

void c3_init(void) {
    u8 i;
    asm { ORCC #$50 }

    /* Enable 1.79 MHz CoCo 3 double speed */
    REG8(0xFFD9) = 0;

    /* Clear ONLY hidden Back Buffer B ($35..$39) so Boot ROM Loading Screen stays visible on Buffer A! */
    for (i = 0; i < 5; ++i) {
        blast_zero_8k((u8)(BANK_VRAM_B + i));
    }

    for (i = 0; i < 16; ++i) {
        g_pal_top[i] = SUNDIAL_PAL[i];
        g_pal_bot[i] = SUNDIAL_PAL[i];
        g_next_pal_top[i] = SUNDIAL_PAL[i];
        g_next_pal_bot[i] = SUNDIAL_PAL[i];
        g_map_pal[i] = SUNDIAL_PAL[i];
    }
    for (i = 0; i < 8; ++i) g_kbd_prev[i] = 0x7F;

    /* Set up GIME 225-line video mode, showing Buffer A while drawing to Buffer B */
    g_layout = LAYOUT_ART;
    g_isr_layout = LAYOUT_ART;
    g_isr_next_lay = LAYOUT_ART;
    g_ui_base_y = 112;
    /* Configure MC6821 PIA0 (Keyboard) & PIA1 (6-bit DAC) DDRs cleanly! */
    REG8(0xFF01) = 0x00; REG8(0xFF00) = 0x00; /* PIA0 DDRA = inputs (kbd rows) */
    REG8(0xFF03) = 0x00; REG8(0xFF02) = 0xFF; /* PIA0 DDRB = outputs (kbd cols) */
    REG8(0xFF21) = 0x00; REG8(0xFF20) = 0xFC; /* PIA1 DDRA = 6-bit DAC outputs */
    REG8(0xFF23) = 0x00; REG8(0xFF22) = 0xFA; /* PIA1 DDRB = outputs */
    REG8(0xFF01) = 0x34; REG8(0xFF03) = 0x34; /* Select PDR, interrupts off, mux=DAC */
    REG8(0xFF21) = 0x34; REG8(0xFF23) = 0x34; /* Select PDR, audio mux OFF (silent) */
    REG8(0xFF02) = 0xFF;                      /* All keyboard columns idle high */
    REG8(0xFF20) = 0x80;                      /* DAC midpoint */
    for (i = 0; i < 8; ++i) g_kbd_prev[i] = 0x7F;

    /* Keep Boot ROM 640x225 Loading Screen visible (LAYOUT_PAGE) on Buffer A while drawing Title to Buffer B! */
    g_layout = LAYOUT_PAGE;
    g_snd_mode = SND_DAC;
    g_script_active = 0;
    g_ui_base_y = 0;
    g_isr_layout = LAYOUT_PAGE;
    g_isr_stage = 0;
    g_isr_next_lay = LAYOUT_PAGE;
    g_c3x_next_bank = BANK_C3X_BASE;
    g_map_decoded = 0;
    g_cur_ov = 0xFF;
    g_fdc_cur_trk[0] = 0xFF;
    g_fdc_cur_trk[1] = 0xFF;
    g_back_buf = 1;
    g_back_bank = BANK_VRAM_B;
    g_draw_bank = BANK_VRAM_B;
    g_last_art_id = 0xFF;
    g_isr_voff = VOFF_BUF_A;
    g_isr_flip = 0;
    g_vbl_count = 0;

    REG8(0xFF98) = 0x80;        /* Bitmap Graphics, 60Hz, 1 line/row */
    REG8(0xFF99) = 0x7D;        /* 225 lines, 160 BPR, 640px 4-color (matches Boot ROM Loading Screen!) */
    REG8(0xFF9A) = 0x01;        /* Aegean Night border */
    REG8(0xFF9C) = 0x00;        /* VSC = 0 */
    REG8(0xFF9F) = 0x00;        /* HOFF = 0 */
    REG16(0xFF9D) = VOFF_BUF_A; /* Keep Boot ROM Loading Screen on Buffer A until Title presents! */

    /* Install FIRQ vector into Low RAM indirect slot $1FFC (jumped to by ROM $FFE0!) */
    REG16(0x1FFC) = (u16)gime_firq_isr;

    /* Load C3X directory from Drive 0 & optional QA script from Drive 1 (with FIRQ still off) */
    c3x_load_dir();
    load_qa_script();

    /* Enable GIME FIRQ (VBORD $08 + TMR $20 = $28) + HSYNC timer clock (INIT1=0) + MC2 (SCS FDC!) */
    REG8(0xFF91) = 0x00;
    REG8(0xFF90) = 0x5E;        /* CoCo 3, MMUEN=1, FEN=1 (FIRQ!), MC3=1, MC2=1 (SCS!), MC1=1 */
    REG8(0xFF93) = 0x28;        /* TMR + VBORD FIRQ */
    (void)REG8(0xFF93);         /* Clear pending */
    asm { ANDCC #$BF }          /* Unmask 6809 FIRQ (leave IRQ masked!) */

    c3_delay_vbls(2);
}

void c3_set_layout(u8 lay) {
    g_layout = lay;
    if (lay == LAYOUT_MAP)       { g_ui_base_y = 160; g_last_art_id = 0xFF; }
    else if (lay == LAYOUT_PAGE) { g_ui_base_y = 0;   g_last_art_id = 0xFF; }
    else                         g_ui_base_y = 112;
}

u16 c3_ui_height(void) {
    if (g_layout == LAYOUT_MAP)  return UI_H_MAP;
    if (g_layout == LAYOUT_PAGE) return UI_H_PAGE;
    return UI_H_ART;
}

/* Atomically present the back buffer on the next VSYNC & swap front/back buffers! */
void c3_present(void) {
    u16 cur_vbl = g_vbl_count;
    g_isr_voff = (g_back_buf == 0) ? VOFF_BUF_A : VOFF_BUF_B;
    g_isr_next_lay = g_layout;
    g_isr_flip = 1;
    /* Wait for VBORD ISR to commit the flip cleanly */
    while (g_isr_flip && (u16)(g_vbl_count - cur_vbl) < 4) { }
    /* Swap back buffer */
    g_back_buf ^= 1;
    g_back_bank = (g_back_buf == 0) ? BANK_VRAM_A : BANK_VRAM_B;
    g_draw_bank = g_back_bank;
}

void c3_delay_vbls(u16 n) {
    u16 start = g_vbl_count;
    while ((u16)(g_vbl_count - start) < n) { }
}

/* ---- 320px 4-bpp Art & Dynamic Map Rendering (into Back Buffer!) ---- */

void c3_draw_art(u8 id) {
    s8 idx;
    u8 i;
    if (g_layout == LAYOUT_ART && g_last_art_id == id) {
        /* Same fresco already on front buffer: copy 2.2 banks (~15ms) instead of re-decoding! */
        c3_copy_art_front_to_back();
        return;
    }
    idx = c3x_find(id);
    if (idx < 0) return;
    c3x_ensure_cached((u8)idx);

    u8  base = g_c3x_bank[idx];
    u16 off0 = (u16)(g_c3x_dir[idx].off & 0xFF);
    u16 end0 = (u16)(off0 + (u16)g_c3x_dir[idx].len);
    for (i = 0; i < 16; ++i) {
        g_next_pal_top[i] = c3x_read_byte(base, (u16)(off0 + i));
        g_next_pal_bot[i] = c3x_read_byte(base, (u16)(off0 + 16 + i));
    }
    u16 raw_bytes = (u16)(g_c3x_dir[idx].h * 160);
    decode_packbits_to_banks(base, (u16)(off0 + 32), end0, g_back_bank, raw_bytes);
    g_last_art_id = id;
}

static void ensure_map_decoded(void) {
    if (g_map_decoded) return;
    s8 idx = c3x_find(GFX_MAP);
    u8 i;
    if (idx < 0) return;
    u8 saved_next = g_c3x_next_bank;
    c3x_ensure_cached((u8)idx);
    u8  base = g_c3x_bank[idx];
    u16 off0 = (u16)(g_c3x_dir[idx].off & 0xFF);
    u16 end0 = (u16)(off0 + (u16)g_c3x_dir[idx].len);
    for (i = 0; i < 16; ++i) g_map_pal[i] = c3x_read_byte(base, (u16)(off0 + i));
    decode_packbits_to_banks(base, (u16)(off0 + 32), end0, BANK_MAP_BASE, 51200u);
    /* Reclaim map's compressed RLE cache banks immediately since decoded map lives in $00..$06! */
    if (g_c3x_next_bank > saved_next) {
        g_c3x_next_bank = saved_next;
        g_c3x_cached[idx] = 0;
    }
    g_map_decoded = 1;
}

/* Globals for 6809 asm map converter (safe across PSHS U,Y,X,D!) */
u16 g_mc_lut;
u16 g_mc_dst;
u16 g_mc_end;

void c3_draw_dynamic_map(const u8 *prov_owner, const u8 *nat_col) {
    /* 104-byte combined LUT: [0..39]=hi nibble, [64..103]=lo nibble (ORB #$40 in 6809 asm!) */
    u8 lut[104];
    u8 i;
    ensure_map_decoded();
    if (!g_map_decoded) return;

    for (i = 0; i < 31; ++i) {
        u8 c = nat_col[prov_owner[i]];
        lut[i]      = (u8)(c << 4);
        lut[64 + i] = c & 0x0F;
    }
    lut[MAP_SEA]     = 0x00; lut[64 + MAP_SEA]     = 0;
    lut[MAP_SHALLOW] = 0x10; lut[64 + MAP_SHALLOW] = 1;
    lut[MAP_GRID]    = 0x20; lut[64 + MAP_GRID]    = 2;
    lut[MAP_RIVER]   = 0x30; lut[64 + MAP_RIVER]   = 3;
    lut[MAP_BORDER]  = 0x40; lut[64 + MAP_BORDER]  = 4;
    lut[MAP_MTN]     = 0x50; lut[64 + MAP_MTN]     = 5;
    lut[MAP_FRAME]   = 0x60; lut[64 + MAP_FRAME]   = 6;
    lut[MAP_STIPPLE] = 0x40; lut[64 + MAP_STIPPLE] = 4;
    lut[39]          = 0x40; lut[64 + 39]          = 4;

    /* Blazing 6809 asm converter: 6 x 4096B + 1 x 1024B = 25,600B with ZERO inner bank checks! */
    u8 saved_b = MMU_WIN_B;
    u8 sb;
    g_mc_lut = (u16)lut;
    for (sb = 0; sb < 7; ++sb) {
        g_mc_dst = (sb & 1) ? 0x5000u : 0x4000u;
        g_mc_end = (sb < 6) ? 0x4000u : 0x2800u;
        MMU_WIN_A = (u8)(BANK_MAP_BASE + sb);
        MMU_WIN_B = (u8)(g_back_bank + (sb >> 1));
        asm {
            PSHS    U,Y,X,D
            LDX     _g_mc_lut
            LDU     #$2000
            LDY     _g_mc_dst
@mconv      LDB     ,U+
            LDA     B,X
            LDB     ,U+
            ORB     #$40
            ORA     B,X
            STA     ,Y+
            LDB     ,U+
            LDA     B,X
            LDB     ,U+
            ORB     #$40
            ORA     B,X
            STA     ,Y+
            CMPU    _g_mc_end
            BLO     @mconv
            PULS    D,X,Y,U
        }
    }
    MMU_WIN_B = saved_b;
    g_last_art_id = 0xFF;
    for (i = 0; i < 16; ++i) {
        g_next_pal_top[i] = g_map_pal[i];
        g_next_pal_bot[i] = g_map_pal[i];
    }
}

/* Map a VRAM byte offset into Window A ($2000-$3FFF) ONLY (never touches Overlay Win B!) */
static u8 *map_vram_ptr(u16 byte_off) {
    MMU_WIN_A = (u8)(g_draw_bank + (u8)(byte_off >> 13));
    return (u8 *)(0x2000 + (u16)(byte_off & 0x1FFF));
}

void c3_art_pixel(s16 x, s16 y, u8 col) {
    if (x < 0 || x >= 320 || y < 0 || y >= 160) return;
    u8 *p = map_vram_ptr((u16)((u16)y * 160u + (u16)(x >> 1)));
    if (x & 1) *p = (u8)((*p & 0xF0) | (col & 0x0F));
    else       *p = (u8)((*p & 0x0F) | ((col & 0x0F) << 4));
}

void c3_art_fill_rect(s16 x0, s16 y0, s16 x1, s16 y1, u8 col) {
    if (x0 < 0) x0 = 0; if (y0 < 0) y0 = 0;
    if (x1 > 319) x1 = 319; if (y1 > 159) y1 = 159;
    if (x1 < x0 || y1 < y0) return;
    u8 pair = (u8)(((col & 0x0F) << 4) | (col & 0x0F));
    s16 y;
    for (y = y0; y <= y1; ++y) {
        u16 row_off = (u16)((u16)y * 160u);
        s16 x = x0;
        if (x & 1) {
            u8 *p = map_vram_ptr((u16)(row_off + (u16)(x >> 1)));
            *p = (u8)((*p & 0xF0) | (col & 0x0F));
            x++;
        }
        while (x + 1 <= x1) {
            *map_vram_ptr((u16)(row_off + (u16)(x >> 1))) = pair;
            x += 2;
        }
        if (x <= x1) {
            u8 *p = map_vram_ptr((u16)(row_off + (u16)(x >> 1)));
            *p = (u8)((*p & 0x0F) | ((col & 0x0F) << 4));
        }
    }
}

void c3_art_line(s16 x0, s16 y0, s16 x1, s16 y1, u8 col) {
    s16 dx = (x1 >= x0) ? (x1 - x0) : (x0 - x1);
    s16 dy = -((y1 >= y0) ? (y1 - y0) : (y0 - y1));
    s16 sx = (x0 < x1) ? 1 : -1;
    s16 sy = (y0 < y1) ? 1 : -1;
    s16 err = dx + dy;
    for (;;) {
        c3_art_pixel(x0, y0, col);
        if (x0 == x1 && y0 == y1) break;
        s16 e2 = err << 1;
        if (e2 >= dy) { err += dy; x0 += sx; }
        if (e2 <= dx) { err += dx; y0 += sy; }
    }
}

void c3_art_arrow(s16 x0, s16 y0, s16 x1, s16 y1, u8 col) {
    c3_art_line(x0, y0, x1, y1, col);
    s16 dx = x1 - x0, dy = y1 - y0;
    s16 ax = (dx < 0) ? -dx : dx;
    s16 ay = (dy < 0) ? -dy : dy;
    s16 len = (ax > ay) ? ax : ay;
    if (len < 6) return;
    s16 ux = (dx * 6) / len;
    s16 uy = (dy * 6) / len;
    s16 bx = x1 - ux, by = y1 - uy;
    c3_art_line(x1, y1, bx - (uy >> 1), by + (ux >> 1), col);
    c3_art_line(x1, y1, bx + (uy >> 1), by - (ux >> 1), col);
}

void c3_art_dot(s16 cx, s16 cy, s16 r, u8 fill_col, u8 ring_col) {
    s16 dx, dy;
    s16 r2 = r * r;
    s16 r3 = (r + 1) * (r + 1);
    for (dy = -r - 1; dy <= r + 1; ++dy) {
        for (dx = -r - 1; dx <= r + 1; ++dx) {
            s16 d2 = dx * dx + dy * dy;
            if (d2 <= r2) c3_art_pixel(cx + dx, cy + dy, fill_col);
            else if (d2 <= r3) c3_art_pixel(cx + dx, cy + dy, ring_col);
        }
    }
}

void c3_art_text(s16 x, s16 y, const char *s, u8 col) {
    while (*s) {
        u8 ch = (u8)*s++;
        u8 gi = (ch >= 32 && ch <= 127) ? (u8)(ch - 32) : 0;
        u8 row;
        for (row = 0; row < 8; ++row) {
            u8 bits = C3_FONT8[gi][row];
            if (!bits) continue;
            u8 b;
            for (b = 0; b < 8; ++b) {
                if (bits & (0x80 >> b)) c3_art_pixel(x + b, y + row, col);
            }
        }
        x += 8;
    }
}

static const char *SUN_SNAMES[4] = { "SPRING", "SUMMER", "AUTUMN", "WINTER" };

void c3_draw_sundial(u8 season, s16 year_num, const char *stage_text) {
    static const s16 SX[4] = { 56, 160, 264, 160 };
    static const s16 SY[4] = { 42,  22,  42,  66 };
    u8 sky = (season == 0) ? 2 : (season == 1) ? 3 : (season == 2) ? 8 : 1;
    u8 i;
    c3_art_fill_rect(0, 0, 319, 28, sky);
    c3_art_fill_rect(0, 29, 319, 56, (u8)(sky + 1));
    c3_art_fill_rect(0, 57, 319, 78, (u8)(sky + 2));
    c3_art_fill_rect(0, 79, 319, 111, 8);
    c3_art_fill_rect(0, 79, 319, 80, 12);
    c3_art_fill_rect(0, 0, 319, 1, 12);
    c3_art_fill_rect(0, 110, 319, 111, 12);
    c3_art_dot(SX[season & 3], SY[season & 3], 7, 13, 12);
    c3_art_fill_rect(128, 66, 192, 78, 10);
    c3_art_fill_rect(136, 58, 184, 65, 12);
    c3_art_line(160, 58, 160, 44, 0);
    c3_art_line(160, 58, (s16)(160 + ((s16)season - 1) * 18), 64, 0);
    for (i = 0; i < 4; ++i)
        c3_art_text((s16)(18 + i * 76), 86, SUN_SNAMES[i], (i == season) ? 6 : 11);
    (void)year_num;
    if (stage_text && stage_text[0]) {
        u16 len = 0; while (stage_text[len]) len++;
        s16 tx = (s16)(160 - (s16)(len * 4));
        if (tx < 8) tx = 8;
        c3_art_text(tx, 98, stage_text, 12);
    }
    g_last_art_id = 0xFF;
    for (i = 0; i < 16; ++i) {
        g_next_pal_top[i] = SUNDIAL_PAL[i];
        g_next_pal_bot[i] = SUNDIAL_PAL[i];
    }
}

/* ---- 640px 2-bpp 80-Column UI Primitives (4 pixels/byte, 160 bytes/row!) ---- */

static void ui_pixel(s16 x, s16 y, u8 col) {
    s16 sy = (s16)g_ui_base_y + y;
    if (x < 0 || x >= UI_W || sy < 0 || sy >= 225) return;
    u8 *p = map_vram_ptr((u16)((u16)sy * 160u + (u16)(x >> 2)));
    u8 sh = (u8)((3 - (x & 3)) << 1);
    *p = (u8)((*p & ~(0x03 << sh)) | ((col & 0x03) << sh));
}

void ui_fill_rect(s16 x0, s16 y0, s16 x1, s16 y1, u8 col) {
    u16 uh = c3_ui_height();
    if (x0 < 0) x0 = 0; if (y0 < 0) y0 = 0;
    if (x1 >= UI_W) x1 = UI_W - 1;
    if (y1 >= (s16)uh) y1 = (s16)uh - 1;
    if (x1 < x0 || y1 < y0) return;

    u8 fill4 = (u8)(col & 3);
    fill4 = (u8)(fill4 | (fill4 << 2));
    fill4 = (u8)(fill4 | (fill4 << 4));
    u16 fill16 = ((u16)fill4 << 8) | fill4;

    s16 bx0 = (x0 + 3) >> 2;
    s16 bx1 = (x1 + 1) >> 2;
    u16 row_off = (u16)((u16)(g_ui_base_y + (u16)y0) * 160u + (u16)bx0);
    s16 y;
    for (y = y0; y <= y1; ++y) {
        if (bx0 >= bx1) {
            s16 x;
            for (x = x0; x <= x1; ++x) ui_pixel(x, y, col);
        } else {
            s16 x;
            for (x = x0; x < (bx0 << 2); ++x) ui_pixel(x, y, col);
            u16 off = row_off;
            u16 rem = (u16)(bx1 - bx0);
            while (rem) {
                u16 boff = (u16)(off & 0x1FFF);
                u16 chunk = (u16)(0x2000 - boff);
                if (chunk > rem) chunk = rem;
                MMU_WIN_A = (u8)(g_draw_bank + (u8)(off >> 13));
                u8 *p = (u8 *)(0x2000 + boff);
                u16 pairs = chunk >> 1;
                if (pairs) {
                    u16 *wp = (u16 *)p;
                    while (pairs--) *wp++ = fill16;
                    p = (u8 *)wp;
                }
                if (chunk & 1) *p = fill4;
                off += chunk;
                rem -= chunk;
            }
            for (x = (bx1 << 2); x <= x1; ++x) ui_pixel(x, y, col);
        }
        row_off += 160u;
    }
}

void ui_clear(u8 bg) {
    if (bg == 0 && g_layout == LAYOUT_PAGE) {
        u8 i;
        for (i = 0; i < 5; ++i) blast_zero_8k((u8)(g_draw_bank + i));
        g_last_art_id = 0xFF;
        return;
    }
    ui_fill_rect(0, 0, UI_W - 1, (s16)c3_ui_height() - 1, bg);
}

void ui_hline(s16 x0, s16 x1, s16 y, u8 col) {
    ui_fill_rect(x0, y, x1, y, col);
}

void ui_frame_rect(s16 x0, s16 y0, s16 x1, s16 y1, u8 col) {
    s16 y;
    ui_fill_rect(x0, y0, x1, y0, col);
    ui_fill_rect(x0, y1, x1, y1, col);
    for (y = y0; y <= y1; ++y) {
        ui_pixel(x0, y, col);
        ui_pixel(x1, y, col);
    }
}

/* Zero-multiply 8x8 640px 2-bpp glyph renderer (single-bank fast path!) */
static void draw_char_640(s16 x, s16 y, u8 ch, u8 fg, u8 bg, u8 opaque) {
    u8 gi = (ch >= 32 && ch <= 127) ? (u8)(ch - 32) : 0;
    s16 sy0 = (s16)g_ui_base_y + y;
    if (sy0 < 0 || sy0 + 7 >= 225) return;
    if ((x & 3) == 0 && x >= 0 && x <= UI_W - 8) {
        const u8 *gptr = C3_FONT8[gi];
        const u8 *f_lut = NIB2B[fg & 3];
        const u8 *b_lut = NIB2B[bg & 3];
        const u8 *m_lut = NIB2B[3];
        u16 boff = (u16)((u16)sy0 * 160u + (u16)(x >> 2));
        u8 row;
        if ((u16)(boff & 0x1FFF) <= (u16)(0x2000 - 1122)) {
            /* Fast path (97% of all chars): 1 MMU write, 0 multiplies, +160 pointer step! */
            MMU_WIN_A = (u8)(g_draw_bank + (u8)(boff >> 13));
            u8 *p = (u8 *)(0x2000 + (u16)(boff & 0x1FFF));
            if (opaque) {
                for (row = 0; row < 8; ++row) {
                    u8 bits = gptr[row];
                    u8 hi = (u8)(bits >> 4);
                    u8 lo = (u8)(bits & 0x0F);
                    p[0] = (u8)(f_lut[hi] | b_lut[hi ^ 0x0F]);
                    p[1] = (u8)(f_lut[lo] | b_lut[lo ^ 0x0F]);
                    p += 160;
                }
            } else {
                for (row = 0; row < 8; ++row) {
                    u8 bits = gptr[row];
                    if (bits) {
                        u8 hi = (u8)(bits >> 4);
                        u8 lo = (u8)(bits & 0x0F);
                        if (hi) p[0] = (u8)((p[0] & ~m_lut[hi]) | f_lut[hi]);
                        if (lo) p[1] = (u8)((p[1] & ~m_lut[lo]) | f_lut[lo]);
                    }
                    p += 160;
                }
            }
        } else {
            for (row = 0; row < 8; ++row) {
                u8 bits = gptr[row];
                u8 *p = map_vram_ptr(boff);
                u8 hi = (u8)(bits >> 4);
                u8 lo = (u8)(bits & 0x0F);
                if (opaque) {
                    p[0] = (u8)(f_lut[hi] | b_lut[hi ^ 0x0F]);
                    if ((boff & 0x1FFF) == 0x1FFF) p = map_vram_ptr((u16)(boff + 1)) - 1;
                    p[1] = (u8)(f_lut[lo] | b_lut[lo ^ 0x0F]);
                } else if (bits) {
                    if (hi) p[0] = (u8)((p[0] & ~m_lut[hi]) | f_lut[hi]);
                    if (lo) {
                        if ((boff & 0x1FFF) == 0x1FFF) p = map_vram_ptr((u16)(boff + 1)) - 1;
                        p[1] = (u8)((p[1] & ~m_lut[lo]) | f_lut[lo]);
                    }
                }
                boff += 160u;
            }
        }
    } else {
        u8 row, b;
        for (row = 0; row < 8; ++row) {
            u8 bits = C3_FONT8[gi][row];
            for (b = 0; b < 8; ++b) {
                if (bits & (0x80 >> b)) ui_pixel(x + b, y + row, fg);
                else if (opaque) ui_pixel(x + b, y + row, bg);
            }
        }
    }
}

void ui_text(s16 x, s16 y, const char *s, u8 fg) {
    while (*s && x <= UI_W - 8) {
        draw_char_640(x, y, (u8)*s++, fg, 0, 0);
        x += 8;
    }
}

void ui_text_bg(s16 x, s16 y, const char *s, u8 fg, u8 bg) {
    while (*s && x <= UI_W - 8) {
        draw_char_640(x, y, (u8)*s++, fg, bg, 1);
        x += 8;
    }
}

void ui_text_center(s16 y, const char *s, u8 fg) {
    u16 len = 0;
    while (s[len]) len++;
    s16 x = (s16)(((UI_W - (s16)(len * 8)) >> 1) & ~3);
    if (x < 8) x = 8;
    ui_text(x, y, s, fg);
}

u8 ui_wrap_text(s16 x, s16 y, u8 max_cols, u8 max_rows, const char *s, u8 fg) {
    char line[80];
    u8 row = 0;
    u16 pos = 0;
    u16 len = 0;
    while (s[len]) len++;
    while (pos < len && row < max_rows) {
        while (pos < len && s[pos] == ' ') pos++;
        if (pos >= len) break;
        u16 cut = pos + max_cols;
        if (cut >= len) {
            cut = len;
        } else {
            u16 i = cut;
            while (i > pos && s[i] != ' ') i--;
            if (i > pos) cut = i;
        }
        u16 n = cut - pos;
        if (n > 78) n = 78;
        u16 k;
        for (k = 0; k < n; ++k) line[k] = s[pos + k];
        line[n] = 0;
        ui_text(x, (s16)(y + row * 9), line, fg);
        pos = cut;
        row++;
    }
    return row;
}

/* ---- Direct CoCo 3 Keyboard Matrix Scanner ($FF00/$FF02) ---- */

static const u8 KBD_MAP[7][8] = {
    { '@', 'a', 'b', 'c', 'd', 'e', 'f', 'g' },
    { 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o' },
    { 'p', 'q', 'r', 's', 't', 'u', 'v', 'w' },
    { 'x', 'y', 'z', KEY_UP, KEY_DOWN, KEY_LEFT, KEY_RIGHT, ' ' },
    { '0', '1', '2', '3', '4', '5', '6', '7' },
    { '8', '9', ':', ';', ',', '-', '.', '/' },
    { KEY_ENTER, KEY_BKSP, KEY_ESC, 0, 0, 0, 0, 0 }
};

static u8 scan_kbd_raw(void) {
    u8 col, row, shift;
    /* Check Shift key (col 7, row 6 -> bit 6) */
    REG8(0xFF02) = (u8)~0x80;
    shift = (u8)((REG8(0xFF00) & 0x40) == 0);

    for (col = 0; col < 8; ++col) {
        REG8(0xFF02) = (u8)~(1 << col);
        u8 cur = (u8)(REG8(0xFF00) & 0x7F);
        u8 pressed = (u8)((g_kbd_prev[col] & ~cur) & 0x7F);
        g_kbd_prev[col] = cur;
        if (pressed) {
            for (row = 0; row < 7; ++row) {
                if (pressed & (1 << row)) {
                    u8 ch = KBD_MAP[row][col];
                    if (ch == 0) continue;
                    if (shift && ch >= 'a' && ch <= 'z') ch = (u8)(ch - 32);
                    return ch;
                }
            }
        }
    }
    return 0;
}

u8 c3_key_pending(void) {
    if (g_script_active && g_script_pos < g_script_len) return 1;
    u8 col;
    for (col = 0; col < 8; ++col) {
        REG8(0xFF02) = (u8)~(1 << col);
        u8 cur = (u8)(REG8(0xFF00) & 0x7F);
        if ((g_kbd_prev[col] & ~cur) & 0x7F) return 1;
    }
    return 0;
}

u8 c3_poll_key(void) {
    if (g_script_active && g_script_pos < g_script_len) {
        u8 ch = g_script_buf[g_script_pos++];
        if (ch == '\\' && g_script_pos < g_script_len) {
            u8 nx = g_script_buf[g_script_pos++];
            if (nx == 'n' || nx == 'r') ch = KEY_ENTER;
            else if (nx == 'e') ch = KEY_ESC;
            else if (nx == 'u') ch = KEY_UP;
            else if (nx == 'd') ch = KEY_DOWN;
            else if (nx == 'l') ch = KEY_LEFT;
            else if (nx == 'g') ch = KEY_RIGHT;
            else if (nx == 'b') ch = KEY_BKSP;
            else if (nx == 'w') { c3_delay_vbls(20); return c3_poll_key(); }
            else ch = nx;
        } else if (ch == '@') {
            char tag[32];
            u8 ti = 0;
            while (g_script_pos < g_script_len && g_script_buf[g_script_pos] != ';') {
                if (ti < 30) tag[ti++] = (char)g_script_buf[g_script_pos];
                g_script_pos++;
            }
            if (g_script_pos < g_script_len && g_script_buf[g_script_pos] == ';') g_script_pos++;
            tag[ti] = 0;
            c3_qa_mark(tag);
            c3_delay_vbls(240);
            return c3_poll_key();
        }
        c3_delay_vbls(2);
        return ch;
    }
    return scan_kbd_raw();
}

u8 c3_wait_key(void) {
    u8 ch;
    while ((ch = c3_poll_key()) == 0) {
        c3_delay_vbls(1);
    }
    return ch;
}

/* ---- Native WD1793 FDC Save Slots on Drive 1 (SAVES.DSK, 6 slots x 8KB) ---- */
/* Slot i (0..5) lives at Drive 1 LBA = 18 + i * 32 (32 sectors = 8192 bytes per slot!)
 * Header at sector 0 of slot: "K3SV" (4B), len (2B BE), name (10B), data starts at +16 */

u8 c3_save_slot(u8 slot, const char *name, const u8 *buf, u16 len) {
    if (slot >= 6 || len > 8160u) return 0;
    u16 base_lba = (u16)(18u + (u16)slot * 32u);
    u16 rem = len;
    u16 pos = 0;
    u16 sec = 0;
    u8 i;

    /* First sector has 16-byte header + up to 240 bytes of payload */
    for (i = 0; i < 16; ++i) g_sec_buf[i] = 0;
    g_sec_buf[0] = 'K'; g_sec_buf[1] = '3'; g_sec_buf[2] = 'S'; g_sec_buf[3] = 'V';
    g_sec_buf[4] = (u8)(len >> 8);
    g_sec_buf[5] = (u8)(len & 0xFF);
    for (i = 0; i < 9 && name[i]; ++i) g_sec_buf[6 + i] = (u8)name[i];
    u16 chunk = (rem > 240u) ? 240u : rem;
    for (i = 0; i < (u8)chunk; ++i) g_sec_buf[16 + i] = buf[pos++];
    while (chunk < 240u) g_sec_buf[16 + (chunk++)] = 0;
    if (!fdc_write_lba(1, base_lba, g_sec_buf)) return 0;
    rem = (rem > 240u) ? (u16)(rem - 240u) : 0u;
    sec = 1;

    while (rem > 0 && sec < 32) {
        u16 k;
        chunk = (rem > 256u) ? 256u : rem;
        for (k = 0; k < chunk; ++k) g_sec_buf[k] = buf[pos++];
        for (k = chunk; k < 256u; ++k) g_sec_buf[k] = 0;
        if (!fdc_write_lba(1, (u16)(base_lba + sec), g_sec_buf)) { fdc_motor_off(); return 0; }
        rem -= chunk;
        sec++;
    }
    fdc_motor_off();
    return 1;
}

u8 c3_slot_info(u8 slot, char *name_out) {
    u8 i;
    if (slot >= 6) return 0;
    if (!c3_d1_sec((u16)(18u + (u16)slot * 32u), 0)) return 0;
    if (g_sec_buf[0] != 'K' || g_sec_buf[1] != '3' || g_sec_buf[2] != 'S' || g_sec_buf[3] != 'V')
        return 0;
    for (i = 0; i < 9 && g_sec_buf[6 + i]; ++i) name_out[i] = (char)g_sec_buf[6 + i];
    name_out[i] = 0;
    return 1;
}

u8 c3_load_slot(u8 slot, u8 *buf, u16 max_len, u16 *out_len) {
    if (slot >= 6) return 0;
    u16 base_lba = (u16)(18u + (u16)slot * 32u);
    if (!fdc_read_lba(1, base_lba, g_sec_buf)) { fdc_motor_off(); return 0; }
    if (g_sec_buf[0] != 'K' || g_sec_buf[1] != '3' || g_sec_buf[2] != 'S' || g_sec_buf[3] != 'V') {
        fdc_motor_off();
        return 0;
    }
    u16 len = ((u16)g_sec_buf[4] << 8) | g_sec_buf[5];
    if (len == 0 || len > max_len) { fdc_motor_off(); return 0; }
    u16 rem = len, pos = 0, sec = 1;
    u16 chunk = (rem > 240u) ? 240u : rem;
    u16 k;
    for (k = 0; k < chunk; ++k) buf[pos++] = g_sec_buf[16 + k];
    rem -= chunk;
    while (rem > 0 && sec < 32) {
        if (!fdc_read_lba(1, (u16)(base_lba + sec), g_sec_buf)) { fdc_motor_off(); return 0; }
        chunk = (rem > 256u) ? 256u : rem;
        for (k = 0; k < chunk; ++k) buf[pos++] = g_sec_buf[k];
        rem -= chunk;
        sec++;
    }
    fdc_motor_off();
    if (out_len) *out_len = len;
    return 1;
}

/* ---- CoCo 3 6-Bit DAC Classical Audio ($FF20 bits 7..2) ---- */

static void dac_tone(u16 half_period, u16 cycles) {
    if (g_snd_mode == SND_NONE) return;
    /* Route 6-bit DAC to audio out: PIA0 CRA/CRB bit3=0 (DAC mux), PIA1 CRB bit3=1 (enable) */
    REG8(0xFF01) = 0x34;
    REG8(0xFF03) = 0x34;
    REG8(0xFF23) = 0x3C;
    while (cycles--) {
        u16 d;
        REG8(0xFF20) = 0xCC;
        for (d = half_period; d; --d) { }
        REG8(0xFF20) = 0x34;
        for (d = half_period; d; --d) { }
    }
    REG8(0xFF20) = 0x80;
    REG8(0xFF23) = 0x34; /* Mute audio mux when idle so DAC is 100% silent */
}

void sfx_click(void)    { dac_tone(45, 16); }
void sfx_title(void)    { dac_tone(120, 45); dac_tone(100, 35); dac_tone(90, 35); dac_tone(80, 60); }
void sfx_new_year(void) { dac_tone(120, 35); dac_tone(80, 55); }
void sfx_battle(void)   { dac_tone(130, 35); dac_tone(130, 28); dac_tone(105, 40); dac_tone(85, 60); }
void sfx_victory(void)  { dac_tone(120, 32); dac_tone(100, 32); dac_tone(80, 40); dac_tone(60, 70); }
void sfx_defeat(void)   { dac_tone(80, 45); dac_tone(95, 45); dac_tone(110, 55); dac_tone(135, 70); }
void sfx_envoy(void)    { dac_tone(95, 35); dac_tone(75, 45); dac_tone(65, 55); }
void sfx_calamity(void) { dac_tone(115, 50); dac_tone(128, 55); dac_tone(145, 75); }
