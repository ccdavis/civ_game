# Playtest report: Kalyria for DOS (Turbo Pascal 7.0)

Tested 31 December 2026 on branch `retro-gfx-sound`, commit `bad7199`, using the overlaid
build in `build/tp7ovr`.

## Status: fixed

All the numbered problems and the low-priority list below have been fixed in the Pascal source,
and both builds rebuilt. The rest of this report describes the game as it was before the fixes,
and the line numbers are from that version. What changed, where the fix differs from what was
proposed or needs explaining:

- **Saves (1 to 3).** Leaving offers Save, Do not save, or Stay, and Esc stays. A failed or
  cancelled save keeps you in the game. The load list shows the 100 newest saves, newest first,
  nine to a page. Saves made before the fixes still load.
- **Diplomacy (4 to 7).** Declaring war now follows Go's penalties. The Envoys screen shows a
  rival's stability, forts, drill, ships, wars and allies.
- **Armies (8).** The yearly report says how many soldiers were mustered out. The briefing warns
  when there are no soldiers, or fewer than 1,500 at home.
- **Messages (9).** Common results were shortened to fit one line. Longer ones open in a box.
- **Text game (11).** A new unit, `KPager.pas`, wraps at words and pauses before a screen scrolls
  away. It is off when a game is played from a script or written to a file.
- **Marshal (12).** The advice counts militia, passage, walls and allies. The game picks a route
  whose owner will let you pass, if there is one, and otherwise offers to force the way.
- **Rivals (13).** They now weigh war as Go's do. With no orders given, Veldria fell in 6 of 9
  games, against 7 of 10 in Go. Earthquakes, locusts and floods were added at Go's odds.
- **Go features.** Demanding coin for peace was added, for an enemy you have beaten in battle. So
  was setting supply for an army you are not with: Marshal, [8] Armies. Go's yearly tribute as a
  peace term, and choosing between routes by hand, were not.

Still different from Go: a player who gives no orders at all falls sooner as Thalassos, Orestia
or Ardasha (typically by years 11 to 14, against 20 to 44). That was already so before the fixes.

Checked by replaying the scenarios below on the new build, by random play and planned wars, by 63
games with no orders, and by `make tp7ovr-check` and `make tp7-check`. There were no runtime
errors. Real hardware and `play.bat` are still untested.

## Summary

The game is stable: nothing crashed, and saves, wars, the 50-year ending and defeat all work.
The screens are readable and the art looks good. The problems worth fixing first are:

1. Leaving the game can lose it. Esc at "Save chronicle before leaving?" quits without saving.
2. Saving gives no message, whether it worked or failed.
3. Diplomacy rules are missing. Gifts are unlimited, truces do not bind, and you can end trade
   pacts that do not exist.
4. Armies shrink every year and the game never says why.
5. About four in ten of the different result messages are cut off, often losing the reason.
6. On EGA, typed numbers and the map legend are drawn wrongly.

## How it was tested

- The graphical game was played in DOSBox with real key presses, by scripts that read the
  screen: random play, planned wars and specific scenarios. All seven realms were played, on
  Tandy, EGA and CGA. PCjr was checked for speed, and its 160x200 mode only on the first screens.
- 98 text games of up to 50 years, ending each year without giving orders, were compared with
  70 of the same games in the Go version. None stopped with a runtime error.
- The Pascal and Go sources were read to find the cause of each problem.
- Not tested: real hardware, the flat build, and `play.bat`. Sound was checked by measuring
  recorded pitches, not by ear.

"Seen" means it happened in play. "From the code" means it was read, not played.

## High: fix first

### 1. Leaving can lose the game

- Seen: Realm Menu, Quit, then Esc at "Save chronicle before leaving?" exits to DOS unsaved.
  Everywhere else Esc means "go back".
- Seen: choosing Yes and then Esc at the filename also leaves, unsaved.
- From the code: if the save fails, the game still leaves.
- Cause: `GuiConfirm` returns only yes or no, so Esc counts as No. The callers then always leave
  (`KGuiPlay.pas:652`, `806`, `873`).
- Fix: offer Yes, No and Cancel, with Esc as Cancel. Make `GuiSaveMenu` return whether it saved,
  and stay in the game if it did not. In the text game, `LeavePrompt` needs the same check.

### 2. No message after saving

- Seen: a good save shows nothing. Saving as `ab/cd` writes no file and also shows nothing.
- Cause: `GuiSaveMenu` (`KGuiCore.pas:926`) draws its message, and the menu redraws over it at once.
- Fix: wait for a key after the message, or pass it back to be shown on the next screen. Limit
  names to 8 letters, digits or underscores, and ask before overwriting a file.

