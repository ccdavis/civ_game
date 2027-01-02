/* Kalyria: Chronicles of the Long Descent -- CoCo 3 6809 C Simulation Core
 * Fixed-point tenths (10 = 1.0) for fast, exact 6809 arithmetic with zero FP! */
#ifndef K_SIM_H
#define K_SIM_H

#include "c3_hw.h"

#define NAT_COUNT   7
#define PROV_COUNT  31
#define DOC_COUNT   7
#define REL_COUNT   7
#define NAT_NONE    255
#define DOC_NONE    255
#define MAX_CAMPS   8
#define MAX_CHRON   18
#define MAX_NOTES   8

/* Turn action bitmask (once-per-year actions) */
#define TA_WORK_COMM  0x0001
#define TA_REPAIRS    0x0002
#define TA_GRANARY    0x0004
#define TA_AGRI       0x0008
#define TA_FESTIVAL   0x0010
#define TA_DRILL      0x0020
#define TA_FORTS      0x0040
#define TA_COVERT     0x0080
#define TA_DONATE     0x0100
#define TA_TEMPLE     0x0200
#define TA_RITES      0x0400
#define TA_MISSION    0x0800

/* Campaign Objectives (matches DOS/Amiga/Atari ST incl. Subjugate & Raid by Sea!) */
#define OBJ_RAID       0
#define OBJ_CONQUER    1
#define OBJ_BESIEGE    2
#define OBJ_SUBJUGATE  3
#define OBJ_NAVAL_RAID 4

/* Battle Tactics */
#define TAC_PHALANX    0
#define TAC_FLANK_CAV  1
#define TAC_SKIRMISH   2
#define TAC_SHIELD     3
#define TAC_FEIGNED    4
#define TAC_WITHDRAW   5
#define TAC_AMBUSH     6
#define TAC_CHARIOT    7

/* Battle Terrain */
#define TER_PLAIN      0
#define TER_HILLS      1
#define TER_PASS       2
#define TER_RIVER      3
#define TER_COASTAL    4
#define TER_SIEGE      5

typedef struct {
    u8  alive;
    u8  coastal;
    u8  provinces;
    u8  conquered_by;
    u8  doctrine;
    u8  reform_target;
    u8  reform_years;
    u8  service_term;    /* 0=4-yr, 1=25-yr */
    u8  collapse_stage;  /* 0..4 */
    u8  granaries;       /* 1..12 */
    u8  ruler_in_cap;
    u8  ruler_camp_idx;  /* 0..MAX_CAMPS-1 or 255 */

    /* Policies */
    u8  tax_level;       /* 0..3 */
    u8  land_policy;     /* 0..4 */
    u8  slavery_policy;  /* 0..2 */
    u8  coin_policy;     /* 0..2 */
    u8  cap_stance;      /* 0..2 */
    u8  works_focus;     /* 0..4 */
    u8  captive_policy;  /* 0..3 */
    u8  tech_patron;     /* 0..2 */

    /* Economy & Ecology (tenths: 10 = 1.0) */
    s16 treasury;        /* coin * 10 */
    s16 grain;           /* k-grain * 10 */
    s16 grain_cap;       /* k-grain * 10 */
    s16 total_pop;       /* k-people * 10 (e.g. 2300 = 230.0k? no, 100 = 1.00M -> 230 = 2.30M! Actually 1 unit = 10k -> 230 = 2.30M!) */
    s16 stability;       /* 0..1000 */
    s16 prestige;        /* 0..1000 */
    s16 slave_unrest;    /* 0..1000 */
    s16 capital;         /* Greer civic capital 0..1500 */
    s16 soil;            /* 0..1000 */
    s16 forests;         /* 0..1000 */
    s16 mines;           /* 0..1000 */
    s16 works[4];        /* Roads, Canals, Aqueducts, Harbors (0..1000) */
    s16 maint_debt;      /* accumulated maintenance pressure */

    /* Military */
    s32 troops;
    s32 fast_cav;
    s16 chariots;
    s16 fleet;
    s16 training;        /* 0..1000 */
    s16 forts;           /* 0..1000 */
    u8  gen_idx;
    u8  gen_skill;
    s16 gen_loyalty;     /* 0..1000 */
    u8  dep_idx;
    u8  dep_skill;
    s16 dep_loyalty;     /* 0..1000 */

    /* Technology */
    u8  tech_focus;      /* 0=none, 1..4 */
    u8  tech_lv[4];      /* Agronomy, Mechanics, Civic, Philosophy */
    s16 tech_prog[4];    /* 0..1000 (100.0%) */

    /* Religion */
    u8  state_rel;
    u8  rel_policy;      /* 0..2 */
    s16 rel_inf;         /* 0..1000 */
    s16 rel_sat;         /* 0..1000 */
    s16 rel_net;         /* 0..1000 */
    u8  great_temples;
    u8  faith_share[REL_COUNT]; /* percent 0..100 */
    u8  has_petition;
    u8  pet_accepted;
    u8  pet_target;
    u8  pet_years;
    u8  pet_kind;        /* 0=war, 1=temple, 2=enforce */

    /* Foreign captives/slaves held */
    s16 held_slaves;     /* k * 10 */
    u8  slave_years;
} Nation;

