# Kalyria retro port: Linux check build and 32-bit DOS (386SX).
# (The 16-bit build for an 8086 is set aside on the git branch retro-dos16.)
#
#   make check      build for Linux and compare against the Go game (needs go)
#   make dos        build both DOS programs (needs Open Watcom v2; set WATCOM)
#   make dos-check  run the DOS test programs in DOSBox and compare against the Go game

WATCOM ?= $(HOME)/opt/open-watcom-v2
export WATCOM
export INCLUDE := $(WATCOM)/h
export PATH := $(WATCOM)/binl64:$(WATCOM)/binw:$(PATH)

CXX      ?= g++
CXXFLAGS := -std=c++98 -O2 -ffp-contract=off -Wall -Wextra -DKALYRIA_CHECK
# 32-bit: 386 instructions, register calling, floating point by library call, DOS/32A extender.
W32FLAGS := -q -bt=dos -3r -fpc -os -xd

B := build
SRC := $(wildcard src/*.cpp)
HDR := $(wildcard src/*.h)
ROOT := $(abspath .)
DOSBOX := SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy timeout 300 dosbox -conf $(ROOT)/dosbox.conf

# The simulation and what it stands on; the front end adds the cli_* files and app/main.cpp.
FRONT := $(wildcard src/cli_*.cpp) src/chronicle.cpp src/art.cpp src/asciimap.cpp src/save.cpp
GAME := $(filter-out $(FRONT),$(SRC))
# The basics test needs only the runtime: strings, math and dice.
CORE := src/core.cpp src/gomath.cpp src/rng.cpp

obj = $(patsubst src/%.cpp,$(B)/$(1)/obj/%.$(2),$(3))
CORE_OBJ_LINUX := $(call obj,linux,o,$(CORE))
GAME_OBJ_LINUX := $(call obj,linux,o,$(GAME))
ALL_OBJ_LINUX := $(call obj,linux,o,$(SRC))

.PHONY: all check basics-check sim-check play-check save-check dos dos-check ref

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

$(B)/dos32/basics.exe: tests/basics.cpp $(CORE) $(HDR)
	@mkdir -p $(B)/dos32
	cd $(B)/dos32 && wcl386 $(W32FLAGS) -l=dos32a -fe=basics.exe $(ROOT)/tests/basics.cpp $(addprefix $(ROOT)/,$(CORE))

$(B)/dos32/obj/%.o: src/%.cpp $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -fo=$@ $<

$(B)/dos32/obj/main.o: app/main.cpp $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -fo=$@ $<

$(B)/dos32/obj/sim.o: tests/sim.cpp $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -fo=$@ $<

$(B)/dos32/obj/savetest.o: tests/savetest.cpp $(HDR)
	@mkdir -p $(B)/dos32/obj
	wpp386 $(W32FLAGS) -fo=$@ $<

# The 32-bit game for a 386 or better: one flat program under the DOS/32A extender.
$(B)/dos32/kalyria.exe: $(B)/dos32/obj/main.o $(call obj,dos32,o,$(SRC))
	cd $(B)/dos32 && wcl386 -q -l=dos32a -k65536 -fm=kalyria.map -fe=kalyria.exe $(addprefix $(ROOT)/,$^)

$(B)/dos32/sim.exe: $(B)/dos32/obj/sim.o $(call obj,dos32,o,$(GAME)) $(B)/dos32/obj/save.o
	cd $(B)/dos32 && wcl386 -q -l=dos32a -k65536 -fm=sim.map -fe=sim.exe $(addprefix $(ROOT)/,$^)

$(B)/dos32/savetest.exe: $(B)/dos32/obj/savetest.o $(call obj,dos32,o,$(GAME)) $(B)/dos32/obj/save.o
	cd $(B)/dos32 && wcl386 -q -l=dos32a -k65536 -fm=savetest.map -fe=savetest.exe $(addprefix $(ROOT)/,$^)

# "make dos" builds the test of the runtime, the game and the two test programs.
dos: $(B)/dos32/basics.exe $(B)/dos32/kalyria.exe $(B)/dos32/sim.exe $(B)/dos32/savetest.exe

# The runtime test must match the Go game exactly; then the game is checked as the Linux build
# is: simulated histories, saved games and scripted games against the Go game.
dos-check: ref dos
	@$(DOSBOX) -c "mount c $(ROOT)/$(B)/dos32" -c "c:" -c "basics.exe > OUT.TXT" -c "exit" >/dev/null 2>&1; \
	tr -d '\r' < $(B)/dos32/OUT.TXT > $(B)/dos32/basics.txt; \
	if cmp -s $(B)/ref/basics.txt $(B)/dos32/basics.txt; then echo "dos32: dice, math and number printing match the Go game"; else echo "dos32: MISMATCH"; diff $(B)/ref/basics.txt $(B)/dos32/basics.txt | head -20; exit 1; fi
	tools/doscheck.sh $(B)/dos32
