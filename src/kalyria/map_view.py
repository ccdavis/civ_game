"""ASCII and SVG parchment reference maps of the continent of Kalyria."""

from __future__ import annotations

from pathlib import Path

from kalyria.models import WorldState

BASE_ASCII_MAP = r"""
                    THE CONTINENT OF KALYRIA & GULF OF SARON
    ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
     ~ ~   MYRTOAN        .---~~---._        ^^^ NORTHERN TIMBERLANDS ^^^
       ~     OCEAN       /   *Branford\=====/\   [VELDRIA]  /\   /\  Copper
      ~                 /  (Veldria)   \   /  \  Twin Rivers  \ /  \  Hills
           .-.         |     ~~river~~  \ /    ~ ~             v    \
     ~    (   ) Ostrakon\               |      HALYX RIVER           \
           '-'   Isle    \   ~~~~~~~    |         ||                  \
         .----.           \             |   [ORESTIA]       EASTERN    \
        / *Kyme\  [THALASSOS]           |   *Orestium       PLAINS      |
       |  Cape  |=========+-------------+========++=========[ARDASHA]   |
        \ Lykos/  Gulf of |   Foothills |        ||       *Susa-Kalyr   |
     ~   '----'   Saron   |             |  /\/\/\||/\/\   Royal Roads   |
          ~  ~    ~   ~   \  /\/\/\/\   | /  Iron Pass \                |
      ~     ~   ~   ~      \| [KRATOS]  |/              \  Steppe       |
         ~    ~   ~   ~     | *Lakedor  |   [SOLYMA]     | Marches     /
            .-~~~-.    ~    \  Highland /  *Heliopolis   /            /
     ~    .'       '.   ~    '.  Basin /    Oasis River /            /
         / *Qart-    \    ~    '--.---'     Terraces   /            /
        |  Hadasht    |  ~   ~     \                  /            /
         \ [QART-    /   ~   ~      '------.________.'            /
          'MELQART]-'  ~   ~   ~    SOUTHERN SEA   ~  ~   ~      /
    ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
    Legend:  * Capital   /\/\ Mountains   === Roads/Routes   ~~ Rivers/Sea
"""


def render_ascii_map(world: WorldState | None = None) -> str:
    """Return the ASCII reference map, annotated with current realm status & wars."""
    lines = [BASE_ASCII_MAP.rstrip()]
    if world is None:
        return "\n".join(lines)

    lines.append("")
    lines.append(f"  CURRENT REALMS (Year {world.year} | Climate: {world.climate_phase}):")
    lines.append("  " + "-" * 74)
    for nid, n in world.nations.items():
        marker = "YOU" if nid == world.player_id else ("   " if n.alive else " X ")
        stage_labels = ["Stable", "Strained", "Maint.Crisis", "Decline I", "Decline II", "Contracted"]
        stage = stage_labels[min(n.greer.collapse_stage, len(stage_labels) - 1)]
        wars = [world.nations[e].short_name for e in world.enemies_of(nid)]
        war_str = f" | WAR: {', '.join(wars)}" if wars else ""
        status = (
            f"  [{marker}] {n.short_name:<13} Prov:{n.provinces}  Pop:{n.total_population:5.0f}k  "
            f"Cap:{n.greer.capital:4.0f} ({stage:<12}){war_str}"
        )
        lines.append(status)

    if world.campaigns:
        lines.append("")
        lines.append("  ACTIVE MILITARY CAMPAIGNS:")
        for c in world.campaigns:
            atk = world.nations[c.attacker_id].short_name
            dfn = world.nations[c.defender_id].short_name
            ruler_tag = " [RULER WITH ARMY]" if c.ruler_present else ""
            lines.append(
                f"   -> {atk} marching on {dfn} ({c.objective.replace('_', ' ')}, "
                f"{c.troops_committed:,} troops, terrain: {c.terrain}){ruler_tag}"
            )
    return "\n".join(lines)


