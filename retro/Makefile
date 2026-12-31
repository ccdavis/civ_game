# Kalyria retro port: Linux check build, 32-bit DOS (386SX), and 16-bit DOS (8086/640K).
#
#   make check          build for Linux and compare against the Go game (needs go)
#   make dos            build exact-Go 32-bit DOS programs (needs Open Watcom v2; set WATCOM)
#   make dos-check      run the 32-bit DOS tests in DOSBox and compare against the Go game
#   make dos32-compact  build compact float32 32-bit DOS kalyria.exe
#   make dos16          build 16-bit 8086 Medium-model (zero-overlay, <640K) kalyria.exe
#   make dos16-check    verify the 16-bit build in pure 640 KB DOSBox (no XMS/EMS/UMB)

WATCOM ?= $(HOME)/opt/open-watcom-v2
export WATCOM
export INCLUDE := $(WATCOM)/h
export PATH := $(WATCOM)/binl64:$(WATCOM)/binw:$(PATH)

CXX      ?= g++
CXXFLAGS := -std=c++98 -O2 -ffp-contract=off -Wall -Wextra -DKALYRIA_CHECK
# 32-bit: 386 instructions, register calling, floating point by library call, DOS/32A extender.
W32FLAGS := -q -bt=dos -3r -fpc -os -xd
# Compact fixed-point 32-bit / 16-bit flags (zero floating-point instructions or FP library calls).
W32CFLAGS := -q -bt=dos -3r -os -xd
W16FLAGS := -q -bt=dos -mm -0 -os -xd

