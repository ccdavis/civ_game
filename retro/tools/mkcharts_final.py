#!/usr/bin/env python3
"""mkcharts_final.py - Generate Part II (Apples-to-Apples) comparison charts (06..09)
while preserving the original Part I (Idiomatic Port) charts (01..05) untouched."""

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


# 6. Final Apples-to-Apples Disk Footprint (DOS Targets Stacked + Before/After delta)
gp6 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1380,560 background rgb "#FFFFFF"
set output "{OUT}/06_final_disk_size.png"
set multiplot layout 1,2 title "{{/:Bold Final Apples-to-Apples Disk Footprint (Q21.10 Fixed-Point C++ vs. Turbo Pascal 7.0)}}" font "DejaVu Sans,14.5"

# --- Left Panel: DOS Targets Stacked Breakdown ---
set title "Final DOS Disk Breakdown (.EXE + .OVR + .STR)" font "DejaVu Sans,12"
set style fill solid 0.88 border rgb "#1E293B"
set grid x lt 1 lc rgb "#E2E8F0"
set xrange [0:1040]
set yrange [-0.7:6.9]
set xtics 0,200,1000
set xlabel "Total Size on Disk (KB, lower is better)"
set ytics nomirror
set border 3 lc rgb "#334155"
set lmargin 26
set rmargin 3
set bmargin 4
set key inside bottom right opaque box lc rgb "#CBD5E1" font "DejaVu Sans,9.2"

set arrow 1 from 360,-0.7 to 360,6.7 nohead dt 2 lw 2 lc rgb "#DC2626" front
set label 1 "360 KB Floppy Limit" at 376,1.35 tc rgb "#DC2626" font "DejaVu Sans Bold,9.2" front

$FDISK << EOD
0 "TP 7.0 Overlaid" 52.1 211.8 41.2 "305 KB"
1 "TP 7.0 Flat" 271.9 0.0 41.2 "313 KB"
2 "Watcom 32b Compact" 497.5 0.0 118.4 "616 KB"
3 "Watcom 16b Flat" 500.2 0.0 118.4 "619 KB"
4 "Borland C++ 3.1 Flat" 558.9 0.0 118.4 "677 KB"
5 "Watcom 32b Exact-Go" 655.6 0.0 105.7 "761 KB"
6 "Turbo C++ 3.0 VROOMM*" 710.5 0.0 118.4 "829 KB"
EOD

plot $FDISK using ($3/2.0):1:($3/2.0):(0.32):ytic(2) with boxxyerror fc rgb "#2563EB" title ".EXE (Code+Data)", \
     $FDISK using ($3+$4/2.0):1:($4/2.0):(0.32) with boxxyerror fc rgb "#0D9488" title ".OVR (Overlay)", \
     $FDISK using ($3+$4+$5/2.0):1:($5/2.0):(0.32) with boxxyerror fc rgb "#94A3B8" title ".STR (String Pool)", \
     $FDISK using ($3+$4+$5+16):1:6 with labels left tc rgb "#0F172A" font "DejaVu Sans Bold,9.2" noenhanced notitle

unset arrow 1
unset label 1

# --- Right Panel: Before vs After Disk Size on Compact C++ Builds ---
set title "C++ Disk Savings: Float32 (Before) vs. Q21.10 Fixed (After)" font "DejaVu Sans,12"
set xrange [-0.6:3.6]
set yrange [0:960]
set xtics ("Watcom\\n32b Comp" 0, "Watcom\\n16b Flat" 1, "Borland C++\\n3.1 Flat" 2, "Turbo C++\\n3.0 VROOMM" 3) nomirror font "DejaVu Sans Bold,9.5"
set ylabel "Total Disk Size (KB)"
set xlabel ""
unset grid
set grid y lt 1 lc rgb "#E2E8F0"
set lmargin 10
set rmargin 3
set bmargin 5
set key inside top left opaque box lc rgb "#CBD5E1" font "DejaVu Sans,9.2"

$DSAV << EOD
0 659.9 615.9 "-44 KB"
1 662.4 618.6 "-44 KB"
2 704.8 677.3 "-28 KB"
3 837.9 828.9 "-9 KB"
EOD

