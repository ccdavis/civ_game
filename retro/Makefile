# Kalyria retro port: 16-bit DOS (8088/8086, 640K) in Turbo Pascal 7.0.
#
#   make              the same as "make tp7ovr"
#   make tp7ovr       build the overlaid game (the one play.sh runs) into build/tp7ovr
#   make tp7          build the flat game, with no overlays, into build/tp7
#   make tp7ovr-check build the overlaid game, then play three scripted games in 640K DOSBox
#   make tp7-check    the same for the flat game
#   make tp7-gfx      draw the art and map again into pascal/KALYRIA.GFX (needs go)
#
# Needs DOSBox, uv, and Turbo Pascal 7.0 extracted under build/tp7comp/tp/TP (TPC.EXE in BIN).

B := build
PAS_SRC := $(wildcard pascal/*.pas) $(wildcard pascal/*.inc) pascal/mkpstr.py pascal/build_tp7.py

.PHONY: all tp7 tp7-check tp7ovr tp7ovr-check tp7-gfx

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
