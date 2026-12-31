# Kalyria Retro Port Benchmark & Architecture Report

> **Note:** This report is a record. The C++ builds it measures (`linux`, `dos32`, `dos32c`, `dos16`, `bc31flat`, `tc3ovr`), their sources, and their `make` targets have since been removed from the tree; only the Turbo Pascal 7.0 builds (`tp7`, `tp7ovr`) remain. The C++ port is in the git history up to commit `2a7f0d5`.

This report compares every implementation of **Kalyria: Chronicles of the Long Descent** built across modern and vintage toolchains, with **feature-comparable text modes** across all compact DOS builds:

- **Condensed Art Descriptions**: All compact DOS builds (`dos32c`, `dos16`, `tc3ovr`, `bc31flat`, `tp7`, `tp7ovr`) use concise city and battle scene descriptions instead of the 727-line procedural classical-art prose generator (`art.cpp`, kept only in the exact-Go reference builds).
- **Selectable Brief / Verbose Text Mode**: Players can toggle **`[v] Text Detail: Brief / Verbose`** directly on the Title Screen (or Council Menu, or via `--brief` / `--verbose` CLI flags) in both Turbo Pascal 7.0 and all C++ DOS builds. **Verbose** mode displays full doctrine, religion, policy, covert-op, and battle tactic descriptions, detailed spring briefings, narrative battle stories, and the full endgame historical epitaph; **Brief** mode offers fast-scanning compact screens for experienced players.

### Targets Measured
- **Go 32-bit Linux Reference** (`ref/kalyria386`) — original garbage-collected Go game.
- **C++98 Linux Reference** (`linux/kalyria`) — exact-Go C++98 translation (`g++ -O2`, verified byte-for-byte against Go).
- **Open Watcom v2 32-bit DOS** (`dos32` exact-Go `double`, and `dos32c` compact `float32`) — DOS/32A protected-mode binaries for 386+ PCs.
- **Open Watcom v2 16-bit DOS Flat** (`dos16`) — 8088/8086 Medium model (`-0 -os -fpc`, `float32`, zero overlays).
- **Borland C++ 3.1 16-bit DOS Flat** (`bc31flat`) — 8088/8086 Medium model (`-O1 -k- -vi-`, `EMU.LIB`, zero overlays).
- **Turbo C++ 3.00 16-bit DOS VROOMM Overlays** (`tc3ovr`) — 8088/8086 Medium model with Borland VROOMM dynamic overlays (`EMU.LIB`).
- **Turbo Pascal 7.0 16-bit DOS (Optimized)** (`tp7` flat and `tp7ovr` with 96 KB overlay buffer) — pure 8088/8086 integer code (`{$G-,N-,E-}`) using Q21.10 fixed-point arithmetic, 1-byte bitsets, specialized subrange/byte types, an O(1) province cache, a precomputed annual trade cache, and an overlaid `KProse` unit streaming verbose text from `KALYPAS.STR`.

Charts can be regenerated at any time with:

```bash
uv run --no-project python retro/tools/mkcharts.py        # Part I (Idiomatic Port Baseline, charts 01-05)
uv run --no-project python retro/tools/mkcharts_final.py  # Part II (Apples-to-Apples Q21.10 C++, charts 06-09)
```

This report is organized in two parts:
- **Part I (Preserved Baseline)** compares the **idiomatic C++ compact ports** (`float32`, software FP libraries, uncached AI trade) against the **idiomatic Turbo Pascal 7.0 port**, showing how dramatic Pascal's advantage was before its lessons were applied back to C++.
- **Part II (Final Apples-to-Apples Comparison)** applies the Turbo Pascal optimization strategies back to every compact C++ DOS build (Q21.10 fixed-point arithmetic, zero FP runtime, precomputed annual trade cache, O(1) province kind cache, and raw chunked I/O) and re-measures every target on identical workloads.

---

# Part I — Idiomatic Port Comparison (C++ Float vs. Turbo Pascal 7.0)

