; Open-Source Tandy Color Computer 3 (512K) Multi-Bank Boot ROM for Kalyria
; Boots a 720KB DS/DD CoCo 3 floppy (Drive 0, 80 cyl x 2 sides x 18 sec x 256B)
; via RS-DOS WD1793 FDC ($FF40 / $FF48-$FF4B), displays a 640x225 classical
; loading screen with a live sector-accurate gold progress bar while loading
; the Resident Kernel ($A000-$FDFF in banks $3D..$3F) and 4 x 24KB MMU Overlays
; ($4000-$9FFF in banks $27..$2F and $3A..$3C) into 512KB RAM, then jumps $A000.
;
; Disk Header at LBA 0 (Cyl 0, Side 0, Sec 1):
;   +0..3  : "K3DS"
;   +4..5  : c3x_start_lba (uint16 BE -> stored at $1FF8 for runtime driver)
;   +6..7  : c3x_sectors   (uint16 BE -> stored at $1FFA for runtime driver)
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

        ; Program MMU Task 0 BEFORE enabling MMUEN (keep $FFA4=$3C so $8000 ROM stays mapped!)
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

        ; Render the full 640x225 classical Loading Screen into VRAM Buffer A ($30..$34)
        ; BEFORE touching Drive 0 so players immediately see loading feedback!
        LBSR    BOOT_DRAW_SCR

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
RL_REM     EQU  $03E0           ; uint16 remaining sectors in current segment
RL_DST     EQU  $03E2           ; uint16 destination address ($2000-$3FFF)
RL_CYL     EQU  $03E4           ; uint8 cylinder (0..79)
RL_SIDE    EQU  $03E5           ; uint8 side (0..1)
RL_SEC     EQU  $03E6           ; uint8 sector (1..18)
RL_BANK    EQU  $03E7           ; uint8 current physical bank in $FFA1
RL_SCNT    EQU  $03E8           ; uint8 remaining segments
RL_SPTR    EQU  $03EA           ; uint16 pointer into segment table ($040A+)
RL_BAR_X   EQU  $03EC           ; uint8 live progress bar column (0..97)
RL_BAR_SUB EQU  $03ED           ; uint8 sectors per bar tick (4 -> 0)

RAM_LOADER_SRC:
        ; Switch to All-RAM mode! Now banks $3D..$3F ($A000-$FFFF) are 100% writable RAM!
        STA     $FFDF

        ; Initialize indirect FIRQ vector in top of Low RAM ($1FFC) to safe RTI
        LEAX    RL_RTI,PCR
        STX     $1FFC

        ; Initialize live progress bar state (progress bar lives inside Bank $32!)
        CLR     RL_BAR_X
        LDA     #4
        STA     RL_BAR_SUB

        ; Reset FDC & restore Drive 0 to Track 0
        LDA     #$D0
        STA     $FF48
        LBSR    FDC_DELAY
        LDA     #$29            ; Drive 0, Motor ON, Double Density, Side 0
        STA     $FF40
        LDA     #$00            ; Restore to Track 0
        STA     $FF48
        LBSR    FDC_WAIT

        ; Read LBA 0 (Cyl 0, Side 0, Sec 1) into $0400 (keeps $0200-$03DF loader intact!)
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

        ; Live sector-accurate Gold progress bar tick (every 4 sectors -> 1 byte = 4px x 8px!)
        DEC     RL_BAR_SUB
        BNE     RL_NBAR
        LDA     #4
        STA     RL_BAR_SUB
        LDA     RL_BAR_X
        CMPA    #98
        BHS     RL_NBAR
        INC     RL_BAR_X
        LDB     #$32            ; VRAM Buffer A bank 2 ($32) holds Y=135..142
        STB     $FFA1
        LDY     #$347F          ; Y=135, byte 31 (X=124px) inside Bank $32
        LEAY    A,Y             ; + RL_BAR_X (0..97)
        LDB     #8              ; 8 rows tall
        LDA     #$AA            ; Gold (4 pixels of color 2)
RL_BRW: STA     ,Y
        LEAY    160,Y
        DECB
        BNE     RL_BRW
        LDA     RL_BANK         ; Restore destination segment bank
        STA     $FFA1
