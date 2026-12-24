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

Run the test suite and benchmarks:

```bash
go test -v -race ./...
go test -bench=. -benchmem ./internal/game
```

## Key Features

- **Seven Distinct Civilizations of Kalyria**: *League of Thalassos*, *Republic of Orestia*, *Iron Ephorate of Kratos*, *Golden Satrapy of Ardasha*, *Suffetate of Qart-Melqart*, *River Confederacy of Veldria*, and *Sun-Temples of Solyma*—each with its own society, currency, temperament, and ecology.
- **Classical Military Doctrines, Navies & Reforms**: Choose at game start from Athenian, Spartan, Roman, Carthaginian, Persian, Macedonian, or Frontier doctrines—differing in standing vs. militia structure, cavalry, navy, siegecraft, and mercenary reliance. Reform later at high cost over 4–7 years. Training, border fortifications, and naval superiority directly shape multi-round tactical battles.
- **Ruler Presence, Deputies & Generals**:
  - **March with the army**: Command every battle starting from **Round 1**, but if still away from the capital next spring, your **Deputy** runs domestic policy according to their personality.
  - **Stay in the capital**: Direct policy yourself while your **Generals** command in the field—or ride out to **visit a complicated battlefield**, arriving late (**missing Round 1 decision-making**) to assume command from **Round 2** onward.
- **Marches & Voyages**: A bordering realm, or one across the sea, is reached and fought within the year, and the army is home by the next spring. Only a march overland across a third realm takes a year each way. A province the enemy holds on your border, or that used to be yours, is reached directly by land. Thalassos and Qart-Melqart are islands, reached only by ship; each ship carries 100 soldiers. Conquests and sieges over the sea last as long as on land.
- **Diplomacy, Alliances, Truces, Military Transit, Prisoners & Covert Operations**: Sign trade pacts (bringing coin and grain), forge defensive alliances that honor calls to arms, negotiate white peace or war indemnities with 4-year truces, negotiate military transit rights across neutral realms, exchange military and civilian captives, and run covert sabotage operations (walls, fleets, barracks, infrastructure, domestic unrest, or undermining foreign alliances—with wartime difficulty, exposure risk, and blow-back).
- **Ancient Economy, Food Security & Slow Technology**: Smallholders vs. aristocratic latifundia estates, slavery, partial monetization, local currencies & coin debasement, transparent grain and production/maintenance ledgers, farmland investments, civic festivals, and slow technological breakthroughs held back in heavily enslaved economies.
- **Public Works & the Steward's Advice**: The steward says in words how your roads and buildings stand, which way they are going, what weighs on them, what would help most, and what to expect of building more, keeping what you have, or letting some go. Coin can pay for a year's repairs, which buys time but is no cure.
- **Sickness**: Armies in the field lose a few in a hundred to disease each year, as classical armies are thought to have done. Sieges are far more dangerous, and an epidemic in the camp can kill a quarter of an army. Now and then many more fall sick for a time, on either side, and miss the first round of battle. Medicine and orderly Roman camps save lives. A plague at home strikes the soldiers as hard as the people.
- **Weather, Climate & Historical Shocks**: Multi-year climate phases, droughts, storms, plagues, locusts, earthquakes, soil-enriching river floods, slave uprisings, and ore discoveries.
- **Pictures in Ancient Manners**: Each realm makes its pictures in a tradition of its own: Athenian red-figure and Aegean fresco, Laconian black-figure, Roman mosaic and Pompeian painting, Persian glazed brick, Phoenician gilded relief, Celtic silver and enamel, and Egyptian wall painting. Battles show the ground, both armies' arms and what each side's tactics led to. Cities show the works, temples, walls, ships and fields as they stand that year. Every picture is drawn by the game and described in words, for screen readers and for the terminal.
- **Reference Maps**: View an annotated ASCII map anytime in-game and an automatically generated parchment SVG reference map in `maps/kalyria_map.svg`.

## Project Structure & Go 1.27 Highlights

- `cmd/kalyria/` — CLI entry point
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