## 1. Master Comparison Table (Idiomatic Baseline)

| Implementation | Target CPU / Mode | `.EXE` Size | `.OVR` + `.STR` | Total Disk | Min Free RAM to Run<sup>1</sup> | Total PC RAM (incl. DOS)<sup>2</sup> | `TOUR3` (10y)<sup>3</sup> | 4.77 MHz 8088 (Yr 1→2)<sup>4</sup> | Vintage Hardware Tier |
|---|---|---:|---:|---:|---:|---:|---:|---:|---|
| **Go Reference** (`ref/kalyria386`) | 386+ / Linux (32-bit) | 19,987 KB *(14,400 KB stripped)* | — | 19,987 KB | 16,964 KB RSS | ~16.6 MB+ | 0.11 s *(host)* | N/A | Modern OS |
| **C++98 Linux** (`linux/kalyria`) | x86_64 / Linux (`g++ -O2`) | 908.0 KB | — | 908.0 KB | 4,992 KB RSS | ~4.9 MB+ | <0.01 s *(host)* | N/A | Modern OS |
| **Watcom C++ 32-bit Exact-Go** (`dos32`) | 386+ / DOS/32A (`double`, exact Go math) | 655.6 KB | 105.7 KB `.STR` | 761.3 KB | ~805 KB | ≥1–2 MB | 2.42 s | N/A | 386SX / 2 MB |
| **Watcom C++ 32-bit Compact** (`dos32c`) | 386+ / DOS/32A (`float32`, condensed art) | 533.5 KB | 126.4 KB `.STR` | 659.9 KB | ~675 KB | ≥1–2 MB | 1.98 s *(1.92 s brief)* | N/A | 386SX / 1–2 MB |
| **Watcom C++ 16-bit Flat** (`dos16`) | 8088/8086 Medium (`-0 -os -fpc`, `float32`) | 536.0 KB | 126.4 KB `.STR` | 662.4 KB | **532 KB** | **~577 KB** | 2.09 s *(2.09 s brief)* | **44.93 s** | Full **640 KB** PC/XT |
| **Borland C++ 3.1 Flat** (`bc31flat`) | 8088/8086 Medium (`-O1`, `EMU.LIB`) | 578.4 KB | 126.4 KB `.STR` | 704.8 KB | **567 KB** | **~612 KB** | 9.12 s *(8.95 s brief)* | **219.37 s** *(~3.7 min)* | Bare **640 KB** PC (no TSRs) |
| **Turbo C++ 3.0 VROOMM** (`tc3ovr`) | 8088/8086 Medium + VROOMM (`EMU.LIB`) | 711.5 KB *(embeds ovr)* | 126.4 KB `.STR` | 837.9 KB | **453 KB** | **~498 KB** | 9.50 s *(9.23 s brief)* | **229.92 s** *(~3.8 min)* | **512–640 KB** PC/XT |
| **Turbo Pascal 7.0 Flat** (`tp7`) | 8088/8086 Q21.10 Fixed (`{$G-,N-,E-}`) | **271.9 KB** | **41.2 KB** `.STR` | **313.0 KB** | **317 KB** | **~362 KB** | **0.88 s** *(0.88 s brief)* | **5.00 s** *(2.52 s/yr sim)* | **384–512 KB** PC (no ovr, 1× 360K floppy) |
| **Turbo Pascal 7.0 Overlaid** (`tp7ovr`) | 8088/8086 Q21.10 Fixed + 96K Ovr | **52.1 KB** | **211.8 KB** `.OVR` + **41.2 KB** `.STR` | **305.1 KB** | **224 KB**<sup>5</sup> | **~269 KB**<sup>5</sup> | **1.48 s** *(1.59 s brief)* | **8.73 s** | **256 KB** IBM PC 5150 / PCjr<sup>5</sup> |

### Measurement Methodology Notes

