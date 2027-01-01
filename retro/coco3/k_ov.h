/* CoCo 3 512KB Hardware MMU 24KB Overlay Dispatcher ($4000-$9FFF)
 * Bank map:
 *   OV_SIM_A   (0): banks $27..$29 (world init, reports, all player actions)
 *   OV_SIM_B   (1): banks $2A..$2C (year sim, tactical battles + UI, summary, endgame)
 *   OV_DOORS_A (2): banks $2D..$2F (title, setup, map, ledger, briefing, saves, council hall)
 *   OV_DOORS_B (3): banks $3A..$3C (all 5 council doors + campaign launch)
 * Resident Kernel ($A000-$FDFF): banks $3D..$3F
 */
#ifndef K_OV_H
#define K_OV_H

#include "c3_hw.h"

#define OV_SIM_A    0
#define OV_SIM_B    1
#define OV_DOORS_A  2
#define OV_DOORS_B  3

/* Shared argument/return mailbox in always-mapped low RAM ($0400-$1EFF) */
typedef struct {
    u8  u8a, u8b, u8c, u8d;
    s16 s16a, s16b;
    s32 s32a, s32b;
    u32 u32a;
    void *ptr1;
    void *ptr2;
} OvArgs;

extern OvArgs g_ov;
u16 ov_call(u8 ov_id, u8 fn_id);

/* OV_SIM_A function IDs */
#define FN_SIM_NEW_WORLD       0
#define FN_SIM_GREER_REPORT    1
#define FN_SIM_GRAIN_REPORT    2
#define FN_SIM_BLOCKADE_INFO   3
#define FN_SIM_COMM_WORK       4
#define FN_SIM_PAY_REPAIRS     5
#define FN_SIM_BUY_GRAIN       6
#define FN_SIM_SELL_GRAIN      7
#define FN_SIM_BUILD_GRANARY   8
#define FN_SIM_INVEST_AGRI     9
#define FN_SIM_HOLD_FESTIVAL   10
#define FN_SIM_CAPTIVE_ACT     11
#define FN_SIM_RECRUIT         12
#define FN_SIM_DISBAND         13
#define FN_SIM_BUILD_SHIPS     14
#define FN_SIM_DRILL           15
#define FN_SIM_FORTIFY         16
#define FN_SIM_MOUNTED         17
#define FN_SIM_REFORM          18
#define FN_SIM_OFFICER         19
#define FN_SIM_BREAK_BLK       20
#define FN_SIM_LAUNCH_CAMP     21
#define FN_SIM_RECALL_CAMP     22
#define FN_SIM_DIPLOMACY       23
#define FN_SIM_COVERT          24
#define FN_SIM_PRISONER        25
#define FN_SIM_TEMPLE          26
#define FN_SIM_INIT_NATION     27

/* OV_SIM_B function IDs */
#define FN_RUN_END_YEAR        0

/* OV_DOORS_A function IDs */
#define FN_APP_MAIN_LOOP       0

/* OV_DOORS_B function IDs */
#define FN_DOOR_STEWARD        0
#define FN_DOOR_WORKS          1
#define FN_DOOR_CAPTIVES       2
#define FN_DOOR_SCHOLARS       3
#define FN_DOOR_MARSHAL        4
#define FN_DOOR_ENVOYS         5
#define FN_DOOR_TEMPLE         6

/* Clean Resident-callable Cross-Overlay Shims (in k_common.c) */
void ov_sim_init_nation(u8 nid, void *n);
void ov_sim_new_world(u8 player_id, u8 doctrine, u32 seed);
void ov_sim_greer_report(u8 nid, void *rep);
void ov_sim_grain_report(u8 nid, void *rep);
void ov_sim_blockade_info(u8 nid, void *blk);
u8   ov_sim_commission_work(u8 nid, u8 kind, char *msg);
u8   ov_sim_pay_repairs(u8 nid, char *msg);
u8   ov_sim_buy_grain(u8 nid, s16 amt10, char *msg);
u8   ov_sim_sell_grain(u8 nid, s16 amt10, char *msg);
u8   ov_sim_build_granary(u8 nid, char *msg);
u8   ov_sim_invest_agri(u8 nid, char *msg);
u8   ov_sim_hold_festival(u8 nid, char *msg);
u8   ov_sim_captive_action(u8 nid, u8 act, char *msg);
u8   ov_sim_recruit_troops(u8 nid, s32 cnt, char *msg);
u8   ov_sim_disband_troops(u8 nid, s32 cnt, char *msg);
u8   ov_sim_build_ships(u8 nid, s16 cnt, char *msg);
u8   ov_sim_drill_army(u8 nid, char *msg);
u8   ov_sim_fortify(u8 nid, char *msg);
u8   ov_sim_mounted_action(u8 nid, u8 act, s32 cnt, char *msg);
u8   ov_sim_start_reform(u8 nid, u8 target_doc, char *msg);
u8   ov_sim_officer_action(u8 nid, u8 act, u8 cand, char *msg);
u8   ov_sim_break_blockade(u8 nid, char *msg);
u8   ov_sim_launch_campaign(u8 nid, u8 tgt, u8 obj, s32 troops, s16 fleet, u8 ruler_goes, char *msg);
u8   ov_sim_recall_campaign(u8 camp_idx, char *msg);
u8   ov_sim_diplomacy(u8 nid, u8 tgt, u8 act, s16 offer_coin, char *msg);
u8   ov_sim_covert_op(u8 nid, u8 tgt, u8 op, char *msg);
u8   ov_sim_prisoner_exch(u8 nid, u8 tgt, u8 mode, char *msg);
u8   ov_sim_temple_action(u8 nid, u8 act, u8 arg, char *msg);

void ov_run_end_year(void);

void ov_door_steward(void);
void ov_door_works(void);
void ov_door_captives(void);
void ov_door_scholars(void);
void ov_door_marshal(void);
void ov_door_envoys(u8 direct_tgt);
void ov_door_temple(void);

#endif
