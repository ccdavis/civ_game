"""ASCII and SVG parchment reference maps of the continent of Kalyria."""

from __future__ import annotations

import html
import math
from pathlib import Path

from kalyria.models import WorldState

BASE_ASCII_MAP = r"""
                     THE CONTINENT OF KALYRIA & GULF OF SARON
  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
   ~  MYRTOAN             _.-~~-._      _.-~~-._     ^^^ NORTHERN TIMBERLANDS ^^^
     ~ OCEAN            .'  &&&   '-..-' && /\  '-.     &&  /\  /\   Copper
   ~               _.-'/  *Branford  &&    /  \    '-.._   /  \/  \  Hills  _.-~-.
        _.-.     .'   |  [VELDRIA] \      /    \  Twin  '-/   /\   '-.__.-'  .    '-.
   ~   ( /\ )    \     \  ~~Bran R. \    /      \ Rivers :   /  \      .   .   .     \
        '--'      '.   _'-._ . . . . \  / . . . .\ . . . : .'    '.     Eastern       '-._
     Ostrakon Isle  \ /     :         \/          \     .'         '.   Plains            \
       _.-~~-.       v Sound:  &&     ||   Great   |  .'             :            _.-~-.  /
     .' *Kyme \  _.-'  of   :         ||   River   : /   [ARDASHA]    :   ====== /     '-'
    / [THALASSOS]     Kyme .'  [ORESTIA]   Halyx  : /   *Susa-Kalyr=============/~~~~Estuary
    \   /\    / ~  _.-~~~-'   *Orestium    ||=====+========Royal Road==========='-.
     '.Cape  / ~  /  Gulf     /\     ||    ||    /:\                        .   .  '-.
   ~   \Lykos|   |  of Saron    \    ||  /\||/\ / : '._     .     .    Steppe    .    \
     ~  '---'  ~ |         _..--+\/\/||/Iron Pass :    '-._     .      Marches     .   |
   ~   (.)  ~    \   /\   /  /\  :   ||    ||  \   :       '-._    .     .     .      /
     ~    ~   ~   | /  \ | [KRATOS]  || /\ || /\\   '._ [SOLYMA]'-._              _.-'
       _.-~-._  ~ |/ /\ \| *Lakedor  : /  \||/  \:     *Heliopolis  '-.       _.-'
   ~ .'  /\   '-. \ Highland Basin  : / Terraced \:   ~  Oasis Canals  '-.  .'
    / *Qart-    /  \  /\      _.-.  :   Foothills :     ~~~   // || \\    '-'
   |  Hadasht  / ~  '._   _.-'    '-:_           _:_       _//_||_\\_   ~   ~
    \ [QART-  '-.  (.) '-'   ~   ~    '~-.___.-~'   '~-..-'  Halyx   '~-._    ~
     'MELQART]--'   (.)   Barrier Isles   SOUTHERN SEA       Delta        '~~~
  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
  Legend: * Capital  [REALM]  :..: Borders  /\/\ Mountains  && Forests  === Roads  ||/~~ Rivers
"""


def render_ascii_map(world: WorldState | None = None) -> str:
    """Return the ASCII reference map, annotated with current realm status & wars."""
    lines = [BASE_ASCII_MAP.rstrip()]
    if world is None:
        return "\n".join(lines)

    lines.append("")
    lines.append(f"  CURRENT REALMS (Year {world.year} | Climate: {world.climate_phase}):")
    lines.append("  " + "-" * 78)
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


# ---------------------------------------------------------------------------
# Deterministic Cartographic Geometry Helpers for the SVG Reference Map
# ---------------------------------------------------------------------------


def _det_noise(seed: int, step: int, idx: int) -> float:
    """Deterministic pseudo-random float in [-1.0, 1.0] independent of global RNG."""
    val = math.sin(seed * 127.1 + step * 311.7 + idx * 74.7) * 43758.5453123
    frac = val - math.floor(val)
    return frac * 2.0 - 1.0


def _subdivide_polyline(
    pts: list[tuple[float, float]],
    iterations: int = 3,
    roughness: float = 0.17,
    max_disp: float = 8.5,
    seed: int = 17,
    closed: bool = True,
) -> list[tuple[float, float]]:
    """Subdivide a polygon or polyline with midpoint displacement for natural coastlines/borders.

    Original control points remain exact so river mouths and border junctions snap cleanly.
    """
    curr = list(pts)
    for step in range(iterations):
        nxt: list[tuple[float, float]] = []
        n = len(curr)
        edge_count = n if closed else n - 1
        decay = 0.56**step
        for i in range(edge_count):
            x1, y1 = curr[i]
            x2, y2 = curr[(i + 1) % n]
            nxt.append((x1, y1))
            dx = x2 - x1
            dy = y2 - y1
            seg_len = math.hypot(dx, dy)
            if seg_len < 3.0:
                continue
            nx = -dy / seg_len
            ny = dx / seg_len
            tx = dx / seg_len
            ty = dy / seg_len

            amp = min(max_disp * decay, seg_len * roughness)
            n_off = _det_noise(seed, step, i * 2) * amp
            t_off = _det_noise(seed + 19, step, i * 2 + 1) * min(amp * 0.45, seg_len * 0.12)
            mx = 0.5 * (x1 + x2) + nx * n_off + tx * t_off
            my = 0.5 * (y1 + y2) + ny * n_off + ty * t_off
            nxt.append((mx, my))
        if not closed:
            nxt.append(curr[-1])
        curr = nxt
    return curr


def _points_to_smooth_path(pts: list[tuple[float, float]], closed: bool = True, tension: float = 0.18) -> str:
    """Convert dense points into a crisp Catmull-Rom cubic Bezier SVG path."""
    n = len(pts)
    if n < 2:
        return ""
    parts = [f"M {pts[0][0]:.1f} {pts[0][1]:.1f}"]
    count = n if closed else n - 1
    for i in range(count):
        p0 = pts[(i - 1) % n] if closed or i > 0 else pts[0]
        p1 = pts[i]
        p2 = pts[(i + 1) % n]
        p3 = pts[(i + 2) % n] if closed or i + 2 < n else pts[-1]

        c1x = p1[0] + (p2[0] - p0[0]) * tension
        c1y = p1[1] + (p2[1] - p0[1]) * tension
        c2x = p2[0] - (p3[0] - p1[0]) * tension
        c2y = p2[1] - (p3[1] - p1[1]) * tension
        parts.append(f"C {c1x:.1f} {c1y:.1f}, {c2x:.1f} {c2y:.1f}, {p2[0]:.1f} {p2[1]:.1f}")
    if closed:
        parts.append("Z")
    return " ".join(parts)


def _soft_region_blob(pts: list[tuple[float, float]], fill: str, opacity: float, seed: int) -> str:
    """Render an organic, feathered cartographic biome/elevation wash without harsh geometric seams."""
    sub = _subdivide_polyline(pts, iterations=2, roughness=0.14, max_disp=12.0, seed=seed, closed=True)
    d = _points_to_smooth_path(sub, closed=True, tension=0.22)
    return f'<path d="{d}" fill="{fill}" fill-opacity="{opacity:.2f}" />'