typedef struct {
    u8  active;
    u8  attacker;
    u8  defender;
    u8  objective;
    u8  supply_mode;     /* 0=Depot, 1=Forage, 2=Tight */
    u8  ruler_leads;
    u8  march_years;
    s32 troops;
    s16 fleet;
    s16 progress;        /* 0..1000 */
    s16 supply;          /* 0..1000 */
    s32 fever_dead;
} Campaign;

typedef struct {
    u32 magic;           /* 0x4B335752 "K3WR" */
    s16 year;
    s16 max_years;
    u8  player_id;
    u8  game_over;
    u8  endless;
    u8  climate_phase;   /* 0=Good, 1=Normal, 2=Dry, 3=Drought */
    u32 rng_state;
    u16 turn_actions;
    u8  gifts_sent;      /* bitmask by nation */

    u8  prov_owner[PROV_COUNT];
    s8  relations[NAT_COUNT][NAT_COUNT];
    u8  at_war[NAT_COUNT];       /* bitmask */
    u8  allied[NAT_COUNT];       /* bitmask */
    u8  trade_pact[NAT_COUNT];   /* bitmask */
    u8  truce[NAT_COUNT][NAT_COUNT];
    u8  tribute_overlord[NAT_COUNT];
    s16 tribute_amt[NAT_COUNT];
    s16 mil_pris[NAT_COUNT][NAT_COUNT]; /* troops/10 held by [holder][origin] */
    u8  pris_years[NAT_COUNT];

    Nation   nations[NAT_COUNT];
    Campaign camps[MAX_CAMPS];

    u8  chron_count;
    u8  chron_head;
    u8  chron_disk_cnt;
    char chron[MAX_CHRON][64];
} World;

/* Economic & Grain Breakdown Reports */
typedef struct {
    s16 prod, out_agri, out_craft, out_cap, out_trade;
    s16 maint, m_base, m_comp, m_mil;
    s16 surplus;
    s16 dep_pct;
} GreerReport;

typedef struct {
    s16 harvest, trade_in, need, net;
} GrainReport;

typedef struct {
    u8  blockader;
    u8  severity_pct;
    s16 ships_needed;
} BlockadeInfo;

/* Battle UI callback structs */
typedef struct {
    u8  attacker, defender, terrain, weather, obj;
    s32 atk_troops, dfn_troops;
    s16 atk_morale, dfn_morale;
    u8  player_is_atk, player_leads;
} BattleCtx;

typedef struct {
    u8  round_num, atk_tac, dfn_tac;
    s32 atk_cas, dfn_cas;
    s16 atk_mor_was, atk_mor, dfn_mor_was, dfn_mor;
    s8  edge; /* +1=atk, -1=dfn, 0=even */
} RoundRep;

typedef struct {
    u8  won_atk, overwhelming, rounds;
    s32 atk_init, atk_loss, dfn_init, dfn_loss;
    char summary[76];
} BattleRes;

typedef struct {
    s16 year;
    s16 old_treas, old_grain, old_pop, old_cap, old_stab;
    s32 old_troops;
    u8  old_collapse, old_tech_sum;
    char climate_msg[68];
    u8  note_cnt;
    char notes[MAX_NOTES][72];
} YearSummary;

/* UI Callbacks invoked by SimulateYear */
typedef struct {
    void (*on_season)(u8 season, const char *stage);
    u8   (*on_envoy)(u8 from_nat, u8 kind, const char *title, const char *text);
    u8   (*on_battle_tactic)(const BattleCtx *ctx, u8 round, u8 rec_tac, const char *reason);
    void (*on_battle_round)(const BattleCtx *ctx, const RoundRep *rep);
    void (*on_battle_end)(const BattleCtx *ctx, const BattleRes *res);
    s32  (*on_militia)(u8 atk, s32 max_troops);
} SimCallbacks;

/* Global World & Shared Scratch Structs (live cleanly in resident low RAM $0400-$1EFF!) */
extern World g_world;
extern YearSummary g_ysum;

u16  rng_next(void);
s16  rng_range(s16 lo, s16 hi);
s16  clamp16(s16 v, s16 lo, s16 hi);

