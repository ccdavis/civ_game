{$I KDefs.inc}
{$IFNDEF FPC}{$O-}{$ENDIF}
unit KPager;

{ Keeps the text game readable on a real 80x25 screen: wraps long lines at a word instead of
  in the middle of one, and stops with a "more" prompt before a full screen scrolls away.
  It is installed over Output only when a person is at the keyboard and the screen, so games
  played from a script, or written to a file, are not changed by it. }

interface

procedure PagerInstall;
procedure PagerReset;                      { the player has answered: start counting again }
procedure PagerBreak(const msg: string);   { stop here until a key is pressed }
procedure PagerHold(hold: Boolean);        { text is coming a letter at a time: keep words whole }
procedure PagerPicture(on: Boolean);       { a drawing made of letters: keep every line as it is }
function PagerJoins(next: Char): Boolean;  { may the next line of a paragraph follow on this one? }

implementation

{$IFDEF FPC}

procedure PagerInstall; begin end;
procedure PagerReset; begin end;
procedure PagerBreak(const msg: string); begin end;
procedure PagerHold(hold: Boolean); begin end;
procedure PagerPicture(on: Boolean); begin end;
function PagerJoins(next: Char): Boolean; begin PagerJoins := False; end;

{$ELSE}

uses Dos;

const
  WRAP_COL  = 79;
  PAGE_ROWS = 23;

type
  TCharBuf = array[0..32767] of Char;
  PCharBuf = ^TCharBuf;

var
  gOn, gSkip, gAtStart, gHold, gWrapped, gPicture: Boolean;
  gCol, gRows, gIndent: Integer;
  gWord: string[80];

procedure Emit(const s: string);
var
  r: Registers;
begin
  if Length(s) = 0 then Exit;
  r.AH := $40;
  r.BX := 1;
  r.CX := Length(s);
  r.DS := Seg(s);
  r.DX := Ofs(s) + 1;
  MsDos(r);
end;

function WaitKey: Char;
var
  r: Registers;
begin
  r.AH := $00;
  Intr($16, r);
  WaitKey := Chr(r.AL);
end;

procedure Stop(const msg: string);
var
  blank: string;
begin
  Emit(msg);
  if WaitKey = #27 then gSkip := True;
  blank[0] := Chr(Length(msg));
  FillChar(blank[1], Length(msg), ' ');
  Emit(#13 + blank + #13);
  gRows := 0;
end;

procedure MorePage;
begin
  if (gRows >= PAGE_ROWS) and (not gSkip) then
    Stop('  -- More: any key, or Esc for the rest --');
end;

procedure EndLine;
begin
  MorePage;
  Emit(#13#10);
  Inc(gRows);
  gCol := 0;
end;

procedure PutWord;
var
  i: Integer;
begin
  if Length(gWord) = 0 then Exit;
  if (gCol + Length(gWord) > WRAP_COL) and (gCol > gIndent) then
  begin
    EndLine;
    gWrapped := True;
    MorePage;
    for i := 1 to gIndent do Emit(' ');
    gCol := gIndent;
  end;
  MorePage;
  Emit(gWord);
  Inc(gCol, Length(gWord));
  gWord := '';
  gAtStart := False;
end;

procedure PutCh(ch: Char);
begin
  case ch of
    #13: ;
    #10: begin
      PutWord;
      EndLine;
      gAtStart := True;
      gWrapped := False;
      gIndent := 0;
    end;
    ' ': begin
      PutWord;
      if gAtStart then Inc(gIndent);
      if gCol < WRAP_COL then
      begin
        MorePage;
        Emit(' ');
        Inc(gCol);
      end;
    end;
  else
    gWord := gWord + ch;
    if Length(gWord) >= WRAP_COL - 1 then PutWord;
  end;
end;

procedure Drain(var t: TextRec);
var
  i: Word;
begin
  if t.BufPos > 0 then
    for i := 0 to t.BufPos - 1 do PutCh(PCharBuf(t.BufPtr)^[i]);
  t.BufPos := 0;
end;

{$F+}
function PagerInOut(var t: TextRec): Integer;
begin
  Drain(t);
  PagerInOut := 0;
end;

function PagerFlush(var t: TextRec): Integer;
begin
  Drain(t);
  if not gHold then PutWord;
  PagerFlush := 0;
end;
{$F-}

procedure PagerReset;
begin
  gCol := 0; gRows := 0; gIndent := 0;
  gAtStart := True; gSkip := False; gHold := False; gWrapped := False;
  gWord := '';
end;

procedure PagerInstall;
begin
  if gOn then Exit;
  gOn := True;
  PagerReset;
  with TextRec(Output) do
  begin
    InOutFunc := @PagerInOut;
    FlushFunc := @PagerFlush;
  end;
end;

procedure PagerBreak(const msg: string);
begin
  if not gOn then Exit;
  PagerReset;
  Stop(msg);
  PagerReset;
end;

procedure PagerHold(hold: Boolean);
begin
  gHold := hold;
  if gOn and (not hold) then PutWord;
end;

procedure PagerPicture(on: Boolean);
begin
  gPicture := on;
end;

function PagerJoins(next: Char): Boolean;
begin
  PagerJoins := gOn and (not gPicture) and (gWrapped or (gCol + Length(gWord) >= 50)) and
                (not (next in ['-', '*', '+', '[']));
end;

begin
  gOn := False;
  gPicture := False;
{$ENDIF}
end.