plot $DSAV using ($1-0.18):2:(0.34) with boxes fc rgb "#94A3B8" title "Before: C++ Float32 + FP Runtime", \
     $DSAV using ($1+0.18):3:(0.34) with boxes fc rgb "#2563EB" title "After: C++ Q21.10 Scalar Fixed-Point", \
     $DSAV using ($1-0.18):($2+24):(sprintf("%.0fK", $2)) with labels center tc rgb "#475569" font "DejaVu Sans Bold,9" noenhanced notitle, \
     $DSAV using ($1+0.18):($3+24):(sprintf("%.0fK", $3)) with labels center tc rgb "#1E40AF" font "DejaVu Sans Bold,9" noenhanced notitle, \
     $DSAV using ($1+0.18):($3-48):4 with labels center tc rgb "#FFFFFF" font "DejaVu Sans Bold,8.8" noenhanced notitle

unset multiplot
"""
run_gp(gp6, "06_final_disk_size.png")


# 7. Final Apples-to-Apples RAM Footprint (Total PC RAM w/ 45 KB DOS)
gp7 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1240,600 background rgb "#FFFFFF"
set output "{OUT}/07_final_ram_footprint.png"
set title "{{/:Bold Final Apples-to-Apples Total PC RAM Needed (Q21.10 C++ vs. TP 7.0 + approx. 45 KB DOS)}}\\n{{/:Italic Empirical LOADFIX binary search in 640 KB DOSBox (Verbose mode, lower is better)}}" font "DejaVu Sans,13"
set style fill solid 0.88 border rgb "#1E293B"
set grid x lt 1 lc rgb "#E2E8F0"
set xrange [0:1150]
set yrange [-0.7:8.6]
set xlabel "Estimated Total PC RAM Required (KB, lower is better)"
set xtics 0,128,1024
set ytics nomirror
set border 3 lc rgb "#334155"
set lmargin 30
set rmargin 4
set bmargin 4
set key inside bottom right opaque box lc rgb "#CBD5E1" font "DejaVu Sans,9.5"

set arrow 1 from 256,-0.7 to 256,7.6 nohead dt 2 lw 1.8 lc rgb "#0D9488" front
set label 1 "256 KB\\nPC 5150 / PCjr" at 256,8.12 center tc rgb "#0D9488" font "DejaVu Sans Bold,8.8" front

set arrow 2 from 384,-0.7 to 384,7.6 nohead dt 2 lw 1.8 lc rgb "#059669" front
set label 2 "384 KB\\nPC/XT" at 384,8.12 center tc rgb "#059669" font "DejaVu Sans Bold,8.8" front

set arrow 3 from 512,-0.7 to 512,7.6 nohead dt 2 lw 1.8 lc rgb "#D97706" front
set label 3 "512 KB\\nPC/XT" at 512,8.12 center tc rgb "#D97706" font "DejaVu Sans Bold,8.8" front

set arrow 4 from 640,-0.7 to 640,7.6 nohead dt 2 lw 2.2 lc rgb "#DC2626" front
set label 4 "640 KB DOS\\nConventional Limit" at 640,8.12 center tc rgb "#DC2626" font "DejaVu Sans Bold,8.8" front

$FRAM << EOD
0 "TP 7.0 Ovr (48K buf est.)" 176 45 0x0D9488 "221 KB  (fits 256K PC 5150 / PCjr!)"
1 "TP 7.0 Ovr (96K buf)" 224 45 0x0D9488 "269 KB  (224K free DOS)"
2 "TP 7.0 Flat (no overlays)" 317 45 0x059669 "362 KB  (317K free DOS — still 123K below TC++ ovr!)"
3 "Turbo C++ 3.0 VROOMM (Q21.10)" 440 45 0xEA580C "485 KB  (440K free DOS, -13K vs float)"
4 "Watcom 16b Flat (Q21.10)" 509 45 0x0EA5E9 "554 KB  (509K free DOS, -23K vs float)"
5 "Borland C++ 3.1 Flat (Q21.10)" 546 45 0xD97706 "591 KB  (546K free DOS, -21K vs float)"
6 "Watcom 32b Compact (Q21.10)" 635 45 0x3B82F6 "680 KB  (needs 386 + 1 MB)"
7 "Watcom 32b Exact-Go (double)" 805 45 0x2563EB "850 KB  (needs 386 + 2 MB)"
EOD

plot $FRAM using ($3/2.0):1:($3/2.0):(0.32):5:ytic(2) with boxxyerror lc rgb variable title "App Free DOS RAM Required", \
     $FRAM using ($3+$4/2.0):1:($4/2.0):(0.32) with boxxyerror fc rgb "#CBD5E1" title "MS-DOS 3.3 Kernel (45 KB)", \
     $FRAM using ($3+$4+14):1:6 with labels left tc rgb "#0F172A" font "DejaVu Sans Bold,9.0" noenhanced notitle
"""
run_gp(gp7, "07_final_ram_footprint.png")


