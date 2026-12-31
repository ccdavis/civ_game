#!/usr/bin/env python3
"""mkcharts.py - Generate benchmark comparison charts for Kalyria retro ports using gnuplot (pngcairo)."""

import os
import subprocess

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
OUT = os.path.join(ROOT, "charts")
os.makedirs(OUT, exist_ok=True)


def run_gp(script: str, name: str):
    p = subprocess.run(["gnuplot"], input=script.encode(), capture_output=True)
    if p.returncode != 0:
        raise RuntimeError(f"gnuplot failed for {name}:\n{p.stderr.decode()}")
    print(f"Generated {os.path.join(OUT, name)}")


# 1. Disk Footprint (2-panel: All Targets Log-Scale + DOS Targets Stacked Linear w/ 360K Floppy line)
gp1 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1380,580 background rgb "#FFFFFF"
set output "{OUT}/01_disk_size.png"
set multiplot layout 1,2 title "{{/:Bold Kalyria Total Disk Footprint (Condensed Art + Brief/Verbose Modes)}}" font "DejaVu Sans,15"

# --- Left Panel: All targets (log scale) ---
set title "All Targets (Log Scale, Total KB on Disk)" font "DejaVu Sans,12"
set style fill solid 0.88 border rgb "#1E293B"
set grid x lt 1 lc rgb "#E2E8F0"
set logscale x 10
set xrange [100:85000]
set yrange [-0.7:9.3]
set xlabel "Total Size on Disk (KB, log scale)"
set xtics ("100 KB" 100, "360 KB" 360, "1 MB" 1024, "5 MB" 5120, "20 MB" 20480)
set ytics nomirror
unset key
set border 3 lc rgb "#334155"
set lmargin 24
set rmargin 3
set bmargin 4

set arrow 1 from 360,-0.7 to 360,8.55 nohead dt 2 lw 2 lc rgb "#DC2626" front
set label 1 "360 KB Floppy" at 360,8.92 center tc rgb "#DC2626" font "DejaVu Sans Bold,9.2" front

$DATA1 << EOD
0 "TP 7.0 Overlaid" 305.1 0x0D9488 "305 KB"
1 "TP 7.0 Flat" 313.0 0x059669 "313 KB"
2 "Watcom 32b Compact" 659.9 0x3B82F6 "660 KB"
3 "Watcom 16b Flat" 662.4 0x0EA5E9 "662 KB"
4 "Borland C++ 3.1 Flat" 704.8 0xD97706 "705 KB"
5 "Watcom 32b Exact-Go" 761.3 0x2563EB "761 KB"
6 "Turbo C++ 3.0 VROOMM" 837.9 0xEA580C "838 KB"
7 "C++98 Linux (g++ -O2)" 908.0 0x64748B "908 KB"
8 "Go Reference (32b)" 19986.8 0x7C3AED "19,987 KB"
EOD

plot $DATA1 using ($3/2.0):1:($3/2.0):(0.32):4:ytic(2) with boxxyerror lc rgb variable, \
     $DATA1 using ($3*1.16):1:5 with labels left tc rgb "#0F172A" font "DejaVu Sans Bold,9.2" noenhanced

unset arrow 1
unset label 1
unset logscale x

# --- Right Panel: DOS Targets Stacked (Linear) ---
set title "DOS Targets Breakdown (.EXE + .OVR + .STR)" font "DejaVu Sans,12"
set xrange [0:1060]
set yrange [-0.7:6.9]
set xtics 0,200,1000
set xlabel "Disk Footprint (KB, linear scale)"
set key inside bottom right opaque box lc rgb "#CBD5E1" font "DejaVu Sans,9.5"
set lmargin 23
set rmargin 3
set bmargin 4

set arrow 2 from 360,-0.7 to 360,6.7 nohead dt 2 lw 2 lc rgb "#DC2626" front
set label 2 "360 KB Floppy Limit" at 376,1.35 tc rgb "#DC2626" font "DejaVu Sans Bold,9.5" front

