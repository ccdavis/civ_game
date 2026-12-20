# Kalyria: Chronicles of the Long Descent

A high-level ancient civilization strategy and simulation game with a text interface, set on the invented continent of **Kalyria** at a Peloponnesian-War / late Republican level of technology and society.

Societies accumulate **Civic Capital** (roads, canals, granaries, fleets, walls, administration) that demands rising annual **Maintenance**. When depleted **Resources** (soil fertility, forests, non-renewable mines) or shocks cause **Production** to fall below **Maintenance**, civilizations suffer a **Maintenance Crisis** or a stair-step **Imperial Decline**—converting neglected infrastructure into ruin unless rulers retrench, invest in productivity and technology, restore the land, trade, or expand.

## Quick Start

Run the game with `uv`:

```bash
uv run kalyria
```

Optional flags:
- `uv run kalyria --no-color` — plain text without ANSI colors
- `uv run kalyria --load saves/<file>.json` — resume a saved chronicle
- `uv run kalyria --seed 42` — start a new game with a deterministic seed

Run the test suite:

```bash
uv run pytest -v
```

## Key Features

- **Seven Distinct Civilizations of Kalyria**: *League of Thalassos*, *Republic of Orestia*, *Iron Ephorate of Kratos*, *Golden Satrapy of Ardasha*, *Suffetate of Qart-Melqart*, *River Confederacy of Veldria*, and *Sun-Temples of Solyma*—each with its own society, currency, temperament, and ecology.
- **Classical Military Doctrines, Navies & Reforms**: Choose at game start from Athenian, Spartan, Roman, Carthaginian, Persian, Macedonian, or Frontier doctrines—differing in standing vs. militia structure, cavalry, navy, siegecraft, and mercenary reliance. Reform later at high cost over 4–7 years. Training, border fortifications, and naval superiority directly shape multi-round tactical battles.
- **Ruler Presence, Deputies & Generals**:
  - **March with the army**: Command every battle starting from **Round 1**, but if still away from the capital next spring, your **Deputy** runs domestic policy according to their personality.
  - **Stay in the capital**: Direct policy yourself while your **Generals** command in the field—or ride out to **visit a complicated battlefield**, arriving late (**missing Round 1 decision-making**) to assume command from **Round 2** onward.
- **Diplomacy, Alliances, Truces & Covert Operations**: Sign trade pacts (bringing coin and grain), forge defensive alliances that honor calls to arms, negotiate white peace or war indemnities with 4-year truces, and run covert sabotage operations (walls, fleets, barracks, infrastructure, domestic unrest, or undermining foreign alliances—with wartime difficulty, exposure risk, and blow-back).
- **Ancient Economy, Food Security & Slow Technology**: Smallholders vs. aristocratic latifundia estates, slavery, partial monetization, local currencies & coin debasement, transparent grain and production/maintenance ledgers, farmland investments, civic festivals, and slow technological breakthroughs held back in heavily enslaved economies.
- **Weather, Climate & Historical Shocks**: Multi-year climate phases, droughts, storms, plagues, locusts, earthquakes, soil-enriching river floods, slave uprisings, and ore discoveries.
- **Reference Maps**: View an annotated ASCII map anytime in-game and an automatically generated parchment SVG reference map in `maps/kalyria_map.svg`.
