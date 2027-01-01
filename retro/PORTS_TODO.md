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

3. **Tandy Color Computer 3 (6809, 512 KB, CMOC or OS-9 Level II)** — *Next*
   - Full 8-bit graphical port! Native `320x200x16` (64-color palette, packed 4-bit nibbles matching Tandy 1000 Mode `09h`).
   - C port using `cmoc` (or OS-9 C) with 8 KB GIME MMU banking.
   - Testing: `xroar` / MAME CoCo 3 emulation.

4. **Generic CP/M-80 (`80x24` text, Z80/8080, overlaid)**
   - Covers TRS-80 Model 4 (CP/M), Commodore 128 (CP/M 3.0), Kaypro II/4, Osborne 1, Amstrad CPC 6128/PCW, and late-70s S-100 Altair/IMSAI systems.
   - Either `z88dk` (C with 32-bit `long` + disk-overlaid phases, supports 8080 & Z80) or Turbo Pascal 3.01A (Z80 with built-in disk `overlay` procedures, 16-bit scaled math).
   - Testing: headless CP/M emulator (`RunCPM` / `z80pack`).

## Reference Baseline (TP7 DOS Build)
- Resident overlaid code: ~55 KB + 342 KB `.OVR`; flat code: ~368 KB (~220 KB text-only)
- Static data: ~14 KB; peak heap: ~43 KB
- External strings (`KALYPAS.STR`): 47 KB; art pack (`KALYRIA.GFX`): 224 KB