$DATA2 << EOD
0 "TP 7.0 Overlaid" 52.1 211.8 41.2 "305 KB"
1 "TP 7.0 Flat" 271.9 0.0 41.2 "313 KB"
2 "Watcom 32b Compact" 533.5 0.0 126.4 "660 KB"
3 "Watcom 16b Flat" 536.0 0.0 126.4 "662 KB"
4 "Borland C++ 3.1 Flat" 578.4 0.0 126.4 "705 KB"
5 "Watcom 32b Exact-Go" 655.6 0.0 105.7 "761 KB"
6 "Turbo C++ 3.0 VROOMM*" 711.5 0.0 126.4 "838 KB"
EOD

plot $DATA2 using ($3/2.0):1:($3/2.0):(0.32):ytic(2) with boxxyerror fc rgb "#2563EB" title ".EXE (Code+Data)", \
     $DATA2 using ($3+$4/2.0):1:($4/2.0):(0.32) with boxxyerror fc rgb "#0D9488" title ".OVR (Overlay)", \
     $DATA2 using ($3+$4+$5/2.0):1:($5/2.0):(0.32) with boxxyerror fc rgb "#94A3B8" title ".STR (String Pool)", \
     $DATA2 using ($3+$4+$5+16):1:6 with labels left tc rgb "#0F172A" font "DejaVu Sans Bold,9.2" noenhanced notitle

unset multiplot
"""
run_gp(gp1, "01_disk_size.png")


# 2. RAM Needed to Run (DOS & Vintage PC Hardware Tiers)
gp2 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1240,600 background rgb "#FFFFFF"
set output "{OUT}/02_ram_footprint.png"
set title "{{/:Bold Total PC RAM Needed to Run (Verbose Mode + approx. 45 KB MS-DOS 3.3)}}\\n{{/:Italic (Linux Reference: Go Max RSS = 16,964 KB  |  C++98 Max RSS = 4,992 KB)}}" font "DejaVu Sans,13"
set style fill solid 0.88 border rgb "#1E293B"
set grid x lt 1 lc rgb "#E2E8F0"
set xrange [0:1150]
set yrange [-0.7:8.6]
set xlabel "Estimated Total PC RAM Required (KB, lower is better)"
set xtics 0,128,1024
set ytics nomirror
set border 3 lc rgb "#334155"
set lmargin 28
set rmargin 4
set bmargin 4
set key inside bottom right opaque box lc rgb "#CBD5E1" font "DejaVu Sans,9.5"

# Hardware tier vertical lines + top band labels
set arrow 1 from 256,-0.7 to 256,7.6 nohead dt 2 lw 1.8 lc rgb "#0D9488" front
set label 1 "256 KB\\nPC 5150 / PCjr" at 256,8.12 center tc rgb "#0D9488" font "DejaVu Sans Bold,8.8" front

set arrow 2 from 384,-0.7 to 384,7.6 nohead dt 2 lw 1.8 lc rgb "#059669" front
set label 2 "384 KB\\nPC/XT" at 384,8.12 center tc rgb "#059669" font "DejaVu Sans Bold,8.8" front

set arrow 3 from 512,-0.7 to 512,7.6 nohead dt 2 lw 1.8 lc rgb "#D97706" front
set label 3 "512 KB\\nPC/XT" at 512,8.12 center tc rgb "#D97706" font "DejaVu Sans Bold,8.8" front

set arrow 4 from 640,-0.7 to 640,7.6 nohead dt 2 lw 2.2 lc rgb "#DC2626" front
set label 4 "640 KB DOS\\nConventional Limit" at 640,8.12 center tc rgb "#DC2626" font "DejaVu Sans Bold,8.8" front

$RAM << EOD
0 "TP 7.0 Ovr (48K buf est.)" 176 45 0x0D9488 "221 KB  (fits 256K PC 5150 / PCjr!)"
1 "TP 7.0 Ovr (96K buf)" 224 45 0x0D9488 "269 KB  (224K free DOS)"
2 "TP 7.0 Flat (no overlays)" 317 45 0x059669 "362 KB  (317K free DOS, no overlays!)"
3 "Turbo C++ 3.0 VROOMM" 453 45 0xEA580C "498 KB  (453K free DOS)"
4 "Watcom 16-bit Flat" 532 45 0x0EA5E9 "577 KB  (532K free DOS)"
5 "Borland C++ 3.1 Flat" 567 45 0xD97706 "612 KB  (567K free DOS)"
6 "Watcom 32b Compact" 675 45 0x3B82F6 "720 KB  (needs 386 + 1 MB)"
7 "Watcom 32b Exact-Go" 805 45 0x2563EB "850 KB  (needs 386 + 2 MB)"
EOD

plot $RAM using ($3/2.0):1:($3/2.0):(0.32):5:ytic(2) with boxxyerror lc rgb variable title "App Free DOS RAM Required", \
     $RAM using ($3+$4/2.0):1:($4/2.0):(0.32) with boxxyerror fc rgb "#CBD5E1" title "MS-DOS 3.3 Kernel (45 KB)", \
     $RAM using ($3+$4+14):1:6 with labels left tc rgb "#0F172A" font "DejaVu Sans Bold,9.2" noenhanced notitle
"""
run_gp(gp2, "02_ram_footprint.png")