/* Static Metadata Tables */
extern const char *NAT_NAME[NAT_COUNT];
extern const char *NAT_SHORT[NAT_COUNT];
extern const char *NAT_TAG[NAT_COUNT];
extern const char *NAT_CAP[NAT_COUNT];
extern const char *NAT_CURR[NAT_COUNT];
extern const char *NAT_DESC[NAT_COUNT];
extern const char *DOC_NAME[DOC_COUNT];
extern const char *DOC_SHORT[DOC_COUNT];
extern const char *DOC_STR[DOC_COUNT];
extern const char *DOC_WEAK[DOC_COUNT];
extern const char *REL_NAME[REL_COUNT];
extern const char *REL_SHORT[REL_COUNT];
extern const char *OBJ_NAME[5];
extern const char *TAC_NAME[8];
extern const char *TER_NAME[6];
extern const char *TAX_NAME[4];
extern const char *LAND_NAME[5];
extern const char *SLAVE_NAME[3];
extern const char *COIN_NAME[3];
extern const char *STANCE_NAME[3];
extern const char *FOCUS_NAME[5];
extern const char *CAPTIVE_NAME[4];
extern const char *TECH_NAME[5];
extern const char *PATRON_NAME[3];
extern const char *RELPOL_NAME[3];
extern const char *SUPPLY_NAME[3];
extern const char *COVERT_NAME[8];
extern const s16   COVERT_COST[8];
extern const s16   DOC_REF_COST[DOC_COUNT];
extern const u8    DOC_REF_YRS[DOC_COUNT];
extern const char *GEN_NAMES[5];
extern const char *DEP_NAMES[5];

/* String & Formatting Utilities */
u16  k_strlen(const char *s);
void k_strcpy(char *dst, const char *src, u16 max_len);
void k_strcat(char *dst, const char *src, u16 max_len);
void fmt_int(char *out, s32 v);
void fmt_comma(char *out, s32 v);
void fmt_fx0(char *out, s16 fx);
void fmt_fx1(char *out, s16 fx);
void fmt_sfx1(char *out, s16 fx);
void fmt_pop(char *out, s16 pop10);
void fmt_signed(char *out, s32 v);
u8   parse_long(const char *s, s32 *out);

/* World Setup & Query */
void sim_init_nation(u8 nid, Nation *n);
void sim_new_world(u8 player_id, u8 doctrine, u32 seed);
u8   sim_at_war(u8 a, u8 b);
u8   sim_any_war(u8 a);
u8   sim_allied(u8 a, u8 b);
u8   sim_has_trade(u8 a, u8 b);
u8   sim_war_count(u8 a);
u8   sim_trade_count(u8 a);
s32  sim_home_troops(u8 nid);
s16  sim_home_fleet(u8 nid);
s32  sim_max_levy(const Nation *n);
s16  sim_grain_price(const Nation *n);
s16  sim_granary_cost(const Nation *n);
s16  sim_repairs_cost(const Nation *n);
s16  sim_temple_cost(const Nation *n);
s16  sim_patron_cost(const Nation *n);
void sim_greer_report(u8 nid, GreerReport *r);
void sim_grain_report(u8 nid, GrainReport *r);
void sim_blockade_info(u8 nid, BlockadeInfo *b);
void sim_add_chron(const char *txt);

/* Player Actions (return 1=ok, 0=err; writes status msg) */
u8 sim_commission_work(u8 nid, u8 kind, char *msg);
u8 sim_pay_repairs(u8 nid, char *msg);
u8 sim_buy_grain(u8 nid, s16 amt10, char *msg);
u8 sim_sell_grain(u8 nid, s16 amt10, char *msg);
u8 sim_build_granary(u8 nid, char *msg);
u8 sim_invest_agri(u8 nid, char *msg);
u8 sim_hold_festival(u8 nid, char *msg);
u8 sim_captive_action(u8 nid, u8 act, char *msg); /* 1=enslave,2=free,3=manumit */

u8 sim_recruit_troops(u8 nid, s32 cnt, char *msg);
u8 sim_disband_troops(u8 nid, s32 cnt, char *msg);
u8 sim_build_ships(u8 nid, s16 cnt, char *msg);
u8 sim_drill_army(u8 nid, char *msg);
u8 sim_fortify(u8 nid, char *msg);
u8 sim_mounted_action(u8 nid, u8 act, s32 cnt, char *msg); /* 1=recCav,2=disCav,3=bldChar,4=retChar */
u8 sim_start_reform(u8 nid, u8 target_doc, char *msg);
u8 sim_officer_action(u8 nid, u8 act, u8 cand, char *msg); /* 1=appGen,2=appDep,3=honGen,4=honDep */
u8 sim_break_blockade(u8 nid, char *msg);
u8 sim_launch_campaign(u8 nid, u8 tgt, u8 obj, s32 troops, s16 fleet, u8 ruler_goes, char *msg);
u8 sim_recall_campaign(u8 camp_idx, char *msg);

u8 sim_diplomacy(u8 nid, u8 tgt, u8 act, s16 offer_coin, char *msg);
u8 sim_covert_op(u8 nid, u8 tgt, u8 op, char *msg);
u8 sim_prisoner_exch(u8 nid, u8 tgt, u8 mode, char *msg);
u8 sim_temple_action(u8 nid, u8 act, u8 arg, char *msg);

/* Year Simulation */
void sim_capture_start(u8 nid, YearSummary *sum);
void sim_advance_year(const SimCallbacks *cb, YearSummary *sum);

#endif