1. **Min Free RAM to Run**: For all five 16-bit DOS builds, measured empirically in Verbose mode by binary-searching DOSBox `LOADFIX -N` (632 KB baseline free RAM in `dos640.conf`, XMS/EMS/UMB disabled) to find the smallest free conventional memory budget that still completes `TOUR3` cleanly. For Go and Linux C++, measured via `/usr/bin/time -v` (`Maximum resident set size`). For 32-bit DOS, computed from linker `.map` (`_TEXT` + `DGROUP`) plus DOS/32A extender and heap.
2. **Total PC RAM (incl. DOS)**: Adds ~45 KB for a real MS-DOS 3.3–5.0 kernel and `COMMAND.COM` on top of the measured free conventional DOS RAM.
3. **`TOUR3` (10-year tour)**: Identical scripted 10-year playthrough (`tools/mkplay.py tour 3 10`, `--seed 3`), timed inside DOS via the 18.2065 Hz BIOS tick counter (`$0040:$006C`) under DOSBox `cycles=max` (`dosbox.conf` for 32-bit, `dos640.conf` for 16-bit), measured in both `--verbose` and `--brief` modes (`dos16` verbose output: `110.7 KB` / `1,767` lines; `tp7` verbose output: `116.1 KB` / `2,249` lines).
4. **4.77 MHz 8088 (`Yr 1→2`)**: Identical 1-year simulation in Verbose mode (launch, pick Orestia + native doctrine, advance Year 1→2, quit, `--seed 3`) timed via BIOS ticks under DOSBox `dos8088.conf` (`cycles=fixed 330`, `core=normal`, `memsize=1`, no XMS/EMS/UMB).
5. **256 KB PC 5150 / PCjr headroom**: `tp7ovr` ships with a generous **96 KB** overlay buffer (`OvrSetBuf(98304)`) for speed (`224 KB` free DOS RAM / `~269 KB` total). Lowering `OvrSetBuf` to **48–64 KB** trims another 32–48 KB (**~176–192 KB** free DOS RAM / **~221–237 KB** total with DOS 2.1–3.3), fitting cleanly inside a **256 KB** original IBM PC 5150 or PCjr.

---

## 2. Binary Size & Disk Footprint

![Total Disk Footprint Across Implementations](charts/01_disk_size.png)

### Why Turbo Pascal Is ~2.2×–2.7× Smaller Than 16-Bit C++ (and 65× Smaller Than Go)

- **Go (`19,987 KB` unstripped / `14,400 KB` stripped)** bundles its complete runtime, garbage collector, goroutine scheduler, reflection tables, and standard library into a single static binary.
- **16-bit C++ (`662–838 KB` total on disk)** drops ~10 KB of `.EXE` code after removing the 727-line procedural art engine, but still carries C++ template instantiations (`List<T>`, `SMap<K,V>`), `stdio`/`printf` formatting tables, software floating-point libraries, and `126.4 KB` of external strings (`KALYRIA.STR`). Every C++ DOS build still needs **two 360 KB 5.25" floppies** or a 720 KB / hard-disk install. `tc3ovr` (`837.9 KB`) is largest on disk because Borland's VROOMM embeds overlays inside `.EXE` with stub/thunk tables and paragraph alignment padding.
- **Turbo Pascal 7.0 (`305.1–313.0 KB` total on disk)**—even **after** adding the full Verbose prose unit (`KProse.pas`), narrative battle stories, historical epitaph, and dual Brief/Verbose toggle—still compiles to `271.9 KB` `.EXE` (`tp7`) or `52.1 KB` `.EXE` + `211.8 KB` `.OVR` (`tp7ovr`) plus `41.2 KB` `KALYPAS.STR` (909 unique strings). Both variants **still fit on a single 360 KB 5.25" floppy disk** with ~45–55 KB left over for binary saves (`9.5 KB` each).

---

## 3. Conventional RAM Footprint & Vintage Hardware Tiers

![Total PC RAM Needed to Run](charts/02_ram_footprint.png)

### Why Restoring Verbose Prose Cost Nearly Zero RAM in Turbo Pascal