# 3. 10-Year Tour Performance in DOSBox (cycles=max, in-DOS BIOS ticks, Verbose mode)
gp3 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1180,470 background rgb "#FFFFFF"
set output "{OUT}/03_perf_dosbox.png"
set title "{{/:Bold 10-Year Scripted Tour Runtime in DOSBox (TOUR3, Verbose, cycles=max)}}\\n{{/:Italic Measured in-DOS via 18.2 Hz BIOS tick counter (lower is better)}}" font "DejaVu Sans,13"
set style fill solid 0.88 border rgb "#1E293B"
set grid x lt 1 lc rgb "#E2E8F0"
set xrange [0:14.2]
set yrange [-0.7:6.7]
set xlabel "Elapsed Time in DOS (seconds, lower is better)"
set xtics 0,2,14
set ytics nomirror
unset key
set border 3 lc rgb "#334155"
set lmargin 26
set rmargin 4
set bmargin 4

$TOUR << EOD
0 "TP 7.0 Flat (Q21.10 Fixed)" 0.88 0x059669 "0.88 s  (2.2x vs 32b Watcom, 10.4x vs BC++ 3.1)"
1 "TP 7.0 Overlaid (96K buf)" 1.48 0x0D9488 "1.48 s  (faster than 32-bit Watcom!)"
2 "Watcom 32b Compact" 1.98 0x3B82F6 "1.98 s  (36 ticks)"
3 "Watcom 16b Flat (-fpc)" 2.09 0x0EA5E9 "2.09 s  (38 ticks)"
4 "Watcom 32b Exact-Go" 2.42 0x2563EB "2.42 s  (44 ticks)"
5 "Borland C++ 3.1 Flat" 9.12 0xD97706 "9.12 s  (166 ticks, EMU.LIB)"
6 "Turbo C++ 3.0 VROOMM" 9.50 0xEA580C "9.50 s  (173 ticks, EMU.LIB + VROOMM)"
EOD

plot $TOUR using ($3/2.0):1:($3/2.0):(0.32):4:ytic(2) with boxxyerror lc rgb variable, \
     $TOUR using ($3+0.18):1:5 with labels left tc rgb "#0F172A" font "DejaVu Sans Bold,9.2" noenhanced
