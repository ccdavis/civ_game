/* Kalyria web interface — the five council doors and the screens behind them. */
(() => {
  const { state, screens, actions, esc, int, kilo, list, words, terrainWords, choice, sure, page, frieze, keys, resultLine, post, render } = K;

  const parents = {
    pickGeneral: "officers", pickDeputy: "officers", pickReform: "officers",
    campaign2: "campaign", campaign3: "campaign2",
    ransom: "audience", covert: "audience", faith: "audience",
  };
  screens.subParent = (sub) => parents[sub] || null;

  const used = (p, tag) => (p.turn_actions_used || []).includes(tag);
  const plainDesc = (s) => String(s || "").replace(/\s*\([^)]*\)/g, "");

  // What hangs on the wall behind each door: our own city for the steward and the temple, the army
  // on parade for the marshal, and the other realm's city when its envoys are here.
  const pictureFor = { steward: "city", temple: "city", scholars: "scholars", marshal: "muster" };

  function doorPage(ui, o) {
    const back = state.sub ? "Back" : "Back to the council";
    return {
      mode: o.mode || "over",
      caption: o.caption || "",
      mapClick: o.mapClick || null,
      html: page({
        head: `<h1>${esc(o.title)}</h1>${o.who ? `<p class="who">${esc(o.who)}</p>` : ""}${o.status ? `<p class="status">${o.status}</p>` : ""}${resultLine(ui)}`,
        body: `${o.body}${o.mode === "beside" ? "" : frieze(o.picture || pictureFor[state.door] || "city")}`,
        foot: `<button type="button" class="btn back" data-act="back">${back}<kbd aria-hidden="true">Esc</kbd></button><span class="spacer"></span>${o.foot || ""}`,
      }),
    };
  }

  // A choice that takes two presses, for orders that cannot be taken back.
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

  // A group of options where exactly one is in force.
  function options(title, key, current, opts, act, field, disabled = false) {
    const id = K.uid();
    return `<h2 class="group-title" id="${id}">${esc(title)}</h2><div role="group" aria-labelledby="${id}"><div role="list" class="choices">${opts.map(([val, label, note]) => choice({
      key: key(), label, note, act, a: field, b: val, selected: val === current, toggle: true, disabled, cls: "opt",
    })).join("")}</div></div>`;
  }

  // A row of mutually exclusive buttons with a spoken group name.
  function segment(label, buttons) {
    return `<div class="form-line"><span aria-hidden="true">${esc(label)}</span><span class="seg" role="group" aria-label="${esc(label)}">${buttons.map((b) => `<button type="button" class="btn ${b.on ? "on" : ""}" aria-pressed="${b.on ? "true" : "false"}" data-act="${esc(b.act)}" data-a="${esc(b.a)}"${b.b !== undefined ? ` data-b="${esc(b.b)}"` : ""}>${esc(b.label)}</button>`).join("")}</span></div>`;
  }

  // ======================================================================
  // The steward
  // ======================================================================
  function steward(ui) {
    const p = ui.player;
    const pol = p.policy;
    const key = keys();
    const who = `${K.titled(p.deputy)}`;
    const status = `The treasury holds ${int(p.treasury)} ${esc(p.currency_name)}. The granaries are ${words.granary(p.grain_stores, p.granary_capacity)}, ${p.grain_est_net >= 0 ? "gaining" : "losing"} about ${kilo(Math.abs(p.grain_est_net))} a year. The people are ${words.order(p.stability)}.`;

    if (state.sub === "taxes") {
      const taxBanner = pol.tax_level === "punitive"
        ? `<div class="said bad">Punitive taxation is in force: silver rises at steep cost to civic stability, smallholder farms, and soil health.</div>` : "";
      const coinBanner = pol.coin_policy === "heavy_debase"
        ? `<div class="said bad">Heavy debasement is in force: base alloy erodes coin purity, inflates grain prices, and strains trade and troop morale.</div>` : "";
      const taxOpts = [
        ["low", "Low", "Steadies the commons and spares smallholders from debt, at the cost of revenue."],
        ["moderate", "Moderate", "A steady balance between revenue and civic quiet."],
        ["heavy", "Heavy", "Swells the treasury, though indebted farmers sell their plots to the great estates."],
        ["punitive", "Punitive", "Wrings emergency silver from the provinces at severe cost to civic order, smallholders, and soil."],
      ];
      const coinOpts = [
        ["sound_coin", "Sound coin", "Trusted by merchants and hired troops alike; purity slowly recovers."],
        ["mild_debase", "Mild debasement", "Stretches this year's silver slightly while trimming coin purity."],
        ["heavy_debase", "Heavy debasement", "Floods the mint with base alloy; trade suffers, prices rise, and mercenaries chafe."],
      ];
      const renderRiskyOptions = (title, current, opts, field, riskyVal, flagText) => {
        const id = K.uid();
        return `<h2 class="group-title" id="${id}">${esc(title)}</h2><div role="group" aria-labelledby="${id}"><div role="list" class="choices">${opts.map(([val, label, note]) => {
          const base = { key: key(), label, note, act: "policy", a: field, b: val, selected: val === current, toggle: true, cls: "opt" };
          if (val === riskyVal && current !== val) {
            return sureChoice({ ...base, flag: flagText }, `policy:${field}:${val}`);
          }
          return choice(base);
        }).join("")}</div></div>`;
      };
      return doorPage(ui, {
        title: "Taxes and coinage", who, status,
        body: `${taxBanner}${coinBanner}`
          + renderRiskyOptions("Taxes", pol.tax_level, taxOpts, "tax_level", "punitive", "Unrest risk")
          + renderRiskyOptions("Coinage", pol.coin_policy, coinOpts, "coin_policy", "heavy_debase", "Debases coin"),
      });
    }

    if (state.sub === "land") {
      const agMax = p.soil_fertility >= 110 && p.smallholders >= p.urban_free;
      const agNote = used(p, "ag_invest")
        ? "Done this year."
        : agMax
          ? "Your farmlands are already richly cultivated and well-staffed."
          : p.forests < 16
            ? "50 coin plus imported timber surcharge. Cuts irrigation channels and enriches tired soil."
            : "50 coin and timber. Cuts irrigation channels and enriches tired soil.";
      return doorPage(ui, {
        title: "Land and farms", who, status,
        body: options("Land", key, pol.land_policy, [
          ["favor_smallholders", "Favour smallholders", "Protects freeholding villages, the citizen levy, and the topsoil."],
          ["balanced", "Balanced", "Smallholdings and senatorial estates side by side."],
          ["favor_estates", "Favour great estates", "Raises near-term grain and tax, while wearing out the soil and swallowing small farms."],
          ["fallow_restoration", "Rest the fields", "Trims this year's harvest (-15%) in exchange for strong recovery of the soil and woodlands."],
          ["urban_crafts", "Charter towns and workshops", "Draws surplus farmers into urban crafts and markets: lifts coin revenue, coinage, and scholarship while trimming excess harvests, though growing quarters need aqueducts."],
        ], "policy", "land_policy") + `<h2 class="group-title">This year</h2><div role="list" class="choices">
          ${choice({ key: key(), label: "Improve the farmland", note: agNote, act: "domestic", a: "ag_invest", disabled: used(p, "ag_invest") || agMax, cls: "opt" })}
        </div>`,
      });
    }

    // How the roads and buildings stand, what weighs on them and what would help. The engine
    // writes the words, so the terminal says the same.
    if (state.sub === "works" || state.sub === "works_projects") {
      const w = p.works;
      const help = (w.help || []).length
        ? `<h2 class="group-title">What would help most</h2><ul class="works-list">${w.help.map((h) => `<li class="said">${esc(h.text)} <strong>Helps ${esc(h.size)}.</strong></li>`).join("")}</ul>` : "";
      const paid = used(p, "repairs");
      const built = used(p, "commission_work");
      const focus = pol.works_focus || "balanced";
      const aqLow = p.urban_free > 350 && p.aqueduct_coverage_pct < 55;
      const harborLabel = p.is_coastal ? "Harbours & granaries" : "Granaries & markets";
      const harborCommission = p.is_coastal ? "Commission harbours and granaries" : "Commission granaries and markets";
      const focusShortNames = {
        roads: "paved roads and bridges",
        canals: "irrigation canals and dikes",
        aqueducts: "aqueducts and sewers",
        harbors: p.is_coastal ? "harbours and granaries" : "granaries and markets",
      };
      const netCost = (id, fallback) => ((w.networks || []).find((n) => n.id === id)?.commission_cost || fallback);
      const nets = (w.networks || []).length
        ? `<h2 class="group-title">The four networks</h2><ul class="works-list">${w.networks.map((n) => `<li class="said${n.id === "aqueducts" && aqLow ? " warn" : ""}"><strong>${esc(n.name)}</strong> — ${esc(n.note)}.</li>`).join("")}</ul>` : "";
      const highlightLine = w.highlight ? `<div class="said ${w.highlight.includes("pestilence") ? "warn" : ""}">${esc(w.highlight)}</div>` : "";
      let priorityExplain = "When expanding, the steward concentrates routine building on your priority network; when letting works go, this network is spared first.";
      if (pol.capital_stance === "retrench") {
        priorityExplain = focus !== "balanced" && focusShortNames[focus]
          ? `Because you are set to “Let some go”, the steward spares ${focusShortNames[focus]} while relinquishing other works. Switch to “Build more” for routine expansion, or commission a major work below.`
          : "Because you are set to “Let some go”, all networks are being trimmed evenly. Set a priority network to spare it, switch to “Build more” to expand, or commission a major work below.";
      } else if (pol.capital_stance === "maintain") {
        priorityExplain = "Under “Keep what we have”, the steward maintains existing works without building anew. Switch to “Build more” for routine expansion into your priority network, or commission a major work below.";
      }
      const harborEffect = p.is_coastal
        ? "Enlarges granaries, lowers sea-grain prices, and lifts trade."
        : "Enlarges granaries, eases import costs, and lifts town trade.";
      const atCap = p.capital_level >= 160;
      const capTag = atCap ? " (at overall works ceiling: shifts lesser works into this network)" : "";
      const workDisabled = (id, extent) => built || (atCap && extent >= 90);
      const expandWarn = w.tone === "bad" && pol.capital_stance === "expand"
        ? `<div class="said bad">Warning: Civic upkeep already exceeds output while policy is set to “Build more”. Switch to “Keep what we have” or “Let some go”, or fund repairs to arrest decline.</div>` : "";
      return doorPage(ui, {
        title: "Roads and public works", who, status: esc(w.state),
        body: `${expandWarn}<p class="sentence">${esc(w.weighs)}</p>${highlightLine}${nets}${help}` + options("Overall stance", key, pol.capital_stance, [
          ["expand", "Build more", `Every new work adds to future upkeep. ${w.stances.expand}`],
          ["maintain", "Keep what we have", `Keep existing works in repair and build nothing new. ${w.stances.maintain}`],
          ["retrench", "Let some go", `Relinquish lesser works each year to lighten upkeep. ${w.stances.retrench}`],
        ], "policy", "capital_stance") + `<h2 class="group-title">Priority network</h2>` + segment("Steward's priority", [
          { label: "Balanced", a: "works_focus", b: "balanced", act: "policy", on: focus === "balanced" },
          { label: "Roads", a: "works_focus", b: "roads", act: "policy", on: focus === "roads" },
          { label: "Canals", a: "works_focus", b: "canals", act: "policy", on: focus === "canals" },
          { label: "Aqueducts", a: "works_focus", b: "aqueducts", act: "policy", on: focus === "aqueducts" },
          { label: harborLabel, a: "works_focus", b: "harbors", act: "policy", on: focus === "harbors" },
        ]) + `<p class="soft">${esc(priorityExplain)}</p><h2 class="group-title">Repairs and major works (once a year)</h2><div role="list" class="choices">
          ${choice({ key: key(), label: "Pay for repairs", note: paid ? "Paid for this year." : `${int(w.repair_coin)} coin. ${w.repair_note}`, act: "domestic", a: "repairs", disabled: paid, cls: "opt" })}
          ${choice({ key: key(), label: "Commission paved roads and bridges", note: built ? "A major public work was already commissioned this year." : `${netCost("roads", "55 coin, 1.5 timber")}. Lifts rural and mine taxes, coinage reach, and overland trade.${capTag}`, act: "domestic", a: "commission_work", b: "roads", disabled: workDisabled("roads", p.roads), cls: "opt" })}
          ${choice({ key: key(), label: "Commission irrigation canals and dikes", note: built ? "A major public work was already commissioned this year." : `${netCost("canals", "55 coin, 2.0 timber")}. Enriches soil and harvests, cushions drought, and holds river floods.${capTag}`, act: "domestic", a: "commission_work", b: "canals", disabled: workDisabled("canals", p.canals), cls: "opt" })}
          ${choice({ key: key(), label: "Commission aqueducts and sewers", flag: !built && aqLow ? "Needed" : "", note: built ? "A major public work was already commissioned this year." : `${netCost("aqueducts", "95 coin, 2.5 timber, 1.5 ore")}. Immediately expands waterworks (+5.0) to guard crowded wards against pestilence, at heavy annual upkeep.${capTag}`, act: "domestic", a: "commission_work", b: "aqueducts", disabled: workDisabled("aqueducts", p.aqueducts), cls: "opt" })}
          ${choice({ key: key(), label: harborCommission, note: built ? "A major public work was already commissioned this year." : `${netCost("harbors", "60 coin, 2.0 timber")}. ${harborEffect}${capTag}`, act: "domestic", a: "commission_work", b: "harbors", disabled: workDisabled("harbors", p.harbors), cls: "opt" })}
        </div>`,
      });
    }

    if (state.sub === "slavery") {
      const holdsPrisoners = p.held_mil_prisoners > 0 || p.held_civ_prisoners_k >= 0.05;
      const canFree = p.elig_mil_prisoners > 0 || p.elig_civ_prisoners_k >= 0.05;
      const canManumit = p.elig_slaves_free_k >= 0.05;
      const restiveBit = p.restive_slaves_k >= 0.05 ? ` (${kilo(p.restive_slaves_k)} newly enslaved and still restive)` : "";
      const unrestLine = `<p class="sentence">Unrest among the slaves is ${words.unrest(p.slave_unrest)} (${Math.round(p.slave_unrest)}/100).${holdsPrisoners ? ` The camps hold ${int(p.held_mil_prisoners)} captured soldiers and ${kilo(p.held_civ_prisoners_k)} civilians.` : ""}${p.foreign_slaves_k >= 0.05 ? ` ${kilo(p.foreign_slaves_k)} foreign captives are enslaved${restiveBit}.` : ""}</p>`;
      const acts = [
        holdsPrisoners && sureChoice({ key: key(), label: "Enslave the prisoners in the camps", flag: "Irreversible", note: "Ends camp upkeep, forfeits ransom or exchange, and raises servile unrest for years.", act: "domestic", a: "enslave_prisoners", cls: "opt" }, "enslave_prisoners"),
        canFree && choice({ key: key(), label: "Free prisoners as citizens", note: "Those held two years or more; integration brings brief unrest.", act: "domestic", a: "free_prisoners", cls: "opt" }),
        canManumit && choice({ key: key(), label: "Free foreign slaves as citizens", note: "Those held three years or more.", act: "domestic", a: "manumit_slaves", cls: "opt" }),
      ].filter(Boolean);
      const slaveLawId = K.uid();
      const slaveWarn = p.slave_unrest >= 45
        ? `<div class="said ${p.slave_unrest >= 60 ? "bad" : "warn"}">Servile unrest is ${words.unrest(p.slave_unrest)} (${Math.round(p.slave_unrest)}/100); expanding bondage or enslaving captives risks an armed slave uprising.</div>` : "";
      const slaveOpts = [
        ["expand_slavery", "Expand bondage", "More hands for the great estates, at the cost of servile unrest and slower invention."],
        ["status_quo", "Uphold customary law", "Leave the old statutes unchanged."],
        ["restrict_manumit", "Restrict and manumit", "Admits bondmen into the citizenry, easing unrest and aiding scholarship."],
      ];
      return doorPage(ui, {
        title: "Slavery and captives", who, status,
        body: `${slaveWarn}<h2 class="group-title" id="${slaveLawId}">The law on slavery</h2><div role="group" aria-labelledby="${slaveLawId}"><div role="list" class="choices">${slaveOpts.map(([val, label, note]) => {
          const base = { key: key(), label, note, act: "policy", a: "slavery_policy", b: val, selected: val === pol.slavery_policy, toggle: true, cls: "opt" };
          if (val === "expand_slavery" && pol.slavery_policy !== val && p.slave_unrest >= 45) {
            return sureChoice({ ...base, flag: "Revolt risk" }, "policy:slavery_policy:expand_slavery");
          }
          return choice(base);
        }).join("")}</div></div>` + options("Captives taken in war", key, pol.captive_policy, [
          ["enslave", "Put them in bondage", "Spares camp upkeep, though newly enslaved captives remain restive for years."],
          ["hold_prisoners", "Hold them in camps", "Costs coin and grain each year, keeping captives ready for ransom, exchange, or eventual release."],
        ], "policy", "captive_policy") + unrestLine + (acts.length ? `<div role="list" class="choices">${acts.join("")}</div>` : ""),
      });
    }

    if (state.sub === "granary") {
      const tightBlockade = p.is_island && p.blockade_severity_pct >= 55;
      const buyPrice = (amt) => `Costs about ${int(amt * p.grain_price_k)} ${p.currency_name}`;
      const sellNote = (amt, coin) => {
        if (tightBlockade) return "Merchant grain ships cannot slip past the naval blockade.";
        if (p.grain_stores < 1) return "Granaries are empty.";
        const actual = Math.min(amt, p.grain_stores);
        return `Brings about ${int(coin)} ${p.currency_name}${actual < amt ? ` (sells remaining ${kilo(actual)})` : ""}`;
      };
      const ranBlockade = used(p, "blockade_grain");
      const builtGran = used(p, "build_granaries");
      const maxGran = p.granaries >= (p.max_granaries || 12);
      const blockadeBanner = tightBlockade
        ? `<div class="said bad">Warships of ${esc(p.blockader_name || "the enemy")} tightly blockade our ports; blockade-runners can slip at most one 25k grain cargo past the patrols this year, and grain exports cannot sail.</div>`
        : (p.blockade_severity_pct >= 15 && p.blockader_name
          ? `<div class="said warn">Enemy warships off our coast have driven up the cost of imported grain and hurt export prices.</div>` : "");
      const marketBanner = p.grain_market_note
        ? `<div class="said ${p.grain_market_note.includes("glutted") ? "warn" : ""}">${esc(p.grain_market_note)}</div>` : "";
      const fullGranaryBanner = p.grain_stores >= p.granary_capacity * 0.90 && p.grain_est_net >= 15
        ? `<div class="said">Granaries are nearly full and surplus grain will spoil. Besides selling grain or building storehouses here, you can trade with grain-hungry realms, hold festivals, field larger forces, or shift labour out of farming under Land and farms (rest the fields or charter towns and workshops).</div>` : "";
      const granStatus = `The granaries hold ${kilo(p.grain_stores)} of ${kilo(p.granary_capacity)} (${p.granaries > 0 ? `${p.granaries} dedicated ${p.granaries === 1 ? "storehouse" : "storehouses"} built` : "no extra storehouses built yet"}), ${p.grain_est_net >= 0 ? "gaining" : "losing"} about ${kilo(Math.abs(p.grain_est_net))} a year.${p.grain_trade_pacts <= -2 ? ` Trade pacts currently carry ${kilo(-p.grain_trade_pacts)} surplus grain abroad for coin.` : p.grain_trade_pacts >= 2 ? ` Trade pacts currently bring in ${kilo(p.grain_trade_pacts)} grain.` : ""}`;
      const sellRow = (amt, coin, minStores) => {
        const disabled = tightBlockade || p.grain_stores < minStores;
        const projected = p.grain_stores - Math.min(amt, p.grain_stores) + Math.min(0, p.grain_est_net);
        const famineRisk = !disabled && projected < 15;
        const base = {
          key: key(),
          label: `Sell ${amt}k grain`,
          flag: famineRisk ? "Famine risk" : "",
          note: `${sellNote(amt, coin)}${famineRisk ? " — leaves granaries dangerously low before winter!" : ""}`,
          act: "sellGrain", a: amt, disabled, cls: "opt",
        };
        return famineRisk ? sureChoice(base, `sellGrain:${amt}`) : choice(base);
      };
      return doorPage(ui, {
        title: "Granary and festival", who, status: granStatus,
        body: `${blockadeBanner}${fullGranaryBanner}${marketBanner}<h2 class="group-title">Storehouses and relief</h2><div role="list" class="choices">
          ${choice({ key: key(), label: "Build public granaries", note: builtGran ? "New granaries were already built this year." : maxGran ? "Public granaries have reached their fullest extent." : `${int(p.granary_build_coin || 40)} ${p.currency_name}${p.forests < 16 ? " plus imported timber surcharge" : " and 1.5 timber"}. Adds +${kilo(p.granary_build_gain || 60)} grain storage apart from other public works, with modest upkeep.`, act: "domestic", a: "build_granaries", disabled: builtGran || maxGran, cls: "opt" })}
          ${choice({ key: key(), label: "Hold a festival", note: used(p, "festival") ? "Held this year." : "55 coin and 12k grain. Restores civic spirit and eases servile unrest.", act: "domestic", a: "festival", disabled: used(p, "festival"), cls: "opt" })}
        </div><h2 class="group-title">Sell excess grain</h2><div role="list" class="choices">
          ${sellRow(20, p.grain_sell_20_coin, 1)}
          ${sellRow(40, p.grain_sell_40_coin, 20)}
          ${sellRow(80, p.grain_sell_80_coin, 40)}
        </div><h2 class="group-title">Buy grain</h2><div role="list" class="choices">
          ${choice({ key: key(), label: "Buy 20k grain", note: tightBlockade && ranBlockade ? "Blockade-runners already brought a cargo this year." : buyPrice(20), act: "buyGrain", a: 20, disabled: tightBlockade && ranBlockade, cls: "opt" })}
          ${choice({ key: key(), label: "Buy 40k grain", note: tightBlockade ? "Too large a convoy to slip past the naval blockade." : buyPrice(40), act: "buyGrain", a: 40, disabled: tightBlockade, cls: "opt" })}
          ${choice({ key: key(), label: "Buy 80k grain", note: tightBlockade ? "Too large a convoy to slip past the naval blockade." : buyPrice(80), act: "buyGrain", a: 80, disabled: tightBlockade, cls: "opt" })}
        </div>`,
      });
    }

    const landWords = { favor_smallholders: "small farmers favoured", balanced: "land balanced", favor_estates: "great estates favoured", fallow_restoration: "fields resting", urban_crafts: "towns and workshops chartered" };
    const worksWords = { expand: "building more", maintain: "keeping what we have", retrench: "letting some go" };
    const slaveWords = { expand_slavery: "Slavery expanding", status_quo: "Old slave laws", restrict_manumit: "Slavery restricted" };
    const taxWords = { low: "Low", moderate: "Moderate", heavy: "Heavy", punitive: "Punitive" };
    const coinWords = { sound_coin: "sound coin", mild_debase: "mild debasement", heavy_debase: "heavy debasement" };
    const aqWarning = p.urban_free > 350 && p.aqueduct_coverage_pct < 55;
    return doorPage(ui, {
      title: "The steward", who, status,
      body: `<div role="list" class="choices">
        ${choice({ key: key(), label: "Taxes and coinage", note: `${taxWords[pol.tax_level]} taxes, ${coinWords[pol.coin_policy]}`, act: "sub", a: "taxes" })}
        ${choice({ key: key(), label: "Land and farms", note: K.cap(landWords[pol.land_policy]), act: "sub", a: "land" })}
        ${choice({ key: key(), label: "Roads and public works", flag: aqWarning ? "Waterworks low" : "", note: `${K.cap(worksWords[pol.capital_stance])}. ${{ good: "Upkeep is covered", warn: "Upkeep is only just covered", bad: "They are falling into ruin" }[p.works.tone]}`, act: "sub", a: "works" })}
        ${choice({ key: key(), label: "Slavery and captives", note: `${slaveWords[pol.slavery_policy]}, captives ${pol.captive_policy === "hold_prisoners" ? "held in camps" : "enslaved"}`, act: "sub", a: "slavery" })}
        ${choice({ key: key(), label: "Granary and festival", note: "Build granaries, buy or sell grain, calm the people", act: "sub", a: "granary" })}
      </div>`,
    });
  }

  actions.policy = (d) => post("domestic/policy", { field: d.a, value: d.b });
  actions.buyGrain = (d) => post("domestic/buy-grain", { amount_k: Number(d.a) });
  actions.sellGrain = (d) => post("domestic/sell-grain", { amount_k: Number(d.a) });
  actions.domestic = (d) => post("domestic/action", d.b ? { action: d.a, value: d.b } : { action: d.a });

  // ======================================================================
  // The scholars
  // ======================================================================
  function scholars(ui) {
    const p = ui.player;
    const t = p.tech;
    const key = keys();
    const costs = state.catalogs?.patronage_costs || { none: 0, modest: 16, generous: 38 };
    const names = { agronomy: "agronomy", mechanics: "mechanics and craft", civic: "civics and finance", philosophy: "philosophy and medicine" };
    const patron = p.policy.tech_patronage;
    let status = t.focus === "none" ? "No royal inquiry is presently directed from the throne."
      : `The academies study ${names[t.focus]}${patron === "none" ? " without royal stipend, advancing only slowly" : ` under ${patron} patronage`}.`;
    if (p.slave_tech_drag_pct > 0) status += ` Heavy reliance on slave labour retards practical invention by ${Math.round(p.slave_tech_drag_pct)} in every hundred.`;
    if (p.rel_tech_note) status += ` ${esc(plainDesc(p.rel_tech_note))}`;

    const field = (id, label, lv, prog, what) => choice({
      key: key(), label, note: `Level ${lv}, ${Math.round(prog)}% of the way to the next. ${what}`,
      act: "tech", a: "focus", b: id, selected: t.focus === id, toggle: true, cls: "opt",
    });
    return doorPage(ui, {
      title: "The scholars", status,
      body: `
        <h2 class="group-title">What they study</h2>
        <div role="list" class="choices">
          ${field("agronomy", "Agronomy", t.agronomy, t.agronomy_progress, "Richer harvests and healthier soil.")}
          ${field("mechanics", "Mechanics and craft", t.mechanics, t.mechanics_progress, "Greater craft output, lighter upkeep, and stronger siegecraft.")}
          ${field("civic", "Civics and finance", t.civic, t.civic_progress, "Brisker commerce and less waste in administration.")}
          ${field("philosophy", "Philosophy and medicine", t.philosophy, t.philosophy_progress, "Milder plagues, healthier camps, and swifter learning.")}
          ${choice({ key: key(), label: "Nothing", note: "The academies pursue their own inquiries without royal direction.", act: "tech", a: "focus", b: "none", selected: t.focus === "none", toggle: true, cls: "opt" })}
        </div>
        ${options("What the throne pays them", key, patron, [
          ["none", "Nothing", "Costs nothing. Progress is very slow."],
          ["modest", "A modest stipend", `${Math.round(costs.modest)} ${p.currency_name} a year. Steady progress.`],
          ["generous", "A generous stipend", `${Math.round(costs.generous)} ${p.currency_name} a year. The fastest progress.`],
        ], "tech", "patronage")}`,
    });
  }

  actions.tech = (d) => post("tech", d.a === "focus" ? { focus: d.b } : { patronage: d.b });

  // ======================================================================
  // The marshal
  // ======================================================================
  const objectives = [
    ["raid", "Raid the borderlands", "Carry off coin, grain, and captives, then march home."],
    ["conquer_border", "Seize a border province", "Annex frontier land to the realm."],
    ["besiege_capital", "Besiege the capital", "Invest their seat of rule and compel annual tribute."],
    ["naval_raid", "Raid the coast by sea", "Strike their harbours from the sea; requires warships."],
  ];

  const aimWords = (obj) => ({
    raid: "to raid the borderlands", conquer_border: "to seize a border province",
    besiege_capital: "to besiege the capital", naval_raid: "to raid the coast",
  }[obj] || "");

  // A neighbour is a season's march away, and a realm across the water a season's sail: an army
  // sent in spring fights there that year. Only a march overland across another realm takes a year
  // each way: that army fights the year after it sets out.
  function routeWords(n) {
    if (!n.is_direct_neighbor) {
      const across = (rs) => list([...new Set(rs.map((r) => r.transit_name))]).replace(/ and /, " or ");
      const all = n.transit_options || [];
      const land = all.filter((r) => !r.needs_sea), sea = all.filter((r) => r.needs_sea);
      const ways = [];
      if (land.length) ways.push(`a year's march away across ${across(land)}`);
      if (sea.length) ways.push(`a season's sail away by way of ${across(sea)}`);
      return ways.join(", or ") || "a year's march away across other realms";
    }
    if (n.route_kind === "sea") return "a season's sail away across the open sea";
    return `a season's march away by the ${terrainWords[n.route_terrain] || n.route_terrain}`;
  }

  // The way an army would go for this aim. When they hold a province we can walk to, a raid or a
  // conquest goes there by land; otherwise by the realm chosen to cross, or straight to them.
  function routeFor(t, objective, transitID) {
    if (t.frontier_province && (objective === "raid" || objective === "conquer_border")) {
      return { distance: 1, sea: false, terrain: t.frontier_terrain, crossing: null };
    }
    // A raid from the water sails straight there, crossing no one's land.
    if (objective === "naval_raid") return { distance: 1, sea: true, terrain: "coastal", crossing: null };
    const r = (t.transit_options || []).find((o) => o.transit_id === transitID);
    if (r) return { distance: r.distance, sea: r.needs_sea, terrain: r.terrain, crossing: r };
    return { distance: t.route_distance, sea: t.route_needs_sea || t.route_kind === "sea", terrain: t.route_terrain, crossing: null };
  }

  // An army that goes by sea is limited by its ships, which each carry so many soldiers.
  const goesBySea = (way, objective) => way.sea || objective === "naval_raid";
  const shipsFor = (p, troops) => Math.ceil(troops / p.soldiers_per_ship);
  const canSend = (p, bySea) => bySea ? Math.min(p.home_troops, p.home_fleet * p.soldiers_per_ship) : p.home_troops;

  function troopSteps(home, limit = home) {
    const cap = Math.min(home, limit);
    const r = (v) => Math.max(1000, Math.floor(v / 500) * 500);
    const steps = cap < home
      ? [["Minimum", 1000], ["Half we can carry", r(cap / 2)], ["Most we can carry", r(cap * 0.75)], ["All we can carry", cap]]
      : [["A quarter", r(home / 4)], ["Half", r(home / 2)], ["Most", r(home * 0.75)], ["All", home]];
    const seen = new Set();
    return steps.filter(([, v]) => v >= 1000 && v <= cap && !seen.has(v) && seen.add(v));
  }

  // need is how many ships it takes to carry the army.
  function fleetSteps(home, need) {
    const steps = [["Just enough", need], ["Half", Math.floor(home / 2)], ["All", home]];
    const seen = new Set();
    return steps.filter(([, v]) => v <= home && v >= need && !seen.has(v) && seen.add(v));
  }

  // What the general thinks of the plan, before the army is sent. The engine works it out, so
  // the terminal and the browser give the same advice; this only fetches and shows it.
  const counselKey = (c) => [c.target, c.objective, c.transit, c.troops, c.fleet, c.leads].join("|");
  function counselHTML() {
    const k = state.counsel;
    if (!k || k.key !== counselKey(state.camp)) return `<div class="said" id="counsel">The general is weighing the plan.</div>`;
    const tone = ["good", "warn", "bad"][k.level] || "";
    return `<div class="said ${tone}" id="counsel"><span class="by">${esc(k.verdict)}</span> ${esc(k.text)}</div>`;
  }
  async function loadCounsel(speak) {
    const c = state.camp;
    const key = counselKey(c);
    if (!state.counsel || state.counsel.key !== key) {
      try {
        const res = await fetch(K.gamePath("military/counsel"), {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ target_id: c.target, objective: c.objective, transit_id: c.transit, troops: c.troops, fleet: c.fleet, ruler_leads: c.leads }),
        });
        state.counsel = { key, ...(await res.json()) };
      } catch (_) { return; }
    }
    if (state.sub !== "campaign3" || counselKey(state.camp) !== key) return; // the plan changed meanwhile
    const el = document.getElementById("counsel");
    if (el) el.outerHTML = counselHTML();
    if (speak) K.say(`${state.counsel.verdict} ${state.counsel.text}`);
  }

  function marshal(ui) {
    const p = ui.player;
    const key = keys();
    const who = `Gen. ${p.general.name}`;
    const living = (ui.nations || []).filter((n) => !n.is_player && n.alive);
    const c = state.camp;
    const target = living.find((n) => n.id === c.target);
    const mountedStatus = [
      p.fast_cavalry > 0 ? `${int(p.fast_cavalry)} fast horsemen` : "",
      p.chariots > 0 ? `${p.chariots} ${p.chariots === 1 ? "war-chariot" : "war-chariots"}` : "",
    ].filter(Boolean).join(" and ");
    let status = `${int(p.standing_troops)} soldiers, ${words.drill(p.army_training)}${p.deployed_troops > 0 || p.returning_troops > 0 ? `; ${int(p.home_troops)} at home${p.deployed_troops > 0 ? `, ${int(p.deployed_troops)} on campaign` : ""}${p.returning_troops > 0 ? `, ${int(p.returning_troops)} on the road home` : ""}` : ""}.${mountedStatus ? ` ${K.cap(mountedStatus)}.` : ""} ${p.fleet} warships. The fortifications are ${words.forts(p.fortifications)}.`;
    if (p.reform_target_name) status += ` The army is being reformed to the ${esc(p.reform_target_name)} tradition (${p.reform_years_left} ${p.reform_years_left === 1 ? "year" : "years"} left).`;
    if (p.blockade_severity_pct >= 15 && p.blockader_name) status += ` Warships of ${esc(p.blockader_name)} are blockading our ports, cutting sea trade and fisheries.`;

    const blockaded = p.blockade_severity_pct >= 15 && Boolean(p.blockader_name);
    const awayShips = Math.max(0, (p.fleet || 0) - (p.home_fleet || 0));
    const blockadeBanner = blockaded
      ? `<div class="said ${p.blockade_severity_pct >= 40 || p.is_island ? "bad" : "warn"}">Warships of ${esc(p.blockader_name)} (${p.blockader_fleet} ships) are blockading our ports (${Math.round(p.blockade_severity_pct)}% blockade), cutting sea trade, fisheries, and grain imports. To relieve it: build about ${p.blockade_ships_needed} more ${p.blockade_ships_needed === 1 ? "warship" : "warships"} at home to deter them${awayShips > 0 ? ` (or recall the ${awayShips} away at sea)` : ""}, sally out with our home fleet to break the blockade, or make peace through the envoys.</div>`
      : "";

    if (state.sub === "muster") {
      const canDismiss = (n) => p.home_troops >= n;
      const atWarAny = living.some((n) => n.at_war);
      return doorPage(ui, {
        title: "Soldiers and ships", who, status,
        body: `
          ${blockadeBanner}
          <p class="sentence">A thousand soldiers cost ${int(p.recruit_coin_per_1k)} ${esc(p.currency_name)} and ${p.recruit_grain_per_1k.toFixed(1)}k grain to raise, then ${p.upkeep_coin_per_1k.toFixed(1)} coin and ${p.upkeep_grain_per_1k.toFixed(1)}k grain every year. The realm can sustain about ${int(p.sustainable_troops)} and could call up ${int(p.max_levy_pool)} at most.</p>
          <div role="list" class="choices">
            ${[500, 1000, 2000].map((n) => choice({ key: key(), label: `Raise ${int(n)} soldiers`, act: "military", a: "recruit", b: n })).join("")}
            ${[500, 1000].map((n) => {
              const risky = canDismiss(n) && atWarAny && p.home_troops - n < 1000;
              const base = { key: key(), label: `Dismiss ${int(n)} soldiers`, flag: risky ? "At war" : "", note: canDismiss(n) ? (risky ? "Leaves fewer than 1,000 soldiers at home during wartime!" : "") : "Not that many at home", act: "military", a: "disband", b: n, disabled: !canDismiss(n) };
              return risky ? sureChoice(base, `disband:${n}`) : choice(base);
            }).join("")}
            ${[1, 5, 10].map((n) => choice({ key: key(), label: `Build ${n} ${n === 1 ? "warship" : "warships"}`, note: p.is_coastal ? `${n * 16} coin and timber. Can carry ${int(n * p.soldiers_per_ship)} soldiers${blockaded ? ". Helps deter and break the naval blockade" : ""}` : "We have no coast", act: "military", a: "build_ships", b: n, disabled: !p.is_coastal })).join("")}
          </div>`,
      });
    }

    if (state.sub === "mounted") {
      const canDismissCav = (n) => (p.home_cavalry || 0) >= n;
      const canRetireCh = (n) => (p.home_chariots || 0) >= n;
      const cavRoom = Math.max(0, (p.max_fast_cavalry || 0) - (p.fast_cavalry || 0));
      const chRoom = Math.max(0, (p.max_chariots || 0) - (p.chariots || 0));
      const hasChariots = (p.max_chariots || 0) > 0 || (p.chariots || 0) > 0;
      const horseNote = p.has_horse_trade
        ? "A trade pact with a horse-breeding realm adds 450 remounts to our pasture capacity."
        : "A trade pact with a horse-breeding realm would add 450 remounts to our pasture capacity.";
      return doorPage(ui, {
        title: hasChariots ? "Horsemen and war-chariots" : "Fast horsemen", who, status,
        body: `
          <p class="sentence">We keep ${int(p.fast_cavalry || 0)} fast horsemen (${int(p.home_cavalry || 0)} at home) out of ${int(p.max_fast_cavalry || 0)} our pastures can bear. A thousand horsemen cost ${int(p.cavalry_coin_per_1k || 56)} ${esc(p.currency_name)} and ${(p.cavalry_grain_per_1k || 8.5).toFixed(1)}k fodder grain to mount, then 13.5 coin and 3.6k fodder every year. ${horseNote} The marshal automatically assigns horsemen${hasChariots ? " and chariots" : ""} to armies sent abroad.</p>
          ${hasChariots
            ? `<p class="sentence">We maintain ${p.chariots || 0} war-chariots (${p.home_chariots || 0} at home) out of ${p.max_chariots || 0} our stables can hold. Each chariot takes 4.5 ${esc(p.currency_name)}, seasoned timber, bronze and iron ore, and 0.25k fodder to outfit, then 0.8 coin and 0.15k fodder each year.</p>`
            : `<p class="soft">Mastering Mechanics unlocks the craft of building scythed war-chariots.</p>`}
          <div role="list" class="choices">
            ${[250, 500].map((n) => choice({ key: key(), label: `Muster ${int(n)} fast horsemen`, note: cavRoom >= n ? "Scouts, raiders and flank pursuit" : "Pasture capacity reached", act: "military", a: "recruit_cavalry", b: n, disabled: cavRoom < n })).join("")}
            ${choice({ key: key(), label: "Dismiss 250 fast horsemen", note: canDismissCav(250) ? "Eases fodder and silver upkeep" : "Not that many at home", act: "military", a: "disband_cavalry", b: 250, disabled: !canDismissCav(250) })}
            ${hasChariots ? [5, 10].map((n) => {
              const noOre = p.mine_reserves < 2 + n * 0.2;
              const noTim = p.forests < 13 + n * 0.25;
              const chNote = chRoom < n ? "Chariot stables full" : noOre ? "Too little bronze and iron ore in our mines" : noTim ? "Forests too thin for chariot timber" : "Shatters heavy infantry on dry plains";
              return choice({ key: key(), label: `Build ${n} war-chariots`, note: chNote, act: "military", a: "build_chariots", b: n, disabled: chRoom < n || noOre || noTim });
            }).join("") : ""}
            ${hasChariots ? choice({ key: key(), label: "Retire 5 war-chariots", note: canRetireCh(5) ? "Frees stables and fodder" : "Not that many at home", act: "military", a: "disband_chariots", b: 5, disabled: !canRetireCh(5) }) : ""}
          </div>`,
      });
    }

    if (state.sub === "readiness") {
      const drillCap = p.drill_ceiling || 98;
      const drillMaxed = p.army_training >= drillCap;
      const fortMaxed = p.fortifications >= 95;
      return doorPage(ui, {
        title: "Drill, walls and terms of service", who, status,
        body: `
          <div role="list" class="choices">
            ${choice({ key: key(), label: "Drill the army", note: used(p, "drill") ? "Drilled this year." : drillMaxed ? `Training is already at our doctrine's peak (${Math.round(drillCap)}).` : `35 coin. The soldiers are ${words.drill(p.army_training)} now.`, act: "military", a: "drill", disabled: used(p, "drill") || drillMaxed || p.standing_troops <= 0, cls: "opt" })}
            ${choice({ key: key(), label: "Strengthen the fortifications", note: used(p, "fortify") ? "Strengthened this year." : fortMaxed ? "The walls and border forts are already formidable." : `45 coin. The walls are ${words.forts(p.fortifications)} now.`, act: "military", a: "fortify", disabled: used(p, "fortify") || fortMaxed, cls: "opt" })}
          </div>
          ${options("How long soldiers serve", key, p.service_term, [
            ["short_term", "Four years", used(p, "service_term") ? "Already changed this year." : "Cheap levies who go home after four years and never become veterans."],
            ["career", "Twenty-five years", used(p, "service_term") ? "Already changed this year." : "Professionals. Dearer to raise and keep, but they grow into veterans."],
          ], "military", "service_term", used(p, "service_term"))}
          <p class="sentence soft">${int(p.short_term_troops)} now serve short terms and ${int(p.career_troops)} are career soldiers.</p>`,
      });
    }

    if (state.sub === "militia") {
      const capability = p.militia_threat_obj === "besiege_capital" ? p.militia_cap_capital : p.militia_cap_province;
      const max = capability.MaxTroops;
      const half = Math.floor(max / 200) * 100;
      return doorPage(ui, {
        title: "Call out the militia", who, status,
        body: `
          <p class="sentence">An enemy marches ${p.militia_threat_obj === "besiege_capital" ? "upon the capital" : "to seize one of our provinces"}. Up to ${int(max)} citizens may be called to arms for this season: stout-hearted in defense of their hearths, though raw in drill, and every man lost is taken from plough or workshop.</p>
          <div role="list" class="choices">
            ${choice({ key: key(), label: `Call out all ${int(max)}`, act: "militia", a: max, disabled: p.militia_raised || max < 200 })}
            ${choice({ key: key(), label: `Call out ${int(half)}`, act: "militia", a: half, disabled: p.militia_raised || half < 200 })}
          </div>`,
      });
    }

    if (state.sub === "campaign") {
      if (p.home_troops < 1000) {
        return doorPage(ui, { title: "Send an army", who, status, body: `<p class="sentence">An expedition requires at least 1,000 soldiers, yet only ${int(p.home_troops)} remain at home. Muster additional troops first.</p>` });
      }
      return doorPage(ui, {
        title: "Send an army: against whom?", who,
        mode: "beside", caption: "Choose a realm from the list, or click it on the map.",
        mapClick: (owner) => { if (living.some((n) => n.id === owner)) actions.campTarget({ a: owner }); },
        body: `<div role="list" class="choices">${living.map((n) => choice({
          key: key(), label: n.short_name,
          note: n.truce_years > 0
            ? `Under peace truce for ${n.truce_years} more ${n.truce_years === 1 ? "year" : "years"} (cannot attack).`
            : `About ${int(n.standing_troops)} soldiers, ${routeWords(n)}${n.frontier_province ? `. They hold ${n.frontier_province}, within our reach by land` : ""}${n.at_war ? ". At war with us" : n.is_allied ? ". Our ally" : ""}`,
          act: "campTarget", a: n.id, disabled: n.truce_years > 0,
        })).join("")}</div>`,
      });
    }

    if (state.sub === "campaign2" && target) {
      const routes = !target.is_direct_neighbor ? (target.transit_options || []) : [];
      const routeRows = routes.length ? `<h2 class="group-title">By which road</h2><div role="list" class="choices">${routes.map((r) => choice({
        key: key(), label: `Across ${r.transit_name}`,
        note: (r.needs_sea ? `A season's sail, ${p.soldiers_per_ship} soldiers to a ship. ` : "A year's march each way. ") + (r.will_allow ? "They will let us pass." : `They will refuse us: ${plainDesc(r.reason).toLowerCase()}.`),
        act: "campTransit", a: r.transit_id, selected: c.transit === r.transit_id, toggle: true, cls: "opt",
      })).join("")}</div>` : "";
      return doorPage(ui, {
        title: `Against ${target.short_name}: to do what?`, who, status,
        body: `${target.frontier_province ? `<p class="sentence">${esc(target.short_name)} holds ${esc(target.frontier_province)}, which our army can reach by land this year, without ships${routes.length ? " or anyone's leave" : ""}. A raid or a conquest will go there.</p>` : ""}${routeRows}<h2 class="group-title">The aim</h2><div role="list" class="choices">${objectives.map(([id, label, note]) => {
          const tooFew = goesBySea(routeFor(target, id, c.transit), id) && canSend(p, true) < 1000;
          return choice({
            key: key(), label, act: "campObjective", a: id, cls: "opt",
            note: tooFew ? `An overseas expedition of at least 1,000 soldiers requires ${shipsFor(p, 1000)} ships; ${p.home_fleet ? `only ${p.home_fleet} ${p.home_fleet === 1 ? "lies" : "lie"}` : "none lie"} at home.` : note,
            disabled: tooFew || (id === "naval_raid" && !(p.is_coastal && target.is_coastal)),
          });
        }).join("")}</div>`,
      });
    }

    if (state.sub === "campaign3" && target) {
      const way = routeFor(target, c.objective, c.transit);
      const bySea = goesBySea(way, c.objective);
      const route = way.crossing;
      const blocked = route && !route.will_allow;
      const aim = objectives.find((o) => o[0] === c.objective)?.[1] || "";
      const steps = (list, current, act) => list.map(([label, v]) => ({ label: `${label} (${int(v)})`, a: v, act, on: v === current }));
      const campWarns = [];
      if (target.is_allied) campWarns.push({ tone: "bad", text: `Betrayal: ${target.short_name} is our sworn ally. Marching against them breaks the alliance and costs 10 Prestige.` });
      if (target.has_trade) campWarns.push({ tone: "warn", text: `War will immediately sever our trade pact with ${target.short_name}.` });
      if (!target.at_war && (target.allies_with || []).length > 0) {
        const allyNames = target.allies_with.map((a) => a.replace(/ \(.*\)$/, ""));
        campWarns.push({ tone: "warn", text: `${target.short_name} is allied with ${list(allyNames)}, who may enter the war against us.` });
      }
      const leftHome = Math.max(0, p.home_troops - c.troops);
      if (leftHome < 1000) campWarns.push({ tone: "warn", text: `Homeland exposed: only ${int(leftHome)} soldiers will remain at home to guard our borders this season.` });
      if (c.leads && way.distance >= 2) campWarns.push({ tone: "warn", text: `Distant march: leading a two-year campaign leaves ${K.titled(p.deputy)} governing ${p.capital} next spring.` });
      const perilous = state.counsel && state.counsel.key === counselKey(c) && state.counsel.level >= 2;
      const needSure = target.is_allied || perilous;
      return doorPage(ui, {
        title: `Against ${target.short_name}: with what?`, who,
        status: `${esc(aim)}. ${int(p.home_troops)} soldiers${bySea ? ` and ${p.home_fleet} warships` : ""} are at home.${bySea ? ` Each ship carries ${p.soldiers_per_ship} soldiers.` : ""} Whoever marches departs as soon as the council rises and cannot defend the homeland this season, however brief the campaign.${way.distance >= 2 ? ` ${esc(target.short_name)} lies a full year's march away; battle will not be joined before next year.` : ""}`,
        body: `
          ${segment("Soldiers", steps(troopSteps(p.home_troops, canSend(p, bySea)), c.troops, "campTroops"))}
          ${bySea ? segment("Warships", steps(fleetSteps(p.home_fleet, shipsFor(p, c.troops)), c.fleet, "campFleet")) : ""}
          ${segment("Command", [
            { label: `Gen. ${p.general.name} leads`, a: "", act: "campLeads", on: !c.leads },
            { label: "I will lead it myself", a: "1", act: "campLeads", on: c.leads },
          ])}
          ${counselHTML()}
          ${campWarns.map((w) => `<div class="said ${w.tone}">${esc(w.text)}</div>`).join("")}
          ${blocked ? `<div class="said bad">${esc(route.transit_name)} will not let us cross. The army can only go by force, which means war with ${esc(route.transit_name)} as well.</div>` : ""}`,
        foot: blocked
          ? sure("force", `Force a way through ${route.transit_name}`, "dispatch", "force")
          : needSure
            ? sure("launch", target.is_allied ? `Betray ${target.short_name} & send the army` : "Send the army despite the marshal's warning", "dispatch", "")
            : `<button type="button" class="btn primary" data-act="dispatch" data-a="" data-primary>Send the army</button>`,
      });
    }

    if (state.sub === "field") {
      const mine = p.my_campaigns || [];
      const coming = p.incoming_campaigns || [];
      const supplyWords = (lvl) => (lvl < 38 ? "starving" : lvl < 65 ? "short of provisions" : "well provisioned");
      return doorPage(ui, {
        title: "Armies in the field", who, status,
        body: `
          ${mine.map((cp) => {
            const lvl = cp.supply_level > 0 ? cp.supply_level : 100;
            const mode = cp.supply_mode === "forage" ? "forage" : "depot";
            const supTone = lvl < 38 ? " bad" : lvl < 65 ? " warn" : "";
            const modeText = mode === "forage" ? "living off the enemy countryside" : "drawing from home supply trains and ships";
            const mountedBits = [
              cp.cavalry_committed > 0 ? `${int(cp.cavalry_committed)} horsemen` : "",
              cp.chariots_committed > 0 ? `${cp.chariots_committed} ${cp.chariots_committed === 1 ? "chariot" : "chariots"}` : "",
            ].filter(Boolean).join(" and ");
            return `<div class="said${supTone}"><p>${int(cp.troops_committed)} soldiers${mountedBits ? ` with ${mountedBits}` : ""} under ${cp.ruler_present ? "your own command" : `Gen. ${esc(cp.general_name)}`} ${cp.march_years_left > 0 ? `are on the road to ${esc(cp.defender_name)} and will not arrive until next year. They go` : `are in the field against ${esc(cp.defender_name)}`} ${aimWords(cp.objective)}.${cp.progress > 0 ? ` The campaign is ${Math.round(cp.progress)}% won.` : ""}${cp.dead_of_sickness > 0 ? ` Sickness has killed ${int(cp.dead_of_sickness)} since they set out.` : ""} The host is ${supplyWords(lvl)}, ${modeText}.</p>
            ${segment("Provisions", [
              { label: "Supply from home", a: `${cp.id}:depot`, act: "campSupply", on: mode === "depot" },
              { label: "Live off the land", a: `${cp.id}:forage`, act: "campSupply", on: mode === "forage" },
            ])}
            <div class="btn-row" style="margin-top:6px">${sure(`recall:${cp.id}`, "Recall this army", "recall", cp.id)}</div></div>`;
          }).join("")}
          ${coming.map((cp) => `<div class="said bad">${esc(cp.attacker_name)} is marching ${int(cp.troops_committed)} soldiers against us ${aimWords(cp.objective)}.${cp.progress > 0 ? ` Their campaign is ${Math.round(cp.progress)}% won.` : ""}</div>`).join("")}
          ${(p.returning_armies || []).map((r) => {
            const retBits = [
              r.cavalry ? `${int(r.cavalry)} horsemen` : "",
              r.chariots ? `${r.chariots} ${r.chariots === 1 ? "chariot" : "chariots"}` : "",
              r.fleet ? `${r.fleet} warships` : "",
            ].filter(Boolean);
            return `<div class="said">${int(r.troops)} soldiers${retBits.length ? ` with ${list(retBits)}` : ""} are on their way home from ${esc(r.from)}. They will not arrive until next spring and cannot fight this year.</div>`;
          }).join("")}
          ${!mine.length && !coming.length && !(p.returning_armies || []).length ? `<p class="soft">No armies are in the field.</p>` : ""}`,
      });
    }

    if (state.sub === "officers") {
      const genYrs = p.general.years_in_post || 0;
      const depYrs = p.deputy.years_in_post || 0;
      const genTenure = genYrs > 0 ? `, ${genYrs} ${genYrs === 1 ? "year" : "years"} in post` : "";
      const depTenure = depYrs > 0 ? `, ${depYrs} ${depYrs === 1 ? "year" : "years"} in post` : "";
      const genHonourNote = used(p, "reward_general")
        ? "Honoured this year."
        : (p.general.loyalty < 45
          ? "30 coin. Steadies a disaffected commander against mutiny and adds renown."
          : "30 coin. Deepens loyalty (devoted generals inspire soldiers in battle) and adds renown.");
      const depHonourNote = used(p, "reward_deputy")
        ? "Honoured this year."
        : (p.deputy.loyalty < 45
          ? "30 coin. Steadies a scheming deputy against palace intrigue and adds renown."
          : "30 coin. Civic honours and stipend to deepen loyalty and renown.");
      return doorPage(ui, {
        title: "Commanders and reform", who, status,
        body: `
          <p class="sentence">Gen. ${esc(p.general.name)} commands the army: ${esc(String(p.general.trait).toLowerCase())}, skill ${p.general.competence} of 10, ${words.loyalty(p.general.loyalty)}${genTenure}, ${p.general.battles_won} won and ${p.general.battles_lost} lost. ${esc(K.titled(p.deputy))} governs when you are away: ${esc(K.aOrAn(String(p.deputy.personality).toLowerCase()))}, skill ${p.deputy.competence} of 10, ${words.loyalty(p.deputy.loyalty)}${depTenure}.</p>
          <div role="list" class="choices">
            ${choice({ key: key(), label: `Bestow honours on Gen. ${p.general.name}`, note: genHonourNote, act: "military", a: "reward_general", disabled: used(p, "reward_general"), cls: "opt" })}
            ${choice({ key: key(), label: `Bestow honours on ${K.titled(p.deputy)}`, note: depHonourNote, act: "military", a: "reward_deputy", disabled: used(p, "reward_deputy"), cls: "opt" })}
            ${choice({ key: key(), label: "Commission a new general", note: "35 coin", act: "sub", a: "pickGeneral" })}
            ${choice({ key: key(), label: "Appoint a new deputy", note: "30 coin", act: "sub", a: "pickDeputy" })}
            ${choice({ key: key(), label: "Reform the army to another tradition", note: p.reform_target_name ? "A reform is already under way" : `Now: ${p.doctrine_name}`, act: "sub", a: "pickReform", disabled: Boolean(p.reform_target_name) })}
          </div>`,
      });
    }

    if (state.sub === "pickGeneral" || state.sub === "pickDeputy") {
      const isGen = state.sub === "pickGeneral";
      const pool = (isGen ? state.catalogs?.general_pool : state.catalogs?.deputy_pool) || [];
      const grumbleWarn = isGen && p.general.battles_won >= 3 && p.general.loyalty < 55
        ? `<div class="said warn">Warning: Dismissing victorious Gen. ${esc(p.general.name)} (${p.general.battles_won} victories) while loyalty is strained will cause veteran soldiers to grumble (−3.5 Stability).</div>` : "";
      return doorPage(ui, {
        title: isGen ? "Commission a new general" : "Appoint a new deputy", who, status,
        body: `${grumbleWarn}<div role="list" class="choices">${pool.map((o, i) => choice({
          key: key(), label: o.Name, note: `${o.RoleTrait}, skill ${o.Competence} of 10`,
          act: "military", a: isGen ? "appoint_general" : "appoint_deputy", b: i,
        })).join("")}</div>`,
      });
    }

    if (state.sub === "pickReform") {
      const docs = (state.catalogs?.doctrines || []).filter((d) => d.id !== p.doctrine_id);
      return doorPage(ui, {
        title: "Reform the army", who,
        status: `The army fights in the ${esc(p.doctrine_name)} tradition. A reform takes years, costs a great deal, and cannot be stopped once begun.`,
        body: `<div role="list" class="choices">${docs.map((d) => sureChoice({
          key: key(), label: d.name, note: `${d.reform_years} years, ${int(d.reform_cost_coin)} ${p.currency_name}`,
          act: "military", a: "reform", b: d.id,
        }, `reform:${d.id}`)).join("")}</div>`,
      });
    }

    const threat = p.militia_threat_obj && !p.militia_raised;
    const abroad = (p.my_campaigns || []).length;
    const coming = (p.incoming_campaigns || []).length;
    const homing = (p.returning_armies || []).length;
    const fieldNote = [abroad ? `${abroad} of ours on campaign` : "", homing ? `${homing} marching home` : "", coming ? `${coming} marching on us` : ""].filter(Boolean).join(", ");
    const hasChariots = (p.max_chariots || 0) > 0 || (p.chariots || 0) > 0;
    const mountedNote = p.chariots > 0
      ? `${int(p.fast_cavalry || 0)} horsemen, ${p.chariots} ${p.chariots === 1 ? "war-chariot" : "war-chariots"}`
      : `${int(p.fast_cavalry || 0)} fast horsemen${p.max_chariots > 0 ? `, up to ${p.max_chariots} war-chariots` : ""}`;
    const sortieDone = used(p, "break_blockade");
    const oddsText = {
      favorable: "favourable",
      even: "evenly matched",
      hard: "uphill",
      desperate: "desperate",
    }[p.blockade_sortie_odds] || "uncertain";
    const sortieNote = sortieDone
      ? "Our fleet has already sallied out against the blockade this year."
      : p.home_fleet < 4
        ? `Requires at least 4 warships at home to sally out (${p.home_fleet} at home; build warships${awayShips > 0 ? " or recall ships at sea" : ""} first).`
        : `Send our ${p.home_fleet} home warships out against ${p.blockader_name}'s ${p.blockader_fleet} blockading ships (aided by harbour defences; odds look ${oddsText}). Victory lifts the blockade for the year.`;
    return doorPage(ui, {
      title: "The marshal", who, status,
      body: `${blockadeBanner}<div role="list" class="choices">
        ${threat ? choice({ key: key(), label: "Call out the militia", flag: "An enemy is marching on us", act: "sub", a: "militia" }) : ""}
        ${blockaded ? choice({ key: key(), label: "Challenge the naval blockade", flag: "Blockaded", note: sortieNote, act: "military", a: "break_blockade", disabled: sortieDone || p.home_fleet < 4, cls: "opt" }) : ""}
        ${choice({ key: key(), label: "Soldiers and ships", note: blockaded ? `Raise or dismiss soldiers, or build warships (~${p.blockade_ships_needed} more at home lifts the blockade)` : "Raise or dismiss soldiers, build warships", act: "sub", a: "muster" })}
        ${choice({ key: key(), label: hasChariots ? "Horsemen and war-chariots" : "Fast horsemen", note: mountedNote, act: "sub", a: "mounted" })}
        ${choice({ key: key(), label: "Drill, walls and terms of service", note: `${K.cap(words.drill(p.army_training))} soldiers, ${words.forts(p.fortifications)} walls`, act: "sub", a: "readiness" })}
        ${choice({ key: key(), label: "Send an army", note: p.home_troops >= 1000 ? `${int(p.home_troops)} soldiers are free to march` : "Too few soldiers at home", act: "campStart" })}
        ${abroad || coming || homing ? choice({ key: key(), label: "Armies in the field", note: K.cap(fieldNote), act: "sub", a: "field" }) : ""}
        ${choice({ key: key(), label: "Commanders and reform", note: `Gen. ${p.general.name}`, act: "sub", a: "officers" })}
      </div>`,
    });
  }

  actions.military = (d) => {
    const body = { action: d.a };
    if (d.a === "service_term" || d.a === "reform") body.value = d.b;
    else if (d.b !== undefined) body.amount = Number(d.b);
    const done = post("military/action", body);
    if (d.a === "appoint_general" || d.a === "appoint_deputy" || d.a === "reform") {
      done.then(() => { if (state.ui.feedback?.ok) { state.sub = "officers"; render(); } });
    }
  };
  actions.militia = (d) => post("military/action", { action: "raise_militia", amount: Number(d.a), value: state.ui.player.militia_threat_obj })
    .then(() => { if (state.ui.feedback?.ok) { state.sub = null; render(); } });
  actions.recall = (d) => post("military/action", { action: "recall_campaign", value: d.a });
  actions.campSupply = (d) => post("military/action", { action: "campaign_supply", value: d.a });

  function startCampaign(targetID) {
    const t = (state.ui.nations || []).find((n) => n.id === targetID);
    state.camp = {
      target: targetID,
      transit: t && !t.is_direct_neighbor ? ((t.transit_options || []).find((r) => r.will_allow) || (t.transit_options || [])[0])?.transit_id || "" : "",
      objective: "",
      troops: 0,
      fleet: 0,
      leads: false,
    };
  }
  actions.campStart = () => { state.door = "marshal"; state.sub = "campaign"; state.ui.feedback = null; render(); };
  actions.campTarget = (d) => { startCampaign(d.a); state.door = "marshal"; state.sub = "campaign2"; state.ui.feedback = null; render(); };
  actions.campTransit = (d) => { state.camp.transit = d.a; render(); };
  actions.campObjective = (d) => {
    const p = state.ui.player;
    const t = (state.ui.nations || []).find((n) => n.id === state.camp.target);
    state.camp.objective = d.a;
    const way = routeFor(t, d.a, state.camp.transit);
    const bySea = goesBySea(way, d.a);
    const steps = troopSteps(p.home_troops, canSend(p, bySea));
    state.camp.troops = (steps.find(([label]) => label === "Half") || steps[steps.length - 1] || ["", 0])[1];
    state.camp.fleet = bySea ? Math.max(shipsFor(p, state.camp.troops), Math.floor(p.home_fleet / 2)) : 0;
    state.sub = "campaign3";
    render();
    loadCounsel(false);
  };
  // Changing the plan changes the general's advice, so it is spoken again.
  const replan = () => { render(); loadCounsel(true); };
  actions.campTroops = (d) => {
    const p = state.ui.player, c = state.camp;
    const t = (state.ui.nations || []).find((n) => n.id === c.target);
    const before = shipsFor(p, c.troops);
    c.troops = Number(d.a);
    // The ships follow the army: enough to carry it, and no spare ones unless they were chosen.
    if (goesBySea(routeFor(t, c.objective, c.transit), c.objective)) {
      const need = shipsFor(p, c.troops);
      c.fleet = c.fleet === before ? need : Math.max(c.fleet, need);
    }
    replan();
  };
  actions.campFleet = (d) => { state.camp.fleet = Number(d.a); replan(); };
  actions.campLeads = (d) => { state.camp.leads = Boolean(d.a); replan(); };
  actions.dispatch = (d) => {
    const c = state.camp;
    post("military/campaign", {
      target_id: c.target, objective: c.objective, troops: c.troops, fleet: c.fleet,
      ruler_leads: c.leads, transit_id: c.transit, force_transit: d.a === "force",
    }).then(() => { if (state.ui.feedback?.ok) { state.sub = null; render(); } });
  };

  // ======================================================================
  // The envoys
  // ======================================================================
  function standing(n) {
    if (!n.alive) return "Fallen";
    const bits = [n.at_war ? "At war with us" : K.cap(words.relation(n.relation))];
    if (n.is_allied) bits.push("our ally");
    if (n.has_trade) bits.push(n.trade_short_tag ? `trading with us (${n.trade_short_tag})` : "trading with us");
    if (n.truce_years > 0) bits.push(`truce for ${n.truce_years} more ${n.truce_years === 1 ? "year" : "years"}`);
    if (n.target_holds_priests > 0) bits.push(`holds ${n.target_holds_priests} of our priests`);
    return bits.join(", ");
  }

  function envoys(ui) {
    const p = ui.player;
    const key = keys();
    const others = (ui.nations || []).filter((n) => !n.is_player);
    const t = others.find((n) => n.id === state.envoy);

    if (state.sub === "audience" && t) {
      if (!t.alive) {
        return doorPage(ui, { picture: "none", title: t.name, body: `<p class="sentence">This realm has fallen; no court remains to receive our envoys.</p>` });
      }
      const faith = { "Same Faith": "our own faith", "Sister Branch": "a sister of our faith", "Rival Faith": "a rival faith" }[t.faith_relation] || "";
      const repute = [
        t.warlikeness >= 7 ? "warlike" : t.warlikeness <= 3 ? "peaceable" : "",
        t.friendliness >= 7 ? "friendly" : t.friendliness <= 3 ? "aloof" : "",
        t.guile >= 7 ? "cunning" : t.guile <= 3 ? "plain-dealing" : "",
      ].filter(Boolean);
      let status = `They are ${words.relation(t.relation)} toward us${repute.length ? `, and by reputation ${list(repute)}` : ""}. They hold ${t.provinces} ${t.provinces === 1 ? "province" : "provinces"}: ${esc(list(t.province_names || []))}. They keep about ${int(t.standing_troops)} soldiers, ${words.drill(t.army_training)}, and ${t.fleet} warships; their walls are ${words.forts(t.fortifications)}. They lie ${routeWords(t)}.`;
      if (t.temple_sway >= 60) status += " Their state leans heavily on its temples.";
      else if (t.temple_sway < 40) status += " Their priests hold little sway over the state.";
      if (t.our_faith_there >= 5) status += ` ${Math.round(t.our_faith_there)} in every hundred of their people follow our faith.`;
      if (t.their_faith_here >= 5) status += ` ${Math.round(t.their_faith_here)} in every hundred of ours follow theirs.`;
      if (t.failed_attacks_on_us >= 3 && t.at_war) status += ` Their last ${t.failed_attacks_on_us} attacks on us failed; chastened, they hold their army back to drill and rebuild.`;
      if (t.collapse_stage > 0) status += ` Their realm shows signs of strain: ${esc(t.collapse_label.toLowerCase())}.`;
      const wars = (t.wars_with || []).filter((w) => w !== p.short_name);
      if (wars.length) status += ` They are at war with ${esc(list(wars))}.`;
      if ((t.allies_with || []).length) status += ` They are allied with ${esc(list(t.allies_with.map((a) => a.replace(/ \(.*\)$/, ""))))}.`;

      let rows;
      if (t.at_war) {
        const pe = t.peace_eval || { Score: -1, WhiteScore: 0, RequiredIndemnity: 60, Reasons: [] };
        status += pe.Score >= 0 ? " Though we remain at war, they are now ready to make peace." : " We remain at war; they show no readiness to yield.";
        const pay = Math.round(Math.max(60, pe.RequiredIndemnity));
        rows = [
          choice({ key: key(), label: "Send gifts", note: t.gift_used ? "Sent this year." : "40 coin. Softens them a little.", act: "diplomacy", a: "gift", disabled: t.gift_used, cls: "opt" }),
          choice({ key: key(), label: "Offer peace", note: pe.Score >= 0 ? "No terms on either side. They would likely accept." : "No terms on either side. They would likely refuse.", act: "diplomacy", a: "peace", cls: "opt" }),
          choice({ key: key(), label: `Offer peace and pay ${int(pay)}`, note: "Buy the peace with an indemnity.", act: "diplomacy", a: "peace_indemnity", cls: "opt" }),
          pe.WhiteScore >= 12 ? choice({ key: key(), label: "Dictate terms as the victor", note: "They are beaten badly enough to pay us for peace.", act: "diplomacy", a: "peace_demand", cls: "opt" }) : "",
        ];
      } else {
        const tradeBtn = t.has_trade
          ? sureChoice({ key: key(), label: "End the trade pact", note: `Halts bilateral trade${t.trade_short_tag ? ` (${t.trade_short_tag})` : ""} and cools relations.`, act: "diplomacy", a: "cancel_trade", cls: "opt" }, `cancel_trade:${t.id}`)
          : choice({ key: key(), label: "Propose a trade pact", note: t.trade_short_tag ? `${K.cap(t.trade_short_tag)} (${K.signed(t.trade_net_coin)} ${p.currency_name}/yr est.).` : "Exchanges surplus grain and goods for coin.", act: "diplomacy", a: "trade", cls: "opt" });
        const warBits = [];
        if (t.is_allied) warBits.push("BETRAYAL: breaks our alliance (−10 Prestige)!");
        if (t.has_trade) warBits.push("Severs our active trade pact.");
        if ((t.allies_with || []).length > 0) warBits.push(`Their allies (${list(t.allies_with.map((a) => a.replace(/ \(.*\)$/, "")))}) may join them.`);
        const warNote = warBits.length ? warBits.join(" ") : "Their allies may join them.";
        rows = [
          choice({ key: key(), label: "Send gifts", note: t.gift_used ? "Sent this year." : "40 coin. Warms them toward us.", act: "diplomacy", a: "gift", disabled: t.gift_used, cls: "opt" }),
          tradeBtn,
          choice({ key: key(), label: "Propose an alliance", note: t.is_allied ? "Already in force." : "Each defends the other. They must be friendly toward us first.", act: "diplomacy", a: "alliance", disabled: t.is_allied, cls: "opt" }),
          t.truce_years > 0
            ? choice({ key: key(), label: "Declare war", note: `A truce binds us for ${t.truce_years} more ${t.truce_years === 1 ? "year" : "years"}.`, disabled: true, cls: "opt" })
            : sureChoice({ key: key(), label: t.is_allied ? `Betray ally & declare war` : "Declare war", flag: t.is_allied ? "Betrayal" : "", note: warNote, act: "diplomacy", a: "declare_war", cls: "opt" }, `war:${t.id}`),
        ];
      }
      const captives = [];
      if (t.target_holds_priests > 0) captives.push(`they hold ${t.target_holds_priests} of our priests`);
      if (t.target_holds_mil > 0) captives.push(`they hold ${int(t.target_holds_mil)} of our soldiers`);
      if (t.player_holds_mil > 0 || t.player_holds_priests > 0 || t.player_holds_civ >= 0.05) captives.push("we hold captives of theirs");
      const tradeBox = (!t.at_war && t.trade_summary) ? `<div class="said">${esc(t.trade_summary)}</div>` : "";
      return doorPage(ui, {
        picture: `city-${t.id}`, title: t.name, who: `${t.capital}. ${t.faith_short_name}${faith ? `, ${faith}` : ""}.`, status,
        body: `${tradeBox}<div role="list" class="choices">
          ${rows.join("")}
          ${t.has_captives ? choice({ key: key(), label: "Ransom and exchange captives", note: K.cap(captives.join("; ")) || "Captives are held", act: "sub", a: "ransom", cls: "opt" }) : ""}
          ${choice({ key: key(), label: "Spies and sabotage", note: t.covert_used ? "Agents were already sent this year." : "Work against them in secret, at some risk.", act: "sub", a: "covert", cls: "opt" })}
          ${choice({ key: key(), label: "Missionaries and temples", note: t.covert_used ? "Agents were already sent this year." : "Spread our faith among them, or strike at theirs.", act: "sub", a: "faith", cls: "opt" })}
          ${choice({ key: key(), label: "March against them", note: t.truce_years > 0 ? `A truce binds us for ${t.truce_years} more ${t.truce_years === 1 ? "year" : "years"}.` : "Take this to the marshal.", act: "campTarget", a: t.id, disabled: p.home_troops < 1000 || t.truce_years > 0, cls: "opt" })}
        </div>`,
      });
    }

    if (state.sub === "ransom" && t) {
      const modes = (t.prisoner_modes || []).filter((m) => m.possible);
      const terms = (m) => {
        const s = [];
        if (m.ransom_coin > 0) s.push(`we receive ${int(m.ransom_coin)} coin`);
        if (m.player_pays_coin > 0) s.push(`we pay ${int(m.player_pays_coin)} coin`);
        if (m.priests_to_player > 0) s.push(`${m.priests_to_player} priests come home`);
        if (m.mil_to_player > 0) s.push(`${int(m.mil_to_player)} soldiers come home`);
        if (m.civ_to_player >= 0.05) s.push(`${kilo(m.civ_to_player)} civilians come home`);
        if (m.priests_to_target > 0 || m.mil_to_target > 0 || m.civ_to_target >= 0.05) s.push("we release theirs");
        return K.cap(s.join(", "));
      };
      return doorPage(ui, {
        picture: `city-${t.id}`, title: `Captives: ${t.short_name}`,
        status: `We hold ${int(t.player_holds_mil)} of their soldiers, ${kilo(t.player_holds_civ)} civilians and ${t.player_holds_priests} priests. They hold ${int(t.target_holds_mil)} of our soldiers, ${kilo(t.target_holds_civ)} civilians and ${t.target_holds_priests} of our priests.${t.exchange_used ? " An offer has already been made this year." : ""}`,
        body: modes.length ? `<div role="list" class="choices">${modes.map((m) => choice({
          key: key(), label: m.name, stacked: true,
          note: `${terms(m)}. ${m.accepted ? "They would agree." : "They would likely refuse."}`,
          act: "ransom", a: m.id, disabled: t.exchange_used,
        })).join("")}</div>` : `<p class="soft">No exchange is possible at present.</p>`,
      });
    }

    // Covert work is offered on two screens so that neither needs scrolling: spies and sabotage on
    // one, the two operations that work through religion on the other. One operation a year in all.
    const faithOps = ["spread_faith", "strike_temples"];
    if ((state.sub === "covert" || state.sub === "faith") && t) {
      const onFaith = state.sub === "faith";
      const thirds = onFaith ? [] : t.third_parties || [];
      const third = thirds.find((x) => x.nation_id === state.form.covertThird) || thirds[0];
      const ops = (t.covert_ops || []).filter((op) => faithOps.includes(op.id) === onFaith);
      let status = t.covert_used ? "Agents were already sent against them this year." : "One operation a year against them, of any kind. If our agents are exposed, relations suffer.";
      if (onFaith) {
        status += t.temple_sway >= 60 ? " Their state leans heavily on its temples." : t.temple_sway < 40 ? " Their priests hold little sway over the state." : " Their priests have some sway over the state.";
        status += ` ${Math.round(t.our_faith_there)} in every hundred of their people follow our faith.`;
      }
      return doorPage(ui, {
        picture: `city-${t.id}`, title: `${onFaith ? "Missionaries and temples" : "Spies and sabotage"}: ${t.short_name}`,
        status,
        body: `
          ${thirds.length > 1 ? segment("Turn them against", thirds.map((x) => ({ label: x.nation_name, a: x.nation_id, act: "covertThird", on: x.nation_id === third.nation_id }))) : ""}
          <div role="list" class="choices">${ops.map((op) => choice({
            key: key(), stacked: true,
            label: `${op.name}${op.id === "undermine_alliance" && third ? ` with ${third.nation_name}` : ""}`,
            flag: op.available && !t.covert_used && op.detect_fail_pct >= 60 ? "High exposure risk" : "",
            note: op.available
              ? `${plainDesc(op.desc)} ${int(op.cost)} coin. Succeeds ${Math.round(op.success_pct)} in 100. Exposed ${Math.round(op.detect_success_pct)} in 100 if it works, ${Math.round(op.detect_fail_pct)} if it fails.`
              : `Not possible: ${String(op.unavailable_note || "").toLowerCase()}.`,
            act: "covert", a: op.id, b: op.id === "undermine_alliance" && third ? third.nation_id : "",
            disabled: !op.available || t.covert_used,
          })).join("")}</div>`,
      });
    }

    return doorPage(ui, {
      title: "The envoys",
      mode: "beside", caption: "Choose a realm from the list, or click it on the map.", mapClick: K.openRealm,
      body: `<div role="list" class="choices">${others.map((n) => choice({
        key: key(), label: n.name, note: standing(n), act: "sub", a: "audience", b: n.id,
      })).join("")}</div>`,
    });
  }

  actions.diplomacy = (d) => post("diplomacy/action", { target_id: state.envoy, action: d.a });
  actions.ransom = (d) => post("diplomacy/prisoners", { target_id: state.envoy, mode_id: d.a });
  actions.covert = (d) => post("diplomacy/covert", { target_id: state.envoy, op_id: d.a, third_party_id: d.b || "" });
  actions.covertThird = (d) => { state.form.covertThird = d.a; render(); };

  // ======================================================================
  // The temple
  // ======================================================================
  function temple(ui) {
    const p = ui.player;
    const key = keys();
    const shares = (p.faith_shares || []).filter((f) => f.share_pct >= 1);
    const status = `The priests are ${words.mood(p.priesthood_satisfaction)} and hold ${words.sway(p.priesthood_influence)} sway over the people. Of every hundred people, ${list(shares.map((f) => `${Math.round(f.share_pct)} follow ${f.short_name}`))}.`;
    const req = p.pending_request;
    const holder = (p.captive_priests_holders || [])[0];
    const adoptable = (p.faith_shares || []).filter((f) => f.adoptable);
    const done = (tag) => used(p, tag);
    const rites = p.rites_held_this_year || done("sacred_rites");

    if (state.sub === "stance") {
      const restrainWarn = p.priesthood_influence >= 60 && p.priesthood_satisfaction < 55
        ? `<div class="said warn">Warning: The priesthood holds strong sway over the people and is already uneasy; restraining them risks religious discord or strife.</div>` : "";
      return doorPage(ui, {
        title: "The throne and the temple", who: p.priesthood_name, status,
        body: restrainWarn + options("How the throne treats the priests", key, p.religious_policy, [
          ["patronize", "Support the temples", `${int(p.patronize_cost)} coin a year. Wins priestly favour and deepens temple sway.`],
          ["balanced", "Keep a respectful distance", "Costs nothing; upholds custom without royal stipends."],
          ["restrain", "Restrain the priests", "Curbs priestly sway over the people, at the cost of temple resentment."],
        ], "religion", "policy"),
      });
    }

    const stateShare = (p.faith_shares || []).find((f) => f.is_state)?.share_pct ?? 100;
    const alreadyUnified = stateShare >= 98;
    const stanceWords = { patronize: "Supporting the temples", balanced: "Keeping a respectful distance", restrain: "Restraining the priests" };
    return doorPage(ui, {
      title: "The temple", who: `${p.priesthood_name}. ${p.state_religion_name}.`, status,
      body: `
        ${holder ? `<div class="said bad"><p>${p.captive_priests_total} of our priests are captives of ${esc(list(p.captive_priests_holders.map((h) => h.nation_name)))}. The priesthood grows angrier each year they are not ransomed.</p>
          <div class="btn-row" style="margin-top:6px"><button type="button" class="btn" data-act="door" data-a="envoys" data-b="audience" data-envoy="${esc(holder.nation_id)}">Send for the envoys of ${esc(holder.nation_name)}</button></div></div>` : ""}
        ${req && !req.accepted ? `<div class="said warn"><p><strong>The priests ask: ${esc(req.title)}.</strong> ${esc(plainDesc(req.description))} They will wait ${req.years_left} more ${req.years_left === 1 ? "year" : "years"} for an answer.${req.kind === "conquest_urge" ? " Granting swears a binding holy vow to strike them within the deadline." : ""}</p>
          <div class="btn-row" style="margin-top:6px"><button type="button" class="btn" data-act="answerPriests" data-a="1">Grant it</button>${p.priesthood_satisfaction < 55 || p.priesthood_influence >= 60 ? sure("refuse_priests", "Refuse (angers priests)", "answerPriests", "") : `<button type="button" class="btn" data-act="answerPriests" data-a="">Refuse</button>`}</div></div>` : ""}
        ${req && req.accepted ? `<div class="said"><strong>Sworn mandate: ${esc(req.title)}.</strong> ${esc(plainDesc(req.description))} ${req.years_left} ${req.years_left === 1 ? "year" : "years"} left to fulfil it.</div>` : ""}
        <div role="list" class="choices">
          ${choice({ key: key(), label: "Give to the temples", note: done("temple_donate") ? "Given this year." : "35 coin. Pleases the priests and steadies the people.", act: "religion", a: "donate", disabled: done("temple_donate"), cls: "opt" })}
          ${choice({ key: key(), label: "Build a great temple", note: done("temple_project") ? "Begun this year." : `85 coin${p.forests < 17 ? " plus imported timber surcharge" : " and timber"}. A lasting work that greatly pleases the priests.`, act: "religion", a: "project", disabled: done("temple_project"), cls: "opt" })}
          ${choice({ key: key(), label: "Hold sacred rites", note: rites ? "Held this year." : "25 coin and 6k grain. Heartens the army and calms fear of bad seasons.", act: "religion", a: "rites", disabled: rites, cls: "opt" })}
          ${choice({ key: key(), label: "Send out missionaries", note: done("missionary") ? "Sent this year." : alreadyUnified ? "The realm is already united in our state faith." : `45 coin. Slowly wins other faiths over to ${p.state_religion_short}.`, act: "religion", a: "missionary", disabled: done("missionary") || alreadyUnified, cls: "opt" })}
          ${choice({ key: key(), label: "The throne and the temple", note: `${stanceWords[p.religious_policy] || ""}.`, act: "sub", a: "stance", cls: "opt" })}
          ${adoptable.map((f) => sureChoice({ key: key(), label: `Adopt ${f.short_name} as the state faith`, flag: "−12 Stability", note: `${Math.round(f.share_pct)} in every hundred already follow it. Causes severe upheaval and replaces the state priesthood.`, act: "religion", a: "adopt", b: f.religion_id, cls: "opt" }, `adopt:${f.religion_id}`)).join("")}
        </div>`,
    });
  }

  actions.religion = (d) => post("religion/action", d.a === "policy" || d.a === "adopt" ? { action: d.a, value: d.b } : { action: d.a });
  actions.answerPriests = (d) => post("religion/action", { action: "answer_request", accept: Boolean(d.a) });

  // The temple's captive-priests line jumps straight to the right audience.
  const openDoor = actions.door;
  actions.door = (d) => {
    if (d.envoy) state.envoy = d.envoy;
    openDoor(d);
  };

  screens.door = (ui) => ({ steward, scholars, marshal, envoys, temple }[state.door] || steward)(ui);
})();
