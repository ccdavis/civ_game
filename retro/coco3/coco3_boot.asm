; Open-Source Tandy Color Computer 3 (512K) Multi-Bank Boot ROM for Kalyria
; Boots a 720KB DS/DD CoCo 3 floppy (Drive 0, 80 cyl x 2 sides x 18 sec x 256B)
; via RS-DOS WD1793 FDC ($FF40 / $FF48-$FF4B), loads the Resident Kernel
; ($A000-$FDFF in banks $3D..$3F) and 4 x 24KB MMU Overlays ($4000-$9FFF in
; banks $27..$2F and $3A..$3C) into 512KB RAM, then jumps to $A000.
;
; Disk Header at LBA 0 (Cyl 0, Side 0, Sec 1):
;   +0..3  : "K3DS"
;   +4..5  : c3x_start_lba (uint16 BE -> stored at $03F0 for runtime driver)
;   +6..7  : c3x_sectors   (uint16 BE -> stored at $03F2 for runtime driver)
;   +8     : seg_count     (uint8, 5 segments stored sequentially from LBA 1)
;   +9     : reserved (0)
;   +10+4i : [num_sectors_hi, num_sectors_lo, first_bank, 0]

        ORG     $8000

BOOT_ENTRY:
        ORCC    #$50            ; Mask IRQ & FIRQ
        LDS     #$1FF0          ; Stack in always-resident bank $07 ($0000-$1FF7)
        STA     $FFD9           ; Enable 1.79 MHz double speed!

        ; Configure MC6821 PIA0 (Keyboard: Port A=in, Port B=out) & PIA1 (DAC: Port A=$FC out)
        CLR     $FF01           ; PIA0 CRA bit2=0 -> select DDRA
        CLR     $FF00           ; PIA0 DDRA = $00 (keyboard row inputs)
        CLR     $FF03           ; PIA0 CRB bit2=0 -> select DDRB
        LDA     #$FF
        STA     $FF02           ; PIA0 DDRB = $FF (keyboard column strobe outputs)
        CLR     $FF21           ; PIA1 CRA bit2=0 -> select DDRA
        LDA     #$FC
        STA     $FF20           ; PIA1 DDRA = $FC (bits 7..2 = 6-bit DAC outputs)
        CLR     $FF23           ; PIA1 CRB bit2=0 -> select DDRB
        LDA     #$FA
        STA     $FF22           ; PIA1 DDRB = $FA (1-bit sound + VDG outputs)

        ; Select PIA Data Registers & silence all PIA interrupts + mute audio mux (CB2=0)
        LDA     #$34
        STA     $FF01
        STA     $FF03
        STA     $FF21
        STA     $FF23
        LDA     #$FF
        STA     $FF02           ; All keyboard columns high (idle)
        LDA     #$80
        STA     $FF20           ; DAC midpoint (silent)
        LDA     $FF00
        LDA     $FF02
        LDA     $FF20
        LDA     $FF22

        ; Program MMU Task 0 BEFORE enabling MMUEN (MUST keep $FFA4=$3C so $8000 ROM stays mapped!)
        LDA     #$07
        STA     $FFA0           ; $0000-$1FFF -> bank $07 (Low RAM + Stack)
        LDA     #$30
        STA     $FFA1           ; $2000-$3FFF -> Window A (bank loader / VRAM)
        LDA     #$3A
        STA     $FFA2
        LDA     #$3B
        STA     $FFA3
        LDA     #$3C
        STA     $FFA4           ; $8000-$9FFF -> bank $3C (32K Boot ROM while TY=0!)
        LDA     #$3D
        STA     $FFA5           ; $A000-$BFFF -> Resident Kernel bank 0
        LDA     #$3E
        STA     $FFA6           ; $C000-$DFFF -> Resident Kernel bank 1
        LDA     #$3F
        STA     $FFA7           ; $E000-$FFFF -> Resident Kernel bank 2 + I/O + Vecs

        ; Enable CoCo 3 GIME + MMUEN + MC3 + MC2 (SCS $FF40-$FF4F FDC!) + 32K Internal ROM ($4E)
        LDA     #$4E
        STA     $FF90
        CLR     $FF91           ; Task 0, HSYNC timer clock

        ; Copy position-independent RAM loader into $0200 (bank $07, <$3C -> always RAM!)
        LDX     #RAM_LOADER_SRC
        LDY     #$0200
L_copy: LDD     ,X++
        STD     ,Y++
        CMPX    #RAM_LOADER_END
        BLO     L_copy

        JMP     $0200

; ---- 100% Position-Independent 6809 RAM Bootloader (copied to $0200!) ----
; Scratch vars live at $03E0-$03FF:
RL_REM  EQU     $03E0           ; uint16 remaining sectors in current segment
RL_DST  EQU     $03E2           ; uint16 destination address ($2000-$3FFF)
RL_CYL  EQU     $03E4           ; uint8 cylinder (0..79)
RL_SIDE EQU     $03E5           ; uint8 side (0..1)
RL_SEC  EQU     $03E6           ; uint8 sector (1..18)
RL_BANK EQU     $03E7           ; uint8 current physical bank in $FFA1
RL_SCNT EQU     $03E8           ; uint8 remaining segments
RL_SPTR EQU     $03EA           ; uint16 pointer into segment table ($030A+)