# 8. Before vs After TOUR3 (10y, DOSBox cycles=max) — C++ Speedup + TP7 Reference
gp8 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1240,540 background rgb "#FFFFFF"
set output "{OUT}/08_final_perf_dosbox.png"
set title "{{/:Bold 10-Year Scripted Tour (TOUR3, Verbose, DOSBox cycles=max): Idiomatic C++ vs. Q21.10 C++ vs. TP 7.0}}\\n{{/:Italic Measured in-DOS via 18.2 Hz BIOS tick counter (median of 3 runs, lower is better)}}" font "DejaVu Sans,13"
set style fill solid 0.88 border rgb "#1E293B"
set grid y lt 1 lc rgb "#E2E8F0"
set xrange [-0.65:5.65]
set yrange [0:11.2]
set ylabel "Elapsed Time in DOS (seconds, lower is better)"
set xtics ("TP 7.0\\nFlat" 0, "TP 7.0\\nOverlaid" 1, "Watcom 32b\\nCompact" 2, "Watcom 16b\\nFlat" 3, "Borland C++\\n3.1 Flat" 4, "Turbo C++\\n3.0 VROOMM" 5) nomirror font "DejaVu Sans Bold,9.8"
set border 3 lc rgb "#334155"
set bmargin 5
set key inside top left opaque box lc rgb "#CBD5E1" font "DejaVu Sans,9.8"

$T3CMP << EOD
0 0.88 0.88 "TP7"
1 1.48 1.48 "TP7"
2 1.98 1.59 "1.25x"
3 2.09 1.81 "1.15x"
4 9.12 1.92 "4.75x"
5 9.50 2.31 "4.11x"
EOD

plot $T3CMP using ($1-0.18):($1>=2?$2:1/0):(0.34) with boxes fc rgb "#F59E0B" title "Before: Idiomatic C++ (Float32 / EMU.LIB / Uncached)", \
     $T3CMP using ($1+0.18):($1>=2?$3:1/0):(0.34) with boxes fc rgb "#2563EB" title "After: C++ w/ Q21.10 Fixed + Trade/Prov Cache + Raw I/O", \
     $T3CMP using ($1):($1<2?$3:1/0):(0.48) with boxes fc rgb "#059669" title "Turbo Pascal 7.0 (Q21.10 Fixed + Native Bitsets)", \
     $T3CMP using ($1-0.18):($1>=2?$2+0.32:1/0):(sprintf("%.2fs", $2)) with labels center tc rgb "#92400E" font "DejaVu Sans Bold,9.0" noenhanced notitle, \
     $T3CMP using ($1+0.20):($1>=2?$3+0.68:1/0):(sprintf("%.2fs\\n(%s)", $3, stringcolumn(4))) with labels center tc rgb "#1E3A8A" font "DejaVu Sans Bold,8.8" noenhanced notitle, \
     $T3CMP using ($1):($1<2?$3+0.35:1/0):(sprintf("%.2fs", $3)) with labels center tc rgb "#065F46" font "DejaVu Sans Bold,9.5" noenhanced notitle