### 3. Only nine saves can be loaded

- Seen: with 48 saves, the list showed 9, with no sign of the rest. Years 16 to 50 could not be
  reached. The suggested name changes every year, so a long game soon passes nine.
- Cause: `KGuiCore.pas:944` stops at 9. The text game stops at 16 (`KCliBase.pas:309`).
- Fix: sort newest first and add a "more" page.

### 4. Gifts are unlimited

- Seen: as Ardasha in year 1, five gifts to Orestia (225 coin) raised relations from -22 to +48,
  and an alliance followed at once. The Go game allows one gift per realm per year.
- Cause: `DiplomacyAction` in `KPol.pas` has no yearly check. `taEnvoys` exists but is never used.
- Fix: keep a set of realms already sent gifts this year, and refuse a second.

### 5. Truces do not bind

- Seen: peace with Orestia gave a "5-year truce". Declaring war again the same turn worked.
- From the code: launching a campaign during a truce also works.
- Cause: `EnsureWarState` (`KMil3.pas:155`) clears the truce, and nothing checks it first.
- Fix: refuse war and campaigns during a truce, as Go does. Show the years left in the realm list;
  the text game does, the graphical one does not.

### 6. "Break Trade/Ally" works with nothing to break

- Seen: with no pact, it says "Ended Trade Pact" and costs 12 relations, every time.
- Cause: action 6 in `DiplomacyAction` does not check `HasTrade`.
- Fix: refuse when there is no pact, and rename the menu item to fit the current state.

### 7. War is declared by one key press

- Seen: pressing 5 in the Envoys menu starts a war immediately, even on an ally. The Go game asks.
- Also seen: attacking an ally left relations at +15 while at war. Go sets them to -40 or lower and
  takes 10 prestige.
- Fix: confirm war, breaking a pact and breaking an alliance, and use Go's penalties.

### 8. Armies vanish without explanation

- Seen: Thalassos went from 4,500 soldiers to 0 in four years. The yearly report shows only the
  number falling, and the briefing still says borders "are steady".
- These are 4-year soldiers finishing their service, which is the intended rule. Go reports
  "886 short-term soldiers mustered out to civilian life" and warns when no soldiers are left.
- Cause: the count is stored (`KEcon.pas:1015`, `LastShortTermOut`) but never shown.
- Fix: add that line to the yearly report, and a briefing alert when the army is small or gone.

### 9. Result messages are cut off

- Seen: 73 of 187 different messages filled or overran the 52-character line. Examples:
  - "Ardasha declined our trade overture (warm relati"
  - "Supply mode for campaign against Kratos set to f" (or "t", or "n"), so the mode is never shown
  - "Kratos rejected peace (They demand concessions o"
- Cause: `GuiToast` (`KGuiCore.pas:172`) cuts at one line.
- Fix: show long messages in a small wrapped box until a key is pressed.

### 10. EGA drawing errors

- Seen: typing `12345678` and backspacing to `123` leaves stray cursor marks: `123__  _`.
- Seen: on the map legend, the colour squares for Kratos and Veldria are missing or a sliver, and
  others are thin.
- Cause: in `FillRect` (`KGfx.pas:673`), a rectangle too narrow to cover a whole byte is only partly
  drawn. The CGA branch, and `GfxFadeRect`, have a milder form.
- Fix: when `bx1 < bx0`, draw every pixel from `x0` to `x1`. This one change should fix both.

### 11. The text game does not fit a 25-line screen

- Seen on the MDA setup: the yearly report scrolls away before it can be read, because the banner,
  briefing and menu follow it. When choosing a realm, 1 to 4 have already scrolled off.
- Words also break in the middle at the right edge.
- Fix: pause with "press a key" every 23 lines when a person is typing, and wrap at 78 columns.
  Skip the pause when input is redirected, so the scripted checks still run.

## Medium

### 12. The marshal's advice misleads

- Seen: Kratos against Veldria is called "Favorable", then refused: "Orestia denied passage". This
  happened four years running, and there is no way to force passage as in Go.
- Seen: advice counts only regular soldiers. One attack on "3,135" met 7,352 once militia joined.
- Cause: `CampaignCounsel` ignores transit, militia, truces and alliances. `forcePass` is always
  False (`KGuiDoor.pas:419`, `KCliMil.pas:104`).
- Fix: add those checks, and offer to force passage when it is denied.

### 13. Rival realms are less varied than in Go

