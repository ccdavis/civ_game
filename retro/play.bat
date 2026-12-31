@echo off
rem Native Windows DOSBox launcher for Kalyria (Turbo Pascal 7.0 DOS edition).
rem Usage: play.bat [tandy|pcjr|pcjr160|cga|cga16|ega|mda]
setlocal
set "RETRO=%~dp0"
set "GAME=%RETRO%build\tp7ovr"
set "MACH=%~1"
if "%MACH%"=="" set "MACH=tandy"

set "DOSBOX=dosbox"
if exist "C:\Program Files (x86)\DOSBox-0.74-3\DOSBox.exe" set "DOSBOX=C:\Program Files (x86)\DOSBox-0.74-3\DOSBox.exe"
if exist "C:\Program Files\DOSBox-0.74-3\DOSBox.exe" set "DOSBOX=C:\Program Files\DOSBox-0.74-3\DOSBox.exe"

if /I "%MACH%"=="tandy"   (set "CONF=dostandy.conf" & set "ARGS=--gfx=tandy --snd=tandy")
if /I "%MACH%"=="pcjr"    (set "CONF=dospcjr.conf"  & set "ARGS=--gfx=tandy --snd=tandy")
if /I "%MACH%"=="pcjr160" (set "CONF=dospcjr.conf"  & set "ARGS=--gfx=tandy160 --snd=tandy")
if /I "%MACH%"=="cga"     (set "CONF=doscga.conf"   & set "ARGS=--gfx=cga4 --snd=spk")
if /I "%MACH%"=="cga16"   (set "CONF=doscga.conf"   & set "ARGS=--gfx=cga16 --snd=spk")
if /I "%MACH%"=="ega"     (set "CONF=dosega.conf"   & set "ARGS=--gfx=ega --snd=spk")
if /I "%MACH%"=="mda"     (set "CONF=dosmda.conf"   & set "ARGS=--gfx=none --snd=spk")

if "%CONF%"=="" (
  echo Usage: play.bat [tandy^|pcjr^|pcjr160^|cga^|cga16^|ega^|mda]
  exit /b 1
)

"%DOSBOX%" -conf "%RETRO%%CONF%" -conf "%RETRO%doswin.conf" -c "mount d \"%GAME%\"" -c "d:" -c "KALYRIA.EXE %ARGS%" -c "exit"
