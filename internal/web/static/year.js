/* Kalyria web interface — what happens after the council: the field camp, decisions and battles
   in the middle of the year, the year-end chronicle, and the ending. */
(() => {
  const { state, screens, actions, esc, int, words, choice, sure, page, frieze, keys, resultLine, post, render } = K;

  const single = (html, cls = "narrow") => ({ mode: "over", html: html.replace('class="page ', `class="page ${cls} `) });

  // Two-step confirmation row for grave field-camp orders (mirrors doors.js sureChoice).
  function sureChoice(o, armKey) {
    const armed = state.armed === armKey;
    return choice({
      ...o,
      fid: armKey,
      label: armed ? `Press again to confirm: ${o.label}` : o.label,
      act: armed ? o.act : "arm",
      a: armed ? o.a : armKey,
      cls: [o.cls, armed ? "armed" : ""].filter(Boolean).join(" "),
    });
  }

  // ---------- Classical Hemicycle Sundial (Turning of the Seasons) ----------
  const SEASONS = [
    { name: "Spring", stage: "Weather, envoys & foreign courts…", sky: ["#3c83a6", "#64a8c4", "#a9d6df"], hill: "#5a8652", earth: "#9e8856", sun: "#f6d35e", ray: "#fae59b" },
    { name: "Summer", stage: "Marches, fleets & campaigns…", sky: ["#1f5f99", "#3c84bd", "#7eb9dc"], hill: "#7a8c48", earth: "#c2a15e", sun: "#ffe25c", ray: "#fff0a6" },
    { name: "Autumn", stage: "Harvest, trade & granaries…", sky: ["#783c24", "#b8632d", "#e3a252"], hill: "#7c5832", earth: "#a57942", sun: "#f5ae42", ray: "#fbd27c" },
    { name: "Winter", stage: "Temples, laws & year-end reckoning…", sky: ["#121d33", "#1d2e4f", "#2f476e"], hill: "#2c3d52", earth: "#595e66", sun: "#e6e2cf", ray: "#b8c8dc" },
  ];

  function sunArcPt(step) {
    const t = step / 11;
    const ang = Math.PI * (0.90 - 0.80 * t);
    return [320 + Math.cos(ang) * 238, 148 - Math.sin(ang) * 102];
  }
  function shadowPt(step) {
    const t = step / 11;
    const ang = Math.PI * (0.14 + 0.72 * t);
    return [320 + Math.cos(ang) * 98, 212 - Math.sin(ang) * 38];
  }

  function sundialSVG(step) {
    const season = Math.min(3, Math.floor(step / 3));
    const pal = SEASONS[season];
    const [sx, sy] = sunArcPt(step);
    const [shX, shY] = shadowPt(step);
    const dots = Array.from({ length: 12 }, (_, i) => {
      const [ax, ay] = sunArcPt(i);
      return `<circle cx="${ax.toFixed(1)}" cy="${ay.toFixed(1)}" r="${i === step ? 3.4 : 2.2}" fill="#efe6ce" opacity="${i <= step ? 0.95 : 0.45}"/>`;
    }).join("");
    const rays = Array.from({ length: 12 }, (_, i) => {
      const a = (i * Math.PI) / 6;
      const r1 = i % 2 === 1 ? 24 : 29;
      return `<line x1="${(sx + Math.cos(a) * 18).toFixed(1)}" y1="${(sy + Math.sin(a) * 18).toFixed(1)}" x2="${(sx + Math.cos(a) * r1).toFixed(1)}" y2="${(sy + Math.sin(a) * r1).toFixed(1)}" stroke="${pal.ray}" stroke-width="2.2" stroke-linecap="round"/>`;
    }).join("");
    const stars = season === 3
      ? [[74, 38, 2.2], [132, 54, 1.6], [188, 32, 2.4], [264, 46, 1.8], [348, 34, 2.1], [416, 52, 1.6], [486, 36, 2.3], [554, 48, 1.9], [108, 86, 1.5], [522, 82, 1.7]]
          .map(([x, y, r]) => `<circle cx="${x}" cy="${y}" r="${r}" fill="#f4f1df"/>`).join("")
      : "";
    const ticks = Array.from({ length: 12 }, (_, i) => {
      const [hx, hy] = shadowPt(i);
      const dx = 320 - hx, dy = 212 - hy, ln = Math.hypot(dx, dy) || 1;
      return `<line x1="${hx.toFixed(1)}" y1="${hy.toFixed(1)}" x2="${(hx + (dx / ln) * 7).toFixed(1)}" y2="${(hy + (dy / ln) * 7).toFixed(1)}" stroke="#6b5638" stroke-width="1.6"/>`
        + `<circle cx="${hx.toFixed(1)}" cy="${hy.toFixed(1)}" r="2" fill="#3a2d1d"/>`;
    }).join("");
    const trees = [46, 98, 542, 594].map((tx) => `
      <rect x="${tx - 2}" y="138" width="4" height="16" fill="#5e3e22"/>
      <ellipse cx="${tx}" cy="126" rx="10" ry="20" fill="${season === 3 ? "#1e3338" : season === 2 ? "#6e5c2c" : "#3a6b3e"}" stroke="#2a2118" stroke-width="1"/>`).join("");
    const wheat = (season === 1 || season === 2)
      ? [136, 150, 164, 476, 490, 504].map((wx) => `<line x1="${wx}" y1="168" x2="${wx}" y2="146" stroke="#d8a836" stroke-width="2"/><ellipse cx="${wx}" cy="144" rx="2.5" ry="5" fill="#ebc54b"/>`).join("")
      : "";
    const moon = season === 3
      ? `<path d="M560 44 A14 14 0 1 0 574 62 A11 11 0 1 1 560 44 Z" fill="#f3ebd2"/>`
      : "";
    const borderBand = (y) => `<rect x="0" y="${y}" width="640" height="10" fill="#d9be7a"/><line x1="0" y1="${y + 2}" x2="640" y2="${y + 2}" stroke="#4a2e14" stroke-width="1.2"/><line x1="0" y1="${y + 8}" x2="640" y2="${y + 8}" stroke="#4a2e14" stroke-width="1.2"/>`;
    return `<svg class="sundial-svg" viewBox="0 0 640 260" aria-hidden="true">
      <rect x="0" y="10" width="640" height="50" fill="${pal.sky[0]}"/>
      <rect x="0" y="60" width="640" height="46" fill="${pal.sky[1]}"/>
      <rect x="0" y="106" width="640" height="48" fill="${pal.sky[2]}"/>
      ${stars}
      ${moon}
      ${dots}
      <circle cx="${sx.toFixed(1)}" cy="${sy.toFixed(1)}" r="23" fill="${pal.ray}" opacity="0.45"/>
      ${rays}
      <circle cx="${sx.toFixed(1)}" cy="${sy.toFixed(1)}" r="15" fill="${pal.sun}" stroke="#4a2e14" stroke-width="1.4"/>
      <path d="M0 152 Q95 128 190 148 T390 144 T640 150 L640 156 L0 156 Z" fill="${pal.hill}"/>
      ${trees}
      <rect x="0" y="152" width="640" height="98" fill="${pal.earth}"/>
      <line x1="0" y1="152" x2="640" y2="152" stroke="#d9be7a" stroke-width="2"/>
      ${wheat}
      <rect x="134" y="224" width="372" height="16" fill="#d6cbb5" stroke="#4a3a24" stroke-width="1.2"/>
      <rect x="158" y="212" width="324" height="13" fill="#e8dec8" stroke="#4a3a24" stroke-width="1.2"/>
      <rect x="188" y="162" width="264" height="52" fill="#efe6d2" stroke="#4a3a24" stroke-width="1.2"/>
      <path d="M206 212 A114 50 0 0 1 434 212 Z" fill="#f7f1e1" stroke="#4a3a24" stroke-width="1.2"/>
      <path d="M216 212 A104 44 0 0 1 424 212" fill="none" stroke="#9a7b3c" stroke-width="1.8"/>
      ${ticks}
      <polygon points="317,212 324,212 ${(shX + 3).toFixed(1)},${shY.toFixed(1)} ${(shX - 2).toFixed(1)},${shY.toFixed(1)}" fill="#3a3026" opacity="0.55"/>
      <line x1="320" y1="212" x2="${shX.toFixed(1)}" y2="${shY.toFixed(1)}" stroke="#1e1812" stroke-width="2.8" stroke-linecap="round"/>
      <polygon points="317,212 320,168 338,212" fill="#b88a32" stroke="#4a2e14" stroke-width="1.2"/>
      <line x1="320" y1="212" x2="320" y2="168" stroke="#f0cf73" stroke-width="2"/>
      ${borderBand(0)}
      ${borderBand(250)}
      <rect x="1" y="1" width="638" height="258" fill="none" stroke="#4a2e14" stroke-width="2"/>
    </svg>`;
  }

  function sundialInner(sd) {
    const season = Math.min(3, Math.floor(sd.step / 3));
    const pal = SEASONS[season];
    const stageText = (sd.stages && sd.stages[season]) || pal.stage;
    const pct = Math.min(100, Math.round(((sd.step + 1) / 12) * 100));
    const strip = SEASONS.map((s, i) => `<span class="season-pill${i === season ? " active" : i < season ? " passed" : ""}">${s.name}</span>`).join("");
    return `
      <div class="sundial-stage" data-act="skipSundial">
        ${sundialSVG(sd.step)}
        <div class="sundial-bar" aria-hidden="true"><i style="width:${pct}%"></i></div>
        <div class="season-strip" aria-hidden="true">${strip}</div>
        <p class="sundial-caption"><strong>Year ${sd.year} — ${pal.name}</strong> · ${esc(stageText)}</p>
      </div>`;
  }

  screens.sundial = (ui, sd) => single(page({
    cls: "sundial-page",
    head: `<p class="chron-year">The turning of the year</p><h1 class="headline">Year ${sd.year}</h1>`,
    body: `<div id="sundial-host">${sundialInner(sd)}</div>`,
    foot: `<span class="soft">Click or press Space to continue immediately.</span><span class="spacer"></span><button type="button" class="btn primary" data-act="skipSundial" data-primary>Skip<kbd aria-hidden="true">Space</kbd></button>`,
  }));

  screens.updateSundial = (sd) => {
    const host = document.getElementById("sundial-host");
    if (host) host.innerHTML = sundialInner(sd);
  };

  // ---------- Immediate Battle Aftermath Dispatch ----------
  screens.battleDispatch = (ui, d) => {
    const tone = d.outcome === "won" ? "good" : d.outcome === "lost" ? "bad" : "warn";
    return single(page({
      cls: `dispatch-page dispatch-${esc(d.outcome)}`,
      head: `<p class="chron-year">Field dispatch · ${esc(d.terrain || "the field")} (${d.rounds_fought} ${d.rounds_fought === 1 ? "round" : "rounds"})</p><h1 class="headline t-${tone}">${esc(d.title)}</h1>`,
      body: `
        ${d.picture_key ? frieze(d.picture_key, "set first") : ""}
        ${battleChart(d.chart, { title: false })}
        <div class="said ${tone}">${esc(d.summary)}</div>
        ${d.naval_report ? `<div class="said warn">${esc(d.naval_report)}</div>` : ""}`,
      foot: `<span class="spacer"></span><button type="button" class="btn primary" data-act="nextDispatch" data-primary>Continue<kbd aria-hidden="true">Enter</kbd></button>`,
    }));
  };

  // ---------- Field camp ----------
  screens.fieldCamp = (ui) => {
    const p = ui.player;
    const camp = p.ruler_campaign;
    const key = keys();
    const letter = (ui.deputy_report || []).map((l) => `<div class="said">${esc(l)}</div>`).join("");
    const mountedBits = camp ? [
      camp.cavalry_committed > 0 ? `${int(camp.cavalry_committed)} horsemen` : "",
      camp.chariots_committed > 0 ? `${camp.chariots_committed} ${camp.chariots_committed === 1 ? "chariot" : "chariots"}` : "",
    ].filter(Boolean).join(" and ") : "";
    const supLvl = camp && camp.supply_level > 0 ? camp.supply_level : 100;
    const supMode = camp && camp.supply_mode === "forage" ? "forage" : "depot";
    const supNote = camp
      ? (supLvl < 38 ? " Provisions are critically low; soldiers risk starvation unless supply lines are secured or the host forages."
        : supLvl < 65 ? " Provisions are running thin."
        : "")
      : "";
    const sickNote = camp && camp.dead_of_sickness > 0 ? ` Sickness has killed ${int(camp.dead_of_sickness)} since the host set out.` : "";
    const marchNote = camp && camp.march_years_left > 0 ? " The army is still on the road and will not reach the frontier until next spring." : "";
    const body = camp ? `
      ${letter}
      <p class="sentence">You are with ${int(camp.troops_committed)} soldiers${mountedBits ? ` and ${mountedBits}` : ""} in the field against ${esc(camp.defender_name)}.${camp.progress > 0 ? ` The campaign is ${Math.round(camp.progress)}% won.` : ""}${marchNote}${sickNote}${supNote}</p>
      <div class="form-line"><span aria-hidden="true">Provisions</span><span class="seg" role="group" aria-label="Provisions"><button type="button" class="btn ${supMode === "depot" ? "on" : ""}" aria-pressed="${supMode === "depot" ? "true" : "false"}" data-act="campSupply" data-a="${esc(camp.id)}:depot">Supply from home</button><button type="button" class="btn ${supMode === "forage" ? "on" : ""}" aria-pressed="${supMode === "forage" ? "true" : "false"}" data-act="campSupply" data-a="${esc(camp.id)}:forage">Live off the land</button></span></div>
      <div role="list" class="choices">
        ${choice({ key: key(), label: "Stay with the army", note: "Command it yourself this year.", act: "fieldCamp", a: "stay", cls: "opt" })}
        ${sureChoice({ key: key(), label: "Ride home", note: `Hand command to Gen. ${camp.general_name} and ride for ${p.capital}.`, act: "fieldCamp", a: "ride_home", cls: "opt" }, "fieldCamp:ride_home")}
        ${sureChoice({ key: key(), label: "Bring the whole army home", note: "Abandon the campaign and march home.", act: "fieldCamp", a: "recall", cls: "opt" }, "fieldCamp:recall")}
      </div>` : `
      ${letter}
      <p class="sentence">You are on the road back to ${esc(p.capital)}. ${esc(K.titled(p.deputy))} governs until you arrive.</p>
      <div role="list" class="choices">${choice({ key: key(), label: "Ride on", note: "The year passes on the road.", act: "fieldCamp", a: "continue_return", cls: "opt" })}</div>`;
    return single(page({
      head: `<h1>Spring, year ${ui.world_meta.year}, ${camp ? "in the field" : "on the road home"}</h1><p class="who">A letter has come${ui.world_meta.ruler_name ? ` to ${esc(ui.world_meta.ruler_name)}` : ""} from ${esc(K.titled(p.deputy))} in ${esc(p.capital)}</p>`,
      body: resultLine(ui) + body + frieze(camp ? "camp" : "city", "set"),
    }));
  };
  actions.fieldCamp = (d) => post("field-camp", { choice: d.a });

  // ---------- Decisions in the middle of the year ----------
  function decision(ui, pr) {
    const key = keys();
    let rows = "";
    if (pr.kind === "transit") {
      rows = choice({ key: key(), label: "Let them pass", act: "answer", a: "bool", b: "1" })
        + choice({ key: key(), label: "Refuse", act: "answer", a: "bool", b: "" });
    } else if (pr.kind === "militia") {
      const max = pr.militia_max || 0;
      const half = Math.floor(max / 200) * 100;
      rows = choice({ key: key(), label: `Call out all ${int(max)}`, act: "answer", a: "int", b: max, disabled: max < 200 })
        + (half >= 200 ? choice({ key: key(), label: `Call out ${int(half)}`, act: "answer", a: "int", b: half }) : "")
        + choice({ key: key(), label: "Call out no one", note: "The regular soldiers fight alone.", act: "answer", a: "int", b: 0 });
    } else if (pr.kind === "visit") {
      rows = choice({ key: key(), label: "Ride out and take command", act: "answer", a: "bool", b: "1" })
        + choice({ key: key(), label: "Stay in the capital", note: "The general commands in your place.", act: "answer", a: "bool", b: "" });
    } else if (pr.kind === "envoy") {
      // The engine words these, so the terminal and the browser offer the same two answers.
      rows = choice({ key: key(), label: pr.accept_label || "Accept", act: "answer", a: "bool", b: "1" })
        + choice({ key: key(), label: pr.refuse_label || "Refuse", note: pr.envoy_kind === "tribute" ? "" : "They will not ask again for some years.", act: "answer", a: "bool", b: "" });
    } else if (pr.kind === "post_visit") {
      rows = choice({ key: key(), label: "Stay with the army", act: "answer", a: "bool", b: "1" })
        + choice({ key: key(), label: "Ride home", act: "answer", a: "bool", b: "" });
    }
    return single(page({
      head: `<h1>${esc(pr.title)}</h1>`,
      body: `
        ${pr.kind === "post_visit" ? battleChart(pr.chart) : ""}
        ${(pr.alerts || []).filter((a) => pr.kind !== "militia" || a.includes("Without warning") || a.includes("broken the peace")).map((a) => `<div class="said bad">${esc(a)}</div>`).join("")}
        <p class="sentence">${esc(pr.description)}</p>
        ${pr.distant_warning ? `<p class="sentence t-warn">${esc(pr.distant_warning)}</p>` : ""}
        <div role="list" class="choices">${rows}</div>
        ${frieze("prompt", "set first")}`,
    }));
  }

  // What the chart says about one army, in words. These are the figures themselves, so the bars are
  // only for the eye and are hidden from screen readers.
  function hostCounts(h, c) {
    const key = (cls, text) => `<span class="${cls ? `key-of ${cls}` : ""}">${text}</span>`;
    return [
      c.fought ? key("fallen", `${int(h.fallen)} fallen`) : "",
      c.fought ? key("captured", `${int(h.captured)} captured`) : "",
      h.sick > 0 ? key("sick", `${int(h.sick)} sick, and missing this round`) : "",
      h.rejoined > 0 ? key("", `${int(h.rejoined)} back from their sickbeds`) : "",
      c.has_morale ? key("", `morale ${Math.round(h.morale)}${c.fought && Math.round(h.morale) !== Math.round(h.morale_was) ? `, was ${Math.round(h.morale_was)}` : ""}`) : "",
    ].filter(Boolean).join(`<span class="sr-only">, </span>`);
  }

  // Two armies face to face, drawn to one scale: those still in the ranks at the middle, those just
  // captured and fallen behind them, and in outline those lost before.
  function battleChart(c, { title = true, caption = "" } = {}) {
    if (!c || !(c.ours.began > 0 || c.theirs.began > 0)) return "";
    const scale = Math.max(c.ours.began, c.theirs.began);
    const side = (h, cls) => {
      const now = h.now || 0;
      const fallen = h.fallen || 0;
      const captured = h.captured || 0;
      const sick = h.sick || 0;
      const part = (kind, n) => (n > 0 ? `<i class="${kind}" style="flex-grow:${n}"></i>` : "");
      const before = Math.max(0, h.began - now - fallen - captured - sick);
      const rest = Math.max(0, scale - Math.max(h.began, now + fallen + captured + sick));
      return `
        <div class="clash-name ${cls}"><b>${esc(h.name)}</b><span class="sr-only">: </span><span><strong>${int(now)}</strong> ${c.fought ? `of ${int(h.began)} still standing` : "ready to fight"}</span></div>
        <div class="clash-bar ${cls}" aria-hidden="true">${part("standing", now)}${part("captured", captured)}${part("fallen", fallen)}${part("sick", sick)}${part("before", before)}${part("rest", rest)}</div>
        ${c.has_morale ? `<div class="clash-morale ${cls}" aria-hidden="true"><i style="width:${Math.max(0, Math.min(100, h.morale)).toFixed(1)}%"></i></div>` : ""}
        <p class="clash-counts ${cls}">${hostCounts(h, c)}</p>`;
    };
    return `
      <figure class="clash${c.fought ? " fought" : ""}${c.has_morale ? "" : " no-morale"}">
        ${title && c.title ? `<h2 class="clash-title">${esc(c.title)}</h2>` : ""}
        <div class="clash-grid">
          <span class="clash-label soldiers" aria-hidden="true">Soldiers</span>
          ${c.has_morale ? `<span class="clash-label morale" aria-hidden="true">Morale</span>` : ""}
          ${side(c.ours, "own")}${side(c.theirs, "foe")}
        </div>
        ${caption || c.caption ? `<figcaption>${esc(caption || c.caption)}</figcaption>` : ""}
      </figure>`;
  }

  // The outcome in a breath, spoken as soon as a round is over.
  function chartWords(c) {
    const lost = (h, who) => `${who} lost ${int((h.fallen || 0) + (h.captured || 0))}${h.captured ? `, ${int(h.captured)} of them captured` : ""}, and ${int(h.now)} still stand.`;
    return `${c.title}. ${lost(c.ours, "We")} ${lost(c.theirs, c.theirs.name)}`;
  }

  // Who makes up an army, when that is worth saying.
  function makeup(side, name, first, away = 0) {
    const doc = (state.catalogs?.doctrines || []).find((d) => d.id === side.DoctrineID);
    const bits = [];
    if (side.MilitiaTroops > 0) bits.push(`${int(Math.max(0, side.Troops - side.MilitiaTroops))} regular soldiers and ${int(side.MilitiaTroops)} militia`);
    if (side.FastCavalry > 0) bits.push(`${int(side.FastCavalry)} fast horsemen`);
    if (side.Chariots > 0) bits.push(`${side.Chariots} ${side.Chariots === 1 ? "war-chariot" : "war-chariots"}`);
    if (first) bits.push(`${words.drill(side.Training)}${doc ? `, ${doc.name}` : ""}`);
    if (first && side.Fortifications > 0) bits.push(`behind ${words.forts(side.Fortifications)} walls`);
    const coh = side.Cohesion > 0 ? Math.round(side.Cohesion) : 100;
    const fat = Math.round(side.Fatigue || 0);
    if (coh < 85) {
      const orderWord = coh < 50 ? "in severe disorder" : coh < 68 ? "ranks disordered" : "ranks shaken";
      bits.push(`${orderWord} (cohesion ${coh})`);
    }
    if (fat >= 25) {
      const wearWord = fat >= 55 ? "exhausted" : fat >= 38 ? "growing weary" : "winded";
      bits.push(`${wearWord} (fatigue ${fat})`);
    }
    const awayText = away > 0 ? ` Another ${int(away)} of our soldiers are away on campaign or on the homeward march, unable to reach this field.` : "";
    return bits.length || awayText ? `<p class="soft">${bits.length ? `${esc(name)}: ${esc(bits.join("; "))}.` : ""}${awayText}</p>` : "";
  }

  // Round-by-round Field Dispatch shown between battle rounds (mirrors PC/Amiga/Atari GuiCbRoundReport).
  const tacticNames = {
    phalanx_push: "Advance Heavy Line",
    flank_cavalry: "Flanking Cavalry",
    skirmish_harass: "Skirmish & Volley",
    shield_wall: "Defensive Shield Wall",
    feigned_retreat: "Feigned Retreat",
    orderly_withdraw: "Orderly Withdrawal",
    irregular_ambush: "Terrain Ambush",
    chariot_shock: "Chariot Shock",
  };
  function roundDispatch(pr) {
    const reps = pr.prev_reports || [];
    if (!reps.length || !pr.me || !pr.enemy) return "";
    const rep = reps[reps.length - 1];
    const playerAtk = !pr.me.IsDefender;
    const myTac = tacticNames[playerAtk ? rep.AttackerTactic : rep.DefenderTactic] || (playerAtk ? rep.AttackerTactic : rep.DefenderTactic);
    const foeTac = tacticNames[playerAtk ? rep.DefenderTactic : rep.AttackerTactic] || (playerAtk ? rep.DefenderTactic : rep.AttackerTactic);
    const mySide = playerAtk ? "attacker" : "defender";
    let edge = "Evenly contested along the line.";
    let tone = "";
    if (pr.enemy.Morale < 22 || pr.enemy.Troops <= 0) { edge = `${pr.enemy.Name}'s line is breaking!`; tone = "good"; }
    else if (pr.me.Morale < 22 || pr.me.Troops <= 0) { edge = "Our line is wavering!"; tone = "bad"; }
    else if (rep.Edge === mySide) { edge = "Our host holds the momentum."; tone = "good"; }
    else if (rep.Edge && rep.Edge !== mySide) { edge = `${pr.enemy.Name} presses the advantage.`; tone = "bad"; }
    const genTag = rep.CommanderControlledPlayer ? " (general led)" : "";
    return `<div class="field-dispatch said ${tone}">
      <div class="dispatch-meta"><strong>Field dispatch — Round ${rep.RoundNum}${genTag}:</strong> Our order: <em>${esc(myTac)}</em> · Foe order: <em>${esc(foeTac)}</em></div>
      ${rep.Narrative ? `<p>${esc(rep.Narrative)}</p>` : ""}
      <div class="dispatch-edge">${esc(edge)}</div>
    </div>`;
  }

  function battle(ui, pr) {
    const key = keys();
    const me = pr.me;
    const foe = pr.enemy;
    const first = pr.round_num === 1;
    const brief = pr.briefing || [];
    const odds = brief.find((b) => b.startsWith("Battle Factors"));
    const sea = brief.find((b) => b.startsWith("NAVAL"));
    const weather = me.Weather && me.Weather !== "Normal" ? me.Weather : "";
    return single(page({
      head: `<h1>${esc(pr.title)}</h1>${weather ? `<p class="who">Weather on the field: ${esc(weather)}.</p>` : ""}`,
      body: `
        ${pr.round_num === 1 ? (pr.alerts || []).map((a) => `<div class="said bad">${esc(a)}</div>`).join("") : ""}
        ${pr.round_num === 1 && sea ? `<div class="said warn">${esc(sea.replace(/^NAVAL CLASH:\s*/, "At sea: "))}</div>` : ""}
        ${roundDispatch(pr)}
        ${battleChart(pr.chart, { title: !first })}
        ${makeup(me, "Our army", first, first ? pr.away_troops || 0 : 0)}
        ${makeup(foe, foe.Name, first)}
        ${pr.is_militia_force ? `<p class="soft">Irregular citizen militia form the bulk of our host; close-order maneuvers are beyond them.</p>` : ""}
        <div class="said good"><span class="by">${esc(pr.advice_header)}</span> ${esc(pr.advice_text)}</div>
        <h2 class="sr-only">Choose a tactic</h2>
        <div role="list" class="choices tactics${first ? "" : " later"}${(pr.tactics || []).length > 6 ? " many" : ""}">
          ${(pr.tactics || []).map((t) => choice({
            key: key(), label: t.name, stacked: true, flag: t.advised ? "advised" : "",
            noteHTML: `<span class="desc">${esc(t.desc)} </span>${t.hint ? `<span class="hint">${esc(t.hint.replace(/\s*\|\s*/g, ". "))}.</span>` : ""}`,
            act: "answer", a: "string", b: t.id, cls: t.advised ? "advised" : "",
          })).join("")}
        </div>
        ${odds ? `<details><summary>The odds in detail</summary><ul><li>${esc(odds.replace("Battle Factors -> ", "").replace(/\s*\|\s*/g, "; "))}</li></ul></details>` : ""}
        ${frieze("prompt", "first")}`,
    }), "");
  }

  screens.prompt = (ui) => {
    const pr = ui.pending_prompt;
    if (!pr) return "";
    return pr.kind === "tactic" ? battle(ui, pr) : decision(ui, pr);
  };
  actions.answer = async (d) => {
    const body = d.a === "bool" ? { bool_val: Boolean(d.b) } : d.a === "int" ? { int_val: Number(d.b) } : { string_val: d.b };
    await post("prompt/respond", body);
    const chart = state.ui.pending_prompt?.chart;
    if (chart && chart.fought) K.say(chartWords(chart));
  };

  // ---------- The year-end chronicle ----------
  const lines = (items) => items.map((l) => `<div class="said ${esc(l.tone || "")}">${esc(l.text)}</div>`).join("");
  const fold = (label, items) => (items && items.length
    ? `<details><summary>${esc(label)} (${items.length})</summary><ul>${items.map((l) => `<li>${esc(l)}</li>`).join("")}</ul></details>` : "");

  function chapters(st) {
    const battles = (st.battles || []).map((b) => `
      <div class="battle ${esc(b.outcome)}">
        ${b.title === st.headline ? "" : `<h3>${esc(b.title)}</h3>`}
        ${battleChart(b.chart, { title: false, caption: b.text }) || `<p>${esc(b.text)}</p>`}
        ${fold("How the battle went", b.details)}
      </div>`);
    const deputy = (st.deputy || []).length ? `<h2 class="group-title">From the capital</h2>${lines(st.deputy.map((t) => ({ text: t })))}` : "";
    const home = `${deputy}${lines(st.realm || [])}${fold("Lesser matters", st.minor)}`;
    const abroad = (st.world || []).length || (st.world_more || []).length
      ? `<h2 class="group-title">From abroad</h2>${lines(st.world || [])}${fold("Other news", st.world_more)}` : "";

    const out = [];
    // Two battles to a page, so a year of war never runs off the bottom.
    for (let i = 0; i < battles.length; i += 2) {
      const pics = battles.slice(i, i + 2).map((_, j) => frieze(`battle-${i + j}`)).join("");
      out.push({ name: i === 0 ? "the battles" : "more battles", html: battles.slice(i, i + 2).join("") + pics });
    }
    if (home) out.push({ name: "matters at home", html: home });
    if (abroad) out.push({ name: "news from abroad", html: abroad });
    if (!out.length) out.push({ name: "", html: `<p class="soft">Nothing of note was recorded.</p>` });
    // A quiet year fits on one page.
    if (!battles.length && out.length === 2 && (st.realm || []).length + (st.world || []).length <= 5) {
      return [{ name: "", html: out[0].html + out[1].html }];
    }
    return out;
  }

  screens.summary = (ui) => {
    const s = ui.last_summary;
    const st = (s && s.story) || { headline: "The year ends" };
    const pages = chapters(st);
    const at = Math.min(state.chapter, pages.length - 1);
    const last = at === pages.length - 1;
    const over = ui.world_meta.game_over || !ui.player.alive;
    const deltas = (st.deltas || []).length ? `<ul class="deltas" aria-label="How the realm changed this year">${st.deltas.map((d) => `
      <li class="delta"><span class="what">${esc(d.label)}</span> <span class="${d.tone === "bad" ? "t-bad" : d.tone === "good" ? "t-good" : ""}">${esc(d.before)} to ${esc(d.after)}</span></li>`).join("")}</ul>` : "";
    const heralds = (st.announcements || []).length
      ? `<div class="heralds" aria-label="Major events this year">${st.announcements.map((a) => `
          <div class="herald ${esc(a.tone || "warn")}">
            <div class="herald-title">${esc(a.title)}</div>
            <div class="herald-text">${esc(a.text)}</div>
          </div>`).join("")}</div>` : "";

    const html = page({
          head: `<p class="chron-year">The chronicle of year ${s ? s.year : ""}</p><h1 class="headline">${esc(st.headline)}</h1>${st.climate ? `<p class="soft">${esc(st.climate)}</p>` : ""}`,
          body: `${at === 0 ? heralds + deltas : ""}${pages[at].html}`,
          foot: `
            ${at > 0 ? `<button type="button" class="btn back" data-act="chapter" data-a="${at - 1}">Back</button>` : ""}
            <span class="spacer"></span>
            ${last
              ? `<button type="button" class="btn primary" data-act="nextYear" data-primary>${over ? "See how it ends" : `Begin year ${ui.world_meta.year}`}<kbd aria-hidden="true">Enter</kbd></button>`
              : `<button type="button" class="btn primary" data-act="chapter" data-a="${at + 1}" data-primary>Next: ${esc(pages[at + 1].name)}<kbd aria-hidden="true">Enter</kbd></button>`}`,
    });
    return { mode: "beside", html, caption: `Kalyria at the end of year ${s ? s.year : ""}` };
  };
  actions.chapter = (d) => { state.chapter = Number(d.a); render(); };
  actions.nextYear = () => post("summary/continue");

  // ---------- The ending ----------
  screens.epitaph = (ui) => {
    const p = ui.player;
    const ep = ui.epitaph || { title: "The end", verdict: "", rows: [], moments: [], year: ui.world_meta.year };
    const html = page({
          head: `<p class="chron-year">${esc(ui.world_meta.ruler_name ? `${ui.world_meta.ruler_name} of ${p.short_name}` : p.name)}, year ${ep.year}</p><h1 class="headline">${esc(ep.title)}</h1>`,
          body: `
            ${resultLine(ui)}
            <p class="sentence">${esc(ep.verdict)}</p>
            <table class="compare">
              <thead><tr><td></td><th scope="col">At your accession</th><th scope="col">At the close</th></tr></thead>
              <tbody>${(ep.rows || []).map((r) => `<tr><th scope="row">${esc(r.label)}</th><td>${esc(r.then)}</td><td>${esc(r.now)}</td></tr>`).join("")}</tbody>
            </table>
            ${(ep.moments || []).length ? `<h2 class="group-title">What the chronicle remembers</h2><ul class="chronicle-list">${ep.moments.map((m) => `<li>${esc(m)}</li>`).join("")}</ul>` : ""}`,
          foot: `
            ${(ui.chronicle || []).length ? `<button type="button" class="btn" data-act="overlay" data-a="chronicle">Read the full chronicle</button>` : ""}
            ${p.alive ? `<button type="button" class="btn" data-act="endless">Rule on past the fiftieth year</button>` : ""}
            <span class="spacer"></span>
            <button type="button" class="btn primary" data-act="toTitle" data-primary>Return to the title</button>`,
    });
    return { mode: "epitaph", html };
  };
  actions.endless = () => post("endless");

  // Boot.
  if (!screens.loginFromLink()) K.goToAddress();
})();