def generate_svg_map(output_path: str | Path, world: WorldState | None = None) -> Path:
    """Generate a fantasy-novel-style parchment SVG reference map of Kalyria."""
    path = Path(output_path)
    path.parent.mkdir(parents=True, exist_ok=True)

    # Coordinates for capitals/regions on a 960x640 canvas
    coords = {
        "thalassos": (195, 290, "League of Thalassos", "Kyme-on-the-Sound"),
        "veldria": (395, 130, "River Confederacy of Veldria", "Branford"),
        "orestia": (475, 265, "Republic of Orestia", "Orestium"),
        "kratos": (390, 415, "Iron Ephorate of Kratos", "Lakedor"),
        "ardasha": (735, 285, "Golden Satrapy of Ardasha", "Susa-Kalyr"),
        "qart_melqart": (220, 505, "Suffetate of Qart-Melqart", "Qart-Hadasht"),
        "solyma": (585, 445, "Sun-Temples of Solyma", "Heliopolis-Solyma"),
    }

    war_lines = []
    if world is not None:
        for a, b in world.wars:
            if a in coords and b in coords:
                x1, y1 = coords[a][0], coords[a][1]
                x2, y2 = coords[b][0], coords[b][1]
                war_lines.append(
                    f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" '
                    f'stroke="#a8201a" stroke-width="3" stroke-dasharray="8,5" opacity="0.85" />'
                )

    trade_lines = []
    if world is not None:
        for a, b in world.trade_pacts:
            if a in coords and b in coords:
                x1, y1 = coords[a][0], coords[a][1]
                x2, y2 = coords[b][0], coords[b][1]
                trade_lines.append(
                    f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" '
                    f'stroke="#2b6cb0" stroke-width="1.8" stroke-dasharray="3,4" opacity="0.55" />'
                )

    nation_markers = []
    for nid, (x, y, title, cap) in coords.items():
        is_player = world is not None and world.player_id == nid
        is_alive = True if world is None else world.nations[nid].alive
        fill = "#888888" if not is_alive else ("#b8860b" if is_player else "#5c3a21")
        text_color = "#777777" if not is_alive else "#2c1d10"
        ring = (
            f'<circle cx="{x}" cy="{y}" r="11" fill="none" stroke="#8b0000" stroke-width="2.2" />'
            if is_player and is_alive
            else ""
        )
        sub = f"★ {cap}" if is_player else cap
        if world is not None:
            n = world.nations[nid]
            sub = f"{cap} (Collapsed)" if not n.alive else f"{cap} ({n.provinces} prov, {n.total_population:.0f}k)"
        nation_markers.append(
            f"""
            <g>
              {ring}
              <circle cx="{x}" cy="{y}" r="6" fill="{fill}" stroke="#f4e6c8" stroke-width="1.5" />
              <text x="{x}" y="{y - 14}" text-anchor="middle" font-family="Georgia, serif"
                    font-size="13" font-weight="bold" fill="{text_color}">{title}</text>
              <text x="{x}" y="{y + 20}" text-anchor="middle" font-family="Georgia, serif"
                    font-size="10.5" font-style="italic" fill="#4a3320">{sub}</text>
            </g>
            """
        )

    year_label = f"Year {world.year} — Climate: {world.climate_phase}" if world else "Classical Era Reference Map"

    svg = f"""<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 960 640" width="960" height="640">
  <defs>
    <radialGradient id="seaGrad" cx="35%" cy="50%" r="75%">
      <stop offset="0%" stop-color="#c9dde3" />
      <stop offset="100%" stop-color="#9cb9c4" />
    </radialGradient>
    <linearGradient id="landGrad" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#efe0be" />
      <stop offset="55%" stop-color="#e5cf9e" />
      <stop offset="100%" stop-color="#d7bc86" />
    </linearGradient>
    <filter id="softShadow" x="-5%" y="-5%" width="110%" height="110%">
      <feDropShadow dx="2" dy="3" stdDeviation="3" flood-color="#4e5d63" flood-opacity="0.45" />
    </filter>
  </defs>

  <!-- Ocean Background -->
  <rect width="960" height="640" fill="url(#seaGrad)" />

  <!-- Subtle cartographic grid lines -->
  <g stroke="#7fa0ad" stroke-width="0.6" opacity="0.45">
    <line x1="0" y1="160" x2="960" y2="160" />
    <line x1="0" y1="320" x2="960" y2="320" />
    <line x1="0" y1="480" x2="960" y2="480" />
    <line x1="240" y1="0" x2="240" y2="640" />
    <line x1="480" y1="0" x2="480" y2="640" />
    <line x1="720" y1="0" x2="720" y2="640" />
  </g>

  <!-- Main Continent of Kalyria -->
  <path d="M 275 82
           C 340 52, 470 55, 570 80
           C 685 102, 820 115, 892 182
           C 925 250, 912 375, 852 448
           C 790 522, 695 552, 588 538
           C 510 526, 465 510, 412 496
           C 348 480, 315 445, 310 398
           C 305 348, 285 335, 250 326
           C 210 315, 232 252, 268 215
           C 295 186, 238 115, 275 82 Z"
        fill="url(#landGrad)" stroke="#6e5134" stroke-width="2.5" filter="url(#softShadow)" />

  <!-- Thalassos Peninsula & Ostrakon Isle -->
  <path d="M 145 268 C 175 240, 238 250, 245 292 C 250 325, 200 345, 160 328 C 132 315, 130 286, 145 268 Z"
        fill="url(#landGrad)" stroke="#6e5134" stroke-width="2" filter="url(#softShadow)" />
  <ellipse cx="122" cy="218" rx="28" ry="16" fill="url(#landGrad)" stroke="#6e5134" stroke-width="1.8" />
  <text x="122" y="246" text-anchor="middle" font-family="Georgia, serif" font-size="9.5" fill="#3a4c54">Ostrakon Isle</text>

  <!-- Qart-Melqart Barrier Island / Southern Headland -->
  <path d="M 148 482 C 185 452, 278 456, 302 494 C 316 520, 274 562, 210 562 C 155 562, 128 518, 148 482 Z"
        fill="url(#landGrad)" stroke="#6e5134" stroke-width="2.2" filter="url(#softShadow)" />

  <!-- Great River Halyx & Northern Twin Rivers -->
  <path d="M 412 105 C 440 165, 480 210, 488 265 C 495 315, 555 375, 588 445 C 600 475, 588 515, 568 534"
        fill="none" stroke="#4a86a8" stroke-width="3.2" stroke-linecap="round" />
  <path d="M 335 128 C 365 162, 412 182, 456 205"
        fill="none" stroke="#4a86a8" stroke-width="2.2" stroke-linecap="round" />

  <!-- Mountain Ranges (Highlands of Kratos & Northern Ridges) -->
  <g fill="none" stroke="#7d6042" stroke-width="1.8">
    <path d="M 355 360 L 370 338 L 385 360 L 402 334 L 420 360 L 438 340 L 454 362" />
    <path d="M 455 415 L 470 392 L 485 415 L 502 396 L 516 416" />
    <path d="M 520 115 L 538 92 L 556 115 L 574 95 L 592 117" />
  </g>

  <!-- Sea Labels -->
  <text x="95" y="135" font-family="Georgia, serif" font-size="14" font-style="italic" fill="#315261" letter-spacing="2">MYRTOAN OCEAN</text>
  <text x="245" y="402" font-family="Georgia, serif" font-size="13" font-style="italic" fill="#315261" letter-spacing="1.5">GULF OF SARON</text>
  <text x="450" y="592" font-family="Georgia, serif" font-size="13" font-style="italic" fill="#315261" letter-spacing="2">SOUTHERN SEA</text>

  <!-- Trade & War Routes -->
  {''.join(trade_lines)}
  {''.join(war_lines)}

  <!-- Nation Capitals & Labels -->
  {''.join(nation_markers)}

  <!-- Title Cartouche -->
  <rect x="20" y="18" width="330" height="58" rx="6" fill="#f7ecd4" stroke="#6e5134" stroke-width="1.8" opacity="0.93" />
  <text x="36" y="42" font-family="Georgia, serif" font-size="18" font-weight="bold" fill="#2c1d10">KALYRIA</text>
  <text x="36" y="62" font-family="Georgia, serif" font-size="11.5" fill="#593f26">{year_label}</text>

  <!-- Compass Rose -->
  <g transform="translate(888, 565)">
    <circle cx="0" cy="0" r="28" fill="#f7ecd4" stroke="#6e5134" stroke-width="1.5" opacity="0.9" />
    <polygon points="0,-22 5,-4 0,-8 -5,-4" fill="#6e5134" />
    <polygon points="0,22 5,4 0,8 -5,4" fill="#a88b66" />
    <polygon points="22,0 4,-5 8,0 4,5" fill="#a88b66" />
    <polygon points="-22,0 -4,-5 -8,0 -4,5" fill="#a88b66" />
    <text x="0" y="-26" text-anchor="middle" font-family="Georgia, serif" font-size="10" font-weight="bold" fill="#2c1d10">N</text>
  </g>

  <!-- Legend -->
  <rect x="655" y="18" width="285" height="56" rx="6" fill="#f7ecd4" stroke="#6e5134" stroke-width="1.5" opacity="0.92" />
  <line x1="670" y1="38" x2="705" y2="38" stroke="#2b6cb0" stroke-width="2" stroke-dasharray="3,4" />
  <text x="714" y="42" font-family="Georgia, serif" font-size="11" fill="#2c1d10">Trade Pact</text>
  <line x1="800" y1="38" x2="835" y2="38" stroke="#a8201a" stroke-width="3" stroke-dasharray="8,5" />
  <text x="844" y="42" font-family="Georgia, serif" font-size="11" fill="#2c1d10">Active War</text>
  <circle cx="688" cy="58" r="5" fill="#b8860b" stroke="#8b0000" stroke-width="1.8" />
  <text x="714" y="62" font-family="Georgia, serif" font-size="11" fill="#2c1d10">Your Capital</text>
</svg>
"""
    path.write_text(svg, encoding="utf-8")
    return path