RL_NBAR:

        INC     RL_SEC
        LDA     RL_SEC
        CMPA    #19
        LBLO    RL_LOOP
        LDA     #1
        STA     RL_SEC
        INC     RL_SIDE
        LDA     RL_SIDE
        CMPA    #2
        LBLO    RL_LOOP
        CLR     RL_SIDE
        INC     RL_CYL
        LBRA    RL_LOOP

RL_GO:
        ; Fill any remaining progress bar slots to 100% cleanly before jumping to kernel!
        LDA     #$32
        STA     $FFA1
RL_FIN: LDA     RL_BAR_X
        CMPA    #98
        BHS     RL_FOK
        INC     RL_BAR_X
        LDY     #$347F
        LEAY    A,Y
        LDB     #8
        LDA     #$AA
RL_FRW: STA     ,Y
        LEAY    160,Y
        DECB
        BNE     RL_FRW
        BRA     RL_FIN
RL_FOK:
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

; =============================================================================
; ROM-Resident 640x225 Classical Loading Screen Renderer (Zero Kernel RAM Cost!)
; Draws directly into VRAM Buffer A ($30..$34, $60000) before RAM loader runs.
; Scratch vars in Low RAM $0100-$010F (freely overwritten later by C BSS):
; =============================================================================
BD_OFF  EQU     $0100           ; uint16 current VRAM byte offset (0..35999)
BD_LUT  EQU     $0102           ; uint16 pointer to 16-byte 2-bpp color LUT
BD_X0   EQU     $0104           ; uint8 start byte column (0..159)
BD_CNT  EQU     $0105           ; uint8 byte width
BD_COL  EQU     $0106           ; uint8 fill byte ($00/$55/$AA/$FF)
BD_Y    EQU     $0107           ; uint8 scanline Y (0..224)

BOOT_DRAW_SCR:
        ; 1. Zero all 5 VRAM Buffer A banks ($30..$34) to Aegean Night ($00)
        LDA     #$30
        STA     BD_Y
BDS_CL: LDA     BD_Y
        STA     $FFA1
        LDX     #$2000
        LDD     #$0000
BDS_Z1: STD     ,X++
        STD     ,X++
        STD     ,X++
        STD     ,X++
        CMPX    #$4000
        BNE     BDS_Z1
        INC     BD_Y
        LDA     BD_Y
        CMPA    #$35
        BLO     BDS_CL

        ; 2. Enable GIME 640x225x4 display immediately so player sees it draw cleanly
        LDA     #$80
        STA     $FF98
        LDA     #$7D            ; 640x225x4 (225 lines, 160 BPR, 4 colors)
        STA     $FF99
        LDA     #$01            ; Border = Deep Aegean Night
        STA     $FF9A
        CLR     $FF9C
        CLR     $FF9F
        LDD     #$C000          ; Buffer A ($60000 = banks $30..$34)
        STD     $FF9D
        LDA     #$01            ; Col 0 = Deep Aegean Night
        STA     $FFB0
        LDA     #$3F            ; Col 1 = Sunlit Ivory
        STA     $FFB1
        LDA     #$36            ; Col 2 = Classical Gold
        STA     $FFB2
        LDA     #$1F            ; Col 3 = Bright Aqua
        STA     $FFB3

        ; 3. Top & bottom gold separator rules (Y=9 and Y=213 match runtime isr_vb_page!)
        LDA     #9
        LDB     #0
        LDX     #160
        LDA     #$AA
        LBSR    BD_HLINE_FULL_9
        LBSR    BD_HLINE_FULL_213

        ; 4. Classical double Gold frame around body (Y=22..200, bytes 6..153)
        LDA     #22
        LBSR    BD_HLINE_FRAME
        LDA     #25
        LBSR    BD_HLINE_FRAME
        LDA     #197
        LBSR    BD_HLINE_FRAME
        LDA     #200
        LBSR    BD_HLINE_FRAME

        ; Vertical rails for outer frame (Y=22..200, byte 6 & byte 153)
        LDA     #22