B := build
SRC := $(wildcard src/*.cpp)
HDR := $(wildcard src/*.h)
ROOT := $(abspath .)
DOSBOX := SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy timeout 300 dosbox -conf $(ROOT)/dosbox.conf
DOSBOX640 := SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy timeout 120 dosbox -conf $(ROOT)/dos640.conf

# The simulation and what it stands on; the front end adds the cli_* files and app/main.cpp.
FRONT := $(wildcard src/cli_*.cpp) src/chronicle.cpp src/art.cpp src/asciimap.cpp src/save.cpp
GAME := $(filter-out $(FRONT),$(SRC))
# The basics test needs only the runtime: strings, math and dice.
CORE := src/core.cpp src/gomath.cpp src/rng.cpp

obj = $(patsubst src/%.cpp,$(B)/$(1)/obj/%.$(2),$(3))
CORE_OBJ_LINUX := $(call obj,linux,o,$(CORE))
GAME_OBJ_LINUX := $(call obj,linux,o,$(GAME))
ALL_OBJ_LINUX := $(call obj,linux,o,$(SRC))

.PHONY: all check basics-check sim-check play-check save-check dos dos-check dos32-compact dos16 dos16-check tc3 tc3-check bc31 bc31-check tp7 tp7-check tp7ovr tp7ovr-check ref

all: check

# The reference is the Go game built for a 32-bit target, where Exp, Log and Pow are Go's
# portable code rather than per-processor assembly.
ref:
	@mkdir -p $(B)/ref
	cd .. && GOARCH=386 go build -o retro/$(B)/ref/ref386 ./retro/ref
	cd .. && GOARCH=386 go build -o retro/$(B)/ref/kalyria386 ./cmd/kalyria
	$(B)/ref/ref386 basics > $(B)/ref/basics.txt

$(B)/linux/obj/%.o: src/%.cpp $(HDR)
	@mkdir -p $(B)/linux/obj
	$(CXX) $(CXXFLAGS) -c -o $@ $<

$(B)/linux/basics: tests/basics.cpp $(CORE_OBJ_LINUX)
	$(CXX) $(CXXFLAGS) -o $@ tests/basics.cpp $(CORE_OBJ_LINUX)

$(B)/linux/sim: tests/sim.cpp $(GAME_OBJ_LINUX) $(B)/linux/obj/save.o
	$(CXX) $(CXXFLAGS) -o $@ tests/sim.cpp $(GAME_OBJ_LINUX) $(B)/linux/obj/save.o

# The game itself, for Linux.
$(B)/linux/kalyria: app/main.cpp $(ALL_OBJ_LINUX)
	$(CXX) $(CXXFLAGS) -o $@ app/main.cpp $(ALL_OBJ_LINUX)

# The save test, once for each save format: save.cpp is compiled both ways.
$(B)/linux/obj/save.bin.o: src/save.cpp $(HDR)
	@mkdir -p $(B)/linux/obj
	$(CXX) $(CXXFLAGS) -DKALYRIA_BINSAVE -c -o $@ $<

$(B)/linux/savetest.json: tests/savetest.cpp $(GAME_OBJ_LINUX) $(B)/linux/obj/save.o
	$(CXX) $(CXXFLAGS) -o $@ tests/savetest.cpp $(GAME_OBJ_LINUX) $(B)/linux/obj/save.o

$(B)/linux/savetest.bin: tests/savetest.cpp $(GAME_OBJ_LINUX) $(B)/linux/obj/save.bin.o
	$(CXX) $(CXXFLAGS) -DKALYRIA_BINSAVE -o $@ tests/savetest.cpp $(GAME_OBJ_LINUX) $(B)/linux/obj/save.bin.o

check: basics-check sim-check play-check save-check

basics-check: ref $(B)/linux/basics
	$(B)/linux/basics > $(B)/linux/basics.txt
	cmp $(B)/ref/basics.txt $(B)/linux/basics.txt
	@echo "linux: basics match the Go game"

# Whole histories: every realm, several seeds, compared year by year with the Go game.
sim-check: ref $(B)/linux/sim
	tools/simcheck.sh $(B)/linux/sim 30

# Whole games: the same keystrokes fed to the Go game and to the port must print the same.
play-check: ref $(B)/linux/kalyria
	tools/playcheck.sh $(B)/linux/kalyria 12

# Saved games: a history in which the world is saved, thrown away and read back after every
# year must still be the Go game's history, in both save formats.
save-check: ref $(B)/linux/savetest.json $(B)/linux/savetest.bin
	tools/savecheck.sh $(B)/linux/savetest.json 30
	tools/savecheck.sh $(B)/linux/savetest.bin 30

# ---------------------------------------------------------------------------------------------
# DOS
# ---------------------------------------------------------------------------------------------

# External string pool for DOS builds: prose, art descriptions, menus and message templates
# are extracted into KALYRIA.STR and loaded on demand via strpool.cpp.
$(B)/dos32/KALYRIA.STR: $(SRC) tools/mkstrings.py
	uv run --no-project python tools/mkstrings.py $(B)/dos32/gen $(B)/dos32/KALYRIA.STR 12 $(SRC)

$(B)/dos32/basics.exe: tests/basics.cpp $(CORE) $(HDR)
	@mkdir -p $(B)/dos32
	cd $(B)/dos32 && wcl386 $(W32FLAGS) -l=dos32a -fe=basics.exe $(ROOT)/tests/basics.cpp $(addprefix $(ROOT)/,$(CORE))

$(B)/dos32/obj/%.o: $(B)/dos32/KALYRIA.STR $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -DKALYRIA_EXTSTR -i=src -fo=$@ $(B)/dos32/gen/$*.cpp

$(B)/dos32/obj/main.o: app/main.cpp $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -DKALYRIA_EXTSTR -i=src -fo=$@ $<

$(B)/dos32/obj/sim.o: tests/sim.cpp $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -DKALYRIA_EXTSTR -i=src -fo=$@ $<

$(B)/dos32/obj/savetest.o: tests/savetest.cpp $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -DKALYRIA_EXTSTR -i=src -fo=$@ $<

# The 32-bit game for a 386 or better: one flat program under the DOS/32A extender.
# DOS builds use binary saves (KALYRIA_BINSAVE), so kalyria.exe omits dump.o and jsonin.o.
DOS32_GAME_SRC := $(filter-out src/dump.cpp src/jsonin.cpp,$(SRC))
$(B)/dos32/obj/save.game.o: $(B)/dos32/KALYRIA.STR $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -DKALYRIA_EXTSTR -DKALYRIA_BINSAVE -DKALYRIA_NO_JSON -i=src -fo=$@ $(B)/dos32/gen/save.cpp

$(B)/dos32/kalyria.exe: $(B)/dos32/obj/main.o $(filter-out $(B)/dos32/obj/save.o,$(call obj,dos32,o,$(DOS32_GAME_SRC))) $(B)/dos32/obj/save.game.o $(B)/dos32/KALYRIA.STR
	cd $(B)/dos32 && wcl386 -q -l=dos32a -k16384 -fm=kalyria.map -fe=kalyria.exe $(addprefix $(ROOT)/,$(filter %.o,$^))

$(B)/dos32/sim.exe: $(B)/dos32/obj/sim.o $(call obj,dos32,o,$(GAME)) $(B)/dos32/obj/save.o $(B)/dos32/KALYRIA.STR
	cd $(B)/dos32 && wcl386 -q -l=dos32a -k16384 -fm=sim.map -fe=sim.exe $(addprefix $(ROOT)/,$(filter %.o,$^))

$(B)/dos32/savetest.exe: $(B)/dos32/obj/savetest.o $(call obj,dos32,o,$(GAME)) $(B)/dos32/obj/save.o $(B)/dos32/KALYRIA.STR
	cd $(B)/dos32 && wcl386 -q -l=dos32a -k16384 -fm=savetest.map -fe=savetest.exe $(addprefix $(ROOT)/,$(filter %.o,$^))

# "make dos" builds the test of the runtime, the game and the two test programs.
dos: $(B)/dos32/basics.exe $(B)/dos32/kalyria.exe $(B)/dos32/sim.exe $(B)/dos32/savetest.exe

# The runtime test must match the Go game exactly; then the game is checked as the Linux build
# is: simulated histories, saved games and scripted games against the Go game.
dos-check: ref dos
	@$(DOSBOX) -c "mount c $(ROOT)/$(B)/dos32" -c "c:" -c "basics.exe > OUT.TXT" -c "exit" >/dev/null 2>&1; \
	tr -d '\r' < $(B)/dos32/OUT.TXT > $(B)/dos32/basics.txt; \
	if cmp -s $(B)/ref/basics.txt $(B)/dos32/basics.txt; then echo "dos32: dice, math and number printing match the Go game"; else echo "dos32: MISMATCH"; diff $(B)/ref/basics.txt $(B)/dos32/basics.txt | head -20; exit 1; fi
	tools/doscheck.sh $(B)/dos32

# ---------------------------------------------------------------------------------------------
# Compact 32-bit DOS (Q21.10 fixed-point, fast PRNG, interned literals, binary saves only)
# ---------------------------------------------------------------------------------------------

COMPACT_DEFS := -DKALYRIA_COMPACT -DKALYRIA_FIXED -DKALYRIA_EXTSTR -DKALYRIA_BINSAVE -DKALYRIA_NO_JSON
DOS_GAME_SRC := $(filter-out src/dump.cpp src/jsonin.cpp,$(SRC))

$(B)/dos32c/KALYRIA.STR: $(DOS_GAME_SRC) tools/mkstrings.py tools/mkfixed.py
	@rm -rf $(B)/dos32c/gen
	uv run --no-project python tools/mkstrings.py --fixed --intern $(B)/dos32c/gen $(B)/dos32c/KALYRIA.STR 8 $(DOS_GAME_SRC)
	uv run --no-project python tools/mkfixed.py src $(B)/dos32c/gen

$(B)/dos32c/obj/%.o: $(B)/dos32c/KALYRIA.STR $(HDR)
	@mkdir -p $(B)/dos32c/obj
	wpp386 $(W32CFLAGS) $(COMPACT_DEFS) -i=src -i=$(B)/dos32c/gen -fo=$@ $(B)/dos32c/gen/$*.cpp

$(B)/dos32c/obj/main.o: app/main.cpp $(HDR)
	@mkdir -p $(B)/dos32c/obj
	wpp386 $(W32CFLAGS) $(COMPACT_DEFS) -i=src -fo=$@ $<

$(B)/dos32c/kalyria.exe: $(B)/dos32c/obj/main.o $(call obj,dos32c,o,$(DOS_GAME_SRC)) $(B)/dos32c/obj/strlit.o $(B)/dos32c/KALYRIA.STR
	cd $(B)/dos32c && wcl386 -q -l=dos32a -k16384 -fm=kalyria.map -fe=kalyria.exe $(addprefix $(ROOT)/,$(filter %.o,$^))

dos32-compact: $(B)/dos32c/kalyria.exe

# ---------------------------------------------------------------------------------------------
# 16-bit 8086 DOS (Medium model, near data, zero overlays, Q21.10 fixed-point, <640 KB RAM)
# ---------------------------------------------------------------------------------------------

$(B)/dos16/KALYRIA.STR: $(DOS_GAME_SRC) tools/mkstrings.py tools/mkfixed.py
	@rm -rf $(B)/dos16/gen
	uv run --no-project python tools/mkstrings.py --fixed --intern $(B)/dos16/gen $(B)/dos16/KALYRIA.STR 8 $(DOS_GAME_SRC)
	uv run --no-project python tools/mkfixed.py src $(B)/dos16/gen

$(B)/dos16/obj/%.o: $(B)/dos16/KALYRIA.STR $(HDR)
	@mkdir -p $(B)/dos16/obj
	wpp $(W16FLAGS) $(COMPACT_DEFS) -i=src -i=$(B)/dos16/gen -fo=$@ $(B)/dos16/gen/$*.cpp

$(B)/dos16/obj/main.o: app/main.cpp $(HDR)
	@mkdir -p $(B)/dos16/obj
	wpp $(W16FLAGS) $(COMPACT_DEFS) -i=src -fo=$@ $<

$(B)/dos16/kalyria.exe: $(B)/dos16/obj/main.o $(call obj,dos16,o,$(DOS_GAME_SRC)) $(B)/dos16/obj/strlit.o $(B)/dos16/KALYRIA.STR
	cd $(B)/dos16 && wlink system dos option quiet option map=kalyria.map option stack=8192 name kalyria.exe $(foreach o,$(filter %.o,$^),file $(ROOT)/$(o))

dos16: $(B)/dos16/kalyria.exe

dos16-check: dos16
	@uv run --no-project python tools/mkplay.py tour 3 10 > $(B)/dos16/TOUR3.IN
	@uv run --no-project python tools/mkplay.py random 3 10 > $(B)/dos16/RND3.IN
	@rm -rf $(B)/dos16/SAVES $(B)/dos16/PASS.TXT $(B)/dos16/E_T3.TXT $(B)/dos16/E_R3.TXT
	@$(DOSBOX640) -c "mount c $(ROOT)/$(B)/dos16" -c "c:" \
		-c "set KALYERR=E_T3.TXT" -c "kalyria --seed 3 < TOUR3.IN > O_T3.TXT" \
		-c "set KALYERR=E_R3.TXT" -c "kalyria --seed 3 < RND3.IN > O_R3.TXT" \
		-c "echo PASS > PASS.TXT" -c "exit" >/dev/null 2>&1
	@test -f $(B)/dos16/PASS.TXT || { echo "dos16-check: FAILED"; cat $(B)/dos16/E_T3.TXT $(B)/dos16/E_R3.TXT 2>/dev/null; exit 1; }
	@! grep -qi "out of memory\|stack overflow\|error\|failed" $(B)/dos16/E_T3.TXT $(B)/dos16/E_R3.TXT
	@echo "dos16 (8086 / 640 KB, zero overlays): tour + random passed!"
	@cat $(B)/dos16/E_T3.TXT $(B)/dos16/E_R3.TXT

# ---------------------------------------------------------------------------------------------
# 16-bit 8086 DOS via Borland Turbo C++ 3.00 (Medium model + VROOMM overlays, ~258-450 KB RAM)
# Expects Turbo C++ 3.00 extracted under $(B)/tc3/TC/BIN/TCC.EXE.
# ---------------------------------------------------------------------------------------------

$(B)/tc3ovr/KALYRIA.EXE: $(DOS_GAME_SRC) $(HDR) app/main.cpp tools/mkstrings.py tools/mktc3.py
	@test -f $(B)/tc3/TC/BIN/TCC.EXE || { echo "tc3: extract Turbo C++ 3.00 under retro/$(B)/tc3/TC/"; exit 1; }
	uv run --no-project python tools/mktc3.py --overlay $(B)/tc3ovr
	@$(DOSBOX) -c "mount c $(ROOT)/$(B)/tc3" -c "mount d $(ROOT)/$(B)/tc3ovr" -c "d:" -c "call BUILD.BAT" -c "exit" >/dev/null 2>&1
	@grep -q "BUILD_OK" $(B)/tc3ovr/BUILD.LOG || { echo "tc3: build failed"; tail -n 30 $(B)/tc3ovr/BUILD.LOG; exit 1; }

tc3: $(B)/tc3ovr/KALYRIA.EXE

tc3-check: tc3
	@uv run --no-project python tools/mkplay.py tour 3 10 > $(B)/tc3ovr/TOUR3.IN
	@uv run --no-project python tools/mkplay.py random 3 10 > $(B)/tc3ovr/RND3.IN
	@rm -rf $(B)/tc3ovr/PASS.TXT $(B)/tc3ovr/E_T3.TXT $(B)/tc3ovr/E_R3.TXT
	@$(DOSBOX640) -c "mount c $(ROOT)/$(B)/tc3ovr" -c "c:" \
		-c "set KALYERR=E_T3.TXT" -c "KALYRIA --seed 3 < TOUR3.IN > O_T3.TXT" \
		-c "set KALYERR=E_R3.TXT" -c "KALYRIA --seed 3 < RND3.IN > O_R3.TXT" \
		-c "echo PASS > PASS.TXT" -c "exit" >/dev/null 2>&1
	@test -f $(B)/tc3ovr/PASS.TXT || { echo "tc3-check: FAILED"; cat $(B)/tc3ovr/E_T3.TXT $(B)/tc3ovr/E_R3.TXT 2>/dev/null; exit 1; }
	@! grep -qi "out of memory\|stack overflow\|error\|failed" $(B)/tc3ovr/E_T3.TXT $(B)/tc3ovr/E_R3.TXT
	@echo "tc3 (Borland TC++ 3.00 / 8086 Medium + VROOMM): tour + random passed!"
	@cat $(B)/tc3ovr/E_T3.TXT $(B)/tc3ovr/E_R3.TXT

# ---------------------------------------------------------------------------------------------
# 16-bit 8086 DOS via Borland C++ 3.1 (Medium model, -O1 -k- -vi-, zero overlays, ~575 KB RAM)
# Expects Borland C++ 3.1 extracted under $(B)/bc31/BIN/BCC.EXE.
# ---------------------------------------------------------------------------------------------

$(B)/bc31flat/KALYRIA.EXE: $(DOS_GAME_SRC) $(HDR) app/main.cpp tools/mkstrings.py tools/mktc3.py
	@test -f $(B)/bc31/BIN/BCC.EXE || { echo "bc31: extract Borland C++ 3.1 under retro/$(B)/bc31/"; exit 1; }
	uv run --no-project python tools/mktc3.py --bc31 $(B)/bc31flat
	@$(DOSBOX) -c "mount c $(ROOT)/$(B)/bc31" -c "mount d $(ROOT)/$(B)/bc31flat" -c "d:" -c "call BUILD.BAT" -c "exit" >/dev/null 2>&1
	@grep -q "BUILD_OK" $(B)/bc31flat/BUILD.LOG || { echo "bc31: build failed"; tail -n 30 $(B)/bc31flat/BUILD.LOG; exit 1; }

bc31: $(B)/bc31flat/KALYRIA.EXE

bc31-check: bc31
	@uv run --no-project python tools/mkplay.py tour 3 10 > $(B)/bc31flat/TOUR3.IN
	@uv run --no-project python tools/mkplay.py random 3 10 > $(B)/bc31flat/RND3.IN
	@rm -rf $(B)/bc31flat/PASS.TXT $(B)/bc31flat/E_T3.TXT $(B)/bc31flat/E_R3.TXT
	@$(DOSBOX640) -c "mount c $(ROOT)/$(B)/bc31flat" -c "c:" \
		-c "set KALYERR=E_T3.TXT" -c "KALYRIA --seed 3 < TOUR3.IN > O_T3.TXT" \
		-c "set KALYERR=E_R3.TXT" -c "KALYRIA --seed 3 < RND3.IN > O_R3.TXT" \
		-c "echo PASS > PASS.TXT" -c "exit" >/dev/null 2>&1
	@test -f $(B)/bc31flat/PASS.TXT || { echo "bc31-check: FAILED"; cat $(B)/bc31flat/E_T3.TXT $(B)/bc31flat/E_R3.TXT 2>/dev/null; exit 1; }
	@! grep -qi "out of memory\|stack overflow\|error\|failed" $(B)/bc31flat/E_T3.TXT $(B)/bc31flat/E_R3.TXT
	@echo "bc31 (Borland C++ 3.1 / 8086 Medium, zero overlays): tour + random passed!"
	@cat $(B)/bc31flat/E_T3.TXT $(B)/bc31flat/E_R3.TXT

# ---------------------------------------------------------------------------------------------
# 16-bit 8088/8086 DOS via Borland Turbo Pascal 7.0 (Q21.10 fixed-point: flat & overlaid)
# Expects Turbo Pascal 7.0 extracted under $(B)/tp7comp/tp/TP/BIN/TPC.EXE.
# ---------------------------------------------------------------------------------------------

PAS_SRC := $(wildcard pascal/*.pas) $(wildcard pascal/*.inc) pascal/mkpstr.py pascal/build_tp7.py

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