- In the untouched games Veldria never fell in 14 DOS games, against 7 of 10 in Go. Qart-Melqart:
  0 of 14 against 3 of 10. Solyma typically lasted to about year 40, against year 7 in Go.
- Cause: a DOS rival starts a war only on a neighbour it rates -15 or lower (`KAI.pas:224`), and no
  neighbour of Veldria starts that low.
- Go's earthquakes and locusts are also absent. If these were cut to save memory, the README's
  "keeps its rules" should say so.
- Fix: let relations drift, or add a small chance of ambition against a weak neighbour.

### 14. Esc on a petition refuses it

- Seen: opening a priesthood petition to read it, then pressing Esc, declines it and costs 8 priest
  satisfaction.
- From the code: Esc also refuses envoys and passage requests.
- Fix: for petitions, Esc should leave the request pending.

### 15. The map in the field camp promises what it cannot do

- Seen: it offers "[Enter] Envoys" and "[H] Council Hall", but both just return to the camp.
- Fix: show only "[Esc] Back to camp" there.

### 16. [G] on the title screen can choose an unusable mode

- Seen: on a CGA machine it switches to Tandy graphics, which shows garbage.
- Seen: on a Tandy it moves to 160x200, which drops you into the text game without warning.
- Fix: step only through modes the detected hardware supports, and label those that use the text game.

### 17. Keys are lost while a tune plays

- Seen: tunes play to the end (up to about a second) before the next screen is drawn, and keys
  pressed meanwhile are thrown away. After a battle it feels as if the key did not register.
- Fix: draw the screen first, then play, and stop the tune when a key is pressed.

### 18. Very large numbers wrap around

- Seen: ordering 65,537 warships or chariots builds 1. Ordering 40,000 says "Enter a positive ship count".
- Cause: `Integer(v)` in `KGuiDoor.pas:321`, `326`, `484`, and the same lines in `KCliMil.pas`.
- Fix: refuse numbers above 32,767 before converting.

## Low: wording and polish

- Three footers are too long and lose their end: choosing a realm ("[Esc] Bac"), the Temple (Esc
  missing) and the field camp (Q missing). `KGuiCore.pas:836`, `KGuiDoor.pas:747`, `KGuiPlay.pas:848`.
- Internal names show as text: "favor_estat", "status_quo", "sound_coin", "conquer border".
- Cut labels: "Appoint General (45c", "Sabotage Forti", and most doctrine names.
- Covert operations show the odds but not the cost.
- "Granaries low: 109k" appears when stores are ample but falling. "Granaries falling" is truer.
- Disbanding troops, horsemen or chariots you do not have says "Must keep/retain at least 0".
- With no captives, Enslave, Free and Manumit report success with 0.
- Meeting engagements are listed twice in the yearly report (`KMil3.pas:445`).
- Offering -500 for peace gives "rejected peace (They are ready for an honorable peace)".
- After your realm falls, the report still says "Enter Spring of Year 10".
- "1 trade pacts" should be "1 trade pact".
- On CGA, Thalassos and Kratos share a map pattern, as do Qart-Melqart and Solyma. A letter on each
  capital would tell them apart.
- Pop-up boxes leave pieces of the menu behind showing at the left edge.

## In the Go game but not in DOS

These may be deliberate cuts:

- Demanding terms or tribute from a beaten enemy.
- Choosing a route through a third realm, and seeing beforehand whether it will be allowed.
- Setting supply for an army the ruler is not with.
- A rival's stability, forts, allies and wars before you deal with them.

## What works well

- Every menu item tried responded, by hotkey or by Enter on the highlighted item.
- Yearly limits hold for festivals, granaries, farming, drills, works, repairs, rites and donations.
- Costs shown matched the coin taken wherever this was checked.
- A game loaded from a year 30 save matched the original at each year compared, up to year 42.
- Both endings work: surviving 50 years (with Endless Mode) and being conquered.
- `play.sh` and the in-game hardware setup both start correctly.
- Economies in the untouched DOS and Go games stay close in the early years.

## Speed at period settings

Approximate, measured with several copies of DOSBox running at once:

- Moving between art screens: about 2 to 4 seconds on Tandy, 1 to 7 on EGA, 3 to 9 on CGA, and
  2 to 8 on PCjr.
- Ending a year without battles: about 8 seconds on Tandy, and 18 to 21 on the others.

## Suggested order of work

1. Items 1, 2, 10 and 18: small changes that prevent lost games and visible errors.
2. Items 4 to 8: a few checks in `DiplomacyAction`, `EnsureWarState` and the yearly report.
3. Item 9, which also makes many other messages understandable.
4. Items 3 and 11, then the rest.