- **32-bit DOS (`dos32` ~850 KB, `dos32c` ~720 KB)** requires a 386SX+ CPU and DOS/32A protected mode with 1–2 MB RAM; it cannot run on an 8088/8086 or within 640 KB conventional RAM.
- **16-bit C++ Flat (`bc31flat` 612 KB total, `dos16` 577 KB total)** improves by ~9 KB after removing the procedural art engine, but still demands a **full 640 KB PC** (`bc31flat` requires `567 KB` free DOS RAM, leaving minimal room for `CONFIG.SYS` drivers or TSRs).
- **16-bit C++ VROOMM Overlays (`tc3ovr` 498 KB total / 453 KB free DOS RAM)** is still required to bring Borland C++ safely into a **512–640 KB PC/XT**.
- **Turbo Pascal 7.0 Flat (`tp7` 362 KB total / 317 KB free DOS RAM)** grew by only `+14 KB` after adding full Verbose prose and the historical epitaph, and still uses **136 KB less RAM with zero overlays** than Turbo C++ uses *with* VROOMM overlays—running flat on a **384 KB or 512 KB PC/XT**.
- **Turbo Pascal 7.0 Overlaid (`tp7ovr` 269 KB total / 224 KB free DOS RAM with 96 KB buffer)** grew by only **`+3 KB`**! Because `KProse`, `KChron`, `KCliBase`, and `KCliMil` are all overlaid and every verbose string streams from `KALYPAS.STR` on disk through `KStrPool`'s fixed 2 KB cache, restoring verbose text adds essentially zero resident RAM. With a 48 KB overlay buffer (`~221 KB` total), it still fits inside an original **256 KB IBM PC 5150 or PCjr**.

---

## 4. CPU Performance: DOSBox (386-Class) & Simulated 4.77 MHz 8088

### 10-Year Scripted Tour (`TOUR3`, Verbose Mode, DOSBox `cycles=max`)

![10-Year Tour Runtime in DOSBox](charts/03_perf_dosbox.png)

### Simulated 4.77 MHz IBM PC 8088 (`SIM1`, Year 1→2, Verbose Mode, `cycles=fixed 330`)

![Simulated 4.77 MHz 8088 Runtime](charts/04_perf_8088.png)

### Why Turbo Pascal Is 9× Faster Than Watcom 16-Bit and 44× Faster Than Borland C++ on an 8088

1. **Borland `EMU.LIB` Interrupt Traps vs. Watcom `-fpc` Direct Calls (5× gap within C++)**:
   - Without an 8087 FPU, Borland C++ (`bc31flat` `219.4 s`, `tc3ovr` `229.9 s`) patches 8087 opcodes to **software interrupts (`INT 34h–3Fh`)** that trap into `EMU.LIB` on every floating-point instruction. On a 4.77 MHz 8088, that interrupt overhead stretches a single simulated year to **3.7–3.8 minutes**.
   - Open Watcom (`dos16` `44.9 s`) generates **direct `CALL` instructions** to compact software FP routines (`-fpc`), avoiding interrupt traps and running **~5× faster** than Borland C++.
2. **Pure Q21.10 Fixed-Point Integer Math vs. Software Floating Point (`tp7` `5.00 s`, `tp7ovr` `8.73 s`)**:
   - Replacing all floating-point arithmetic with 32-bit **Q21.10 fixed-point integers** (`KFixed.pas`, `1.0 = 1024`, `{$N-,E-}`) turns additions into native 8086 `ADD`/`ADC` instructions, uses integer shifts/decomposition for multiplies and divides, and replaces slow `Exp`/`Ln` power calls with a 17-entry `log2`/`exp2` lookup table.
   - Even **`tp7ovr`** (`8.73 s` on 4.77 MHz 8088, `1.48 s` on `TOUR3`) runs **5.1× faster than non-overlaid Watcom 16-bit**, **1.3× faster than 32-bit Watcom on `TOUR3`**, and **26× faster than Turbo C++ VROOMM**.

---

## 5. Inside Turbo Pascal 7.0: Optimization Breakdown on 4.77 MHz 8088

