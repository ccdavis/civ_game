# Kalyria Retro Ports Roadmap (`other-ports` branch)

Target order and engineering notes for porting Kalyria beyond IBM PC / DOS (`retro/pascal/`).

## Port Queue

1. **Commodore Amiga (68000, Free Pascal `m68k-amiga`, FS-UAE)** — *Completed*
   - Reuses all 19 shared Pascal simulation units (`KFixed`, `KCore`, `KStrPool`, `KTypes`, `KData`, `KProse`, `KProvs`, `KModels`, `KRelig`, `KEcon`, `KWorks`, `KMil1..3`, `KPol`, `KAI`, `KSim`, `KChron`, `KSave`) directly via `ppcross68k -Tamiga -Cp68000`.
   - Graphics: True OCS/ECS Hardware Copper Split-Screen — `320x112` (or `320x160` Live Map) **64-color Extra Half-Brite (EHB)** custom per-scene 12-bit palettes (`KALYRIA.AGX`, 455 KB native 6-bitplane planar RLE) above **`640px` HiRes 16-color 80-column Topaz UI** (sliding to full `640x256` 30-row reader for Briefing/Ledger/Chronicle/Endgame), with keyboard + Amiga hardware-sprite mouse support.
   - Sound: Paula 3-voice DMA audio via `audio.device` (`retro/amiga/KSound.pas`).
   - Binary + Art Pack: `395 KB` + `455 KB` = `850 KB` (fits on a single 880 KB Amiga DD floppy).
   - Build & Play: `make -C retro amiga`, `make -C retro amiga-check`, `retro/play-amiga.sh`.

2. **Atari ST / STE (68000, Free Pascal `m68k-atari`, Hatari)** — *Completed*
   - Reuses all 19 shared Pascal simulation units directly via `ppcross68k -Tatari -Cp68000` (same `m68k` compiler as Amiga, with dynamic GEMDOS `Malloc` heap + 64 KB TOS stack).
   - Graphics: Genuine **MFP 68901 Timer-B Mid-Screen Resolution + Dual-Palette Raster Split** — `320x112` **32-color** split-band frescoes (two custom 16-color palettes per scene switched at `Y=56`, `KALYRIA.STX`, 386 KB native ST 4-plane interleaved PackBits RLE) above **`640px` Med-Res 80-column crisp 8x8 UI** (plus `320x160` 16-color shaded Mediterranean Dynamic Map with 68000 `roxr`/`addx` C2P converter, and full `640x200` 80-column paginated reader). Palette words use Atari STE 12-bit encoding that automatically degrades cleanly to stock 1985 520ST/1040ST 512-color hardware.
   - Sound: Real **YM2149 3-voice PSG** via XBIOS `Giaccess` (`retro/atari/KSound.pas`).
   - Binary + Art Pack: `336 KB` + `386 KB` = `722 KB` (fits on a single 720 KB double-sided Atari ST floppy).
   - Build & Play: `make -C retro atari`, `make -C retro atari-check` (verifies both STE 4,096-color and stock 520ST 512-color in Hatari + EmuTOS), `retro/play-atari.sh`.

