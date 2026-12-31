# Kalyria retro port

Kalyria for the first IBM PCs, written in Turbo Pascal 7.0: a 16-bit DOS program for an 8088
or 8086 with 640K or less. It has the text game, a 320x200 graphical game for CGA, EGA,
PCjr and Tandy 1000, and sound for the PC speaker and the three-voice PCjr and Tandy chip.

The Go game in `internal/` is the original. The port keeps its rules and its prose, but not
its arithmetic: numbers are 32-bit fixed point (Q21.10, where 1.0 is 1024) so that no
floating-point hardware or emulation is needed. A seed therefore gives a different history
here than in the Go game.

An earlier port in C++ (a Linux check build, 32-bit DOS, and three 16-bit DOS builds) was
removed once this one overtook it. It is in the git history up to commit `2a7f0d5`, and
`BENCHMARK_REPORT.md` records how the two compared.

## Building

You need DOSBox, `uv`, and Turbo Pascal 7.0 extracted under `build/tp7comp/tp/TP`, so that
the compiler is `build/tp7comp/tp/TP/BIN/TPC.EXE`. The compiler runs inside DOSBox.

    make              # the same as "make tp7ovr"
    make tp7ovr       # the overlaid game, into build/tp7ovr
    make tp7          # the flat game, with no overlays, into build/tp7
    make tp7ovr-check # build the overlaid game, then play three scripted games
    make tp7-check    # the same for the flat game
    make tp7-gfx      # draw the art and the map again (needs go)

There are two builds of the same source:

- **`tp7ovr`**, overlaid: a small `KALYRIA.EXE` that loads most of its code from
  `KALYRIA.OVR` as needed. It needs the least memory, and it is the build `play.sh` runs.
- **`tp7`**, flat: one larger `KALYRIA.EXE` with no overlay file. It is a little faster and
  needs more memory.

Both builds read two data files beside the program: `KALYPAS.STR`, the game's longer text,
which it cannot start without, and `KALYRIA.GFX`, the pictures and the map, without which
the game is text only.

## Checking

`make tp7ovr-check` and `make tp7-check` play three scripted games in DOSBox with 640K and
no extended or expanded memory: a 10-year tour of the screens, and two games of random
entries at every prompt. The check fails if a game stops with a runtime error or never
finishes a year. It also prints the time each game took and the least free memory seen.

The check shows that the game runs; it does not compare the output with the Go game.

## Playing

    ./play.sh           # asks which machine
    ./play.sh tandy     # 1984 Tandy 1000: 320x200 in 16 colors, three-voice sound
    ./play.sh pcjr      # 1983 IBM PCjr: 320x200 in 16 colors, three-voice sound
    ./play.sh pcjr160   # 1983 IBM PCjr: 160x200 in 16 colors, three-voice sound
    ./play.sh cga       # 1981 IBM PC with CGA: 320x200 in 4 colors, PC speaker
    ./play.sh cga16     # 1981 IBM PC with CGA: 160x100 in 16 colors, PC speaker
    ./play.sh ega       # 1984 IBM PC with EGA: 320x200 in 16 colors, PC speaker
    ./play.sh mda       # 1981 IBM PC with MDA: text only, PC speaker

`play.sh` builds the game first if it has not been built. Add `--flat` for the flat build,
or `--setup` to be asked about graphics and sound by the game itself. Any other option is
passed on to the game. `play-tandy.sh`, `play-pcjr.sh`, `play-pc-cga.sh`, `play-pc-ega.sh`
and `play-pc-mda.sh` are shortcuts for one machine each, and `play.bat` does the same from
Windows.

Each machine has a DOSBox configuration (`dostandy.conf`, `dospcjr.conf`, `doscga.conf`,
`dosega.conf`, `dosmda.conf`) that sets its video hardware and slows DOSBox to about that
machine's speed. `doswin.conf` holds the window settings. `dos640.conf` is the fast 640K
machine used for building and checking, and `dos8088.conf` is a 4.77 MHz 8088 used for
timing.

The game's own options:

- `--seed N`: the seed for a new game.
- `--load FILE`: start from a saved game.
- `--save-dir DIR`: where saved games go.
- `--brief`, `--verbose`: how much text to show.
- `--gfx=MODE`: `none`, `cga4`, `cga16`, `tandy`, `tandy160` or `ega`. `--nogfx` is `--gfx=none`.
- `--snd=MODE`: `none`, `spk` or `tandy`. `--nosnd` is `--snd=none`.
- `--mem`: report free memory when the game ends.

## Layout

- `pascal/Kalyria.pas`: the program. It reads the options and starts the text or graphical game.
- `pascal/KDefs.inc`: the compiler switches every unit shares (8088 instructions only, no
  floating point, overlays when `OVERLAY` is defined).
- `pascal/KFixed.pas`: fixed-point arithmetic. `KCore.pas`: dice and basic helpers.
  `KStrPool.pas`: reads text from `KALYPAS.STR`.
- `pascal/KPager.pas`: wraps the text game's lines at words and pauses before a full screen
  scrolls away. It works only when a person is playing, not a script.
- `pascal/KTypes.pas`, `KData.pas`: the world's types and the game's tables.
- `pascal/KProvs.pas`, `KModels.pas`, `KRelig.pas`, `KEcon.pas`, `KWorks.pas`, `KMil1.pas`,
  `KMil2.pas`, `KMil3.pas`, `KPol.pas`, `KAI.pas`, `KSim.pas`: the simulation: provinces,
  realms, religion, economy, public works, war, politics, the other realms' decisions, and
  the year's turn.
- `pascal/KChron.pas`, `KProse.pas`: the chronicle and the longer descriptions.
- `pascal/KSave.pas`: saved games, in a binary format.
- `pascal/KCliBase.pas`, `KCliMil.pas`, `KArtMap.pas`: the text game.
- `pascal/KGfx.pas`, `KSound.pas`: the graphics and sound drivers.
- `pascal/KGuiCore.pas`, `KGuiDoor.pas`, `KGuiPlay.pas`: the graphical game.
- `pascal/KFont57.inc`: a 5x7 font. `pascal/KMapGeo.inc` and `pascal/KALYRIA.GFX`: the map's
  coordinates and the pictures, both written by `tools/mkgfx`.
- `pascal/build_tp7.py`: builds and checks the game. `pascal/mkpstr.py`: moves the long
  strings out of the source into `KALYPAS.STR` and writes the source with DOS file names.
- `tools/mkgfx`: a Go program that draws the art and the map from the Go game's own art
  package. `tools/mkplay.py`: writes the keystrokes for a scripted game.
- `tools/mkcharts.py`, `tools/mkcharts_final.py`, `charts/`, `BENCHMARK_REPORT.md`: the
  benchmark report and its charts.