def _mountain_svg(cx: float, cy: float, w: float, h: float, variant: int = 0) -> str:
    """Render an engraved hand-drawn classical mountain peak that blends naturally into parchment."""
    skew = ((variant % 5) - 2) * (w * 0.045)
    tx = cx + skew
    ty = cy - h
    lx = cx - w * 0.54
    ly = cy + h * 0.06
    rx = cx + w * 0.56
    ry = cy + h * 0.05

    # Winding central ridge spine with organic spur (open bottom so it doesn't look like a pyramid!)
    mx = tx - w * 0.07 + skew * 0.3
    my = cy - h * 0.46
    bx = tx + w * 0.05
    by = cy + h * 0.04
    spur_x = mx - w * 0.19
    spur_y = cy - h * 0.12

    # Concave natural slopes
    c_lx = (lx + tx) * 0.5 + w * 0.05
    c_ly = (ly + ty) * 0.5 + h * 0.10
    c_rx = (rx + tx) * 0.5 - w * 0.04
    c_ry = (ry + ty) * 0.5 + h * 0.08

    # Soft sunlit west flank & feathered east shadow flank
    sun_flank = (
        f"M {lx + w * 0.06:.1f} {ly - 1.0:.1f} Q {c_lx:.1f} {c_ly:.1f} {tx:.1f} {ty:.1f} "
        f"L {mx:.1f} {my:.1f} Q {spur_x + 2:.1f} {spur_y:.1f} {bx - w * 0.08:.1f} {by - 1.5:.1f} Z"
    )
    shade_flank = (
        f"M {tx:.1f} {ty:.1f} Q {c_rx:.1f} {c_ry:.1f} {rx:.1f} {ry:.1f} "
        f"Q {(rx + bx) * 0.5:.1f} {by - h * 0.10:.1f} {bx:.1f} {by:.1f} L {mx:.1f} {my:.1f} Z"
    )

    # Fine engraved hachure strokes down the eastern slope
    hachures = []
    for frac in (0.25, 0.45, 0.66):
        sx = tx + (rx - tx) * frac * 0.85
        sy = ty + (ry - ty) * frac * 0.92 + h * 0.04
        ex = sx + w * (0.14 - frac * 0.05)
        ey = sy + h * (0.26 - frac * 0.10)
        hachures.append(f"M {sx:.1f} {sy:.1f} L {ex:.1f} {ey:.1f}")
    hachure_d = " ".join(hachures)

    return (
        f'<g>'
        f'<ellipse cx="{cx:.1f}" cy="{cy - h * 0.08:.1f}" rx="{w * 0.50:.1f}" ry="{h * 0.24:.1f}" '
        f'fill="#b69870" fill-opacity="0.22" />'
        f'<path d="{sun_flank}" fill="#f5ead0" fill-opacity="0.62" />'
        f'<path d="{shade_flank}" fill="#856848" fill-opacity="0.48" />'
        f'<path d="{hachure_d}" stroke="#5c442a" stroke-width="0.85" stroke-linecap="round" stroke-opacity="0.65" />'
        f'<path d="M {lx:.1f} {ly:.1f} Q {c_lx:.1f} {c_ly:.1f} {tx:.1f} {ty:.1f} '
        f'Q {c_rx:.1f} {c_ry:.1f} {rx:.1f} {ry:.1f}" '
        f'fill="none" stroke="#4a341e" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />'
        f'<path d="M {tx:.1f} {ty:.1f} L {mx:.1f} {my:.1f} Q {(mx + bx) * 0.5 + 1.2:.1f} {(my + by) * 0.5:.1f} {bx:.1f} {by:.1f} '
        f'M {mx:.1f} {my:.1f} L {spur_x:.1f} {spur_y:.1f}" '
        f'fill="none" stroke="#5b4127" stroke-width="1.05" stroke-linecap="round" />'
        f'</g>'
    )


def _hill_svg(cx: float, cy: float, w: float, h: float) -> str:
    """Render a soft rounded hill dome with antique slope shading."""
    lx, rx = cx - w * 0.5, cx + w * 0.5
    return (
        f'<g>'
        f'<path d="M {cx:.1f} {cy - h * 0.72:.1f} Q {cx + w * 0.28:.1f} {cy - h * 0.65:.1f} {rx:.1f} {cy:.1f} '
        f'Q {cx + w * 0.2:.1f} {cy - h * 0.12:.1f} {cx - w * 0.04:.1f} {cy:.1f} Z" fill="#9c7f5a" fill-opacity="0.34" />'
        f'<path d="M {lx:.1f} {cy:.1f} Q {cx:.1f} {cy - h * 1.35:.1f} {rx:.1f} {cy:.1f}" '
        f'fill="none" stroke="#664e34" stroke-width="1.15" stroke-linecap="round" />'
        f'</g>'
    )


def _tree_cluster_svg(cx: float, cy: float, scale: float = 1.0) -> str:
    """Render a lush classical woodland clump (5 overlapping tree crowns + ground shadow)."""
    s = scale
    return (
        f'<g>'
        f'<ellipse cx="{cx:.1f}" cy="{cy + 2.6 * s:.1f}" rx="{7.8 * s:.1f}" ry="{2.8 * s:.1f}" '
        f'fill="#5d6e43" fill-opacity="0.28" />'
        f'<circle cx="{cx - 4.5 * s:.1f}" cy="{cy + 0.8 * s:.1f}" r="{3.4 * s:.1f}" '
        f'fill="#748c54" fill-opacity="0.86" stroke="#3f502a" stroke-width="0.8" />'
        f'<circle cx="{cx + 4.4 * s:.1f}" cy="{cy + 1.0 * s:.1f}" r="{3.3 * s:.1f}" '
        f'fill="#627944" fill-opacity="0.88" stroke="#3f502a" stroke-width="0.8" />'
        f'<circle cx="{cx - 1.8 * s:.1f}" cy="{cy - 1.8 * s:.1f}" r="{3.7 * s:.1f}" '
        f'fill="#839b61" fill-opacity="0.90" stroke="#3f502a" stroke-width="0.8" />'
        f'<circle cx="{cx + 2.0 * s:.1f}" cy="{cy - 1.5 * s:.1f}" r="{3.5 * s:.1f}" '
        f'fill="#6e864e" fill-opacity="0.90" stroke="#3f502a" stroke-width="0.8" />'
        f'<circle cx="{cx:.1f}" cy="{cy + 0.6 * s:.1f}" r="{3.6 * s:.1f}" '
        f'fill="#8ca468" fill-opacity="0.92" stroke="#3b4b27" stroke-width="0.85" />'
        f'</g>'
    )


def _halo_text(
    x: float,
    y: float,
    text: str,
    size: float = 13.0,
    fill: str = "#1c1007",
    halo: str = "#f7eed8",
    halo_width: float = 5.0,
    outer_halo: str | None = None,
    outer_width: float = 9.0,
    weight: str = "normal",
    style: str = "normal",
    anchor: str = "middle",
    spacing: float = 0.0,
    halo_opacity: float = 0.94,
) -> str:
    """Render crisp serif text with contoured parchment/water halos (no boxy UI rectangles)."""
    esc = html.escape(text)
    sp_attr = f' letter-spacing="{spacing}"' if spacing else ""
    wt_attr = f' font-weight="{weight}"' if weight != "normal" else ""
    st_attr = f' font-style="{style}"' if style != "normal" else ""
    common = (
        f'x="{x:.1f}" y="{y:.1f}" text-anchor="{anchor}" '
        f'font-family="Georgia, \'Times New Roman\', serif" font-size="{size}"{wt_attr}{st_attr}{sp_attr}'
    )
    outer_svg = (
        f'<text {common} stroke="{outer_halo}" stroke-width="{outer_width}" '
        f'stroke-linejoin="round" stroke-linecap="round" stroke-opacity="0.52" fill="{outer_halo}">{esc}</text>'
        if outer_halo
        else ""
    )
    return (
        f'{outer_svg}'
        f'<text {common} stroke="{halo}" stroke-width="{halo_width}" '
        f'stroke-linejoin="round" stroke-linecap="round" stroke-opacity="{halo_opacity}" fill="{halo}">{esc}</text>'
        f'<text {common} fill="{fill}">{esc}</text>'
    )