![Turbo Pascal 7.0 Optimization Impact on 4.77 MHz 8088](charts/05_tp7_opt_breakdown.png)

| Simulation Phase (4.77 MHz 8088) | Before (TP7 `Real`, uncached) | After (Q21.10 Fixed + Cache + Bitsets) | Speedup |
|---|---:|---:|---:|
| **Full Year-End (`SimulateYear`, 5-yr avg)** | **14.87 s/yr** (271 ticks) | **2.52 s/yr** (45 ticks) | **5.91×** |
| `AI_Dom` (all 6 AI nations) | 12.03 s (219 ticks) | **0.77 s** (14 ticks) | **15.6×** |
| `AllEcon + Rel` (all 7 nations) | 2.86 s (52 ticks) | **1.10 s** (20 ticks) | **2.6×** |
| `1x World Trade` (`PrepareAnnualTrade`) | 0.55 s (10 ticks) | **0.27 s** (5 ticks) | **2.0×** |

### Four Compounding Optimizations Behind the 5.91× Year-End Speedup

1. **Precomputed Annual Trade Cache (`KSim.pas`)**: Eliminated ~20–24 redundant full-world trade computations per year during `RunAIDomesticPolicy`, cutting `AI_Dom` from **12.03 s → 0.77 s (15.6× faster)**.
2. **Q21.10 Fixed-Point Math (`KFixed.pas`)**: Eliminated TP7's 6-byte software `Real` runtime library and sped up trade, economy, religion, and battle math by **2.0×–2.6×**.
3. **1-Byte Pascal Bitsets & Specialized Subranges (`KTypes.pas`, `KData.pas`, `KSave.pas`)**: Compressed diplomacy matrices (`Wars`, `TradePacts`, `Alliances`) from 147 bytes to 21 bytes (`TNationSet`), packed entity flags into 1-byte sets, shrunk `TNation` to `1,212 B` and `TWorldCore` to `784 B`, and cut binary `.SAV` files to **9,493 B**.
4. **O(1) Province Cache, Overlaid Verbose Prose & Guarded AI Formatting (`KProvs.pas`, `KProse.pas`, `KEcon.pas`, `KRelig.pas`, `KPol.pas`)**: Replaced 31-province rescans with a 42-byte cached table, kept verbose prose overlaid on disk (`KProse` + `KALYPAS.STR`), and skipped discarded string formatting for AI nations.

---

# Part II — Final Apples-to-Apples Comparison (Pascal Lessons Applied to C++)

After seeing how decisively Turbo Pascal 7.0 beat idiomatic 16-bit C++ in Part I, we back-ported every transferable optimization into all four compact C++ DOS builds (`dos32c`, `dos16`, `bc31flat`, `tc3ovr`) while keeping the Linux exact-Go reference build (`make check`: 42 histories + 12 scripts + JSON/binary save checks) 100% byte-for-byte identical to Go.

### What Was Back-Ported into Compact C++ (`-DKALYRIA_COMPACT -DKALYRIA_FIXED`)

1. **Q21.10 32-Bit Scalar Fixed-Point Math (`core.h`, `gomath.cpp`, `core.cpp`, `cli_core.cpp`, `rng.cpp`, `tools/mkfixed.py`)**:
   - Replaced all `float`/`double` arithmetic with Q21.10 signed 32-bit integers (`1.0 = 1024`), pure-integer `fmtFixed` (`svfmt`/`fmtV`), pure-integer `parseFloatStrict`, pure-integer `RNG::Float64`, Newton-Raphson `goSqrt`, and 17-entry `log2`/`exp2` lookup tables matching `KFixed.pas`.
   - **Critical 16-bit C++ finding (`struct Fixed` vs. scalar `long`)**: A natural C++98 `struct Fixed` wrapper with overloaded operators and constructors actually **bloated** `bc31flat` from 578 KB to **779 KB** (failing to load in 640 KB DOS) and `tc3ovr` from 711 KB to **934 KB**, because 1992 16-bit C++ compilers cannot return a class with constructors in `DX:AX` registers and emit stack temporaries + out-of-line copies on every operation. Adding a build-time Clang AST lowerer ([mkfixed.py](tools/mkfixed.py)) type-checks `struct Fixed` and lowers all 2,110 `*`/`/`/`*=`/`/=` and `int`→`real` conversions to **native scalar `typedef long real;`** (`fxMul`, `fxDiv`, `fxI`) — matching Pascal's zero-cost `TFixed = LongInt` in `DX:AX` while keeping `retro/src/*.cpp` clean and readable.