"""
run_gp(gp3, "03_perf_dosbox.png")


# 4. Simulated 4.77 MHz IBM PC 8088 Performance (Year 1->2, Verbose, dos8088.conf cycles=330)
gp4 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1180,460 background rgb "#FFFFFF"
set output "{OUT}/04_perf_8088.png"
set title "{{/:Bold Simulated 4.77 MHz IBM PC 8088 Runtime (1 Full Year: Yr 1 -> Yr 2, Verbose)}}\\n{{/:Italic DOSBox dos8088.conf (cycles=fixed 330, 8088-class speed, lower is better)}}" font "DejaVu Sans,13"
set style fill solid 0.88 border rgb "#1E293B"
set grid x lt 1 lc rgb "#E2E8F0"
set xrange [0:355]
set yrange [-0.7:4.7]
set xlabel "Wall-Clock Time on 4.77 MHz 8088 (seconds, lower is better)"
set xtics 0,40,320
set ytics nomirror
unset key
set border 3 lc rgb "#334155"
set lmargin 26
set rmargin 4
set bmargin 4

$P88 << EOD
0 "TP 7.0 Flat (Q21.10 Fixed)" 5.00 0x059669 "5.00 s  (9.0x vs Watcom 16b, 43.9x vs BC++ 3.1!)"
1 "TP 7.0 Overlaid (96K buf)" 8.73 0x0D9488 "8.73 s  (5.1x vs Watcom 16b, 26.3x vs TC++ VROOMM)"
2 "Watcom 16b Flat (-fpc)" 44.93 0x0EA5E9 "44.93 s  (direct-call software float32)"
3 "Borland C++ 3.1 Flat" 219.37 0xD97706 "219.4 s  (3.7 min, INT 34h EMU.LIB)"
4 "Turbo C++ 3.0 VROOMM" 229.92 0xEA580C "229.9 s  (3.8 min, EMU.LIB + VROOMM)"
EOD

plot $P88 using ($3/2.0):1:($3/2.0):(0.32):4:ytic(2) with boxxyerror lc rgb variable, \
     $P88 using ($3+5):1:5 with labels left tc rgb "#0F172A" font "DejaVu Sans Bold,9.2" noenhanced
"""
run_gp(gp4, "04_perf_8088.png")


# 5. Inside TP7: Before vs After Optimization Breakdown on 4.77 MHz 8088
gp5 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1080,490 background rgb "#FFFFFF"
set output "{OUT}/05_tp7_opt_breakdown.png"
set title "{{/:Bold Turbo Pascal 7.0 Optimization Impact on 4.77 MHz 8088 (Year-End Simulation)}}\\n{{/:Italic TP7 Software Real (Before) vs Q21.10 Fixed-Point + Trade Cache + Bitsets (After)}}" font "DejaVu Sans,13"
set style fill solid 0.88 border rgb "#1E293B"
set grid y lt 1 lc rgb "#E2E8F0"
set xrange [-0.65:3.65]
set yrange [0:17.2]
set ylabel "Time per Year on 4.77 MHz 8088 (seconds)"
set xtics ("Full Year-End\\n(SimulateYear)" 0, "AI Domestic\\n(6 AI Nations)" 1, "All Economy\\n+ Religion (7)" 2, "1x World Trade\\n(PrepareTrade)" 3) nomirror font "DejaVu Sans Bold,10"
set border 3 lc rgb "#334155"
set bmargin 5
set key inside top right opaque box lc rgb "#CBD5E1" font "DejaVu Sans,10"

$OPT << EOD
0 14.87 2.52 "5.9x"
1 12.03 0.77 "15.6x"
2 2.86 1.10 "2.6x"
3 0.55 0.27 "2.0x"
EOD

plot $OPT using ($1-0.18):2:(0.34) with boxes fc rgb "#F59E0B" title "Before: TP7 Software Real (uncached AI trade)", \
     $OPT using ($1+0.18):3:(0.34) with boxes fc rgb "#059669" title "After: Q21.10 Fixed-Point + Trade Cache + Bitsets", \
     $OPT using ($1-0.18):($2+0.48):(sprintf("%.2fs", $2)) with labels center tc rgb "#92400E" font "DejaVu Sans Bold,9.5" noenhanced notitle, \
     $OPT using ($1+0.22):($3+0.48):(sprintf("%.2fs (%s)", $3, stringcolumn(4))) with labels center tc rgb "#065F46" font "DejaVu Sans Bold,9.5" noenhanced notitle
"""
run_gp(gp5, "05_tp7_opt_breakdown.png")
