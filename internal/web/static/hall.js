/* Kalyria web interface — the council hall, and the read-only overview, chronicle and menu. */
(() => {
  const { state, screens, actions, esc, int, kilo, signed, list, cap, words, choice, page, frieze, keys, resultLine, post, render } = K;

  const taxWords = { low: "Low taxes", moderate: "Moderate taxes", heavy: "Heavy taxes", punitive: "Punitive taxes" };
  const coinWords = { sound_coin: "sound coin", mild_debase: "coin mildly debased", heavy_debase: "coin heavily debased" };
  const focusWords = { agronomy: "agronomy", mechanics: "mechanics and craft", civic: "civics and finance", philosophy: "philosophy and medicine" };

  // One line per door saying how things stand there now.
  function doorNotes(ui) {
    const p = ui.player;
    const others = (ui.nations || []).filter((n) => !n.is_player && n.alive);
    const wars = others.filter((n) => n.at_war).map((n) => n.short_name);
    const trade = others.filter((n) => n.has_trade).map((n) => n.short_name);
    const allies = others.filter((n) => n.is_allied).map((n) => n.short_name);

    const steward = `${taxWords[p.policy.tax_level] || "Taxes"}, ${coinWords[p.policy.coin_policy] || "sound coin"}`;
    const scholars = p.tech.focus === "none" || p.policy.tech_patronage === "none"
      ? (p.tech.focus === "none" ? "Scholarship paused" : `Studying ${focusWords[p.tech.focus]}, unfunded`)
      : `Studying ${focusWords[p.tech.focus]}`;
    const away = p.deployed_troops + (p.returning_troops || 0);
    const marshal = away > 0
      ? `${int(p.home_troops)} soldiers at home, ${int(away)} away`
      : `${int(p.standing_troops)} soldiers, ${p.fleet} warships`;
    let envoys = "At peace with all";
    if (wars.length) envoys = `At war with ${list(wars)}`;
    else if (allies.length) envoys = `Allied with ${list(allies)}`;
    else if (trade.length) envoys = `Trading with ${list(trade)}`;
    let temple = `The priests are ${words.mood(p.priesthood_satisfaction)}`;
    if (p.pending_request && !p.pending_request.accepted) temple = "Petition awaiting reply!";
    else if (p.pending_request && p.pending_request.accepted) temple = `Sworn mandate (${p.pending_request.years_left}y left)`;
    return { steward, scholars, marshal, envoys, temple };
  }

  screens.hall = (ui) => {
    const p = ui.player;
    const m = ui.world_meta;
    const notes = doorNotes(ui);
    const key = keys();
    const brief = ui.briefing || [];
    const shown = state.briefAll ? brief : brief.slice(0, 4);
    const rest = brief.length - shown.length;

    const doorNames = { steward: "See the steward", scholars: "See the scholars", marshal: "See the marshal", envoys: "See the envoys", temple: "Go to the temple" };
    const urgency = { bad: "Urgent. ", warn: "", good: "" };
    const briefing = shown.map((b) => `<li class="said ${esc(b.tone)}"><span class="sr-only">${urgency[b.tone] || ""}</span>${esc(b.text)}${b.door ? ` <button type="button" class="link" data-act="door" data-a="${esc(b.door)}" data-b="${esc(b.page || "")}" data-fid="brief:${esc(b.door)}:${esc(b.text.slice(0, 24))}">${b.page === "works" || b.page === "works_projects" ? "See the public works" : b.page === "granary" ? "See the granary" : b.page === "field" ? "See armies in the field" : b.page === "officers" ? "See commanders" : doorNames[b.door]}</button>` : ""}</li>`).join("");

    const html = page({
          cls: "hall",
          head: `<h1 class="hall-year">Spring, year ${m.year}</h1><p class="who">${esc(K.titled(p.deputy))} reports to ${esc(m.ruler_name || "the council")} in ${esc(p.capital)}</p>`,
          body: `
            ${resultLine(ui)}
            <ul class="briefing" aria-label="The steward's report">
              ${briefing}
              ${rest > 0 ? `<li class="said"><button type="button" class="link" data-act="briefAll">Hear ${rest} lesser ${rest === 1 ? "matter" : "matters"}</button></li>` : ""}
            </ul>
            <h2 class="sr-only">The council</h2>
            <div role="list" class="choices doors">
              ${choice({ key: key(), label: "The steward", note: notes.steward, act: "door", a: "steward" })}
              ${choice({ key: key(), label: "The scholars", note: notes.scholars, act: "door", a: "scholars" })}
              ${choice({ key: key(), label: "The marshal", note: notes.marshal, act: "door", a: "marshal" })}
              ${choice({ key: key(), label: "The envoys", note: notes.envoys, act: "door", a: "envoys" })}
              ${choice({ key: key(), label: "The temple", note: notes.temple, act: "door", a: "temple" })}
            </div>`,
          foot: `<span class="soft">Your orders stand until you change them.</span><span class="spacer"></span>
            <button type="button" class="btn primary" data-act="endYear" data-key="0">End the year<kbd aria-hidden="true">0</kbd></button>`,
    });
    return { mode: "beside", html, caption: "Click a realm on the map to send for its envoys.", mapClick: K.openRealm };
  };

  actions.briefAll = () => { state.briefAll = true; render(); };
  actions.endYear = () => {
    const warns = state.ui?.end_year_warnings || [];
    if (warns.length > 0) {
      state.overlay = "end_year_warn";
      state.overlayParent = null;
      state.armed = null;
      render();
      return;
    }
    post("end-year");
  };
  actions.confirmEndYear = () => {
    state.overlay = null;
    state.overlayParent = null;
    state.armed = null;
    post("end-year");
  };
  actions.warnJump = (d) => {
    state.overlay = null;
    state.overlayParent = null;
    state.armed = null;
    state.door = d.a || null;
    state.sub = d.b || null;
    if (state.ui) state.ui.feedback = null;
    render();
  };

  // ---------- Overview ----------
  const land = (v) => words.soil(v);
  const templeWord = (v) => (v >= 75 ? "grand" : v >= 50 ? "well kept" : v >= 25 ? "modest" : "neglected");

  function overview(ui) {
    const p = ui.player;
    const others = (ui.nations || []).filter((n) => !n.is_player && n.alive);
    const wars = others.filter((n) => n.at_war).map((n) => n.short_name);
    const trade = others.filter((n) => n.has_trade).map((n) => n.short_name);

    const short = p.grain_est_net < 0 && p.grain_stores + p.grain_est_net < 0;
    const purse = p.treasury <= 0 || short ? ["In want", "t-bad"] : p.grain_est_net < 0 || p.last_coin_net < 0 ? ["Strained", "t-warn"] : ["Secure", "t-good"];
    const people = p.collapse_stage > 0 ? [p.collapse_stage_label, p.collapse_stage >= 2 ? "t-bad" : "t-warn"]
      : [cap(words.order(p.stability)), p.stability < 40 ? "t-warn" : "t-good"];
    const army = wars.length ? [`At war with ${list(wars)}`, "t-bad"] : ["At peace", "t-good"];
    const faithShare = (p.faith_shares || []).find((f) => f.is_state);
    const faith = [`Priests ${words.mood(p.priesthood_satisfaction)}`, p.priesthood_satisfaction < 30 ? "t-bad" : p.priesthood_satisfaction < 50 ? "t-warn" : "t-good"];

    const pillar = (title, verdict, lines) => `
      <div class="pillar">
        <h2><span>${title}</span><span class="verdict ${verdict[1]}">${esc(verdict[0])}</span></h2>
        <ul>${lines.filter(Boolean).map((l) => `<li>${esc(l)}</li>`).join("")}</ul>
      </div>`;

    const req = p.pending_request;
    return page({
      dialog: "Overview of the realm",
      head: `<h1>${esc(p.name)}</h1><p class="who">A reckoning of the realm as it stands this spring. Matters of policy are decided in the council.</p>`,
      body: `
        <div class="pillars">
          ${pillar("Treasury and grain", purse, [
            `${int(p.treasury)} ${p.currency_name} in the treasury${Math.abs(p.last_coin_net) >= 1 ? ` (${signed(p.last_coin_net)} last year)` : ""}.`,
            `The granaries stand ${words.granary(p.grain_stores, p.granary_capacity)} (${kilo(p.grain_stores)} of ${kilo(p.granary_capacity)}), ${p.grain_est_net >= 0 ? "gaining" : "drawing down"} roughly ${kilo(Math.abs(p.grain_est_net))} a year.`,
            p.grain_trade_pacts <= -2 ? `Trade pacts ship roughly ${kilo(-p.grain_trade_pacts)} of our surplus grain abroad each year for coin.` : p.grain_trade_pacts >= 2 ? `Trade pacts bring roughly ${kilo(p.grain_trade_pacts)} foreign grain into our granaries each year.` : "",
            `The coinage is ${words.purity(p.coin_purity)}.`,
            trade.length ? `Trade pacts with ${list(trade)}.` : "No foreign trade pacts are in force.",
          ])}
          ${pillar("People and works", people, [
            `${kilo(p.total_pop)} people: ${kilo(p.smallholders)} farmers, ${kilo(p.urban_free)} townsfolk and ${kilo(p.slaves)} slaves.`,
            `The people are ${words.order(p.stability)}. Unrest among the slaves is ${words.unrest(p.slave_unrest)}.`,
            p.works.state,
            p.works.highlight || "",
            `Soil ${land(p.soil_fertility)}, forests ${land(p.forests)}, mines ${land(p.mine_reserves)}.`,
            p.deputy.loyalty < 55 ? `${K.titled(p.deputy)} appears ${words.loyalty(p.deputy.loyalty)}.` : "",
          ])}
          ${pillar("Army and fleet", army, [
            (() => {
              const mnt = [
                p.fast_cavalry > 0 ? `${int(p.fast_cavalry)} fast horsemen` : "",
                p.chariots > 0 ? `${p.chariots} ${p.chariots === 1 ? "war-chariot" : "war-chariots"}` : "",
              ].filter(Boolean).join(" and ");
              return `${int(p.standing_troops)} soldiers${mnt ? ` (${mnt})` : ""}, ${words.drill(p.army_training)}. ${p.standing_troops > p.sustainable_troops ? `This exceeds the ~${int(p.sustainable_troops)} the realm can readily sustain.` : `The realm can readily sustain roughly ${int(p.sustainable_troops)}.`}`;
            })(),
            `${p.fleet} warships. The fortifications are ${words.forts(p.fortifications)}.`,
            p.blockade_severity_pct >= 15 && p.blockader_name ? `Warships of ${p.blockader_name} blockade our ports, choking sea trade and fisheries.` : "",
            `Gen. ${p.general.name} commands in the field${p.general.loyalty >= 82 || p.general.loyalty < 55 ? ` (${words.loyalty(p.general.loyalty)})` : ""}.`,
            `We hold ${p.provinces} ${p.provinces === 1 ? "province" : "provinces"}: ${list(p.province_names || [])}.`,
            (p.incoming_campaigns || []).length ? `${list(p.incoming_campaigns.map((c) => c.attacker_name))} ${p.incoming_campaigns.length === 1 ? "marches" : "march"} on us.` : "",
            (p.my_campaigns || []).length ? `Our army is in the field against ${list(p.my_campaigns.map((c) => c.defender_name))}.` : "",
          ])}
          ${pillar("Faith", faith, [
            `${p.state_religion_name}${faithShare ? `, followed by ${Math.round(faithShare.share_pct)} in every hundred` : ""}.`,
            `${p.priesthood_name}: ${words.mood(p.priesthood_satisfaction)}, with ${words.sway(p.priesthood_influence)} sway over the people.`,
            `The temples are ${templeWord(p.temple_network)}.`,
            p.captive_priests_total > 0 ? `${p.captive_priests_total} of our priests are held captive abroad.` : "",
            req ? (req.accepted ? `Sworn mandate: ${req.title}.` : `The priests await an answer: ${req.title}.`) : "",
          ])}
        </div>${frieze("city", "set tall-only")}`,
      foot: `<button type="button" class="btn" data-act="overlay" data-a="chronicle">Read the chronicle</button><span class="spacer"></span>
        ${closeBtn}`,
    });
  }

  function chronicle(ui) {
    const lines = (ui.chronicle || []).slice().reverse();
    return page({
      cls: "narrow", dialog: "The chronicle",
      head: `<h1>The chronicle of ${esc(ui.player.short_name)}</h1>`,
      body: lines.length
        ? `<ul class="chronicle-list">${lines.map((l) => `<li>${esc(l)}</li>`).join("")}</ul>`
        : `<p class="soft">Nothing is yet inscribed; the chronicle receives its first entry when Year 1 closes.</p>`,
      foot: `${ui.phase !== "gameover" ? `<button type="button" class="btn back" data-act="overlay" data-a="overview">Back to the overview</button>` : ""}<span class="spacer"></span>
        ${closeBtn}`,
    });
  }

  // ---------- The menu: the player's games, keyboard help, leave ----------
  const closeBtn = `<button type="button" class="btn primary" data-act="closeOverlay" data-primary>Close<kbd aria-hidden="true">Esc</kbd></button>`;
  const backToMenu = (ui) => (ui.phase !== "title" && state.overlayParent === "menu"
    ? `<button type="button" class="btn back" data-act="overlay" data-a="menu">Back to the menu</button>` : "");

  function menu(ui) {
    const key = keys();
    const midYear = ui.phase === "prompt";
    return page({
      cls: "narrow", dialog: "Menu",
      head: `<h1>Menu</h1><p class="who">${midYear ? "The game is saved as you play. This year will be saved once it ends." : "The game is saved as you play. You can leave at any time."}</p>`,
      body: `
        ${resultLine(ui)}
        <div role="list" class="choices">
          ${choice({ key: key(), label: "Your games", note: "Continue another game, or view a completed one", act: "showGames" })}
          ${ui.can_save_file ? choice({ key: key(), label: "Save a copy to a file", note: midYear ? "Not in the middle of a year" : "For the terminal version", act: "overlay", a: "save", disabled: midYear }) : ""}
          ${choice({ key: key(), label: "Inter-year sundial scene", note: state.prefs.sundial ? "On — shows the turning of the seasons between years" : "Off — jumps straight to the next screen", act: "toggleSundialPref", selected: state.prefs.sundial, toggle: true })}
          ${choice({ key: key(), label: "Keyboard shortcuts", note: "Every key the game answers to", act: "overlay", a: "help" })}
        </div>${frieze("city", "set")}`,
      foot: `<button type="button" class="btn" data-act="toTitle">Leave for the title screen</button><span class="spacer"></span>${closeBtn}`,
    });
  }

  function gamesScreen(ui) {
    return page({
      cls: "narrow", dialog: "Your games",
      head: `<h1>Your games</h1>`,
      body: K.gameLists(keys()),
      foot: `${backToMenu(ui)}<span class="spacer"></span>${closeBtn}`,
    });
  }
  actions.showGames = async () => {
    try {
      const res = await fetch("api/state");
      const data = await res.json();
      if (!res.ok) {
        state.ui.feedback = { ok: false, message: data.error };
        return render();
      }
      if (data.phase !== "title") return K.goTitle("Please sign in again.");
      state.games = data.games || [];
      return actions.overlay({ a: "games" });
    } catch (_) {
      state.ui.feedback = { ok: false, message: "Unable to reach the server. Check your connection, then try again." };
      return render();
    }
  };

  function saveScreen(ui) {
    const defName = `${ui.player.id}_year${ui.world_meta.year}`;
    return page({
      cls: "narrow", dialog: "Save a copy to a file",
      head: `<h1>Save a copy to a file</h1>`,
      body: `
        ${resultLine(ui)}
        <div class="btn-row">
          <input class="field" style="flex:1" data-model="saveName" value="${esc(state.form.saveName ?? defName)}" aria-label="Name for the file" />
          <button type="button" class="btn" data-act="saveGame" data-enter>Save</button>
        </div>
        <p class="soft">The terminal version can load the file. A file that already has this name is replaced.</p>`,
      foot: `${backToMenu(ui)}<span class="spacer"></span>${closeBtn}`,
    });
  }

  // Every key the game answers to. Keep this in step with the key handler in core.js.
  const shortcuts = [
    ["Tab and Shift+Tab", "Move to the next or previous button."],
    ["Enter or Space", "Press the button that has focus."],
    ["1 to 9", "Choose the row with that number on the current screen."],
    ["0", "End the year, from the council."],
    ["Enter", "When no button has focus: press the main button of the screen, such as “Begin year”, “Next” or “Send the army”."],
    ["Escape", "Go back one step, or close the open dialog."],
    ["O", "Open or close the overview of your realm."],
    ["M", "Open or close this menu."],
    ["Question mark", "Open or close this list of keys."],
  ];

  function helpScreen(ui) {
    return page({
      cls: "narrow", dialog: "Keyboard shortcuts",
      head: `<h1>Keyboard shortcuts</h1>`,
      body: `
        <table class="compare keys-table">
          <thead><tr><th scope="col">Key</th><th scope="col">What it does</th></tr></thead>
          <tbody>${shortcuts.map(([k, what]) => `<tr><th scope="row">${esc(k)}</th><td>${esc(what)}</td></tr>`).join("")}</tbody>
        </table>
        <p class="sentence">Everything can be done with Tab, Enter and Escape alone. The number and letter keys are shortcuts.</p>
        <p class="sentence">With a screen reader, the number and letter keys reach the game only while the reader's browse mode (its virtual cursor) is off. Tab, Enter and Escape always work.</p>`,
      foot: `${backToMenu(ui)}<span class="spacer"></span>${closeBtn}`,
    });
  }

  function endYearWarn(ui) {
    const warns = ui.end_year_warnings || [];
    const key = keys();
    const rows = warns.map((w) => {
      const btn = w.door
        ? `<div class="btn-row" style="margin-top:6px"><button type="button" class="btn" data-act="warnJump" data-a="${esc(w.door)}" data-b="${esc(w.page || "")}" data-key="${esc(key())}">${esc(w.action_label || "Attend to this")}</button></div>`
        : "";
      return `<div class="said ${esc(w.tone || "warn")}"><p><strong>${esc(w.title)}.</strong> ${esc(w.text)}</p>${btn}</div>`;
    }).join("");
    return page({
      cls: "narrow", dialog: "Warnings before ending the year",
      head: `<h1>Before the council rises</h1><p class="who">Your advisors urge caution before year ${ui.world_meta?.year || ""} ends:</p>`,
      body: `<div class="warn-stack">${rows}</div>`,
      foot: `<button type="button" class="btn back" data-act="closeOverlay">Stay in council<kbd aria-hidden="true">Esc</kbd></button><span class="spacer"></span>
        <button type="button" class="btn danger" data-act="confirmEndYear" data-primary>End the year anyway<kbd aria-hidden="true">Enter</kbd></button>`,
    });
  }

  screens.overlay = (ui) => {
    const inner = {
      chronicle, menu, games: gamesScreen, save: saveScreen, help: helpScreen, end_year_warn: endYearWarn,
    }[state.overlay] || overview;
    return `<div class="overlay" data-act="overlayBackdrop">${inner(ui)}</div>`;
  };

  actions.overlayBackdrop = (d, el, e) => {
    // Only a click on the dimmed backdrop itself closes the overlay.
    if (e.target === el) actions.closeOverlay();
  };
  actions.saveGame = () => {
    const ui = state.ui;
    const name = (state.form.saveName ?? `${ui.player.id}_year${ui.world_meta.year}`).trim();
    post("save-file", { filename: name });
  };
  actions.toTitle = () => K.goTitle();
})();