2. **Complete Removal of FP Runtime Libraries (`Makefile`, `tools/mktc3.py`)**:
   - Dropped `-f`, `EMU.LIB`, and `MATHM.LIB` (switched to `-f-`) in Borland C++ 3.1 and Turbo C++ 3.0 — eliminating Borland's `INT 34h–3Fh` 8087 emulation traps — and dropped `-fpc` in Open Watcom. Verified **zero FP library symbols** in `dos16`, `bc31flat`, and `tc3ovr` linker `.map` files.
3. **Precomputed Annual Trade Cache (`simulation2.cpp`)**:
   - Called `world->PrepareAnnualTrade(unitWeather)` once before `RunAIDomesticPolicy` (and cleared it afterward), eliminating ~20–24 redundant full-world trade computations per year.
4. **O(1) Province Kind Cache (`provinces.cpp`, `types.h`)**:
   - Replaced repeated 31-province scans + stack `SMap<Int, 8>` allocations (`ProvinceCountsByKind(...).get(...)`) with a 42-byte `provKindCache[7][6]` table invalidated only on province ownership changes (`ProvinceKindCount`).
5. **Raw Chunked String-Pool I/O & Batched Output (`strpool.cpp`, `cli_core.cpp`)**:
   - Profiling Borland C++ after removing `EMU.LIB` uncovered a second hidden DOS bottleneck: Borland `CM.LIB`'s `fread` on an `_IONBF` stream issued **1,024 separate 1-byte DOS `INT 21h` reads per 1 KB cache miss**! Switching `strpool.cpp` to raw `open`/`lseek`/`read` in 256-byte chunks and batching `writeText` into 128-byte `fwrite` chunks eliminated tens of thousands of DOS syscalls per playthrough.
6. **Dead Procedural-Art String Pruning (`tools/mkstrings.py`)**:
   - Skipped `art.cpp`'s compiled-out `#else` branch during string extraction, trimming `KALYRIA.STR` from `126.4 KB` to `118.4 KB` (-8.0 KB).

---

## 6. Before vs. After Impact on Compact C++ Builds

| C++ Target | Disk Size (Before → After) | Min Free DOS RAM (Before → After) | `TOUR3` 10y, DOSBox `cycles=max` (Before → After) | 4.77 MHz 8088, Yr 1→2 (Before → After) | 8088 Speedup |
|---|---:|---:|---:|---:|---:|
| **Watcom C++ 32-bit Compact** (`dos32c`) | 659.9 KB → **615.9 KB** *(-44.0 KB)* | ~675 KB → **~635 KB** | 1.98 s → **1.59 s** *(1.25×)* | N/A | — |
| **Watcom C++ 16-bit Flat** (`dos16`) | 662.4 KB → **618.6 KB** *(-43.8 KB)* | 532 KB → **509 KB** *(-23 KB)* | 2.09 s → **1.81 s** *(1.15×)* | 44.93 s → **14.94 s** | **3.01×** |
| **Borland C++ 3.1 Flat** (`bc31flat`) | 704.8 KB → **677.3 KB** *(-27.5 KB)* | 567 KB → **546 KB** *(-21 KB)* | 9.12 s → **1.92 s** *(4.75×)* | 219.37 s → **15.54 s** | **14.12×** |
| **Turbo C++ 3.0 VROOMM** (`tc3ovr`) | 837.9 KB → **828.9 KB** *(-9.0 KB)* | 453 KB → **440 KB** *(-13 KB)* | 9.50 s → **2.31 s** *(4.11×)* | 229.92 s → **18.45 s** | **12.46×** |