def _build_mainland_and_islands() -> dict[str, str]:
    """Construct realistic, organic high-detail SVG path strings for Kalyria and its archipelagos."""
    # Exact shared coastal anchor points (preserved unchanged through subdivision):
    # - NW border Veldria/Orestia: (352, 260)
    # - Branford Firth river mouth: (460, 152)
    # - North border Veldria/Ardasha (Bay of Dawn): (804, 174)
    # - Royal River estuary mouth (Gulf of Susa): (1012, 344)
    # - SE border Solyma/Ardasha: (882, 594)
    # - Halyx Delta 4 mouths: (754, 644), (724, 648), (694, 640), (662, 644)
    # - South border Kratos/Solyma: (548, 612)
    # - Lakedor river cove: (444, 612)
    # - Gulf border Orestia/Kratos: (424, 444)
    mainland_ctrl = [
        (344, 162),  # Cape Ashwood (NW Veldria)
        (366, 132),
        (404, 120),
        (438, 132),
        (460, 152),  # Branford Firth (Bran River mouth)
        (482, 128),
        (522, 114),
        (566, 112),
        (604, 128),  # Timber Bay indentation
        (638, 138),
        (672, 118),
        (716, 112),  # Copper Headland
        (758, 126),
        (784, 152),
        (804, 174),  # Bay of Dawn & Veldria/Ardasha coastal border anchor
        (838, 164),
        (884, 152),  # Northern Steppe Cape
        (936, 164),
        (984, 192),
        (1036, 220),
        (1082, 252),  # Darik Peninsula
        (1098, 286),
        (1072, 316),
        (1038, 328),
        (1012, 344),  # Deep Estuary of the Royal River
        (1048, 366),
        (1086, 396),
        (1104, 438),  # Steppe Promontory
        (1088, 484),
        (1054, 524),
        (1008, 552),
        (962, 562),  # Bay of Marches indentation
        (922, 578),
        (882, 594),  # Solyma / Ardasha coastal border anchor
        (838, 612),
        (792, 626),
        (754, 644),  # Halyx Delta East mouth
        (738, 635),
        (724, 648),  # Halyx Delta Mid-East mouth
        (708, 634),
        (694, 640),  # Halyx Delta Mid-West mouth
        (678, 633),
        (662, 644),  # Halyx Delta West mouth
        (632, 626),
        (590, 614),
        (548, 612),  # Kratos / Solyma coastal border anchor
        (516, 624),
        (492, 640),  # Eastern prong of Kratos peninsula
        (470, 614),
        (444, 612),  # Lakedor Cove
        (418, 638),  # Iron Cape (SW prong of Kratos)
        (394, 608),
        (378, 572),
        (392, 538),
        (374, 504),  # Western crags of Kratos
        (396, 474),
        (424, 444),  # Orestia / Kratos coastal border anchor
        (446, 412),  # Deep Orestian Port Bay at head of Gulf of Saron
        (422, 382),
        (386, 368),
        (348, 352),
        (320, 328),  # Mainland headland on Sound of Kyme
        (316, 298),
        (332, 278),
        (352, 260),  # Veldria / Orestia coastal border anchor
        (334, 232),
        (348, 202),
        (332, 180),
    ]
    mainland_pts = _subdivide_polyline(mainland_ctrl, iterations=3, roughness=0.16, max_disp=7.5, seed=23, closed=True)

    # Thalassos main island (articulated peninsula/island across Sound of Kyme, with Cape Lykos jutting south)
    thalassos_ctrl = [
        (222, 268),
        (254, 274),
        (278, 296),
        (282, 320),
        (256, 334),  # Sheltered Harbor of Kyme-on-the-Sound
        (274, 354),
        (258, 380),
        (238, 404),
        (220, 418),  # Cape Lykos
        (202, 392),
        (208, 364),
        (184, 346),
        (174, 318),
        (192, 290),
    ]
    thalassos_pts = _subdivide_polyline(thalassos_ctrl, iterations=3, roughness=0.18, max_disp=5.5, seed=41, closed=True)

    # Ostrakon Isle (craggy crescent island NW of Thalassos)
    ostrakon_ctrl = [
        (132, 224),
        (158, 214),
        (184, 222),
        (190, 238),
        (172, 250),
        (154, 242),
        (136, 248),
        (124, 236),
    ]
    ostrakon_pts = _subdivide_polyline(ostrakon_ctrl, iterations=3, roughness=0.18, max_disp=4.0, seed=59, closed=True)

    # Qart-Melqart main island (rich crescent island with harbor cove & northern cape)
    qart_ctrl = [
        (174, 598),
        (208, 578),
        (248, 576),
        (274, 594),
        (264, 616),  # Great Harbor of Qart-Hadasht
        (294, 608),
        (322, 584),
        (344, 590),  # Northern Punic Cape
        (340, 618),
        (318, 646),
        (282, 668),
        (236, 674),
        (192, 662),
        (166, 638),
        (162, 614),
    ]
    qart_pts = _subdivide_polyline(qart_ctrl, iterations=3, roughness=0.17, max_disp=5.5, seed=73, closed=True)

    # Smaller archipelago & barrier islands
    minor_islands_ctrl = [
        # Thalassos Archipelago islets
        [(290, 256), (304, 254), (308, 264), (294, 268)],
        [(288, 356), (302, 358), (298, 370), (284, 366)],
        [(260, 398), (274, 402), (268, 414), (256, 408)],
        [(162, 358), (176, 356), (178, 368), (164, 370)],
        [(108, 246), (118, 244), (120, 252), (110, 254)],
        # Southern Barrier Isles chain
        [(358, 604), (374, 600), (378, 612), (362, 618)],
        [(372, 632), (390, 630), (394, 642), (376, 646)],
        [(340, 656), (360, 654), (362, 666), (344, 668)],
        [(188, 560), (204, 556), (208, 566), (192, 568)],
        [(140, 594), (154, 590), (156, 602), (142, 606)],
        # Northern, Eastern & Delta offshore skerries
        [(318, 146), (332, 142), (334, 152), (320, 154)],
        [(456, 112), (472, 110), (474, 118), (458, 120)],
        [(816, 146), (828, 144), (830, 152), (818, 154)],
        [(704, 654), (718, 654), (716, 661), (702, 660)],
        [(738, 652), (750, 653), (748, 659), (736, 658)],
        [(1058, 344), (1074, 342), (1076, 354), (1060, 354)],
    ]
    minor_paths = []
    for idx, ictrl in enumerate(minor_islands_ctrl):
        ipts = _subdivide_polyline(ictrl, iterations=2, roughness=0.18, max_disp=2.5, seed=101 + idx * 7, closed=True)
        minor_paths.append(_points_to_smooth_path(ipts, closed=True))

    return {
        "mainland": _points_to_smooth_path(mainland_pts, closed=True),
        "thalassos": _points_to_smooth_path(thalassos_pts, closed=True),
        "ostrakon": _points_to_smooth_path(ostrakon_pts, closed=True),
        "qart": _points_to_smooth_path(qart_pts, closed=True),
        "minor_all": " ".join(minor_paths),
    }


