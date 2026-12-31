{$IFNDEF FPC}
  {$G-}          { Pure 8088/8086 instructions }
  {$N-,E-}       { Pure integer / fixed-point: zero FPU or FP emulation needed }
  {$R-,S+,I+,B-,V-,X+,A+}
  {$IFDEF OVERLAY}
    {$F+,O+}
  {$ELSE}
    {$F+}
  {$ENDIF}
{$ELSE}
  {$MODE TP}
  {$H-}
{$ENDIF}