---

## 7. Final Apples-to-Apples Master Table (Q21.10 C++ vs. Turbo Pascal 7.0)

| Implementation | Target CPU / Mode | `.EXE` Size | `.OVR` + `.STR` | Total Disk | Min Free RAM to Run | Total PC RAM (incl. DOS) | `TOUR3` (10y) | 4.77 MHz 8088 (Yr 1→2) | Vintage Hardware Tier |
|---|---|---:|---:|---:|---:|---:|---:|---:|---|
| **Go Reference** (`ref/kalyria386`) | 386+ / Linux (32-bit) | 19,987 KB *(14,400 KB stripped)* | — | 19,987 KB | 16,964 KB RSS | ~16.6 MB+ | 0.11 s *(host)* | N/A | Modern OS |
| **C++98 Linux** (`linux/kalyria`) | x86_64 / Linux (`g++ -O2`) | 908.0 KB | — | 908.0 KB | 4,992 KB RSS | ~4.9 MB+ | <0.01 s *(host)* | N/A | Modern OS |
| **Watcom C++ 32-bit Exact-Go** (`dos32`) | 386+ / DOS/32A (`double`, exact Go) | 655.6 KB | 105.7 KB `.STR` | 761.3 KB | ~805 KB | ≥1–2 MB | 2.42 s | N/A | 386SX / 2 MB |
| **Watcom C++ 32-bit Compact** (`dos32c`) | 386+ / DOS/32A (**Q21.10 Fixed**) | 497.5 KB | 118.4 KB `.STR` | 615.9 KB | ~635 KB | ≥1 MB | 1.59 s *(1.59 s brief)* | N/A | 386SX / 1 MB |
| **Watcom C++ 16-bit Flat** (`dos16`) | 8088/8086 Medium (**Q21.10 Fixed**) | 500.2 KB | 118.4 KB `.STR` | 618.6 KB | **509 KB** | **~554 KB** | 1.81 s *(1.81 s brief)* | **14.94 s** | **640 KB** PC/XT |
| **Borland C++ 3.1 Flat** (`bc31flat`) | 8088/8086 Medium (**Q21.10 Fixed**) | 558.9 KB | 118.4 KB `.STR` | 677.3 KB | **546 KB** | **~591 KB** | 1.92 s *(1.92 s brief)* | **15.54 s** | **640 KB** PC/XT |
| **Turbo C++ 3.0 VROOMM** (`tc3ovr`) | 8088/8086 Medium + VROOMM (**Q21.10**) | 710.5 KB *(embeds ovr)* | 118.4 KB `.STR` | 828.9 KB | **440 KB** | **~485 KB** | 2.31 s *(2.31 s brief)* | **18.45 s** | **512–640 KB** PC/XT |
| **Turbo Pascal 7.0 Flat** (`tp7`) | 8088/8086 **Q21.10 Fixed** (`{$G-,N-,E-}`) | **271.9 KB** | **41.2 KB** `.STR` | **313.0 KB** | **317 KB** | **~362 KB** | **0.88 s** *(0.88 s brief)* | **5.00 s** *(2.52 s/yr sim)* | **384–512 KB** PC (no ovr, 1× 360K floppy) |
| **Turbo Pascal 7.0 Overlaid** (`tp7ovr`) | 8088/8086 **Q21.10 Fixed** + 96K Ovr | **52.1 KB** | **211.8 KB** `.OVR` + **41.2 KB** `.STR` | **305.1 KB** | **224 KB** | **~269 KB** | **1.48 s** *(1.59 s brief)* | **8.73 s** | **256 KB** IBM PC 5150 / PCjr |

---

## 8. Final Apples-to-Apples Charts & Conclusions

### Disk Footprint (Final Apples-to-Apples & C++ Savings)

