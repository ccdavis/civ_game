# Kalyria retro ports:
#   - 16-bit DOS (8088/8086, 640K) in Turbo Pascal 7.0
#   - Commodore Amiga (68000, OCS/ECS 64-color EHB + 640px HiRes + Paula) in Free Pascal
#   - Atari ST / STE (68000, Timer-B 32-color split + 640px Med-Res + YM2149) in Free Pascal
#
#   make              the same as "make tp7ovr"
#   make tp7ovr       build the overlaid DOS game (the one play.sh runs) into build/tp7ovr
#   make tp7          build the flat DOS game, with no overlays, into build/tp7
#   make tp7ovr-check build the overlaid DOS game, then play three scripted games in 640K DOSBox
#   make tp7-check    the same for the flat DOS game
#   make tp7-gfx      draw the DOS art and map again into pascal/KALYRIA.GFX (needs go)
#   make amiga-gfx    draw the 64-color EHB Amiga art pack into amiga/KALYRIA.AGX (needs go)
#   make amiga        cross-compile the 68000 Amiga binary into build/amiga/Kalyria
#   make amiga-check  build and run a scripted Amiga playthrough in headless FS-UAE (AROS 68k)
#   make atari-gfx    draw the 32-color split Atari ST/STE art pack into atari/KALYRIA.STX (needs go)
#   make atari        cross-compile the 68000 Atari ST/STE binary into build/atari/KALYRIA.TOS
#   make atari-check  build and run scripted Atari STE + 520ST playthroughs in Hatari (EmuTOS)

B := build
PAS_SRC := $(wildcard pascal/*.pas) $(wildcard pascal/*.inc) pascal/mkpstr.py pascal/build_tp7.py
AMI_SRC := $(wildcard amiga/*.pas) $(wildcard pascal/*.pas) $(wildcard pascal/*.inc)
ST_SRC  := $(wildcard atari/*.pas) $(wildcard atari/*.inc) $(wildcard pascal/*.pas) $(wildcard pascal/*.inc)

.PHONY: all tp7 tp7-check tp7ovr tp7ovr-check tp7-gfx amiga-gfx amiga amiga-check atari-gfx atari atari-check

all: tp7ovr

tp7-gfx:
	cd .. && go run ./retro/tools/mkgfx -out retro/pascal/KALYRIA.GFX -inc retro/pascal/KMapGeo.inc

tp7: $(PAS_SRC)
	@test -f $(B)/tp7comp/tp/TP/BIN/TPC.EXE || { echo "tp7: extract Turbo Pascal 7.0 under retro/$(B)/tp7comp/tp/TP/"; exit 1; }
	uv run --no-project python pascal/build_tp7.py tp7

tp7-check: $(PAS_SRC)
	uv run --no-project python pascal/build_tp7.py tp7 --bench

tp7ovr: $(PAS_SRC)
	@test -f $(B)/tp7comp/tp/TP/BIN/TPC.EXE || { echo "tp7ovr: extract Turbo Pascal 7.0 under retro/$(B)/tp7comp/tp/TP/"; exit 1; }
	uv run --no-project python pascal/build_tp7.py tp7ovr

tp7ovr-check: $(PAS_SRC)
	uv run --no-project python pascal/build_tp7.py tp7ovr --bench

amiga-gfx:
	cd .. && go run ./retro/tools/mkamigagfx -out retro/amiga/KALYRIA.AGX

amiga: $(AMI_SRC)
	bash amiga/build_amiga.sh

amiga-check: amiga
	bash amiga/check_amiga.sh

atari-gfx:
	cd .. && go run ./retro/tools/mkatarigfx -out retro/atari/KALYRIA.STX

atari: $(ST_SRC)
	bash atari/build_atari.sh

atari-check: atari
	bash atari/check_atari.sh
