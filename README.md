# Kalyria: Chronicles of the Long Descent

A high-level ancient civilization strategy and simulation game with a text interface and a browser interface, rewritten in **Go 1.27** as a single program with one dependency (a pure-Go SQLite driver, for the browser version's saved games), set on the invented continent of **Kalyria** at a Peloponnesian-War / late Republican level of technology and society.

Societies accumulate **Civic Capital** (roads, canals, granaries, fleets, walls, administration) that demands rising annual **Maintenance**. When depleted **Resources** (soil fertility, forests, non-renewable mines) or shocks cause **Production** to fall below **Maintenance**, civilizations suffer a **Maintenance Crisis** or a stair-step **Imperial Decline**—converting neglected infrastructure into ruin unless rulers retrench, invest in productivity and technology, restore the land, trade, or expand.

## Quick Start

Requires **Go 1.27+**.

Run directly:

```bash
go run ./cmd/kalyria
```

Or build a standalone binary:

```bash
go build -o kalyria ./cmd/kalyria
./kalyria
```

Play in the browser instead of the terminal:

```bash
go run ./cmd/kalyria --web
```

Then open http://127.0.0.1:8080 (change the address with `--addr`).

The two are faces of one game: every order, report and decision is in both, and the same choices from the same seed lead to the same history. Saves can be carried from one to the other.

In the browser, every game is saved as you play. The title page and the menu list your games, to continue or, once completed, to look back on. They are kept in `saves/kalyria.db`. Files the terminal version has saved in `saves/` join the list when the server starts, and "Save a copy to a file" in the menu makes one the terminal version can load. You can give your ruler a name at the start of each game.

The game can also be hosted for others, who sign in with a link sent by email and see only their own games. See [deploy/DEPLOY.md](deploy/DEPLOY.md).

Optional flags:
- `--no-color` — plain text without ANSI colors
- `--load saves/<file>.json` — resume a saved chronicle (compatible with existing Python JSON saves)
- `--seed 42` — start a new game with a deterministic seed

## Native Desktop Edition (Windows & macOS)

Kalyria also ships as a self-contained native desktop application (`cmd/kalyria-desktop/`) with all art and assets embedded via Go's `embed.FS` and pure-Go SVG/map rasterization (`CGO_ENABLED=0` cross-compilation from Linux):

- **Windows (`kalyria-win64.exe`)**: Classic 1990s Windows 95/98 native Win32 UI (`windigo`) using real Win32 controls (push buttons, radio buttons in group boxes, checkboxes, text inputs, menu bar, status bar) and dialog keyboard navigation (`Tab`, arrow keys, `Alt` mnemonics, `Escape`), fully accessible to **NVDA, JAWS, and Windows Narrator**.
- **macOS (`Kalyria-arm64.app` / `Kalyria-amd64.app`)**: Native AppKit/Cocoa UI (`purego/objc`) using real Cocoa controls (`NSWindow`, `NSMenu`, `NSBox`, `NSButton`, `NSTextField`, `NSScrollView`, `NSImageView`) with `NSAccessibility` labels and descriptions for **VoiceOver**.

Build all platform targets with `make`:

```bash
make linux    # dist/kalyria-linux-amd64 (CLI + Web)
make windows  # dist/kalyria-win64.exe (Win32 desktop) + dist/kalyria-cli-win64.exe
make macos    # dist/Kalyria-arm64.app & dist/Kalyria-amd64.app (AppKit desktop)
make all      # build every target
make test     # run full test suite and cross-platform go vet
```

Run the test suite and benchmarks:

```bash
go test -v -race ./...
go test -bench=. -benchmem ./internal/game
```

## Key Features

- **Seven Distinct Civilizations & Specialized Provinces**: *League of Thalassos*, *Republic of Orestia*, *Iron Ephorate of Kratos*, *Golden Satrapy of Ardasha*, *Suffetate of Qart-Melqart*, *River Confederacy of Veldria*, and *Sun-Temples of Solyma*—each with its own society, currency, temperament, and ecology across 31 provinces of distinct endowment (fertile valleys, timberlands, mining hills, horse steppes, harbor coasts, and mountain fortresses).
- **Classical Military Doctrines, Mounted Arms & Dynamic Battles**: Choose at game start from Athenian, Spartan, Roman, Carthaginian, Persian, Macedonian, or Frontier doctrines, or reform later over 4–7 years. Raise **Fast Cavalry** and scythed **War Chariots** within pasture, remount, and workshop limits. Multi-round tactical battles track unit **cohesion**, **fatigue**, battlefield **weather**, scout screens, cavalry pursuit, fortifications, and naval superiority.
- **Ruler Presence, Officer Loyalty & Career Veteran Politics**:
  - **March with the army**: Command every battle starting from **Round 1**, while your **Deputy** governs the capital according to their personality—and loyalty.
  - **Stay in the capital**: Direct policy yourself while your **Generals** command in the field, or ride out to **visit a complicated battlefield** from **Round 2** onward.
  - **Loyalty, Honors & Veterans**: Generals and deputies gain tenure, age into succession, and may grow disaffected or mutinous when pay falters or the ruler stays long afar; triumphal honors and silver donatives keep them steadfast, while retiring 25-year career veterans demand silver bounties or frontier land allotments.
- **Marches, Voyages, Campaign Logistics & Naval Blockades**: A bordering realm, or one across the sea, is reached and fought within the year; only an overland march across a third realm takes a year each way, while islands are reached by ship (100 soldiers per vessel). Expeditions draw upon **depot wagon trains and supply ships** or **forage off enemy country** at the cost of rural devastation; besieged garrisons endure starvation unless fed by an open sea lifeline, and superior war-fleets enforce wartime **naval blockades** that strangle maritime trade and coastal fisheries.
- **Diplomacy, Complementary Trade, Alliances, Transit, Prisoners & Covert Operations**: Sign trade pacts that reward complementary endowments (grain from breadbaskets, timber from forest realms, ore from mining powers, and remounts from horse-breeders), forge defensive alliances that honor calls to arms, negotiate white peace or war indemnities with 4-year truces, arrange military transit across neutral realms, exchange captives, and run covert sabotage operations with exposure risk and blow-back.
- **Ancient Economy, Food Security & Slow Technology**: Smallholders vs. aristocratic latifundia estates, slavery, partial monetization, local currencies & coin debasement, transparent grain and production/maintenance ledgers, farmland investments, civic festivals, and slow technological breakthroughs held back in heavily enslaved economies.
- **Public Works Networks & the Steward's Advice**: Direct growth, commissions, or retrenchment across four concrete networks—**Roads & Bridges**, **Irrigation Canals & Dikes**, costly **Aqueducts & Sewers** (warding off urban pestilence), and **Harbors & Granaries** (enlarging storage against overflow spoilage and lifting commerce). The steward reports in plain words how each network stands, what weighs on upkeep, and what to expect of building, holding, or retrenching; coin can hire a year's repairs, buying time without curing a deficit.
- **Sickness**: Armies in the field lose a few in a hundred to disease each year, as classical armies are thought to have done. Sieges are far more dangerous, and an epidemic in the camp can kill a quarter of an army. Now and then many more fall sick for a time, on either side, and miss the first round of battle. Medicine and orderly Roman camps save lives. A plague at home strikes the soldiers as hard as the people.
- **Weather, Climate & Historical Shocks**: Multi-year climate phases, droughts, storms, plagues, locusts, earthquakes, soil-enriching river floods, slave uprisings, and ore discoveries.
- **Pictures in Ancient Manners**: Each realm makes its pictures in a tradition of its own: Athenian red-figure and Aegean fresco, Laconian black-figure, Roman mosaic and Pompeian painting, Persian glazed brick, Phoenician gilded relief, Celtic silver and enamel, and Egyptian wall painting. Battles show the ground, infantry, cavalry, and custom war-chariot artwork alongside what each side's tactics led to. Cities show the works, temples, walls, ships and fields as they stand that year. Every picture is drawn by the game and described in words, for screen readers and for the terminal.
- **Reference Maps**: View an annotated ASCII map anytime in-game and an automatically generated parchment SVG reference map in `maps/kalyria_map.svg` with province control and specialty tooltips.

## Project Structure & Go 1.27 Highlights

- `cmd/kalyria/` — CLI and Web entry point
- `cmd/kalyria-desktop/` — Native desktop GUI entry point (Windows Win32 & macOS AppKit)
- `internal/desktop/` — Shared desktop presenter, embedded assets (`embed.FS`), pure-Go SVG art & map rasterizer, Win32 1990s UI (`ui_windows.go`), and macOS AppKit UI (`ui_darwin.go`)
- `internal/game/` — Core simulation engine, models, Greer economy, weather/events, military tactics & transit, covert espionage, AI realms, save/load, and ASCII/SVG map rendering
- `internal/art/` — The pictures, drawn as SVG, and their descriptions (`ART_SHEET=<folder> go test -run Sheet ./internal/art` draws contact sheets)
- `internal/chronicle/` — The storytelling both interfaces share: the spring briefing, the year-end chronicle, and the closing epitaph
- `internal/cli/` — Interactive terminal interface and scripted CLI tests
- `internal/web/` — Browser interface: a small JSON API over the same engine, signing in, plus the static pages in `internal/web/static/`
- `internal/store/` — Players, sign-ins and the browser version's saved games, in SQLite
- `deploy/` — Hosting the game on a server

Go 1.27 features leveraged:
- **Generic Methods**: Type-safe sampling methods on `*game.RNG` (`Range[Int]`, `Pick[T]`, `WeightedPick[T]`, backed by `math/rand/v2`'s generic `(*Rand).N`) and interactive menu selection on `*cli.CLI` (`PickIndexed[T]`).
- **Promoted Field Selectors in Struct Literals**: Clean composition via embedded `Officer` (`General`, `Deputy`) and `NationIdentity`/`NationTraits` (`Nation`) structs initialized directly in flat struct literals.
- **Generalized Function Type Inference**: Generic helpers such as `game.Clamp` used directly in typed function fields and expressions without explicit type arguments.
- **`encoding/json/v2` & `encoding/json/jsontext`**: Deterministic, indented JSON save/load (`json.MarshalWrite` / `json.UnmarshalRead`) with full backwards compatibility for existing Python save files.
- **Modern Go Standard Library**: `iter.Seq2` deterministic world iterators, `math/rand/v2`, `new(expr)`, and `testing.(*B).Loop()` benchmarks.