BDS_VR: STA     BD_Y
        LBSR    BD_ROW_OFF      ; D = Y * 160
        ADDD    #6
        LBSR    BD_MAP_PTR      ; X = mapped ptr in $2000-$3FFF
        LDA     ,X
        ORA     #$A0            ; Left Gold rail
        STA     ,X
        LDD     BD_OFF
        ADDD    #153
        LBSR    BD_MAP_PTR
        LDA     ,X
        ORA     #$0A            ; Right Gold rail
        STA     ,X
        LDA     BD_Y
        INCA
        CMPA    #201
        BLO     BDS_VR

        ; 5. Progress Bar Gold Outline (Y=132..145, bytes 30..129 inside Bank $32!)
        LDA     #$32
        STA     $FFA1
        ; Top border Y=132 ($3280 + 30 = $329E, 100 bytes)
        LDX     #$329E
        LDB     #100
        LDA     #$AA
BDS_PT: STA     ,X+
        DECB
        BNE     BDS_PT
        ; Bottom border Y=145 ($3AA0 + 30 = $3ABE, 100 bytes)
        LDX     #$3ABE
        LDB     #100
        LDA     #$AA
BDS_PB: STA     ,X+
        DECB
        BNE     BDS_PB
        ; Left & right vertical endcaps (Y=133..144, 12 rows, byte 30 & byte 129)
        LDX     #$333E          ; Y=133, byte 30
        LDB     #12
BDS_PE: LDA     #$80
        STA     ,X
        LDA     #$02
        STA     99,X
        LEAX    160,X
        DECB
        BNE     BDS_PE

        ; 6. Centered Classical Loading Screen Text
        ; Top status bar (Y=1): Gold (54 chars -> centered at byte col 26)
        LDU     #STR_TOP
        LDA     #1
        LDB     #26
        LDX     #BOOT_LUT_GOLD
        LBSR    BD_TEXT

        ; Title (Y=42): Gold
        LDU     #STR_TITLE
        LDA     #42
        LDB     #40             ; 39 chars -> col 20 -> byte 40 (X=160px)
        LDX     #BOOT_LUT_GOLD
        LBSR    BD_TEXT

        ; Subtitle (Y=58): Aqua
        LDU     #STR_SUB
        LDA     #58
        LDB     #34             ; 46 chars -> byte 34 (X=136px)
        LDX     #BOOT_LUT_AQUA
        LBSR    BD_TEXT

        ; Thin gold inner divider (Y=74, bytes 24..135)
        LDA     #74
        LBSR    BD_HLINE_INNER

        ; Loading header (Y=92): Ivory
        LDU     #STR_LOAD1
        LDA     #92
        LDB     #40             ; 39 chars -> byte 40
        LDX     #BOOT_LUT_IVORY
        LBSR    BD_TEXT

        ; Loading detail (Y=108): Aqua
        LDU     #STR_LOAD2
        LDA     #108
        LDB     #28             ; 51 chars -> byte 28
        LDX     #BOOT_LUT_AQUA
        LBSR    BD_TEXT

        ; Hint below progress bar (Y=166): Ivory
        LDU     #STR_WAIT
        LDA     #166
        LDB     #30             ; 49 chars -> byte 30
        LDX     #BOOT_LUT_IVORY
        LBSR    BD_TEXT

        ; Footer bar (Y=215): Gold
        LDU     #STR_FOOT
        LDA     #215
        LDB     #38             ; 41 chars -> byte 38
        LDX     #BOOT_LUT_GOLD
        LBSR    BD_TEXT
        RTS

; Helper: compute BD_OFF = A * 160 (A = Y 0..224), returns result in D and BD_OFF
BD_ROW_OFF:
        LDB     #160
        MUL
        STD     BD_OFF
        RTS

; Helper: map VRAM byte offset D into $FFA1 (bank $30 + D>>13), return ptr in X
BD_MAP_PTR:
        PSHS    A,B
        LSRA
        LSRA
        LSRA
        LSRA
        LSRA
        ADDA    #$30
        STA     $FFA1
        PULS    A,B
        ANDA    #$1F
        ADDA    #$20
        TFR     D,X
        RTS

; Helper: draw horizontal line at Y=A from byte X0=B for CNT=Y bytes with color $AA
BD_HLINE_FULL_9:
        LDA     #9
        LDB     #0
        LDY     #160
        BRA     BD_HLINE_DO
BD_HLINE_FULL_213:
        LDA     #213
        LDB     #0
        LDY     #160
        BRA     BD_HLINE_DO
BD_HLINE_FRAME:
        LDB     #6
        LDY     #148
        BRA     BD_HLINE_DO