3. **Tandy Color Computer 3 (6809, 512 KB, CMOC + LWTOOLS, XRoar)** — *Completed*
   - Native Motorola 6809 machine code + inline 6809 assembly built with **CMOC 0.1.102** (`--void-target`, zero BASIC ROM dependencies) + **LWTOOLS 4.26** (`lwasm`/`lwlink`), running in **1.79 MHz double-speed (`$FFD9`)** with **512 KB GIME MMU hardware banking**:
     - Resident Kernel (`$A000-$FDFF`, banks `$3D..$3F`, 23 KB) + 4 × 24 KB MMU Code Overlays (`$4000-$9FFF`, banks `$27..$2F` & `$3A..$3C`, 69 KB total — 6.7 µs bank switches, zero disk seeks after boot!) + 248 KB dynamic fresco RLE RAM cache (`$08..$26`) + 56 KB decoded map cache (`$00..$06`) + Low RAM (`$0020-$1518`) + 2.7 KB hardware stack (`$1FF0`).
   - Graphics: Genuine **GIME 225-Line HSYNC Timer FIRQ Mid-Screen Resolution + Dual-Palette Raster Split** with **True Hardware Double Buffering (`$FF9D/$FF9E`, Buffer A `$60000` / Buffer B `$6A000`, atomic VSYNC flip)** and **6809 Stack-Blasting (`PSHU Y,X,D`)** — `320x112` **32-color** split-band frescoes (two 16-color palettes from CoCo 3's 64-color RGB palette switched cleanly at `Y=56`, `KALYRIA.C3X`, 297 KB packed-nibble RLE) above crisp **`640x113` 80-column 4-color UI** (Royal Navy header/footer + Deep Aegean Night body), `320x160` 16-color shaded 31-province Dynamic Map above `640x65` dashboard, and full `640x225` 80-column paginated reader.
   - Sound & Storage: CoCo 3 **6-bit DAC audio (`$FF20`)** + direct **`$FF00/$FF02` keyboard matrix** + native **RS-DOS WD1793/WD2793 FDC (`$FF40/$FF48-$FF4B`)** booting from an open-source 32 KB `coco3_boot.rom` (zero proprietary Tandy ROMs required), packaged onto a single 720 KB DS/DD `KALYRIA.DSK` + 160 KB `SAVES.DSK` (6 × 8 KB named save slots).
   - Build & Play: `make -C retro coco3`, `make -C retro coco3-check` (verifies full gameplay, Year 1 simulation, and Drive 1 save/reload in XRoar), `retro/play-coco3.sh`.

4. **Generic CP/M-80 (`80x24` text, Z80, Turbo Pascal 3.01A, RunCPM)** — *Completed (Full-Featured)*
   - Native Z80 CP/M-80 port written in genuine **Borland Turbo Pascal 3.01A** (`retro/cpm/KALYRIA.PAS` + `KSTRIDS.INC` + `K1DATA.INC`..`K7OV5.INC`, 4,773 lines) using **22 single-group disk overlays** (`KALYRIA.COM` + `KALYRIA.000`), **external 128-byte CP/M sector prose** (`KALYRIA.STR`, 0 bytes TPA RAM), and 16-bit scaled fixed-point math (`MulDiv` via 6-byte `Real` + 31-bit Park-Miller PRNG).
   - Full Simulation Mechanics: Deputy Spring Regency (when Ruler leads campaigns), Global Climate + Per-Realm Regional Weather (Bountiful/Normal/Dry/Drought/Stormy/Floods), Annual Bilateral Trade Flow Solver (Timber/Ore/Grain endowments & blockades), Full AI Domestic/Religion/Diplomacy/Campaigns (wars, alliances, peace, transit requests), Multi-Year Marches (1–2 yr geography), Third-Party Transit Permission, Supply Modes (Depot/Forage/Tight), Camp Sickness, Meeting Engagements, Full Tactical Battle Engine (doctrine fit, terrain, weather, traits, militia ambush, Chariot Shock, Fifth Column sabotage, Conquest Urge vows), Social Classes (Smallholders/Estates/Slaves), Dynamic Grain Market Depth, Religious Strife & Tech Modifiers, Officer Aging/Succession/Mutiny, 8 Historical Random Events, Dynamic Historical Epitaphs, and native CP/M untyped-sector `*.SAV` files (`3,456 B`).
   - Broad CP/M Hardware Compatibility: Compiled with TP 3.01A `End address = $D000` (52 KB TPA ceiling; `Code` 30.4 KB, `Data` 9.3 KB, `Free` stack headroom **4,176 B**) — runs on Kaypro II/4/10, Osborne 1, TRS-80 Model 4 (CP/M), Commodore 128 (CP/M 3.0), Amstrad CPC 6128/PCW, Morrow, Altair/IMSAI 64K, RC2014, Z80-MBC2, and RunCPM. On 256K+ CP/M 3.0 systems, copy all 3 files to `M:` RAM disk for zero-seek overlay & prose loading.
   - Universal Terminal & Disk Footprint: Zero `TINST` patching required — defaults to universal 7-bit 80-column Plain TTY with a 22-line `-- More (Enter) --` pager (`KALYRIA NOPAGE` or `[P]` to toggle) and `[T]` terminal mode cycling (`Plain TTY`, `ANSI/VT100`, `ADM-3A/Kaypro`, `VT52/TRS-80`).
   - Binary + Overlays + Prose: `39,296 B` (`KALYRIA.COM`) + `104,576 B` (`KALYRIA.000`) + `9,856 B` (`KALYRIA.STR`) = `153,728 B` (`150.1 KB` — fits on a single 180 KB single-sided CP/M floppy with ~26 KB left for saves!).
   - Build & Play: `make -C retro cpm`, `make -C retro cpm-check` (verifies full multi-year playthrough, disk prose, Deputy Regency, 2-yr transit/Subjugate, Raid by Sea, Chariot Shock, Save/Load round-trip, corrupt save rejection, 22-line pager, and 80-column compliance in RunCPM), `retro/play-cpm.sh`.

## Reference Baseline (TP7 DOS Build)
- Resident overlaid code: ~55 KB + 342 KB `.OVR`; flat code: ~368 KB (~220 KB text-only)
- Static data: ~14 KB; peak heap: ~43 KB
- External strings (`KALYPAS.STR`): 47 KB; art pack (`KALYRIA.GFX`): 224 KB