"""
run_gp(gp8, "08_final_perf_dosbox.png")


# 9. Simulated 4.77 MHz IBM PC 8088 — 2-Panel: Before vs After C++ Leap + Final Apples-to-Apples Ranking
gp9 = f"""
set terminal pngcairo enhanced font "DejaVu Sans,11" size 1380,540 background rgb "#FFFFFF"
set output "{OUT}/09_final_perf_8088.png"
set multiplot layout 1,2 title "{{/:Bold Simulated 4.77 MHz IBM PC 8088 (Yr 1 -> Yr 2, Verbose): C++ Speedup and Final Apples-to-Apples Ranking}}" font "DejaVu Sans,13.5"

# --- Left Panel: Before vs After on 16-bit C++ (log/linear showing massive 3x-14x drop) ---
set title "16-Bit C++ Speedup on 4.77 MHz 8088 (Before vs. After)" font "DejaVu Sans,11.5"
set style fill solid 0.88 border rgb "#1E293B"
set grid y lt 1 lc rgb "#E2E8F0"
set xrange [-0.65:2.65]
set yrange [0:268]
set ylabel "Time for Yr 1 -> Yr 2 on 4.77 MHz 8088 (seconds)"
set xtics ("Watcom 16b\\nFlat" 0, "Borland C++\\n3.1 Flat" 1, "Turbo C++\\n3.0 VROOMM" 2) nomirror font "DejaVu Sans Bold,10"
set border 3 lc rgb "#334155"
set bmargin 5
set lmargin 10
set rmargin 3
set key inside top left opaque box lc rgb "#CBD5E1" font "DejaVu Sans,9.2"

$C88 << EOD
0 44.93 14.94 "3.0x"
1 219.37 15.54 "14.1x"
2 229.92 18.45 "12.5x"
EOD

plot $C88 using ($1-0.18):2:(0.34) with boxes fc rgb "#F59E0B" title "Before: C++ Float32 / EMU.LIB", \
     $C88 using ($1+0.18):3:(0.34) with boxes fc rgb "#2563EB" title "After: C++ Q21.10 + Caches + Raw I/O", \
     $C88 using ($1-0.18):($2+8):(sprintf("%.1fs", $2)) with labels center tc rgb "#92400E" font "DejaVu Sans Bold,9.5" noenhanced notitle, \
     $C88 using ($1+0.20):($3+20):(sprintf("%.1fs\\n(%s!)", $3, stringcolumn(4))) with labels center tc rgb "#1E3A8A" font "DejaVu Sans Bold,9.2" noenhanced notitle

# --- Right Panel: Final Apples-to-Apples Ranking on 4.77 MHz 8088 ---
set title "Final Apples-to-Apples Ranking (All 5 16-Bit Builds on 8088)" font "DejaVu Sans,11.5"
unset grid
set grid x lt 1 lc rgb "#E2E8F0"
set xrange [0:33.5]
set yrange [-0.7:4.7]
set xtics 0,5,30
set xlabel "Time for Yr 1 -> Yr 2 on 4.77 MHz 8088 (seconds, lower is better)"
set ylabel ""
set ytics nomirror
unset key
set lmargin 26
set rmargin 3
set bmargin 5

$F88 << EOD
0 "TP 7.0 Flat (Q21.10)" 5.00 0x059669 "5.00 s  (3.0x faster than Watcom/BC++!)"
1 "TP 7.0 Overlaid (96K)" 8.73 0x0D9488 "8.73 s  (1.7x-2.1x faster than all C++!)"
2 "Watcom 16b Flat (Q21.10)" 14.94 0x0EA5E9 "14.94 s  (down from 44.9 s)"
3 "Borland C++ 3.1 (Q21.10)" 15.54 0xD97706 "15.54 s  (down from 219.4 s!)"
4 "Turbo C++ 3.0 VROOMM" 18.45 0xEA580C "18.45 s  (down from 229.9 s!)"
EOD

plot $F88 using ($3/2.0):1:($3/2.0):(0.32):4:ytic(2) with boxxyerror lc rgb variable, \
     $F88 using ($3+0.55):1:5 with labels left tc rgb "#0F172A" font "DejaVu Sans Bold,8.9" noenhanced

unset multiplot
"""
run_gp(gp9, "09_final_perf_8088.png")