![Final Apples-to-Apples Disk Footprint](charts/06_final_disk_size.png)

### Conventional RAM Footprint (Final Apples-to-Apples)

![Final Apples-to-Apples RAM Footprint](charts/07_final_ram_footprint.png)

### 10-Year Tour Performance in DOSBox (`TOUR3`, `cycles=max`)

![Final Apples-to-Apples TOUR3 Performance](charts/08_final_perf_dosbox.png)

### Simulated 4.77 MHz IBM PC 8088 (`Yr 1→2`, `cycles=fixed 330`)

![Final Apples-to-Apples 4.77 MHz 8088 Performance](charts/09_final_perf_8088.png)

### Key Conclusions: What Closing the Gap Revealed

1. **Borland C++ Was Held Back Primarily by `EMU.LIB` and `_IONBF` `fread`, Not Its Code Generator**:
   - Once Borland C++ 3.1 (`bc31flat`) dropped `EMU.LIB` and fixed `_IONBF` byte-by-byte string-pool reads, its 4.77 MHz 8088 year-end time plunged **14.1×** (from **219.4 s** down to **15.54 s**), landing within **4%** of Open Watcom 16-bit (**14.94 s**)! Likewise, Turbo C++ 3.0 VROOMM (`tc3ovr`) jumped **12.5×** (from **229.9 s** to **18.45 s**), making all three 16-bit C++ builds genuinely playable on an original 4.77 MHz 8088.
2. **Even on a True Apples-to-Apples Footing, Turbo Pascal 7.0 Still Wins Every Metric by 1.6×–3.0×**:
   - **Disk size**: `305–313 KB` vs. `616–829 KB` (**2.0×–2.7× smaller**) — Turbo Pascal remains the **only** implementation that fits on a single 360 KB 5.25" floppy disk.
   - **RAM**: `362 KB` flat / `269 KB` overlaid vs. `554–591 KB` flat / `485 KB` overlaid (**1.5×–2.2× less RAM**) — TP7 *without* overlays (`362 KB`) still needs **123 KB less RAM** than Turbo C++ *with* VROOMM overlays (`485 KB`), and `tp7ovr` still reaches the **256 KB IBM PC 5150 / PCjr** tier that no C++ build can approach.
   - **4.77 MHz 8088 speed**: `5.00 s` flat / `8.73 s` overlaid vs. `14.94–18.45 s` in C++ (**3.0× faster** flat-to-flat; even overlaid TP7 beats every non-overlaid C++ build by **1.7×–2.1×**!).
   - **`TOUR3` (386-class DOSBox)**: `0.88 s` flat / `1.48 s` overlaid vs. `1.59–2.31 s` in C++ — even overlaid 16-bit TP7 still edges out 32-bit protected-mode Watcom C++ (`1.59 s`).
3. **Why the Structural 2×–3× Gap Persists**:
   - **Data Representation**: Even with identical Q21.10 math and caches, the C++ port inherits Go's string-keyed maps (`SMap`, `NationMap`), `strcmp` comparisons on string IDs (`"thalassos"`, `"favor_estates"`), `List<T>`/`HeapVec<T>` allocations, and `printf`-style `sfmt` parsing. Turbo Pascal natively represents those same concepts with **1-byte enums, 1-byte `set of` bitsets (`TNationSet`), dense integer-indexed arrays, length-prefixed `string[N]` values (no `strlen`), and a contiguous 784-byte `TWorldCore`** — eliminating both heap traffic and string-matching overhead.
   - **16-Bit Compiler & Language Ergonomics**: Pascal's `type TFixed = LongInt;` is zero-cost out of the box, its Pascal calling convention (`RET n`) shrinks every call site, and its native `Overlay` unit produces a tiny `52.1 KB` resident `.EXE` + `211.8 KB` `.OVR` without VROOMM's stub bloat. Achieving the same zero-cost scalar fixed-point in 1992 16-bit C++ required a modern Clang AST lowering pass (`mkfixed.py`) to work around 16-bit C++98's `struct` wrapper overhead.