def _curved_route_path(
    src_id: str,
    dst_id: str,
    x1: float,
    y1: float,
    x2: float,
    y2: float,
    offset_scale: float = 0.0,
) -> tuple[str, float, float]:
    """Return a clean cubic or quadratic Bezier path (and midpoint) curving along natural sea/land corridors."""
    key = (src_id, dst_id)
    rev_key = (dst_id, src_id)

    # Custom cubic Bezier waypoints [(c1x, c1y), (c2x, c2y)] ordered from key[0] -> key[1]
    cubic_routes: dict[tuple[str, str], tuple[tuple[float, float], tuple[float, float]]] = {
        ("ardasha", "qart_melqart"): ((965.0, 675.0), (520.0, 720.0)),
        ("solyma", "qart_melqart"): ((580.0, 695.0), (410.0, 690.0)),
        ("thalassos", "solyma"): ((250.0, 520.0), (460.0, 710.0)),
        ("thalassos", "qart_melqart"): ((195.0, 445.0), (195.0, 535.0)),
        ("thalassos", "kratos"): ((288.0, 428.0), (348.0, 498.0)),
        ("orestia", "thalassos"): ((445.0, 372.0), (340.0, 356.0)),
        ("orestia", "solyma"): ((615.0, 382.0), (675.0, 452.0)),
    }
    if key in cubic_routes or rev_key in cubic_routes:
        if key in cubic_routes:
            (c1x, c1y), (c2x, c2y) = cubic_routes[key]
        else:
            (c2x, c2y), (c1x, c1y) = cubic_routes[rev_key]
        c1y += offset_scale * 0.6
        c2y += offset_scale * 0.6
        d1 = max(1.0, math.hypot(c1x - x1, c1y - y1))
        d2 = max(1.0, math.hypot(c2x - x2, c2y - y2))
        sx, sy = x1 + (c1x - x1) / d1 * 13.0, y1 + (c1y - y1) / d1 * 13.0
        ex, ey = x2 + (c2x - x2) / d2 * 13.0, y2 + (c2y - y2) / d2 * 13.0
        bmx = 0.125 * sx + 0.375 * c1x + 0.375 * c2x + 0.125 * ex
        bmy = 0.125 * sy + 0.375 * c1y + 0.375 * c2y + 0.125 * ey
        return f"M {sx:.1f} {sy:.1f} C {c1x:.1f} {c1y:.1f}, {c2x:.1f} {c2y:.1f}, {ex:.1f} {ey:.1f}", bmx, bmy

    mx = 0.5 * (x1 + x2)
    my = 0.5 * (y1 + y2)
    dx = x2 - x1
    dy = y2 - y1
    dist = max(1.0, math.hypot(dx, dy))
    nx, ny = -dy / dist, dx / dist
    bend = 20.0 + offset_scale
    cx, cy = mx + nx * bend, my + ny * bend

    d1 = max(1.0, math.hypot(cx - x1, cy - y1))
    d2 = max(1.0, math.hypot(cx - x2, cy - y2))
    sx = x1 + (cx - x1) / d1 * 13.0
    sy = y1 + (cy - y1) / d1 * 13.0
    ex = x2 + (cx - x2) / d2 * 13.0
    ey = y2 + (cy - y2) / d2 * 13.0
    bmx = 0.25 * sx + 0.5 * cx + 0.25 * ex
    bmy = 0.25 * sy + 0.5 * cy + 0.25 * ey
    return f"M {sx:.1f} {sy:.1f} Q {cx:.1f} {cy:.1f} {ex:.1f} {ey:.1f}", bmx, bmy