BD_HLINE_INNER:
        LDB     #24
        LDY     #112
BD_HLINE_DO:
        PSHS    B,Y
        LBSR    BD_ROW_OFF      ; D = Y * 160
        LDB     ,S              ; X0
        CLRA
        ADDD    BD_OFF
        STD     BD_OFF
        LDY     1,S             ; count
BD_HLL: LDD     BD_OFF
        LBSR    BD_MAP_PTR
        LDA     #$AA
        STA     ,X
        LDD     BD_OFF
        ADDD    #1
        STD     BD_OFF
        LEAY    -1,Y
        BNE     BD_HLL
        PULS    B,Y,PC

; Helper: draw NUL-terminated ASCII string at U, scanline Y=A, byte col X0=B, LUT=X
BD_TEXT:
        STX     BD_LUT
        STB     BD_X0
        STA     BD_Y
BDT_CH: LDA     ,U+
        BEQ     BDT_DN
        SUBA    #32
        BPL     BDT_OK
        CLRA
BDT_OK: LDB     #8
        MUL
        ADDD    #BOOT_FONT
        TFR     D,Y             ; Y -> 8-byte glyph bitmap
        LDA     BD_Y
        LBSR    BD_ROW_OFF      ; BD_OFF = Y * 160
        LDB     BD_X0
        CLRA
        ADDD    BD_OFF
        STD     BD_OFF          ; top-left byte offset of glyph
        LDB     #8              ; 8 scanlines per glyph
BDT_RW: PSHS    B
        LDA     ,Y+             ; glyph row bits
        PSHS    A               ; save bits on stack
        LSRA
        LSRA
        LSRA
        LSRA                    ; high nibble (0..15)
        LDX     BD_LUT
        LDA     A,X             ; 2-bpp left 4 pixels
        PSHS    A
        LDD     BD_OFF
        LBSR    BD_MAP_PTR
        PULS    A
        STA     ,X
        LDA     ,S+             ; restore glyph row bits
        ANDA    #$0F            ; low nibble (0..15)
        LDX     BD_LUT
        LDA     A,X             ; 2-bpp right 4 pixels
        PSHS    A
        LDD     BD_OFF
        ADDD    #1
        LBSR    BD_MAP_PTR
        PULS    A
        STA     ,X
        LDD     BD_OFF
        ADDD    #160
        STD     BD_OFF
        PULS    B
        DECB
        BNE     BDT_RW
        LDA     BD_X0
        ADDA    #2              ; advance 8 pixels (2 bytes)
        STA     BD_X0
        BRA     BDT_CH
BDT_DN: RTS

; 2-bpp color expansion tables (4 pixels/byte for colors 1=Ivory, 2=Gold, 3=Aqua)
BOOT_LUT_IVORY:
        FCB     $00,$01,$04,$05,$10,$11,$14,$15,$40,$41,$44,$45,$50,$51,$54,$55
BOOT_LUT_GOLD:
        FCB     $00,$02,$08,$0A,$20,$22,$28,$2A,$80,$82,$88,$8A,$A0,$A2,$A8,$AA
BOOT_LUT_AQUA:
        FCB     $00,$03,$0C,$0F,$30,$33,$3C,$3F,$C0,$C3,$CC,$CF,$F0,$F3,$FC,$FF

STR_TOP:
        FCC     "KALYRIA: CHRONICLES OF THE LONG DESCENT  (CoCo 3 512K)"
        FCB     0
STR_TITLE:
        FCC     "KALYRIA: CHRONICLES OF THE LONG DESCENT"
        FCB     0
STR_SUB:
        FCC     "TANDY COLOR COMPUTER 3 (512K) -- GIME 32-COLOR"
        FCB     0
STR_LOAD1:
        FCC     "UNROLLING THE CHRONICLE FROM DRIVE 0..."
        FCB     0
STR_LOAD2:
        FCC     "Loading Resident Kernel & 4 MMU Overlays (512K RAM)"
        FCB     0
STR_WAIT:
        FCC     "Please wait while the 720KB chronicle disk loads."
        FCB     0
STR_FOOT:
        FCC     "Drive 0: Reading Kernel & MMU Overlays..."
        FCB     0

        INCLUDE "boot_font.inc"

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