RAM_LOADER_SRC:
        ; Switch to All-RAM mode! Now banks $3D..$3F ($A000-$FFFF) are 100% writable RAM!
        STA     $FFDF

        ; Initialize indirect FIRQ vector in top of Low RAM ($1FFC) to safe RTI
        LEAX    RL_RTI,PCR
        STX     $1FFC

        ; Minimal GIME dark Aegean blue loading screen while loading segments
        LDA     #$80
        STA     $FF98
        LDA     #$7D            ; 640x225x4
        STA     $FF99
        LDA     #$01
        STA     $FF9A
        STA     $FFB0
        LDA     #$36
        STA     $FFB2
        LDD     #$C000          ; Buffer A ($60000 = bank $30)
        STD     $FF9D

        ; Reset FDC & restore Drive 0 to Track 0
        LDA     #$D0
        STA     $FF48
        LBSR    FDC_DELAY
        LDA     #$29            ; Drive 0, Motor ON, Double Density, Side 0
        STA     $FF40
        LDA     #$00            ; Restore to Track 0
        STA     $FF48
        LBSR    FDC_WAIT

        ; Read LBA 0 (Cyl 0, Side 0, Sec 1) into $0400 (keeps $0200-$0360 loader intact!)
        CLR     $FF49           ; Track 0
        LDA     #1
        STA     $FF4A           ; Sector 1
        LDX     #$0400
        LBSR    FDC_READ_SEC

        ; Save C3X LBA/Count into $1FF8..$1FFB for runtime C driver (safely above stack!)
        LDD     $0404           ; c3x_start_lba
        STD     $1FF8
        LDD     $0406           ; c3x_sectors
        STD     $1FFA

        ; Initialize sequential disk position at LBA 1 (Cyl 0, Side 0, Sec 2)
        CLR     RL_CYL
        CLR     RL_SIDE
        LDA     #2
        STA     RL_SEC

        ; Initialize segment loop from $0408 (seg_count) and $040A (descriptors)
        LDA     $0408
        STA     RL_SCNT
        LDD     #$040A
        STD     RL_SPTR

RL_SEG:
        TST     RL_SCNT
        LBEQ    RL_GO
        DEC     RL_SCNT

        LDY     RL_SPTR
        LDD     ,Y++            ; num_sectors
        STD     RL_REM
        LDA     ,Y++            ; first_bank (and skip pad byte)
        STA     RL_BANK
        STA     $FFA1           ; Map first_bank into $2000-$3FFF
        STY     RL_SPTR

        LDD     #$2000
        STD     RL_DST

RL_LOOP:
        LDD     RL_REM
        BEQ     RL_SEG
        SUBD    #1
        STD     RL_REM

        LDA     #$29
        TST     RL_SIDE
        BEQ     RL_S0
        LDA     #$69            ; Side 1
RL_S0:  STA     $FF40

        LDA     $FF49
        CMPA    RL_CYL
        BEQ     RL_AT_CYL
        LDA     RL_CYL
        STA     $FF4B
        LDA     #$18            ; Seek
        STA     $FF48
        LBSR    FDC_WAIT
RL_AT_CYL:
        LDA     RL_SEC
        STA     $FF4A
        LDX     RL_DST
        LBSR    FDC_READ_SEC
        CMPX    #$4000
        BLO     RL_NOBK
        INC     RL_BANK
        LDA     RL_BANK
        STA     $FFA1
        LDX     #$2000
RL_NOBK:
        STX     RL_DST

        INC     RL_SEC
        LDA     RL_SEC
        CMPA    #19
        BLO     RL_LOOP
        LDA     #1
        STA     RL_SEC
        INC     RL_SIDE
        LDA     RL_SIDE
        CMPA    #2
        BLO     RL_LOOP
        CLR     RL_SIDE
        INC     RL_CYL
        BRA     RL_LOOP

RL_GO:
        CLR     $FF40           ; Motor off
        LDS     #$1FF0          ; Final 6809 stack in always-mapped low RAM bank $07!
        JMP     $A000           ; Jump to Resident Kernel program_start!

RL_RTI:
        RTI

FDC_READ_SEC:
        LDA     #$80            ; Read Sector command
        STA     $FF48
        BSR     FDC_DELAY
RL_RDW: LDA     $FF48
        BITA    #$02            ; DRQ?
        BNE     RL_RDB
        BITA    #$01            ; Busy?
        BNE     RL_RDW
        RTS
RL_RDB: LDA     $FF4B
        STA     ,X+
        BRA     RL_RDW

FDC_WAIT:
        BSR     FDC_DELAY
RL_WT:  LDA     $FF48
        BITA    #$01
        BNE     RL_WT
        RTS

FDC_DELAY:
        LDB     #6
RL_DL:  DECB
        BNE     RL_DL
        RTS
RAM_LOADER_END:

        ; $FFE0-$FFFF ALWAYS maps to Internal ROM even in All-RAM mode (TY=1)!
        ; Put 6-byte hardware vector trampolines right here in $FFE0-$FFEF:
        ZMB     $FFE0-*
ROM_FIRQ:
        JMP     [$1FFC]         ; Indirect FIRQ -> runtime C gime_firq_isr!
ROM_RTI:
        RTI                     ; Safe NMI (RS-DOS FDC) / IRQ / SWI return!

        ZMB     $FFF0-*
        FDB     ROM_RTI         ; $FFF0 Reserved
        FDB     ROM_RTI         ; $FFF2 SWI3
        FDB     ROM_RTI         ; $FFF4 SWI2
        FDB     ROM_FIRQ        ; $FFF6 FIRQ -> $FFE0 -> JMP [$1FFC]
        FDB     ROM_RTI         ; $FFF8 IRQ
        FDB     ROM_RTI         ; $FFFA SWI
        FDB     ROM_RTI         ; $FFFC NMI  -> RTI (WD2793 Double-Density INTRQ!)
        FDB     BOOT_ENTRY      ; $FFFE RESET -> $8000