def generate_svg_map(output_path: str | Path, world: WorldState | None = None) -> Path:
    """Generate a high-detail classical parchment SVG reference map of Kalyria."""
    path = Path(output_path)
    path.parent.mkdir(parents=True, exist_ok=True)

    shapes = _build_mainland_and_islands()
    all_land_d = " ".join([
        shapes["mainland"],
        shapes["thalassos"],
        shapes["ostrakon"],
        shapes["qart"],
        shapes["minor_all"],
    ])

    # Capital coordinates & label positions on a 1200x820 canvas
    # (cap_x, cap_y, label_x, title_y, sub_y, title, capital_name)
    coords: dict[str, tuple[float, float, float, float, float, str, str]] = {
        "thalassos": (254, 334, 186, 286, 356, "League of Thalassos", "Kyme-on-the-Sound"),
        "veldria": (462, 186, 488, 166, 207, "River Confederacy of Veldria", "Branford"),
        "orestia": (556, 330, 556, 307, 351, "Republic of Orestia", "Orestium"),
        "kratos": (466, 534, 468, 511, 555, "Iron Ephorate of Kratos", "Lakedor"),
        "ardasha": (886, 338, 886, 315, 359, "Golden Satrapy of Ardasha", "Susa-Kalyr"),
        "qart_melqart": (264, 616, 250, 574, 642, "Suffetate of Qart-Melqart", "Qart-Hadasht"),
        "solyma": (690, 536, 694, 513, 557, "Sun-Temples of Solyma", "Heliopolis-Solyma"),
    }

    # -----------------------------------------------------------------------
    # Feathered Organic Biome & Elevation Relief Contours (no hard edges!)
    # -----------------------------------------------------------------------
    biome_layers = [
        # Veldria Northern Timberlands layered sage-parchment watercolor wash
        _soft_region_blob(
            [(356, 174), (442, 142), (562, 134), (656, 152), (636, 212), (528, 246), (416, 252), (354, 232)],
            "#c2cca0", 0.48, 301,
        ),
        _soft_region_blob(
            [(372, 178), (452, 152), (558, 148), (602, 186), (518, 228), (408, 232)],
            "#b5c391", 0.42, 307,
        ),
        # Copper Hills & Northern Ridges warm upland contour
        _soft_region_blob(
            [(575, 138), (712, 128), (788, 168), (766, 218), (668, 224), (582, 184)],
            "#d2b78e", 0.50, 313,
        ),
        # Orestia Halyx Valley lush alluvial meadow contour
        _soft_region_blob(
            [(434, 286), (546, 258), (644, 288), (666, 366), (618, 418), (496, 418), (424, 366)],
            "#cbd4a2", 0.48, 319,
        ),
        _soft_region_blob(
            [(486, 294), (566, 278), (622, 316), (624, 382), (542, 396), (478, 354)],
            "#c1cd96", 0.38, 325,
        ),
        # Kratos stony highland plateau (2 concentric elevation contours)
        _soft_region_blob(
            [(396, 482), (474, 448), (558, 460), (564, 542), (536, 604), (446, 608), (394, 578)],
            "#cbb28e", 0.55, 331,
        ),
        _soft_region_blob(
            [(424, 494), (484, 472), (538, 486), (538, 556), (486, 586), (426, 562)],
            "#bfa37d", 0.45, 337,
        ),
        # Ardasha Eastern Plains & Steppe Marches soft golden-ochre contours
        _soft_region_blob(
            [(722, 226), (884, 178), (1036, 248), (1068, 396), (1048, 502), (944, 558), (854, 556), (756, 462), (706, 356)],
            "#e3c68c", 0.50, 343,
        ),
        _soft_region_blob(
            [(788, 258), (926, 222), (1026, 278), (1052, 434), (994, 522), (892, 524), (796, 432)],
            "#dec082", 0.40, 349,
        ),
        # Ardasha Royal River fertile irrigated ribbon
        _soft_region_blob(
            [(776, 268), (878, 308), (996, 326), (1006, 358), (886, 362), (792, 316)],
            "#c3cf9a", 0.52, 355,
        ),
        # Solyma sandstone desert-terraces & soft emerald Oasis / Halyx Delta fan
        _soft_region_blob(
            [(578, 468), (694, 432), (792, 496), (856, 578), (776, 618), (572, 602)],
            "#ecd196", 0.52, 361,
        ),
        _soft_region_blob(
            [(656, 466), (706, 472), (732, 548), (762, 632), (706, 640), (654, 632), (662, 546)],
            "#bccb94", 0.62, 367,
        ),
        # Island interior upland contours
        _soft_region_blob(
            [(204, 298), (248, 292), (258, 352), (228, 386), (198, 348)],
            "#cfb68e", 0.50, 373,
        ),
        _soft_region_blob(
            [(188, 612), (256, 598), (318, 608), (304, 648), (234, 656), (184, 638)],
            "#cfb68e", 0.48, 379,
        ),
    ]

    # -----------------------------------------------------------------------
    # Naturalistic River Systems (Headwaters -> Tributaries -> Mainstems -> Delta)
    # -----------------------------------------------------------------------
    rivers_svg = """
    <g fill="none" stroke-linecap="round" stroke-linejoin="round">
      <!-- Subtle pale riverbank sheen -->
      <path d="M 588 152 C 578 182, 562 204, 556 232 C 548 268, 564 298, 558 332
               C 552 368, 594 402, 628 438 C 660 472, 682 502, 692 538 C 698 564, 704 580, 706 592"
            stroke="#f4ead2" stroke-width="5.2" stroke-opacity="0.65" />
      <!-- Great River Halyx upper, middle, and lower reaches -->
      <path d="M 588 152 C 578 182, 562 204, 556 232" stroke="#367599" stroke-width="1.8" />
      <path d="M 556 232 C 548 268, 564 298, 558 332 C 552 368, 594 402, 628 438" stroke="#317094" stroke-width="2.7" />
      <path d="M 628 438 C 660 472, 682 502, 692 538 C 698 564, 704 580, 706 592" stroke="#2c6b8f" stroke-width="3.4" />

      <!-- Halyx Braided Delta Distributaries -->
      <path d="M 706 592 C 690 608, 674 624, 662 644" stroke="#2c6b8f" stroke-width="2.1" />
      <path d="M 706 592 C 702 608, 698 624, 694 640" stroke="#2c6b8f" stroke-width="2.4" />
      <path d="M 706 592 C 714 610, 720 628, 724 648" stroke="#2c6b8f" stroke-width="2.2" />
      <path d="M 706 592 C 724 608, 740 626, 754 644" stroke="#2c6b8f" stroke-width="1.8" />
      <path d="M 684 615 C 696 620, 708 620, 718 616" stroke="#367599" stroke-width="1.2" />

      <!-- Solyma Ancient Stone Irrigation Canals -->
      <path d="M 678 514 L 652 524 M 686 528 L 654 542 M 694 526 L 726 518 M 696 544 L 732 540"
            stroke="#4585a6" stroke-width="1.05" stroke-dasharray="3,2" stroke-opacity="0.8" />

      <!-- Veldria Twin Rivers & Halyx Tributaries -->
      <path d="M 492 166 C 508 192, 530 214, 556 232" stroke="#367599" stroke-width="1.7" />
      <path d="M 538 156 C 544 184, 550 206, 556 232" stroke="#367599" stroke-width="1.5" />
      <path d="M 642 268 C 612 286, 586 304, 560 318" stroke="#367599" stroke-width="1.4" />
      <path d="M 494 398 C 524 386, 552 376, 574 378" stroke="#367599" stroke-width="1.3" />
      <path d="M 738 446 C 708 462, 684 476, 668 486" stroke="#367599" stroke-width="1.25" />

      <!-- Bran River (Veldria NW) -->
      <path d="M 404 214 C 426 202, 446 196, 458 180 C 462 168, 461 160, 460 152" stroke="#347296" stroke-width="2.1" />
      <path d="M 432 224 C 442 208, 450 196, 456 184" stroke="#367599" stroke-width="1.2" />

      <!-- Royal Darik River (Ardasha East -> Gulf of Susa at 1012,344) -->
      <path d="M 756 226 C 792 266, 836 310, 886 336 C 932 352, 974 348, 1012 344" stroke="#317094" stroke-width="2.4" />
      <path d="M 852 228 C 866 266, 876 300, 886 336" stroke="#367599" stroke-width="1.4" />
      <path d="M 942 426 C 958 394, 974 368, 988 347" stroke="#367599" stroke-width="1.3" />

      <!-- Lakedor Highland Stream (Kratos -> Lakedor Cove at 444,612) -->
      <path d="M 476 492 C 470 516, 462 544, 454 574 C 448 592, 445 602, 444 612" stroke="#367599" stroke-width="1.7" />
    </g>
    """

    # -----------------------------------------------------------------------
    # Visible Political / Realm Borders (Two-Tone Antique Atlas Style)
    # -----------------------------------------------------------------------
    # Shared internal triple points:
    # T1 = (534, 254) [Veldria - Orestia - Ardasha]
    # T2 = (696, 412) [Orestia - Ardasha - Solyma]
    # T3 = (568, 452) [Orestia - Kratos - Solyma]
    border_polylines = [
        # Veldria / Orestia (coast at 352,260 to T1)
        [(352, 260), (398, 256), (446, 262), (492, 252), (534, 254)],
        # Veldria / Ardasha (T1 through Copper Hills to Bay of Dawn at 804,174)
        [(534, 254), (594, 240), (654, 224), (712, 204), (762, 188), (804, 174)],
        # Orestia / Ardasha (T1 across Eastern Plains margin to T2)
        [(534, 254), (596, 276), (652, 304), (682, 356), (696, 412)],
        # Orestia / Kratos (gulf coast at 424,444 across Iron Pass ridge to T3)
        [(424, 444), (460, 441), (498, 438), (534, 444), (568, 452)],
        # Orestia / Solyma (T3 across Halyx gorge to T2)
        [(568, 452), (612, 442), (654, 428), (696, 412)],
        # Kratos / Solyma (T3 down Eastern Kratos range to south coast at 548,612)
        [(568, 452), (572, 496), (564, 540), (555, 578), (548, 612)],
        # Solyma / Ardasha (T2 across oasis marches to SE coast at 882,594)
        [(696, 412), (748, 450), (798, 496), (844, 546), (882, 594)],
    ]
    border_paths = []
    for idx, bctrl in enumerate(border_polylines):
        bpts = _subdivide_polyline(bctrl, iterations=2, roughness=0.09, max_disp=4.5, seed=211 + idx * 13, closed=False)
        border_paths.append(_points_to_smooth_path(bpts, closed=False))
    all_borders_d = " ".join(border_paths)

    maritime_borders_svg = """
    <g fill="none" stroke="#4a6a79" stroke-width="1.45" stroke-dasharray="4,4" stroke-opacity="0.72">
      <path d="M 294 242 C 310 278, 298 318, 304 352 C 308 378, 294 406, 276 426" />
      <path d="M 332 562 C 358 574, 378 594, 400 624" />
    </g>
    """

    # -----------------------------------------------------------------------
    # Ancient Roads & Mountain Passes
    # -----------------------------------------------------------------------
    roads_svg = """
    <g fill="none" stroke="#7a4b2a" stroke-width="1.45" stroke-dasharray="4.5,3" stroke-linecap="round" stroke-opacity="0.72">
      <!-- The Royal Road: Susa-Kalyr to Orestium & Sound of Kyme -->
      <path d="M 886 338 C 805 342, 725 338, 650 332 C 605 328, 580 330, 556 330 C 480 336, 405 344, 326 326" />
      <!-- Northern Post Road: Orestium to Branford & Copper Hills track -->
      <path d="M 556 330 C 544 282, 512 228, 462 186" />
      <path d="M 462 186 C 555 188, 650 200, 756 246 C 810 274, 852 308, 886 338" stroke-opacity="0.52" />
      <!-- Iron Pass Road: Orestium through Iron Pass (522,442) to Lakedor & Heliopolis-Solyma -->
      <path d="M 556 330 C 546 376, 534 410, 522 442 C 504 478, 484 506, 466 534" />
      <path d="M 522 442 C 578 474, 636 508, 690 536 C 768 512, 834 432, 886 338" stroke-opacity="0.56" />
    </g>
    """

    # -----------------------------------------------------------------------
    # Engraved Mountain Ranges, Foothills, Woodland Canopies, Marshes & Steppe
    # -----------------------------------------------------------------------
    mountains_spec = [
        # Northern Ridges & Copper Hills (Veldria / N. Ardasha)
        (572, 152, 30, 21),
        (598, 148, 36, 26),
        (626, 154, 32, 22),
        (658, 150, 28, 19),
        (694, 154, 34, 24),
        (724, 162, 38, 27),
        (754, 172, 32, 22),
        (676, 176, 28, 18),
        (710, 184, 30, 20),
        # NW Coastal Crags (Veldria / Sound of Kyme)
        (378, 242, 26, 17),
        (398, 256, 28, 19),
        (372, 294, 25, 16),
        # Thalassos & Island Crags
        (158, 234, 22, 14),
        (224, 302, 24, 15),
        (226, 376, 26, 17),
        # Northern Kratos Range — flanking Iron Pass at x=522!
        (440, 464, 30, 21),
        (466, 456, 38, 27),
        (494, 452, 35, 25),
        # [Open saddle gap at (522, 442) for Iron Pass]
        (552, 454, 35, 25),
        (578, 464, 33, 23),
        # Western & Southern Kratos Spurs + Eastern Kratos Crags
        (414, 496, 30, 21),
        (420, 532, 32, 22),
        (560, 496, 34, 24),
        (566, 530, 35, 25),
        (552, 564, 32, 22),
        (536, 592, 28, 19),
        (414, 578, 30, 21),
        (494, 600, 28, 19),
        # Solyma Terraced Foothills (flanking middle Halyx gorge)
        (618, 468, 28, 18),
        (718, 434, 30, 20),
        (744, 452, 26, 17),
        # Qart-Melqart Western Silver Hills
        (194, 624, 28, 18),
        (220, 644, 26, 16),
    ]
    mountains_spec.sort(key=lambda m: m[1])
    mountains_svg = "\n    ".join(
        _mountain_svg(mx, my, mw, mh, idx) for idx, (mx, my, mw, mh) in enumerate(mountains_spec)
    )

    hills_spec = [
        (544, 156, 18, 9), (644, 172, 20, 10), (740, 198, 22, 11), (774, 194, 20, 10),
        (798, 208, 18, 9), (654, 252, 20, 9), (676, 274, 18, 8), (416, 322, 20, 9),
        (444, 364, 20, 9), (476, 382, 18, 8), (602, 488, 20, 9), (626, 504, 18, 8),
        (746, 476, 20, 9), (772, 494, 18, 8), (938, 208, 22, 9), (974, 226, 20, 8),
        (1018, 252, 18, 8), (998, 496, 20, 8), (246, 652, 18, 8), (302, 636, 18, 8),
    ]
    hills_svg = "\n    ".join(_hill_svg(hx, hy, hw, hh) for hx, hy, hw, hh in hills_spec)

    forest_coords = [
        # Dense Northern Timberlands & Ashwood of Veldria
        (372, 168, 1.0), (392, 154, 1.05), (414, 164, 0.98), (432, 152, 0.92),
        (382, 190, 1.0), (406, 186, 0.95), (366, 212, 0.92), (424, 232, 0.95),
        (504, 142, 1.02), (524, 134, 1.0), (514, 158, 0.95), (552, 168, 0.92),
        (578, 184, 0.98), (602, 178, 0.95), (624, 194, 0.92), (484, 218, 0.92),
        # Western Orestian & Coastal Groves
        (388, 282, 0.9), (414, 292, 0.86), (446, 284, 0.85), (618, 314, 0.85),
        # Ardasha Northern River Woods
        (828, 212, 0.86), (848, 226, 0.82),
        # Island Cedar & Olive Groves
        (202, 326, 0.82), (298, 620, 0.82), (222, 600, 0.82),
    ]
    forests_svg = "\n    ".join(_tree_cluster_svg(fx, fy, fs) for fx, fy, fs in forest_coords)

    # Steppe grass tufts & Halyx delta marsh reeds
    tufts = []
    for gx, gy in [
        (812, 274), (862, 266), (942, 278), (996, 292), (1036, 404),
        (974, 418), (916, 444), (992, 466), (1046, 462), (938, 514),
        (886, 528), (972, 534), (788, 378), (836, 404),
    ]:
        tufts.append(
            f'<path d="M {gx - 4} {gy} L {gx - 6} {gy - 5} M {gx} {gy} L {gx} {gy - 6} '
            f'M {gx + 4} {gy} L {gx + 6} {gy - 5}" stroke="#7e6a45" stroke-width="0.95" stroke-opacity="0.58" />'
        )
    for mx, my in [(676, 628), (708, 624), (738, 628), (688, 604), (722, 606)]:
        tufts.append(
            f'<path d="M {mx - 5} {my} L {mx + 5} {my} M {mx - 2} {my} L {mx - 3} {my - 6} '
            f'M {mx + 1} {my} L {mx + 2} {my - 7}" stroke="#446b46" stroke-width="1.0" stroke-opacity="0.75" />'
        )
    tufts_svg = "\n    ".join(tufts)

    # -----------------------------------------------------------------------
    # Diplomatic & Military Route Arcs (drawn UNDER labels so text is never obscured)
    # -----------------------------------------------------------------------
    trade_lines: list[str] = []
    alliance_lines: list[str] = []
    war_lines: list[str] = []

    if world is not None:
        for a, b in world.trade_pacts:
            if a in coords and b in coords:
                d_str, _, _ = _curved_route_path(a, b, coords[a][0], coords[a][1], coords[b][0], coords[b][1], -8.0)
                trade_lines.append(
                    f'<path d="{d_str}" fill="none" stroke="#1d5e96" stroke-width="2.15" '
                    f'stroke-dasharray="3,4.5" stroke-linecap="round" stroke-opacity="0.72" />'
                )
        for a, b in world.alliances:
            if a in coords and b in coords:
                d_str, _, _ = _curved_route_path(a, b, coords[a][0], coords[a][1], coords[b][0], coords[b][1], 10.0)
                alliance_lines.append(
                    f'<path d="{d_str}" fill="none" stroke="#236b48" stroke-width="2.3" '
                    f'stroke-dasharray="8,4" stroke-linecap="round" stroke-opacity="0.78" />'
                )
        active_camp_pairs = {
            frozenset((c.attacker_id, c.defender_id)) for c in world.campaigns
        }
        for a, b in world.wars:
            if a in coords and b in coords:
                d_str, bmx, bmy = _curved_route_path(a, b, coords[a][0], coords[a][1], coords[b][0], coords[b][1], 0.0)
                war_lines.append(
                    f'<path d="{d_str}" fill="none" stroke="#f7ebd2" stroke-width="5.0" stroke-opacity="0.55" />'
                    f'<path d="{d_str}" fill="none" stroke="#a61c19" stroke-width="3.1" '
                    f'stroke-dasharray="9,5" stroke-linecap="round" stroke-opacity="0.92" />'
                )
                if frozenset((a, b)) in active_camp_pairs:
                    war_lines.append(
                        f'<g transform="translate({bmx:.1f},{bmy:.1f})">'
                        f'<circle cx="0" cy="0" r="8.5" fill="#f7ecd4" stroke="#9e1b18" stroke-width="1.6" />'
                        f'<path d="M -4.5 -4.5 L 4.5 4.5 M 4.5 -4.5 L -4.5 4.5" '
                        f'stroke="#9e1b18" stroke-width="1.8" stroke-linecap="round" />'
                        f'</g>'
                    )

    # -----------------------------------------------------------------------
    # Sea & Geographic Feature Labels
    # -----------------------------------------------------------------------
    feature_labels = [
        _halo_text(158, 156, "M Y R T O A N", size=14.5, fill="#1e4355", halo="#b3ced9", halo_width=4.0, style="italic", halo_opacity=0.72),
        _halo_text(158, 178, "O C E A N", size=14.5, fill="#1e4355", halo="#b3ced9", halo_width=4.0, style="italic", halo_opacity=0.72),
        _halo_text(304, 462, "G U L F   O F", size=13.0, fill="#1e4355", halo="#bfd8e1", halo_width=4.0, style="italic", halo_opacity=0.75),
        _halo_text(304, 481, "S A R O N", size=13.0, fill="#1e4355", halo="#bfd8e1", halo_width=4.0, style="italic", halo_opacity=0.75),
        _halo_text(575, 744, "S O U T H E R N   S E A", size=14.5, fill="#1e4355", halo="#aecad5", halo_width=4.0, style="italic", halo_opacity=0.72),
        # Coastal & Island landmarks
        _halo_text(154, 263, "Ostrakon Isle", size=10.5, fill="#264452", halo="#cbe0e7", halo_width=3.5, style="italic"),
        _halo_text(220, 436, "Cape Lykos", size=10.2, fill="#264452", halo="#cbe0e7", halo_width=3.5, style="italic"),
        _halo_text(312, 238, "Sound of Kyme", size=9.8, fill="#264452", halo="#cbe0e7", halo_width=3.2, style="italic"),
        _halo_text(378, 682, "Barrier Isles", size=10.2, fill="#264452", halo="#cbe0e7", halo_width=3.5, style="italic"),
        _halo_text(712, 676, "Halyx Delta", size=10.5, fill="#264452", halo="#cbe0e7", halo_width=3.5, style="italic"),
        # Mainland topographic landmarks
        _halo_text(596, 130, "Northern Timberlands", size=10.5, fill="#3d2f1d", halo="#efe2c4", halo_width=3.8, style="italic"),
        _halo_text(742, 214, "Copper Hills", size=10.5, fill="#4a3520", halo="#efe2c4", halo_width=3.8, style="italic"),
        _halo_text(520, 236, "Twin Rivers", size=10.0, fill="#285670", halo="#efe2c4", halo_width=3.6, style="italic"),
        _halo_text(588, 396, "Great River Halyx", size=10.5, fill="#24516b", halo="#efe2c4", halo_width=3.8, style="italic"),
        _halo_text(522, 433, "Iron Pass", size=10.4, fill="#4a2a16", halo="#f5e9ce", halo_width=4.0, weight="bold", style="italic"),
        _halo_text(480, 582, "Highland Basin", size=10.0, fill="#4a3520", halo="#e8d6b3", halo_width=3.5, style="italic"),
        _halo_text(756, 588, "Oasis Terraces", size=10.2, fill="#45351f", halo="#efe2c4", halo_width=3.6, style="italic"),
        _halo_text(828, 258, "Eastern Plains", size=11.0, fill="#4a3520", halo="#efe2c4", halo_width=3.8, style="italic"),
        _halo_text(756, 331, "Royal Road", size=9.8, fill="#5c3920", halo="#efe2c4", halo_width=3.5, style="italic"),
        _halo_text(966, 488, "Steppe Marches", size=11.0, fill="#4a3520", halo="#efe2c4", halo_width=3.8, style="italic"),
    ]

    # -----------------------------------------------------------------------
    # Nation Capital Medallions & High-Contrast Contoured Labels
    # -----------------------------------------------------------------------
    nation_markers: list[str] = []
    for nid, (cx, cy, lx, ty, sy, title, cap) in coords.items():
        is_player = world is not None and world.player_id == nid
        is_alive = True if world is None else world.nations[nid].alive

        if not is_alive:
            dot_fill = "#7f7a72"
            title_color = "#5e5850"
            sub_color = "#6b645b"
        elif is_player:
            dot_fill = "#c58f0a"
            title_color = "#170c04"
            sub_color = "#3a210e"
        else:
            dot_fill = "#6e3219"
            title_color = "#170c04"
            sub_color = "#362211"

        player_ring = (
            f'<circle cx="{cx}" cy="{cy}" r="13.5" fill="#f9eed6" fill-opacity="0.50" '
            f'stroke="#991b1b" stroke-width="2.4" />'
            if is_player and is_alive
            else ""
        )

        sub = cap
        if world is not None:
            n = world.nations[nid]
            sub = (
                f"{cap} (Collapsed)"
                if not n.alive
                else f"{cap} ({n.provinces} prov, {n.total_population:.0f}k)"
            )

        star_emblem = (
            f'<polygon points="{cx},{cy - 5.5} {cx + 1.4},{cy - 1.8} {cx + 5.2},{cy - 1.8} '
            f'{cx + 2.1},{cy + 0.6} {cx + 3.3},{cy + 4.4} {cx},{cy + 2.1} '
            f'{cx - 3.3},{cy + 4.4} {cx - 2.1},{cy + 0.6} {cx - 5.2},{cy - 1.8} {cx - 1.4},{cy - 1.8}" '
            f'fill="{dot_fill}" stroke="#5a3204" stroke-width="0.6" />'
            if is_player and is_alive
            else f'<circle cx="{cx}" cy="{cy}" r="4.6" fill="{dot_fill}" />'
        )

        nation_markers.append(
            f"""
            <g>
              {player_ring}
              <circle cx="{cx}" cy="{cy}" r="8.2" fill="#f7edd6" stroke="#382211" stroke-width="1.65" />
              {star_emblem}
              {_halo_text(lx, ty, title, size=14.5, fill=title_color, halo="#f8f0dc", halo_width=5.4, outer_halo="#ead8b1", outer_width=9.5, weight="bold")}
              {_halo_text(lx, sy, sub, size=11.5, fill=sub_color, halo="#f8f0dc", halo_width=4.6, outer_halo="#ead8b1", outer_width=8.0, weight="bold", style="italic")}
            </g>
            """
        )

    raw_year_label = (
        f"Year {world.year} — Climate: {world.climate_phase}" if world else "Classical Era Reference Map"
    )
    year_label = html.escape(raw_year_label)

    # Portolan wind/rhumb lines radiating softly from western sea focal rose (165, 435)
    rhumb_lines = []
    for deg in range(0, 360, 22):
        rad = math.radians(deg)
        rx2 = 165.0 + math.cos(rad) * 1250.0
        ry2 = 435.0 + math.sin(rad) * 1250.0
        rhumb_lines.append(f'<line x1="165" y1="435" x2="{rx2:.1f}" y2="{ry2:.1f}" />')

    # Outer frame alternating degree ticks
    frame_ticks = []
    for ix, x0 in enumerate(range(20, 1160, 60)):
        w_tick = min(60, 1180 - x0)
        fill_c = "#5a4027" if ix % 2 == 0 else "#f4e7cb"
        frame_ticks.append(f'<rect x="{x0}" y="14" width="{w_tick}" height="6" fill="{fill_c}" />')
        frame_ticks.append(f'<rect x="{x0}" y="800" width="{w_tick}" height="6" fill="{fill_c}" />')
    for iy, y0 in enumerate(range(20, 780, 60)):
        h_tick = min(60, 800 - y0)
        fill_c = "#5a4027" if iy % 2 == 0 else "#f4e7cb"
        frame_ticks.append(f'<rect x="14" y="{y0}" width="6" height="{h_tick}" fill="{fill_c}" />')
        frame_ticks.append(f'<rect x="1180" y="{y0}" width="6" height="{h_tick}" fill="{fill_c}" />')

    svg = f"""<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 820" width="1200" height="820">
  <!-- Deep Myrtoan & Southern Ocean Base -->
  <rect width="1200" height="820" fill="#9bbbc8" />
  <ellipse cx="140" cy="380" rx="260" ry="340" fill="#89acba" fill-opacity="0.45" />
  <ellipse cx="620" cy="780" rx="520" ry="150" fill="#89acba" fill-opacity="0.42" />
  <ellipse cx="325" cy="465" rx="145" ry="125" fill="#b4d0da" fill-opacity="0.45" />

  <!-- Subtle Cartographic Grid & Portolan Rhumb Lines -->
  <g stroke="#6c909f" stroke-width="0.6" stroke-opacity="0.38">
    <line x1="20" y1="205" x2="1180" y2="205" />
    <line x1="20" y1="410" x2="1180" y2="410" />
    <line x1="20" y1="615" x2="1180" y2="615" />
    <line x1="300" y1="20" x2="300" y2="800" />
    <line x1="600" y1="20" x2="600" y2="800" />
    <line x1="900" y1="20" x2="900" y2="800" />
  </g>
  <g stroke="#698d9c" stroke-width="0.45" stroke-opacity="0.24">
    {''.join(rhumb_lines)}
  </g>

  <!-- Concentric Coastal Shelf Bathymetry & Engraved Shoreline Waterlines -->
  <g fill="none" stroke-linejoin="round" stroke-linecap="round">
    <path d="{all_land_d}" stroke="#b4d0da" stroke-width="38" stroke-opacity="0.50" />
    <path d="{all_land_d}" stroke="#618594" stroke-width="19" stroke-opacity="0.26" />
    <path d="{all_land_d}" stroke="#c4dce4" stroke-width="16.8" stroke-opacity="0.92" />
    <path d="{all_land_d}" stroke="#517685" stroke-width="9.5" stroke-opacity="0.36" />
    <path d="{all_land_d}" stroke="#d9eaef" stroke-width="7.4" stroke-opacity="0.95" />
  </g>

  <!-- Base Parchment Landmasses -->
  <path d="{all_land_d}" fill="#e7d4a7" />

  <!-- Feathered Interior Regional Biomes & Elevation Relief -->
  <g>
    {''.join(biome_layers)}
  </g>

  <!-- River Systems & Halyx Braided Delta -->
  {rivers_svg}

  <!-- Crisp Engraved Coastline Border -->
  <path d="{all_land_d}" fill="none" stroke="#3f2917" stroke-width="2.35" stroke-linejoin="round" />

  <!-- Political / Realm Borders (Soft Atlas Tint Band + Crisp Dash-Dot Line) -->
  <path d="{all_borders_d}" fill="none" stroke="#b56c49" stroke-width="7.0"
        stroke-linecap="round" stroke-linejoin="round" stroke-opacity="0.28" />
  <path d="{all_borders_d}" fill="none" stroke="#5c2214" stroke-width="2.2"
        stroke-dasharray="8,3.5,2,3.5" stroke-linecap="round" stroke-linejoin="round" stroke-opacity="0.90" />
  {maritime_borders_svg}

  <!-- Ancient Highways & Mountain Passes -->
  {roads_svg}

  <!-- Hills, Shaded Relief Mountains, Woodland Canopies & Marshes -->
  <g>
    {hills_svg}
    {mountains_svg}
    {forests_svg}
    {tufts_svg}
  </g>

  <!-- Diplomatic & Military Route Overlays (drawn beneath all text labels) -->
  <g>
    {''.join(trade_lines)}
    {''.join(alliance_lines)}
    {''.join(war_lines)}
  </g>

  <!-- Sea & Topographic Landmark Labels -->
  <g>
    {''.join(feature_labels)}
  </g>

  <!-- Nation Capital Medallions & Contoured High-Visibility Labels -->
  <g>
    {''.join(nation_markers)}
  </g>

  <!-- Title Cartouche (Upper Left) -->
  <g transform="translate(34, 32)">
    <rect x="3" y="4" width="320" height="68" rx="5" fill="#3a2818" fill-opacity="0.24" />
    <rect x="0" y="0" width="320" height="68" rx="5" fill="#f7edd6" stroke="#5a3e24" stroke-width="2.2" />
    <rect x="5" y="5" width="310" height="58" rx="3" fill="none" stroke="#9e7f56" stroke-width="0.9" />
    <text x="160" y="29" text-anchor="middle" font-family="Georgia, 'Times New Roman', serif"
          font-size="16.5" font-weight="bold" fill="#211308">THE CONTINENT OF KALYRIA</text>
    <text x="160" y="50" text-anchor="middle" font-family="Georgia, 'Times New Roman', serif"
          font-size="12.2" font-style="italic" fill="#543a21">{year_label}</text>
  </g>

  <!-- Legend Cartouche (Upper Right) -->
  <g transform="translate(838, 32)">
    <rect x="3" y="4" width="328" height="84" rx="5" fill="#3a2818" fill-opacity="0.22" />
    <rect x="0" y="0" width="328" height="84" rx="5" fill="#f7edd6" stroke="#5a3e24" stroke-width="2.0" />
    <rect x="4.5" y="4.5" width="319" height="75" rx="3" fill="none" stroke="#9e7f56" stroke-width="0.8" />

    <!-- Left column -->
    <line x1="16" y1="22" x2="52" y2="22" stroke="#b56c49" stroke-width="5.5" stroke-opacity="0.3" />
    <line x1="16" y1="22" x2="52" y2="22" stroke="#5c2214" stroke-width="2.1" stroke-dasharray="7,3,2,3" />
    <text x="60" y="26" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Realm Border</text>

    <line x1="16" y1="44" x2="52" y2="44" stroke="#1d5e96" stroke-width="2.1" stroke-dasharray="3,4" />
    <text x="60" y="48" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Trade Pact</text>

    <line x1="16" y1="66" x2="52" y2="66" stroke="#236b48" stroke-width="2.2" stroke-dasharray="7,4" />
    <text x="60" y="70" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Alliance</text>

    <!-- Right column -->
    <line x1="172" y1="22" x2="208" y2="22" stroke="#a61c19" stroke-width="3.0" stroke-dasharray="8,4" />
    <text x="216" y="26" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Active War</text>

    <line x1="172" y1="44" x2="208" y2="44" stroke="#7a4b2a" stroke-width="1.5" stroke-dasharray="4,2.5" />
    <text x="216" y="48" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Ancient Road</text>

    <circle cx="190" cy="66" r="8.5" fill="none" stroke="#991b1b" stroke-width="1.8" />
    <circle cx="190" cy="66" r="5.5" fill="#f7edd6" stroke="#382211" stroke-width="1.2" />
    <polygon points="190,62.0 191.0,64.7 193.8,64.7 191.5,66.4 192.4,69.1 190,67.5 187.6,69.1 188.5,66.4 186.2,64.7 189.0,64.7"
             fill="#c58f0a" stroke="#5a3204" stroke-width="0.4" />
    <text x="216" y="70" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Your Capital</text>
  </g>

  <!-- Classical 8-Point Compass Rose & Scale of Leagues (Lower Right) -->
  <g transform="translate(1098, 718)">
    <circle cx="0" cy="0" r="38" fill="#f7edd6" fill-opacity="0.92" stroke="#5a3e24" stroke-width="1.6" />
    <circle cx="0" cy="0" r="33" fill="none" stroke="#8f724d" stroke-width="0.8" />
    <!-- Diagonal minor points -->
    <polygon points="0,0 18,-18 6,-2" fill="#8f724d" />
    <polygon points="0,0 18,-18 2,-6" fill="#d9c39a" />
    <polygon points="0,0 18,18 6,2" fill="#8f724d" />
    <polygon points="0,0 18,18 2,6" fill="#d9c39a" />
    <polygon points="0,0 -18,18 -6,2" fill="#8f724d" />
    <polygon points="0,0 -18,18 -2,6" fill="#d9c39a" />
    <polygon points="0,0 -18,-18 -6,-2" fill="#8f724d" />
    <polygon points="0,0 -18,-18 -2,-6" fill="#d9c39a" />
    <!-- Cardinal major points -->
    <polygon points="0,-31 6,-6 0,0" fill="#4a311b" />
    <polygon points="0,-31 -6,-6 0,0" fill="#b8986c" />
    <polygon points="0,31 6,6 0,0" fill="#b8986c" />
    <polygon points="0,31 -6,6 0,0" fill="#5e4126" />
    <polygon points="31,0 6,6 0,0" fill="#5e4126" />
    <polygon points="31,0 6,-6 0,0" fill="#b8986c" />
    <polygon points="-31,0 -6,6 0,0" fill="#b8986c" />
    <polygon points="-31,0 -6,-6 0,0" fill="#5e4126" />
    <circle cx="0" cy="0" r="3.5" fill="#f7edd6" stroke="#4a311b" stroke-width="1.2" />
    {_halo_text(0, -43, "N", size=12.5, fill="#211308", halo="#b3ced9", halo_width=3.5, weight="bold")}
  </g>

  <!-- Scale Bar -->
  <g transform="translate(918, 756)">
    <rect x="-10" y="-16" width="136" height="32" rx="4" fill="#f7edd6" fill-opacity="0.86" stroke="#6e5134" stroke-width="1.1" />
    <rect x="0" y="0" width="28" height="4.5" fill="#4a311b" stroke="#4a311b" stroke-width="0.6" />
    <rect x="28" y="0" width="28" height="4.5" fill="#f7edd6" stroke="#4a311b" stroke-width="0.6" />
    <rect x="56" y="0" width="28" height="4.5" fill="#4a311b" stroke="#4a311b" stroke-width="0.6" />
    <rect x="84" y="0" width="28" height="4.5" fill="#f7edd6" stroke="#4a311b" stroke-width="0.6" />
    <text x="0" y="-4" text-anchor="middle" font-family="Georgia, serif" font-size="8.8" fill="#2c1d10">0</text>
    <text x="56" y="-4" text-anchor="middle" font-family="Georgia, serif" font-size="8.8" fill="#2c1d10">100</text>
    <text x="112" y="-4" text-anchor="middle" font-family="Georgia, serif" font-size="8.8" fill="#2c1d10">200</text>
    <text x="56" y="13" text-anchor="middle" font-family="Georgia, serif" font-size="8.8" font-style="italic" fill="#4a3320">Leagues</text>
  </g>

  <!-- Antique Map Double Border & Degree Ticks -->
  <g>
    {''.join(frame_ticks)}
    <rect x="14" y="14" width="1172" height="792" fill="none" stroke="#422c19" stroke-width="2.2" />
    <rect x="20" y="20" width="1160" height="780" fill="none" stroke="#5a3e24" stroke-width="1.2" />
  </g>
</svg>
"""
    path.write_text(svg, encoding="utf-8")
    return path
