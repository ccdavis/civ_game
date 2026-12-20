/* Kalyria: Chronicles of the Long Descent — Web Interface */
(() => {
  const state = {
    ui: null,
    catalogs: null,
    tab: "snapshot", // snapshot, map, reports, domestic, tech, military, diplomacy, religion, ledger
    selectedReportNation: null,
    selectedDipNation: null,
    setupNation: "orestia",
    setupDoctrine: "roman",
    setupSeed: "",
    setupView: "new", // new, load, map
    campaignTarget: "",
    campaignObjective: "conquer_border",
    campaignTroops: 2000,
    campaignFleet: 0,
    campaignRuler: false,
    campaignTransit: "",
    militiaInput: "",
    busy: false,
    mapSVG: "",
    mapSVGVersion: -1,
    mapHoverText: "Hover over any province to see its name and controlling nation. Click a province to inspect that realm's report.",
    modal: null, // null | "save" | "load"
  };

  // --- Utilities ---
  function esc(v) {
    return String(v ?? "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function fmtInt(n) {
    return Math.round(Number(n || 0)).toLocaleString("en-US");
  }

  function fmt1(n) {
    const v = Number(n || 0);
    return (Math.abs(v) < 0.05 ? 0 : v).toFixed(1);
  }

  function fmtSigned(n, digits = 0) {
    const v = Number(n || 0);
    const clean = Math.abs(v) < (digits === 0 ? 0.5 : 0.05) ? 0 : v;
    const sign = clean > 0 ? "+" : "";
    return sign + clean.toFixed(digits);
  }

  function clamp(v, lo, hi) {
    return Math.max(lo, Math.min(hi, v));
  }

  function healthTone(val, warnBelow, badBelow) {
    if (val <= badBelow) return "bad";
    if (val <= warnBelow) return "warn";
    return "good";
  }

  function inverseTone(val, warnAbove, badAbove) {
    if (val >= badAbove) return "bad";
    if (val >= warnAbove) return "warn";
    return "good";
  }

  function meterHTML(label, valueText, pct, tone = "good", sub = "") {
    const p = clamp(pct, 0, 100);
    return `
      <div class="meter">
        <div class="meter-head">
          <span><strong>${esc(label)}</strong>${sub ? ` <span class="section-sub">${esc(sub)}</span>` : ""}</span>
          <span class="num"><strong>${esc(valueText)}</strong></span>
        </div>
        <div class="meter-track"><div class="meter-fill ${tone}" style="width:${p.toFixed(1)}%"></div></div>
      </div>`;
  }

  function bipolarRelHTML(rel) {
    const v = clamp(Number(rel || 0), -100, 100);
    const width = Math.abs(v) / 2;
    const left = v >= 0 ? 50 : 50 - width;
    const color = v >= 20 ? "var(--good)" : v <= -20 ? "var(--bad)" : "var(--gold)";
    return `
      <div class="bipolar-track" title="Relations: ${fmtSigned(v, 0)}">
        <div class="bipolar-zero"></div>
        <div class="bipolar-fill" style="left:${left}%;width:${width}%;background:${color}"></div>
      </div>`;
  }

  function popStackedBarHTML(small, urban, slaves) {
    const tot = Math.max(0.1, small + urban + slaves);
    const ps = (small / tot) * 100;
    const pu = (urban / tot) * 100;
    const psl = (slaves / tot) * 100;
    return `
      <div class="stacked-bar" title="Farmers ${fmt1(small)}k | Urban ${fmt1(urban)}k | Slaves ${fmt1(slaves)}k">
        <div class="stacked-seg" style="width:${ps.toFixed(1)}%;background:#4d8c5b"></div>
        <div class="stacked-seg" style="width:${pu.toFixed(1)}%;background:#3b82a6"></div>
        <div class="stacked-seg" style="width:${psl.toFixed(1)}%;background:#9e4736"></div>
      </div>
      <div class="legend-row">
        <span class="legend-item"><i class="legend-dot" style="background:#4d8c5b"></i>Farmers ${fmt1(small)}k (${Math.round(ps)}%)</span>
        <span class="legend-item"><i class="legend-dot" style="background:#3b82a6"></i>Urban ${fmt1(urban)}k (${Math.round(pu)}%)</span>
        <span class="legend-item"><i class="legend-dot" style="background:#9e4736"></i>Slaves ${fmt1(slaves)}k (${Math.round(psl)}%)</span>
      </div>`;
  }

  // --- API Layer ---
  async function api(method, path, body = null) {
    if (state.busy && method !== "GET") return null;
    state.busy = true;
    try {
      const opts = { method, headers: {} };
      if (body !== null) {
        opts.headers["Content-Type"] = "application/json";
        opts.body = JSON.stringify(body);
      }
      const res = await fetch(path, opts);
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.error || `HTTP ${res.status}`);
      }
      applyUIState(data);
      return data;
    } catch (err) {
      if (state.ui) {
        state.ui.feedback = { ok: false, message: `Request error: ${err.message}` };
        render();
      }
    } finally {
      state.busy = false;
    }
  }

  function applyUIState(data) {
    const prevPhase = state.ui?.phase;
    const prevPlayer = state.ui?.world_meta?.player_id;
    state.ui = data;
    if (data.catalogs) {
      state.catalogs = data.catalogs;
      if (data.catalogs.default_seed && !state.setupSeed) {
        state.setupSeed = String(data.catalogs.default_seed);
      }
    }
    if (data.world_meta?.player_id !== prevPlayer) {
      state.mapHoverText = "Hover over any province to see its name and controlling nation. Click a province to inspect that realm's report.";
    }
    if (data.player && data.nations) {
      const others = data.nations.filter((n) => !n.is_player);
      if (!state.selectedDipNation || !others.some((n) => n.id === state.selectedDipNation)) {
        state.selectedDipNation = others.find((n) => n.alive)?.id || others[0]?.id || null;
      }
      if (!state.selectedReportNation || !data.nations.some((n) => n.id === state.selectedReportNation)) {
        state.selectedReportNation = others.find((n) => n.alive)?.id || data.player.id;
      }
      if (!state.campaignTarget || !others.some((n) => n.id === state.campaignTarget && n.alive)) {
        state.campaignTarget = others.find((n) => n.alive)?.id || "";
      }
      if (data.pending_prompt && data.pending_prompt.kind === "militia") {
        state.militiaInput = String(data.pending_prompt.militia_max || 0);
      }
    }
    const mapVer = data.world_meta ? data.world_meta.map_version : 0;
    if (mapVer !== state.mapSVGVersion) {
      loadMapSVG(mapVer);
    }
    render();
    if (data.phase !== prevPhase || data.world_meta?.player_id !== prevPlayer) {
      window.scrollTo(0, 0);
    }
  }

  async function loadMapSVG(ver) {
    try {
      const res = await fetch(`/api/map.svg?v=${ver}&t=${Date.now()}`);
      if (res.ok) {
        state.mapSVG = await res.text();
        state.mapSVGVersion = ver;
        const container = document.getElementById("svg-map-container");
        if (container) {
          container.innerHTML = state.mapSVG;
          bindMapInteractions(container);
        }
      }
    } catch (_) {}
  }

  function bindMapInteractions(container) {
    const hoverBar = document.getElementById("map-hover-text");
    container.querySelectorAll(".kalyria-province").forEach((poly) => {
      poly.addEventListener("mouseenter", () => {
        const provName = poly.getAttribute("data-province-name");
        const ownerId = poly.getAttribute("data-owner-id");
        const ownerName = poly.getAttribute("data-owner-name");
        const rep = state.ui?.nations?.find((n) => n.id === ownerId);
        let extra = "";
        if (rep) {
          extra = rep.alive
            ? ` — ${rep.provinces} prov, Pop ${fmt1(rep.total_pop)}k, Army ${fmtInt(rep.standing_troops)}, ${rep.collapse_label}`
            : " — Collapsed Realm";
        }
        state.mapHoverText = `${provName} • Controlled by ${ownerName}${extra} (Click to inspect realm report)`;
        if (hoverBar) hoverBar.textContent = state.mapHoverText;
      });
      poly.addEventListener("click", () => {
        const ownerId = poly.getAttribute("data-owner-id");
        if (ownerId && state.ui?.nations) {
          state.selectedReportNation = ownerId;
          state.tab = "reports";
          render();
        }
      });
    });
  }

  // --- Rendering ---
  function render() {
    const root = document.getElementById("app");
    const ui = state.ui;
    if (!ui) return;

    if (ui.phase === "title") {
      root.innerHTML = renderTitleScreen(ui);
      bindTitleEvents();
      const mc = document.getElementById("svg-map-container");
      if (mc && state.mapSVG) {
        mc.innerHTML = state.mapSVG;
      }
    } else {
      root.innerHTML = `
        ${renderTopBar(ui)}
        ${renderVitalStrip(ui)}
        ${renderMainBody(ui)}
      `;
      bindAppEvents();
      const mc = document.getElementById("svg-map-container");
      if (mc && state.mapSVG) {
        mc.innerHTML = state.mapSVG;
        bindMapInteractions(mc);
      }
    }
    renderModal();
  }

  // --- Title & Setup Screen ---
  function renderTitleScreen(ui) {
    const cat = state.catalogs;
    const nations = cat?.setup_nations || [];
    const doctrines = cat?.doctrines || [];
    const saves = ui.save_files || [];
    const selectedN = nations.find((n) => n.id === state.setupNation) || nations[0];
    if (selectedN && !doctrines.some((d) => d.id === state.setupDoctrine)) {
      state.setupDoctrine = selectedN.native_doctrine;
    }

    return `
      <div class="title-container">
        <div class="hero-banner">
          <h1>KALYRIA: CHRONICLES OF THE LONG DESCENT</h1>
          <p>An Ancient Civilization Strategy Simulation of Growth, Priesthood, Empire &amp; Catabolic Decline</p>
          <div class="form-row" style="margin-top:16px">
            <button class="btn ${state.setupView === "new" ? "btn-gold" : "btn-ghost-dark"}" data-setup-view="new">Begin New Chronicle</button>
            <button class="btn ${state.setupView === "load" ? "btn-gold" : "btn-ghost-dark"}" data-setup-view="load">Load Saved Chronicle (${saves.length})</button>
            <button class="btn ${state.setupView === "map" ? "btn-gold" : "btn-ghost-dark"}" data-setup-view="map">Reference Map of Kalyria</button>
          </div>
        </div>

        ${ui.feedback ? `<div class="feedback ${ui.feedback.ok ? "ok" : "err"}"><span>${esc(ui.feedback.message)}</span></div>` : ""}

        ${state.setupView === "new" ? `
          <div class="card" style="margin-bottom:16px">
            <div class="card-title"><span>1. Choose Your Civilization</span><span class="section-sub">Seven distinct classical realms across Kalyria</span></div>
            <div class="grid-auto">
              ${nations.map((n) => `
                <button type="button" class="setup-choice-card ${n.id === state.setupNation ? "selected" : ""}" data-pick-nation="${esc(n.id)}">
                  <div class="nation-card-head">
                    <span style="display:flex;align-items:center;gap:8px;font-family:var(--font-serif);font-size:15.5px;font-weight:700">
                      <i class="swatch" style="background:${esc(n.color.fill)}"></i>${esc(n.name)}
                    </span>
                    <span class="pill neutral">${n.provinces} prov</span>
                  </div>
                  <div class="section-sub"><strong>${esc(n.capital)}</strong> (${esc(n.currency_name)}) • ${esc(n.region_desc)}</div>
                  <div style="font-size:12.5px;color:var(--ink)">${esc(n.society_desc)}</div>
                  <div class="stat-mini-grid">
                    <div class="stat-mini"><span>Pop / Slaves</span><strong>${n.total_pop}k (${n.slave_pct}%)</strong></div>
                    <div class="stat-mini"><span>Soil / Capital</span><strong>${n.soil} / ${n.capital_level}</strong></div>
                    <div class="stat-mini"><span>Faith</span><strong>${esc(n.faith_name)}</strong></div>
                  </div>
                  <div class="legend-row">
                    <span>Attractive ${n.attractiveness}/10</span>
                    <span>Friendly ${n.friendliness}/10</span>
                    <span>Warlike ${n.warlikeness}/10</span>
                    <span>Industrious ${n.industriousness}/10</span>
                  </div>
                </button>
              `).join("")}
            </div>
          </div>

          <div class="card" style="margin-bottom:16px">
            <div class="card-title">
              <span>2. Choose Starting Military Doctrine</span>
              <span class="section-sub">Native tradition for ${esc(selectedN?.short_name || "")} is highlighted</span>
            </div>
            <div class="grid-auto">
              ${doctrines.map((d) => {
                const isNative = selectedN && d.id === selectedN.native_doctrine;
                return `
                  <button type="button" class="setup-choice-card ${d.id === state.setupDoctrine ? "selected" : ""}" data-pick-doctrine="${esc(d.id)}">
                    <div class="nation-card-head">
                      <strong style="font-family:var(--font-serif);font-size:14.5px">${esc(d.name)}</strong>
                      ${isNative ? `<span class="pill good">NATIVE</span>` : ""}
                    </div>
                    <div class="section-sub">${esc(d.organization)}</div>
                    <div style="font-size:12.5px">${esc(d.description)}</div>
                    <div class="stack-sm">
                      ${meterHTML("Heavy / Light / Cav", `${d.heavy_infantry.toFixed(2)} / ${d.light_infantry.toFixed(2)} / ${d.cavalry.toFixed(2)}`, (d.heavy_infantry / 1.5) * 100, "info")}
                      ${meterHTML("Naval / Siege", `${d.naval.toFixed(2)} / ${d.siege.toFixed(2)}`, (d.naval / 1.5) * 100, "warn")}
                    </div>
                    <div style="font-size:12px;color:var(--good)">+ ${esc(d.strengths)}</div>
                    <div style="font-size:12px;color:var(--bad)">− ${esc(d.weaknesses)}</div>
                  </button>`;
              }).join("")}
            </div>
          </div>

          <div class="card">
            <div class="form-row" style="justify-content:space-between">
              <div class="form-row">
                <label for="setup-seed"><strong>Optional RNG Seed:</strong></label>
                <input id="setup-seed" class="input input-num" type="number" placeholder="Random" value="${esc(state.setupSeed)}" />
                <span class="section-sub">Playing as <strong>${esc(selectedN?.name || "")}</strong> with <strong>${esc(state.setupDoctrine)}</strong> doctrine</span>
              </div>
              <button id="btn-start-game" class="btn btn-primary" style="padding:10px 22px;font-size:15px">Begin Chronicle →</button>
            </div>
          </div>
        ` : state.setupView === "load" ? `
          <div class="card">
            <div class="card-title"><span>Load a Saved Chronicle</span><span class="section-sub">JSON files in saves directory</span></div>
            ${saves.length === 0 ? `<p class="section-sub">No saved chronicles found yet.</p>` : `
              <div class="stack-sm">
                ${saves.map((f) => `
                  <div class="form-row" style="justify-content:space-between;padding:8px 12px;background:var(--surface-alt);border-radius:6px;border:1px solid var(--border)">
                    <strong>${esc(f)}</strong>
                    <button class="btn btn-primary btn-sm" data-load-file="${esc(f)}">Load Chronicle</button>
                  </div>
                `).join("")}
              </div>
            `}
          </div>
        ` : `
          <div class="card">
            <div class="card-title"><span>Reference Map of Kalyria</span><span class="section-sub">31 provinces shaded by realm</span></div>
            <div id="svg-map-container" class="map-frame">${state.mapSVG || "<p style='padding:24px'>Loading parchment map…</p>"}</div>
          </div>
        `}
      </div>`;
  }

  function bindTitleEvents() {
    document.querySelectorAll("[data-setup-view]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.setupView = btn.getAttribute("data-setup-view");
        render();
      });
    });
    document.querySelectorAll("[data-pick-nation]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const nid = btn.getAttribute("data-pick-nation");
        state.setupNation = nid;
        const found = state.catalogs?.setup_nations?.find((n) => n.id === nid);
        if (found) state.setupDoctrine = found.native_doctrine;
        render();
      });
    });
    document.querySelectorAll("[data-pick-doctrine]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.setupDoctrine = btn.getAttribute("data-pick-doctrine");
        render();
      });
    });
    const seedEl = document.getElementById("setup-seed");
    if (seedEl) {
      seedEl.addEventListener("input", () => { state.setupSeed = seedEl.value; });
    }
    const startBtn = document.getElementById("btn-start-game");
    if (startBtn) {
      startBtn.addEventListener("click", () => {
        const seedNum = state.setupSeed.trim() ? parseInt(state.setupSeed.trim(), 10) : null;
        state.tab = "snapshot";
        api("POST", "/api/new-game", {
          nation_id: state.setupNation,
          doctrine_id: state.setupDoctrine,
          seed: Number.isFinite(seedNum) ? seedNum : null,
        });
      });
    }
    document.querySelectorAll("[data-load-file]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.tab = "snapshot";
        api("POST", "/api/load-game", { filename: btn.getAttribute("data-load-file") });
      });
    });
  }

  // --- Active Game Top Bar & Vital Strip ---
  function renderTopBar(ui) {
    const m = ui.world_meta;
    const p = ui.player;
    const locCls = p.ruler_location === "capital" ? "" : p.ruler_location === "returning" ? "warn" : "bad";
    return `
      <header class="topbar">
        <div class="topbar-left">
          <span class="brand">KALYRIA</span>
          <span class="realm-badge">
            <i class="swatch" style="background:${esc(p.color.fill)}"></i>
            ${esc(p.name)}
          </span>
          <span class="meta-pill num">Year ${m.year}${m.endless_mode ? " (Endless)" : ` / ${m.max_years}`}</span>
          <span class="meta-pill">${esc(m.climate_phase)} • ${esc(p.last_weather)}</span>
          <span class="meta-pill ${locCls}">${esc(p.ruler_location_label)}</span>
        </div>
        <div class="topbar-actions">
          <button class="btn btn-ghost-dark btn-sm" id="btn-open-save">Save</button>
          <button class="btn btn-ghost-dark btn-sm" id="btn-open-load">Load</button>
          <button class="btn btn-ghost-dark btn-sm" id="btn-return-title">Title</button>
          ${ui.phase === "council" ? `<button class="btn btn-gold" id="btn-end-year">End Year ${m.year} &amp; Play Out →</button>` : ""}
        </div>
      </header>`;
  }

  function renderVitalStrip(ui) {
    const p = ui.player;
    const grainTone = p.grain_est_net < -2 || p.grain_stores < 25 ? "bad" : p.grain_est_net < 0 ? "warn" : "good";
    const surpTone = p.est_surplus < -2 ? "bad" : p.est_surplus < 2 ? "warn" : "good";
    const coinTone = p.last_coin_net < -5 ? "bad" : p.last_coin_net < 0 ? "warn" : "good";
    const stabTone = healthTone(p.stability, 55, 35);
    const relTone = p.captive_priests_total > 0 ? "bad" : healthTone(p.priesthood_satisfaction, 50, 30);

    return `
      <section class="vital-strip" aria-label="Realm Vital Summary">
        <div class="vital-card">
          <div class="vital-label"><span>Treasury</span><span class="pill ${coinTone} num">${fmtSigned(p.last_coin_net)}/yr</span></div>
          <div class="vital-val num">${fmtInt(p.treasury)} <span class="vital-sub">${esc(p.currency_name)}</span></div>
          <div class="vital-sub">Coin Purity ${Math.round(p.coin_purity)}%</div>
        </div>
        <div class="vital-card">
          <div class="vital-label"><span>Grain Stores</span><span class="pill ${grainTone} num">${fmtSigned(p.grain_est_net, 1)}k/yr</span></div>
          <div class="vital-val num">${fmtInt(p.grain_stores)} / ${fmtInt(p.granary_capacity)}k</div>
          <div class="meter-track"><div class="meter-fill ${grainTone}" style="width:${clamp((p.grain_stores / Math.max(1, p.granary_capacity)) * 100, 0, 100)}%"></div></div>
        </div>
        <div class="vital-card">
          <div class="vital-label"><span>Civic Balance</span><span class="pill ${surpTone} num">${fmtSigned(p.est_surplus, 1)}</span></div>
          <div class="vital-val num">${fmt1(p.est_production)} vs ${fmt1(p.est_maintenance)}</div>
          <div class="vital-sub">${esc(p.collapse_stage_label)}</div>
        </div>
        <div class="vital-card">
          <div class="vital-label"><span>Military &amp; Territory</span><span class="pill info num">${p.provinces} prov</span></div>
          <div class="vital-val num">${fmtInt(p.standing_troops)} <span class="vital-sub">${p.fleet} ships</span></div>
          <div class="vital-sub">Sust. ~${fmtInt(p.sustainable_troops)} | Forts ${Math.round(p.fortifications)}</div>
        </div>
        <div class="vital-card">
          <div class="vital-label"><span>Stability &amp; Unrest</span><span class="pill ${stabTone} num">${Math.round(p.stability)}/100</span></div>
          <div class="vital-val num">Pop ${fmt1(p.total_pop)}k</div>
          <div class="vital-sub">Slave Unrest ${Math.round(p.slave_unrest)} | Prestige ${Math.round(p.prestige)}</div>
        </div>
        <div class="vital-card">
          <div class="vital-label"><span>Priesthood &amp; Faith</span><span class="pill ${relTone} num">Sat ${Math.round(p.priesthood_satisfaction)}</span></div>
          <div class="vital-val" style="font-size:14px">${esc(p.state_religion_short)}</div>
          <div class="vital-sub">${p.captive_priests_total > 0 ? `${p.captive_priests_total} priests captive!` : p.pending_request ? "Appeal pending!" : `Temples ${Math.round(p.temple_network)} | Wealth ${Math.round(p.temple_wealth)}`}</div>
        </div>
      </section>`;
  }

  // --- Main Body Router (Prompt / Summary / Field Camp / GameOver / Council) ---
  function renderMainBody(ui) {
    if (ui.phase === "prompt") return renderPromptView(ui);
    if (ui.phase === "summary") return renderSummaryView(ui);
    if (ui.phase === "gameover") return renderGameOverView(ui);
    if (ui.phase === "field_camp") return renderFieldCampView(ui);

    const p = ui.player;
    const relAlert = p.captive_priests_total > 0
      ? `<span class="nav-badge bad">${p.captive_priests_total} captive</span>`
      : p.pending_request ? `<span class="nav-badge warn">appeal</span>` : "";
    const warCount = (ui.nations || []).filter((n) => n.at_war).length;
    const dipBadge = warCount > 0 ? `<span class="nav-badge bad">${warCount} war</span>` : "";
    const incBadge = (p.incoming_campaigns || []).length > 0 ? `<span class="nav-badge bad">invasion</span>` : "";
    const foodBadge = p.grain_est_net < 0 ? `<span class="nav-badge bad">deficit</span>` : "";

    const navItem = (id, label, badge = "") => `
      <button class="nav-btn ${state.tab === id ? "active" : ""}" data-tab="${id}">
        <span>${label}</span>${badge}
      </button>`;

    return `
      <div class="workspace">
        <nav class="sidebar" aria-label="Council Navigation">
          <div class="sidebar-heading">Overview &amp; Atlas</div>
          ${navItem("snapshot", "Realm Snapshot")}
          ${navItem("map", "Map of Kalyria")}
          ${navItem("reports", "World Reports")}
          <div class="sidebar-heading">Annual Council</div>
          ${navItem("domestic", "1. Domestic & Civic", foodBadge)}
          ${navItem("tech", "2. Technology")}
          ${navItem("military", "3. Military & Campaigns", incBadge)}
          ${navItem("diplomacy", "4. Diplomacy & Covert", dipBadge)}
          ${navItem("religion", "5. Religion & Temples", relAlert)}
          ${navItem("ledger", "6. Chronicle & Ledger")}
        </nav>
        <main class="main-pane">
          ${ui.feedback ? `
            <div class="feedback ${ui.feedback.ok ? "ok" : "err"}" role="status">
              <span>${esc(ui.feedback.message)}</span>
              <button class="btn btn-sm" id="btn-dismiss-fb" aria-label="Dismiss">✕</button>
            </div>` : ""}
          ${renderActiveTab(ui)}
        </main>
      </div>`;
  }

  function renderActiveTab(ui) {
    switch (state.tab) {
      case "snapshot": return renderSnapshotTab(ui);
      case "map": return renderMapTab(ui);
      case "reports": return renderReportsTab(ui);
      case "domestic": return renderDomesticTab(ui);
      case "tech": return renderTechTab(ui);
      case "military": return renderMilitaryTab(ui);
      case "diplomacy": return renderDiplomacyTab(ui);
      case "religion": return renderReligionTab(ui);
      case "ledger": return renderLedgerTab(ui);
      default: return renderSnapshotTab(ui);
    }
  }

  // --- Tab 0: Country Snapshot (Graphs & Deficit/Surplus Bars) ---
  function renderSnapshotTab(ui) {
    const p = ui.player;
    const grainSupply = p.grain_harvest + p.grain_trade_sea;
    const grainMax = Math.max(10, grainSupply, p.grain_total_need);
    const greerMax = Math.max(10, p.est_production, p.est_maintenance);

    const alerts = [];
    if (p.grain_est_net < 0 || p.grain_stores < 30) {
      alerts.push({ tone: "bad", text: `Food Deficit Alert: Estimated net ${fmtSigned(p.grain_est_net, 1)}k/yr (Stores ${fmtInt(p.grain_stores)}k). Buy grain, invest in farmlands, or sign trade pacts in Domestic & Diplomacy.` });
    }
    if (p.est_surplus < 0 || p.collapse_stage >= 2) {
      alerts.push({ tone: "bad", text: `Maintenance Strain (${p.collapse_stage_label}): Civic Output ${fmt1(p.est_production)} vs Maintenance ${fmt1(p.est_maintenance)} (${fmtSigned(p.est_surplus, 1)}). Consider Voluntary Retrenchment or trimming military upkeep.` });
    }
    if (p.captive_priests_total > 0) {
      const holders = (p.captive_priests_holders || []).map((h) => `${h.nation_name} (${h.count})`).join(", ");
      alerts.push({ tone: "bad", text: `Captive Priests Abroad: ${p.captive_priests_total} priests held by ${holders}. Priesthood loses satisfaction every year until ransomed in Diplomacy!` });
    }
    if (p.pending_request) {
      alerts.push({ tone: "warn", text: `Priesthood Appeal Pending: "${p.pending_request.title}" (${p.pending_request.years_left} yr left) — review in Religion & Temples.` });
    }
    if ((p.incoming_campaigns || []).length > 0) {
      alerts.push({ tone: "bad", text: `Incoming Invasion! ${p.incoming_campaigns.map((c) => `${c.attacker_name} (${fmtInt(c.troops_committed)} troops, ${c.objective_label})`).join("; ")}.` });
    }

    const recentChron = (ui.chronicle || []).slice(-6).reverse();

    return `
      <div class="section-header">
        <div>
          <h2>${esc(p.name)} — Realm Snapshot</h2>
          <div class="section-sub">${esc(p.region_desc)} • Capital: ${esc(p.capital)} • Controlled Provinces (${p.provinces}): ${esc((p.province_names || []).join(", "))}</div>
        </div>
        <div class="form-row">
          <button class="btn btn-sm" data-tab="map">Open Province Map</button>
          <button class="btn btn-sm" data-tab="reports">Compare All Realms</button>
        </div>
      </div>

      ${alerts.length > 0 ? `<div class="stack-sm" style="margin-bottom:16px">${alerts.map((a) => `<div class="callout ${a.tone}">${esc(a.text)}</div>`).join("")}</div>` : ""}

      <div class="grid-2" style="margin-bottom:16px">
        <div class="card">
          <div class="card-title">
            <span>Food &amp; Grain Balance</span>
            <span class="pill ${p.grain_est_net >= 0 ? "good" : "bad"} num">${p.grain_est_net >= 0 ? "SURPLUS" : "DEFICIT"} ${fmtSigned(p.grain_est_net, 1)}k/yr</span>
          </div>
          <div class="balance-chart">
            <div class="balance-row">
              <strong>Supply</strong>
              <div class="balance-bar-wrap">
                <div class="stacked-seg" style="width:${(p.grain_harvest / grainMax) * 100}%;background:#3a8a57" title="Domestic Harvest +${fmt1(p.grain_harvest)}k"></div>
                <div class="stacked-seg" style="width:${(p.grain_trade_sea / grainMax) * 100}%;background:#2b7aa8" title="Trade & Sea +${fmt1(p.grain_trade_sea)}k"></div>
              </div>
              <span class="num" style="text-align:right;color:var(--good)"><strong>+${fmt1(grainSupply)}k</strong></span>
            </div>
            <div class="balance-row">
              <strong>Demand</strong>
              <div class="balance-bar-wrap">
                <div class="stacked-seg" style="width:${(p.grain_pop_need / grainMax) * 100}%;background:#c26a2b" title="Population -${fmt1(p.grain_pop_need)}k"></div>
                <div class="stacked-seg" style="width:${(p.grain_army_need / grainMax) * 100}%;background:#a82822" title="Army Rations -${fmt1(p.grain_army_need)}k"></div>
                <div class="stacked-seg" style="width:${(p.grain_pris_need / grainMax) * 100}%;background:#7c5c8e" title="Prisoner Camps -${fmt1(p.grain_pris_need)}k"></div>
              </div>
              <span class="num" style="text-align:right;color:var(--bad)"><strong>-${fmt1(p.grain_total_need)}k</strong></span>
            </div>
          </div>
          <div class="legend-row" style="margin-top:10px">
            <span class="legend-item"><i class="legend-dot" style="background:#3a8a57"></i>Harvest +${fmt1(p.grain_harvest)}k</span>
            <span class="legend-item"><i class="legend-dot" style="background:#2b7aa8"></i>Trade/Sea +${fmt1(p.grain_trade_sea)}k</span>
            <span class="legend-item"><i class="legend-dot" style="background:#c26a2b"></i>Pop -${fmt1(p.grain_pop_need)}k</span>
            <span class="legend-item"><i class="legend-dot" style="background:#a82822"></i>Army -${fmt1(p.grain_army_need)}k</span>
            ${p.grain_pris_need >= 0.05 ? `<span class="legend-item"><i class="legend-dot" style="background:#7c5c8e"></i>Prisoners -${fmt1(p.grain_pris_need)}k</span>` : ""}
          </div>
          <div style="margin-top:12px">
            ${meterHTML("Granary Reserve", `${fmtInt(p.grain_stores)} / ${fmtInt(p.granary_capacity)}k`, (p.grain_stores / Math.max(1, p.granary_capacity)) * 100, healthTone(p.grain_stores, 40, 20), p.war_disrupt_pct > 0 ? `War harvest hit -${p.war_disrupt_pct}%` : "")}
          </div>
        </div>

        <div class="card">
          <div class="card-title">
            <span>Civic Output vs Maintenance</span>
            <span class="pill ${p.est_surplus >= 2 ? "good" : p.est_surplus >= 0 ? "warn" : "bad"} num">${p.est_surplus >= 0 ? "SURPLUS" : "DEFICIT"} ${fmtSigned(p.est_surplus, 1)}</span>
          </div>
          <div class="balance-chart">
            <div class="balance-row">
              <strong>Output</strong>
              <div class="balance-bar-wrap">
                <div class="stacked-seg" style="width:${(p.out_agrarian / greerMax) * 100}%;background:#4d8c5b" title="Agrarian ${fmt1(p.out_agrarian)}"></div>
                <div class="stacked-seg" style="width:${(p.out_craft / greerMax) * 100}%;background:#3b82a6" title="Craft ${fmt1(p.out_craft)}"></div>
                <div class="stacked-seg" style="width:${(p.out_capital / greerMax) * 100}%;background:#c99738" title="Capital ${fmt1(p.out_capital)}"></div>
                <div class="stacked-seg" style="width:${(p.out_trade / greerMax) * 100}%;background:#7c5c8e" title="Trade ${fmt1(p.out_trade)}"></div>
              </div>
              <span class="num" style="text-align:right;color:var(--good)"><strong>${fmt1(p.est_production)}</strong></span>
            </div>
            <div class="balance-row">
              <strong>Maint.</strong>
              <div class="balance-bar-wrap">
                <div class="stacked-seg" style="width:${(p.maint_base / greerMax) * 100}%;background:#b87c1e" title="Base Capital ${fmt1(p.maint_base)}"></div>
                <div class="stacked-seg" style="width:${(p.maint_complexity / greerMax) * 100}%;background:#bf4d3b" title="Complexity Drag ${fmt1(p.maint_complexity)}"></div>
                <div class="stacked-seg" style="width:${(p.maint_military / greerMax) * 100}%;background:#8e241f" title="Military ${fmt1(p.maint_military)}"></div>
              </div>
              <span class="num" style="text-align:right;color:var(--bad)"><strong>${fmt1(p.est_maintenance)}</strong></span>
            </div>
          </div>
          <div class="legend-row" style="margin-top:10px">
            <span>Capital <strong>${fmt1(p.capital_level)}</strong> (Waste ${fmt1(p.waste)})</span>
            <span>Stab Mult x${p.stab_mult.toFixed(2)}</span>
            <span>Depletion Overhead +${p.depletion_overhead_pct}%</span>
            <span>Stage: <strong>${esc(p.collapse_stage_label)}</strong></span>
          </div>
          <div style="margin-top:12px">
            ${meterHTML("Coin Purity", `${Math.round(p.coin_purity)}%`, p.coin_purity, healthTone(p.coin_purity, 82, 65), `Last Coin Net: ${fmtSigned(p.last_coin_net)}/yr`)}
          </div>
        </div>
      </div>

      <div class="grid-3" style="margin-bottom:16px">
        <div class="card stack-sm">
          <div class="card-title"><span>Ecological Base</span></div>
          ${meterHTML("Soil Fertility", `${fmt1(p.soil_fertility)} / 120`, (p.soil_fertility / 120) * 100, healthTone(p.soil_fertility, 65, 42))}
          ${meterHTML("Forests & Timber", `${fmt1(p.forests)} / 120`, (p.forests / 120) * 100, healthTone(p.forests, 50, 28))}
          ${meterHTML("Mine Reserves", `${fmt1(p.mine_reserves)} / 120`, (p.mine_reserves / 120) * 100, healthTone(p.mine_reserves, 45, 22))}
          ${meterHTML("Virgin Land Buffer", `${fmt1(p.virgin_land)} / 100`, p.virgin_land, healthTone(p.virgin_land, 30, 12))}
        </div>

        <div class="card stack-sm">
          <div class="card-title"><span>Demographics &amp; Order</span><span class="section-sub num">${fmt1(p.total_pop)}k total</span></div>
          ${popStackedBarHTML(p.smallholders, p.urban_free, p.slaves)}
          ${meterHTML("Stability", `${Math.round(p.stability)} / 100`, p.stability, healthTone(p.stability, 55, 35))}
          ${meterHTML("Slave Unrest", `${Math.round(p.slave_unrest)} / 100`, p.slave_unrest, inverseTone(p.slave_unrest, 35, 60))}
          <div class="legend-row">
            <span>Estates ${Math.round(p.estate_share_pct)}%</span>
            <span>Monetized ${Math.round(p.monetization_pct)}%</span>
            <span>Births +${fmt1(p.last_births_k)}k / Deaths -${fmt1(p.last_deaths_k)}k</span>
          </div>
        </div>

        <div class="card stack-sm">
          <div class="card-title"><span>Military &amp; Priesthood</span></div>
          ${meterHTML("Army vs Sustainable", `${fmtInt(p.standing_troops)} / ${fmtInt(p.sustainable_troops)}`, (p.standing_troops / Math.max(1, p.sustainable_troops)) * 100, p.standing_troops > p.sustainable_troops ? "warn" : "good", `Train ${Math.round(p.army_training)}`)}
          ${meterHTML("Priesthood Satisfaction", `${Math.round(p.priesthood_satisfaction)} / 100`, p.priesthood_satisfaction, healthTone(p.priesthood_satisfaction, 50, 30), esc(p.priesthood_name))}
          ${meterHTML("Temple Network", `${Math.round(p.temple_network)} / 100`, p.temple_network, "info", `Wealth ${Math.round(p.temple_wealth)}`)}
          <div class="legend-row">
            <span>Service: <strong>${p.service_term === "career" ? "25yr Career" : "4yr Short-Term"}</strong></span>
            <span>Vet +${p.veteran_bonus_pct}%</span>
            <span>Militia cap: ${fmtInt(p.militia_cap_province.MaxTroops)}</span>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="card-title"><span>Recent Chronicle Highlights</span><button class="btn btn-sm" data-tab="ledger">Full Chronicle &amp; Ledger</button></div>
        ${recentChron.length === 0 ? `<p class="section-sub">Your chronicle begins this year.</p>` : `
          <ul class="chronicle-list">
            ${recentChron.map((line) => `<li class="chronicle-item">${esc(line)}</li>`).join("")}
          </ul>
        `}
      </div>`;
  }

  // --- Tab 1: Interactive Province-Shaded SVG Map ---
  function renderMapTab(ui) {
    const nations = ui.nations || [];
    return `
      <div class="section-header">
        <div>
          <h2>Map of Kalyria — Province Control</h2>
          <div class="section-sub">All 31 provinces shaded by controlling realm. Hover for province intel; click any province or realm badge to inspect its Country Report.</div>
        </div>
      </div>
      <div class="map-hover-bar">
        <span id="map-hover-text">${esc(state.mapHoverText)}</span>
        <span class="pill info">Year ${ui.world_meta.year} • ${esc(ui.world_meta.climate_phase)}</span>
      </div>
      <div id="svg-map-container" class="map-frame">${state.mapSVG || "<p style='padding:28px'>Loading Kalyria map…</p>"}</div>
      <div class="map-legend-strip">
        ${nations.map((n) => `
          <button class="map-legend-btn" data-inspect-nation="${esc(n.id)}">
            <i class="swatch" style="background:${n.alive ? esc(n.color.fill) : "#8c857c"}"></i>
            <span>${esc(n.short_name)}${n.is_player ? " (You)" : ""}</span>
            <span class="pill ${n.alive ? "neutral" : "bad"} num">${n.alive ? `${n.provinces} prov` : "Collapsed"}</span>
          </button>
        `).join("")}
      </div>`;
  }

  // --- Tab 2: World Reports (All Countries with Visual Bars) ---
  function renderReportsTab(ui) {
    const nations = ui.nations || [];
    const maxPop = Math.max(100, ...nations.map((n) => n.total_pop));
    const maxArmy = Math.max(4000, ...nations.map((n) => n.standing_troops));
    const sel = nations.find((n) => n.id === state.selectedReportNation) || nations[0];

    return `
      <div class="section-header">
        <div>
          <h2>World Reports — All Realms of Kalyria</h2>
          <div class="section-sub">Compare surpluses, deficits, ecology, military strength, and faith across every civilization. Click any realm for its full dossier.</div>
        </div>
      </div>

      <div class="grid-auto" style="margin-bottom:18px">
        ${nations.map((n) => {
          const grainTone = n.grain_est_net >= 0 ? "good" : "bad";
          const surpTone = n.last_surplus >= 2 ? "good" : n.last_surplus >= 0 ? "warn" : "bad";
          return `
            <div class="nation-card ${sel && sel.id === n.id ? "selected" : ""}" data-select-report="${esc(n.id)}">
              <div class="nation-card-head">
                <div style="display:flex;align-items:center;gap:8px">
                  <i class="swatch" style="background:${n.alive ? esc(n.color.fill) : "#8c857c"}"></i>
                  <div>
                    <div style="font-family:var(--font-serif);font-weight:700;font-size:15px">${esc(n.short_name)}${n.is_player ? " (You)" : ""}</div>
                    <div class="section-sub">${n.provinces} prov • ${esc(n.collapse_label)}</div>
                  </div>
                </div>
                <div style="display:flex;gap:4px;flex-wrap:wrap;justify-content:flex-end">
                  ${!n.alive ? `<span class="pill bad">COLLAPSED</span>` : ""}
                  ${n.at_war ? `<span class="pill bad">WAR</span>` : ""}
                  ${n.is_allied ? `<span class="pill good">ALLY</span>` : ""}
                  ${n.has_trade ? `<span class="pill info">TRADE</span>` : ""}
                  ${n.truce_years > 0 ? `<span class="pill warn">TRUCE ${n.truce_years}y</span>` : ""}
                </div>
              </div>
              <div class="form-row" style="justify-content:space-between;font-size:12px">
                <span class="pill ${grainTone} num">Grain ${fmtSigned(n.grain_est_net, 1)}k</span>
                <span class="pill ${surpTone} num">Civic ${fmtSigned(n.last_surplus, 1)}</span>
                <span class="pill neutral num">Stab ${Math.round(n.stability)}</span>
              </div>
              ${meterHTML("Population", `${fmt1(n.total_pop)}k`, (n.total_pop / maxPop) * 100, "info")}
              ${meterHTML("Army", `${fmtInt(n.standing_troops)} (${n.fleet} ships)`, (n.standing_troops / maxArmy) * 100, "warn")}
              ${!n.is_player ? `
                <div>
                  <div class="meter-head"><span>Relations</span><span class="num"><strong>${fmtSigned(n.relation)}</strong></span></div>
                  ${bipolarRelHTML(n.relation)}
                </div>` : `<div class="section-sub">Your ruling civilization</div>`}
            </div>`;
        }).join("")}
      </div>

      ${sel ? renderCountryDossier(sel) : ""}`;
  }

  function renderCountryDossier(n) {
    const greerMax = Math.max(10, n.last_production, n.last_maintenance);
    return `
      <div class="card">
        <div class="section-header" style="margin-bottom:12px">
          <div>
            <h2 style="display:flex;align-items:center;gap:10px">
              <i class="swatch" style="width:16px;height:16px;background:${n.alive ? esc(n.color.fill) : "#8c857c"}"></i>
              ${esc(n.name)} ${n.is_player ? "(Your Realm)" : ""}
            </h2>
            <div class="section-sub">Capital: ${esc(n.capital)} • Currency: ${esc(n.currency_name)} • ${esc(n.region_desc)}</div>
          </div>
          <div class="form-row">
            ${!n.is_player && n.alive ? `<button class="btn btn-primary btn-sm" data-goto-dip="${esc(n.id)}">Open in Diplomacy →</button>` : ""}
          </div>
        </div>
        <p style="margin:0 0 14px;color:var(--ink-muted)">${esc(n.society_desc)}</p>

        <div class="grid-3">
          <div class="stack-sm">
            <h4>Economy &amp; Surpluses</h4>
            <div class="form-row">
              <span class="pill ${n.grain_est_net >= 0 ? "good" : "bad"} num">Grain Net ${fmtSigned(n.grain_est_net, 1)}k/yr</span>
              <span class="pill ${n.last_surplus >= 0 ? "good" : "bad"} num">Civic ${fmtSigned(n.last_surplus, 1)}</span>
            </div>
            ${meterHTML("Civic Output", fmt1(n.last_production), (n.last_production / greerMax) * 100, "good")}
            ${meterHTML("Maintenance", fmt1(n.last_maintenance), (n.last_maintenance / greerMax) * 100, n.last_maintenance > n.last_production ? "bad" : "warn")}
            ${meterHTML("Granaries", `${fmtInt(n.grain_stores)} / ${fmtInt(n.granary_capacity)}k`, (n.grain_stores / Math.max(1, n.granary_capacity)) * 100, healthTone(n.grain_stores, 40, 20))}
            <div class="section-sub">Treasury: <strong>${fmtInt(n.treasury)} ${esc(n.currency_name)}</strong> (${fmtSigned(n.last_coin_net)}/yr) • Stage: <strong>${esc(n.collapse_label)}</strong></div>
          </div>

          <div class="stack-sm">
            <h4>Ecology &amp; Society</h4>
            ${meterHTML("Soil Fertility", `${fmt1(n.soil_fertility)}/120`, (n.soil_fertility / 120) * 100, healthTone(n.soil_fertility, 65, 42))}
            ${meterHTML("Forests", `${fmt1(n.forests)}/120`, (n.forests / 120) * 100, healthTone(n.forests, 50, 28))}
            ${meterHTML("Mine Reserves", `${fmt1(n.mine_reserves)}/120`, (n.mine_reserves / 120) * 100, healthTone(n.mine_reserves, 45, 22))}
            ${meterHTML("Stability", `${Math.round(n.stability)}/100`, n.stability, healthTone(n.stability, 55, 35))}
            ${meterHTML("Slave Unrest", `${Math.round(n.slave_unrest)}/100`, n.slave_unrest, inverseTone(n.slave_unrest, 35, 60))}
            ${popStackedBarHTML(n.smallholders, n.urban_free, n.slaves)}
          </div>

          <div class="stack-sm">
            <h4>Military, Faith &amp; Provinces</h4>
            <div class="stat-mini-grid">
              <div class="stat-mini"><span>Standing Army</span><strong>${fmtInt(n.standing_troops)}</strong></div>
              <div class="stat-mini"><span>Warships</span><strong>${n.fleet}</strong></div>
              <div class="stat-mini"><span>Forts / Train</span><strong>${Math.round(n.fortifications)} / ${Math.round(n.army_training)}</strong></div>
            </div>
            <div class="section-sub">Doctrine: <strong>${esc(n.doctrine_name)}</strong></div>
            <div class="section-sub">Faith: <strong>${esc(n.faith_name)}</strong> (${esc(n.faith_relation)}) • ${esc(n.priesthood_name)}</div>
            ${meterHTML("Priesthood Sat.", `${Math.round(n.priesthood_satisfaction)}/100`, n.priesthood_satisfaction, healthTone(n.priesthood_satisfaction, 50, 30), `Inf ${Math.round(n.priesthood_influence)} | Temples ${Math.round(n.temple_network)}`)}
            <div class="section-sub">Controlled Provinces (${n.provinces}): <strong>${esc((n.province_names || []).join(", ") || "None")}</strong></div>
            ${n.wars_with?.length ? `<div class="callout bad">At war with: ${esc(n.wars_with.join(", "))}</div>` : ""}
            ${n.allies_with?.length ? `<div class="section-sub">Allied with: <strong>${esc(n.allies_with.join(", "))}</strong></div>` : ""}
            ${!n.is_player && n.has_captives ? `<div class="callout info">Captives: You hold ${fmtInt(n.player_holds_mil)} soldiers, ${fmt1(n.player_holds_civ)}k civ, ${n.player_holds_priests} priests • They hold ${fmtInt(n.target_holds_mil)} soldiers, ${fmt1(n.target_holds_civ)}k civ, ${n.target_holds_priests} priests</div>` : ""}
          </div>
        </div>
      </div>`;
  }

  // --- Tab 3: Domestic Policy, Food & Captives ---
  function renderDomesticTab(ui) {
    const p = ui.player;
    const pol = p.policy;
    const used = p.turn_actions_used || [];
    const agDone = used.includes("ag_invest");
    const festDone = used.includes("festival");

    const policySelect = (field, label, current, options) => {
      const curDesc = options.find((o) => o[0] === current)?.[2] || "";
      return `
        <div class="policy-box">
          <label for="pol-${field}">${label}</label>
          <select id="pol-${field}" class="select" data-policy-field="${field}">
            ${options.map(([val, txt]) => `<option value="${val}" ${val === current ? "selected" : ""}>${txt}</option>`).join("")}
          </select>
          <div class="policy-desc">${esc(curDesc)}</div>
        </div>`;
    };

    return `
      <div class="section-header">
        <div>
          <h2>Domestic Policy, Food &amp; Civic Stewardship</h2>
          <div class="section-sub">Estimated Grain Net: <strong style="color:${p.grain_est_net >= 0 ? "var(--good)" : "var(--bad)"}">${fmtSigned(p.grain_est_net, 1)}k/yr</strong> (Stores ${fmtInt(p.grain_stores)}/${fmtInt(p.granary_capacity)}k) • Treasury: <strong>${fmtInt(p.treasury)} ${esc(p.currency_name)}</strong></div>
        </div>
      </div>

      <div class="card" style="margin-bottom:16px">
        <div class="card-title"><span>State Policies</span><span class="section-sub">Changes take effect immediately for this year's resolution</span></div>
        <div class="policy-grid">
          ${policySelect("tax_level", "Tax Level", pol.tax_level, [
            ["low", "Low Taxes", "Boosts stability & protects smallholders; lower coin revenue."],
            ["moderate", "Moderate Taxes", "Balanced revenue and civic calm."],
            ["heavy", "Heavy Taxes", "More coin, but indebted farmers sell land to estates."],
            ["punitive", "Punitive Taxes", "Emergency coin; severe unrest, soil pressure, estate growth."],
          ])}
          ${policySelect("land_policy", "Land & Agriculture", pol.land_policy, [
            ["favor_smallholders", "Favor Smallholders", "Protects free farmers, citizen levies, and topsoil."],
            ["balanced", "Balanced", "Small farms and aristocratic estates coexist."],
            ["favor_estates", "Favor Large Estates", "Higher short-term grain & tax; faster soil erosion & slave growth."],
            ["fallow_restoration", "Fallow & Soil Restoration", "-12% grain this year; strongly restores soil fertility & eases forest drain."],
          ])}
          ${policySelect("capital_stance", "Civic Infrastructure Stance", pol.capital_stance, [
            ["expand", "Expand Infrastructure", "Invest surplus in roads, canals & cities (raises future maintenance)."],
            ["maintain", "Maintain Steady State", "Repair existing capital without overreaching."],
            ["retrench", "Voluntary Retrenchment", "Gracefully shed excess complexity to slash maintenance & avoid collapse."],
          ])}
          ${policySelect("slavery_policy", "Slavery Policy", pol.slavery_policy, [
            ["expand_slavery", "Expand Slavery", "Boosts estate labor; raises slave unrest & drags invention."],
            ["status_quo", "Status Quo", "Maintain traditional laws."],
            ["restrict_manumit", "Restrict & Manumit", "Enables freeing eligible slaves into citizens; lowers unrest & aids tech."],
          ])}
          ${policySelect("coin_policy", "Coinage Standard", pol.coin_policy, [
            ["sound_coin", "Sound Coinage", "Preserves trade & mercenary trust; gradually restores purity."],
            ["mild_debase", "Mild Debasement", "+18% emergency coin; lowers purity by 4%."],
            ["heavy_debase", "Heavy Debasement", "+36% emergency coin; lowers purity by 9%, hurts trade & mercs."],
          ])}
          ${policySelect("captive_policy", "Captive Disposition Policy", pol.captive_policy, [
            ["enslave", "Enslave on Capture", "No camp upkeep; swells Slaves & causes 4 yrs of foreign slave restiveness."],
            ["hold_prisoners", "Hold as Prisoners", "Costs coin & grain upkeep; avoids slave unrest & keeps captives for ransom/freeing."],
          ])}
        </div>
      </div>

      <div class="grid-2" style="margin-bottom:16px">
        <div class="card stack-sm">
          <div class="card-title"><span>Grain Market &amp; Civic Investments</span></div>
          <div class="form-row">
            <label for="buy-grain-amt"><strong>Buy Grain (k):</strong></label>
            <input id="buy-grain-amt" class="input input-num" type="number" min="1" max="200" step="5" value="25" />
            <button class="btn btn-primary btn-sm" id="btn-buy-grain">Buy (${p.grain_price_k.toFixed(2)} ${esc(p.currency_name)}/k)</button>
            <button class="btn btn-sm" data-quick-grain="20">+20k</button>
            <button class="btn btn-sm" data-quick-grain="40">+40k</button>
          </div>
          <hr style="border:none;border-top:1px solid var(--border);margin:6px 0" />
          <div class="form-row" style="justify-content:space-between">
            <div>
              <strong>Invest in Farmlands &amp; Irrigation</strong>
              <div class="section-sub">50 coin, 2 timber → +6 soil &amp; farm plots (1/yr)</div>
            </div>
            <button class="btn btn-good btn-sm" data-dom-action="ag_invest" ${agDone ? "disabled" : ""}>${agDone ? "Done This Year" : "Invest"}</button>
          </div>
          <div class="form-row" style="justify-content:space-between">
            <div>
              <strong>Hold Civic Festivals &amp; Relief</strong>
              <div class="section-sub">55 coin, 12k grain → +8 Stability, −4 Unrest (1/yr)</div>
            </div>
            <button class="btn btn-good btn-sm" data-dom-action="festival" ${festDone ? "disabled" : ""}>${festDone ? "Done This Year" : "Hold Festival"}</button>
          </div>
        </div>

        <div class="card stack-sm">
          <div class="card-title"><span>War Captives, Prisoner Camps &amp; Foreign Slaves</span></div>
          <div class="stat-mini-grid">
            <div class="stat-mini"><span>Held Prisoners</span><strong>${fmtInt(p.held_mil_prisoners)} mil / ${fmt1(p.held_civ_prisoners_k)}k civ</strong></div>
            <div class="stat-mini"><span>Camp Upkeep/yr</span><strong>${fmtInt(p.prisoner_coin_upkeep)} coin / ${fmt1(p.prisoner_grain_upkeep)}k</strong></div>
            <div class="stat-mini"><span>Foreign Slaves</span><strong>${fmt1(p.foreign_slaves_k)}k (${fmt1(p.restive_slaves_k)}k restive)</strong></div>
          </div>
          <div class="section-sub">Captured enemies must be held 2+ yrs as prisoners or 3+ yrs as slaves before freeing into citizens (adds assimilation unrest).</div>
          <div class="form-row">
            <button class="btn btn-sm" data-dom-action="enslave_prisoners" ${(p.held_mil_prisoners === 0 && p.held_civ_prisoners_k < 0.01) ? "disabled" : ""}>Enslave Held Prisoners</button>
            <button class="btn btn-sm" data-dom-action="free_prisoners" ${(p.elig_mil_prisoners === 0 && p.elig_civ_prisoners_k < 0.01) ? "disabled" : ""}>Free Eligible Prisoners (${fmtInt(p.elig_mil_prisoners)} / ${fmt1(p.elig_civ_prisoners_k)}k)</button>
            <button class="btn btn-sm" data-dom-action="manumit_slaves" ${p.elig_slaves_free_k < 0.01 ? "disabled" : ""}>Manumit Foreign Slaves (${fmt1(p.elig_slaves_free_k)}k)</button>
          </div>
        </div>
      </div>`;
  }

  // --- Tab 4: Technology & Patronage ---
  function renderTechTab(ui) {
    const p = ui.player;
    const t = p.tech;
    const costs = state.catalogs?.patronage_costs || { none: 0, modest: 16, generous: 38 };
    const fields = [
      ["agronomy", "Agronomy", t.agronomy, t.agronomy_progress, "Plows, crop rotation & irrigation — boosts harvests and soil recovery."],
      ["mechanics", "Mechanics & Craft", t.mechanics, t.mechanics_progress, "Watermills, cranes, siegecraft & metallurgy — boosts craft and cuts maintenance."],
      ["civic", "Civic & Finance", t.civic, t.civic_progress, "Surveying, granaries, coinage & roads — raises monetization and lowers complexity drag."],
      ["philosophy", "Philosophy & Medicine", t.philosophy, t.philosophy_progress, "Clinics, sanitation & navigation — softens plagues and boosts scholarship."],
      ["none", "Pause Research", null, null, "Halt state-directed scholarship."],
    ];

    return `
      <div class="section-header">
        <div>
          <h2>Technology &amp; Invention Patronage</h2>
          <div class="section-sub">Treasury: <strong>${fmtInt(p.treasury)} ${esc(p.currency_name)}</strong> • Slave-Economy Drag: <strong style="color:${p.slave_tech_drag_pct > 15 ? "var(--bad)" : "var(--ink)"}">${p.slave_tech_drag_pct > 0 ? `-${p.slave_tech_drag_pct}%` : "0%"}</strong></div>
        </div>
      </div>

      ${p.rel_tech_note ? `<div class="callout ${p.rel_tech_mult < 1 ? "warn" : "good"}" style="margin-bottom:14px">${esc(p.rel_tech_note)} (Current focus speed multiplier: x${p.rel_tech_mult.toFixed(2)})</div>` : ""}

      <div class="grid-2" style="margin-bottom:16px">
        <div class="card stack-sm">
          <div class="card-title"><span>Research Progress &amp; Focus</span></div>
          ${fields.filter((f) => f[2] !== null).map(([id, name, lv, prog, desc]) => `
            <div style="padding:8px 10px;border-radius:6px;background:${t.focus === id ? "#fff7e3" : "var(--surface-alt)"};border:1px solid ${t.focus === id ? "var(--gold)" : "var(--border)"}">
              <div class="form-row" style="justify-content:space-between;margin-bottom:4px">
                <strong>${esc(name)} — Lv.${lv}</strong>
                <button class="btn btn-sm ${t.focus === id ? "btn-gold" : ""}" data-tech-focus="${id}">${t.focus === id ? "Active Focus" : "Set Focus"}</button>
              </div>
              ${meterHTML("Progress", `${Math.round(prog)}%`, prog, "info")}
              <div class="section-sub" style="margin-top:4px">${esc(desc)}</div>
            </div>
          `).join("")}
          <div class="form-row" style="justify-content:flex-end">
            <button class="btn btn-sm ${t.focus === "none" ? "btn-gold" : ""}" data-tech-focus="none">${t.focus === "none" ? "Research Paused" : "Pause Research"}</button>
          </div>
        </div>

        <div class="card stack-sm">
          <div class="card-title"><span>Patronage Level</span></div>
          ${[
            ["none", "None", costs.none, "Only tiny organic drift; 0 coin/yr."],
            ["modest", "Modest", costs.modest, "Steady classical scholarship with minimal social friction."],
            ["generous", "Generous", costs.generous, "Fastest progress; may provoke estate/labor friction in slave-heavy societies."],
          ].map(([id, label, cost, desc]) => `
            <div class="setup-choice-card ${p.policy.tech_patronage === id ? "selected" : ""}" data-tech-patronage="${id}">
              <div class="nation-card-head">
                <strong>${label} Patronage</strong>
                <span class="pill neutral num">${Math.round(cost)} coin/yr</span>
              </div>
              <div class="section-sub">${desc}</div>
            </div>
          `).join("")}
        </div>
      </div>`;
  }

  // --- Tab 5: Military, Fleet, Campaigns & Reform ---
  function renderMilitaryTab(ui) {
    const p = ui.player;
    const used = p.turn_actions_used || [];
    const drillDone = used.includes("drill");
    const fortDone = used.includes("fortify");
    const aliveOthers = (ui.nations || []).filter((n) => !n.is_player && n.alive);
    const campTarget = aliveOthers.find((n) => n.id === state.campaignTarget) || aliveOthers[0];
    const doctrines = (state.catalogs?.doctrines || []).filter((d) => d.id !== p.doctrine_id);
    const deputies = state.catalogs?.deputy_pool || [];
    const generals = state.catalogs?.general_pool || [];

    const needsSea = campTarget && (campTarget.route_needs_sea || campTarget.route_kind === "sea" || campTarget.route_kind === "land/coast" || state.campaignObjective === "naval_raid");
    if (campTarget && !campTarget.is_direct_neighbor && campTarget.transit_options?.length) {
      if (!campTarget.transit_options.some((t) => t.transit_id === state.campaignTransit)) {
        state.campaignTransit = campTarget.transit_options[0].transit_id;
      }
    } else {
      state.campaignTransit = "";
    }

    return `
      <div class="section-header">
        <div>
          <h2>Military, Fleet, Campaigns &amp; Doctrine</h2>
          <div class="section-sub">Doctrine: <strong>${esc(p.doctrine_name)}</strong> ${p.reform_target_name ? `• Reforming → ${esc(p.reform_target_name)} (${p.reform_years_left}y left)` : ""}</div>
        </div>
      </div>

      ${p.militia_threat_obj && !p.militia_raised ? `
        <div class="callout warn" style="margin-bottom:14px">
          <div class="form-row" style="justify-content:space-between">
            <div>
              <strong>Emergency Home Militia Available!</strong> Incoming invasion (${esc(p.militia_threat_obj)}).
              Max levy: <strong>${fmtInt(p.militia_threat_obj === "besiege_capital" ? p.militia_cap_capital.MaxTroops : p.militia_cap_province.MaxTroops)}</strong> (1-year defense).
            </div>
            <div class="form-row">
              <input id="mil-militia-amt" class="input input-num" type="number" min="200" max="${p.militia_threat_obj === "besiege_capital" ? p.militia_cap_capital.MaxTroops : p.militia_cap_province.MaxTroops}" value="${p.militia_threat_obj === "besiege_capital" ? p.militia_cap_capital.MaxTroops : p.militia_cap_province.MaxTroops}" />
              <button class="btn btn-gold btn-sm" id="btn-raise-militia">Raise Home Militia</button>
            </div>
          </div>
        </div>` : ""}

      <div class="grid-2" style="margin-bottom:16px">
        <div class="card stack-sm">
          <div class="card-title"><span>Forces, Recruitment &amp; Readiness</span></div>
          ${meterHTML("Standing Army vs Max Pool", `${fmtInt(p.standing_troops)} / ${fmtInt(p.max_levy_pool)}`, (p.standing_troops / Math.max(1, p.max_levy_pool)) * 100, "info", `Home: ${fmtInt(p.home_troops)} | Deployed: ${fmtInt(p.deployed_troops)}`)}
          ${meterHTML("Army Training", `${Math.round(p.army_training)} / 100`, p.army_training, healthTone(p.army_training, 65, 45), `Vet Bonus +${p.veteran_bonus_pct}% (Avg ${fmt1(p.avg_service_years)} yrs)`)}
          ${meterHTML("Fortifications", `${Math.round(p.fortifications)} / 100`, p.fortifications, healthTone(p.fortifications, 45, 25), `Fleet: ${p.fleet} ships (${p.home_fleet} at home)`)}
          <div class="section-sub">
            Recruit 1,000 from civilians: <strong>${fmt1(p.recruit_coin_per_1k)} coin &amp; ${fmt1(p.recruit_grain_per_1k)}k grain</strong> • Upkeep: ${fmt1(p.upkeep_coin_per_1k)} coin &amp; ${fmt1(p.upkeep_grain_per_1k)}k/1,000/yr
          </div>

          <div class="form-row" style="margin-top:6px">
            <input id="mil-recruit-amt" class="input input-num" type="number" min="100" step="500" value="1000" />
            <button class="btn btn-primary btn-sm" id="btn-recruit">Recruit Troops</button>
            <button class="btn btn-sm" id="btn-disband">Disband Troops</button>
          </div>
          <div class="form-row">
            <input id="mil-ships-amt" class="input input-num" type="number" min="1" max="50" value="3" />
            <button class="btn btn-sm" id="btn-build-ships" ${!p.is_coastal ? "disabled" : ""}>Build Warships (16 coin, 0.55 timber ea)</button>
          </div>
          <div class="form-row">
            <button class="btn btn-good btn-sm" data-mil-action="drill" ${drillDone ? "disabled" : ""}>${drillDone ? "Drilled This Year" : "Drill Army (35 coin, 1/yr)"}</button>
            <button class="btn btn-good btn-sm" data-mil-action="fortify" ${fortDone ? "disabled" : ""}>${fortDone ? "Fortified This Year" : "Strengthen Forts (45 coin, 1/yr)"}</button>
          </div>

          <hr style="border:none;border-top:1px solid var(--border);margin:6px 0" />
          <div class="form-row" style="justify-content:space-between">
            <div>
              <strong>Service Term:</strong> ${p.service_term === "career" ? "Career (25-yr professional)" : "Short-Term (4-yr levy)"}
              <div class="section-sub">Cohorts: ${fmtInt(p.short_term_troops)} short-term, ${fmtInt(p.career_troops)} career</div>
            </div>
            <div class="form-row">
              <button class="btn btn-sm ${p.service_term === "short_term" ? "btn-gold" : ""}" data-service-term="short_term">4-Yr Levy</button>
              <button class="btn btn-sm ${p.service_term === "career" ? "btn-gold" : ""}" data-service-term="career">25-Yr Career</button>
            </div>
          </div>
        </div>

        <div class="card stack-sm">
          <div class="card-title"><span>Launch Military Campaign</span><span class="section-sub">Home troops available: ${fmtInt(p.home_troops)}</span></div>
          ${aliveOthers.length === 0 ? `<p class="section-sub">No living rival realms remain.</p>` : `
            <div class="policy-box">
              <label for="camp-target">Target Realm</label>
              <select id="camp-target" class="select">
                ${aliveOthers.map((n) => `<option value="${esc(n.id)}" ${campTarget && n.id === campTarget.id ? "selected" : ""}>${esc(n.short_name)} — ${esc(n.route_desc)} | Army ~${fmtInt(n.standing_troops)}${n.at_war ? " [AT WAR]" : ""}${n.truce_years > 0 ? ` [TRUCE ${n.truce_years}y]` : ""}</option>`).join("")}
              </select>
              ${campTarget && !campTarget.is_direct_neighbor && campTarget.transit_options?.length ? `
                <label for="camp-transit" style="margin-top:6px">Transit Route (Crosses Third Realm)</label>
                <select id="camp-transit" class="select">
                  ${campTarget.transit_options.map((tr) => `<option value="${esc(tr.transit_id)}" ${tr.transit_id === state.campaignTransit ? "selected" : ""}>Cross ${esc(tr.transit_name)} (${esc(tr.route)}, ${esc(tr.terrain)}) — ${tr.will_allow ? "Will Allow" : "Will Deny"} (${esc(tr.reason)})</option>`).join("")}
                </select>` : ""}
              <label for="camp-objective" style="margin-top:6px">Campaign Objective</label>
              <select id="camp-objective" class="select">
                <option value="raid" ${state.campaignObjective === "raid" ? "selected" : ""}>Border Raid (plunder coin, grain, captives &amp; temples)</option>
                <option value="conquer_border" ${state.campaignObjective === "conquer_border" ? "selected" : ""}>Conquer Border Province (annex territory on map)</option>
                <option value="besiege_capital" ${state.campaignObjective === "besiege_capital" ? "selected" : ""}>Besiege Capital (humble rival &amp; extract tribute)</option>
                <option value="naval_raid" ${state.campaignObjective === "naval_raid" ? "selected" : ""}>Coastal / Naval Raid (strike harbors &amp; coastal temples)</option>
              </select>
              <div class="form-row" style="margin-top:8px">
                <div>
                  <label for="camp-troops" style="display:block;font-size:12px">Troops (1,000–${fmtInt(p.home_troops)})</label>
                  <input id="camp-troops" class="input input-num" type="number" min="1000" max="${Math.max(1000, p.home_troops)}" step="500" value="${Math.min(state.campaignTroops, Math.max(1000, p.home_troops))}" />
                </div>
                ${needsSea ? `
                  <div>
                    <label for="camp-fleet" style="display:block;font-size:12px">Warships (0–${p.home_fleet}; sea needs ≥8)</label>
                    <input id="camp-fleet" class="input input-num" type="number" min="0" max="${p.home_fleet}" value="${Math.min(state.campaignFleet, p.home_fleet)}" />
                  </div>` : ""}
              </div>
              <label class="checkbox-row" style="margin-top:8px">
                <input type="checkbox" id="camp-ruler" ${state.campaignRuler ? "checked" : ""} />
                <span>March personally with army (command Round 1; ${esc(p.deputy.title)} ${esc(p.deputy.name)} governs if away next year)</span>
              </label>
              <div class="form-row" style="margin-top:10px">
                <button class="btn btn-primary" id="btn-launch-campaign">Dispatch Campaign</button>
                ${campTarget && !campTarget.is_direct_neighbor ? `<button class="btn btn-danger btn-sm" id="btn-force-campaign" title="Force passage if transit realm denies">Force Transit Passage</button>` : ""}
              </div>
            </div>
          `}
        </div>
      </div>

      <div class="grid-2" style="margin-bottom:16px">
        <div class="card stack-sm">
          <div class="card-title"><span>Active &amp; Incoming Campaigns</span></div>
          ${(p.my_campaigns || []).length === 0 ? `<p class="section-sub">No active offensive campaigns.</p>` : p.my_campaigns.map((cp) => `
            <div class="form-row" style="justify-content:space-between;padding:8px 10px;background:var(--surface-alt);border-radius:6px;border:1px solid var(--border)">
              <div>
                <strong>${esc(cp.id)}: vs ${esc(cp.defender_name)}</strong> (${esc(cp.objective_label)})
                <div class="section-sub">${fmtInt(cp.troops_committed)} troops • Progress ${Math.round(cp.progress)}% • ${cp.ruler_present ? "Ruler leading" : `Gen. ${esc(cp.general_name)}`}</div>
              </div>
              <button class="btn btn-sm" data-recall-camp="${esc(cp.id)}">Recall</button>
            </div>
          `).join("")}
          ${(p.incoming_campaigns || []).length > 0 ? `
            <div class="callout bad">
              <strong>Incoming Enemy Campaigns:</strong>
              ${p.incoming_campaigns.map((cp) => `<div>• ${esc(cp.attacker_name)}: ${fmtInt(cp.troops_committed)} troops (${esc(cp.objective_label)}, ${Math.round(cp.progress)}% progress)</div>`).join("")}
            </div>` : ""}
        </div>

        <div class="card stack-sm">
          <div class="card-title"><span>Officers &amp; Military Doctrine Reform</span></div>
          <div class="section-sub">
            General: <strong>${esc(p.general.name)}</strong> (${esc(p.general.trait)}, Skill ${p.general.competence}/10, W:${p.general.battles_won}/L:${p.general.battles_lost})<br />
            Deputy: <strong>${esc(p.deputy.title)} ${esc(p.deputy.name)}</strong> (${esc(p.deputy.personality)}, Skill ${p.deputy.competence}/10)
          </div>
          <div class="form-row">
            <select id="sel-general" class="select" style="flex:1">
              ${generals.map((g, i) => `<option value="${i}">${esc(g.Name)} — ${esc(g.RoleTrait)} (Skill ${g.Competence}/10)</option>`).join("")}
            </select>
            <button class="btn btn-sm" id="btn-appoint-gen">Commission General (35 coin)</button>
          </div>
          <div class="form-row">
            <select id="sel-deputy" class="select" style="flex:1">
              ${deputies.map((d, i) => `<option value="${i}">${esc(d.Name)} — ${esc(d.RoleTrait)} (Skill ${d.Competence}/10)</option>`).join("")}
            </select>
            <button class="btn btn-sm" id="btn-appoint-dep">Appoint Deputy (30 coin)</button>
          </div>
          <div class="form-row">
            <select id="sel-reform" class="select" style="flex:1">
              ${doctrines.map((d) => `<option value="${esc(d.id)}">${esc(d.name)} — ${d.reform_years}y, ${Math.round(d.reform_cost_coin)} coin</option>`).join("")}
            </select>
            <button class="btn btn-sm" id="btn-start-reform">Begin Reform</button>
          </div>
        </div>
      </div>`;
  }

  // --- Tab 6: Diplomacy, Covert Ops & Prisoner/Priest Exchange ---
  function renderDiplomacyTab(ui) {
    const p = ui.player;
    const others = (ui.nations || []).filter((n) => !n.is_player);
    const t = others.find((n) => n.id === state.selectedDipNation) || others[0];

    return `
      <div class="section-header">
        <div>
          <h2>Diplomacy, Covert Ops &amp; Prisoner / Priest Ransoms</h2>
          <div class="section-sub">Treasury: <strong>${fmtInt(p.treasury)} ${esc(p.currency_name)}</strong></div>
        </div>
      </div>

      <div class="grid-2" style="grid-template-columns: 310px minmax(0, 1fr)">
        <div class="stack-sm">
          ${others.map((n) => `
            <div class="nation-card ${t && t.id === n.id ? "selected" : ""}" data-select-dip="${esc(n.id)}" style="padding:10px 12px;gap:6px">
              <div class="nation-card-head">
                <span style="display:flex;align-items:center;gap:7px;font-weight:700">
                  <i class="swatch" style="background:${n.alive ? esc(n.color.fill) : "#8c857c"}"></i>
                  ${esc(n.short_name)}
                </span>
                <span class="num" style="font-size:12.5px;font-weight:700;color:${n.relation >= 20 ? "var(--good)" : n.relation <= -20 ? "var(--bad)" : "var(--ink-muted)"}">${fmtSigned(n.relation)}</span>
              </div>
              <div class="form-row" style="gap:4px">
                ${!n.alive ? `<span class="pill bad">COLLAPSED</span>` : ""}
                ${n.at_war ? `<span class="pill bad">WAR</span>` : ""}
                ${n.truce_years > 0 ? `<span class="pill warn">TRUCE ${n.truce_years}y</span>` : ""}
                ${n.has_trade ? `<span class="pill info">TRADE</span>` : ""}
                ${n.is_allied ? `<span class="pill good">ALLY</span>` : ""}
                ${n.target_holds_priests > 0 ? `<span class="pill bad">HOLDS ${n.target_holds_priests} PRIESTS</span>` : ""}
                ${n.player_holds_priests > 0 ? `<span class="pill warn">YOU HOLD ${n.player_holds_priests} PRIESTS</span>` : ""}
              </div>
              <div class="section-sub">${n.provinces} prov • Army ${fmtInt(n.standing_troops)} • ${esc(n.collapse_label)}</div>
            </div>
          `).join("")}
        </div>

        <div class="stack">
          ${!t ? `<div class="card"><p>Select a realm.</p></div>` : !t.alive ? `
            <div class="card"><h3>${esc(t.name)}</h3><p class="section-sub">This civilization has collapsed and no longer maintains envoys.</p></div>
          ` : `
            <div class="card stack-sm">
              <div class="nation-card-head">
                <div>
                  <h3 style="display:flex;align-items:center;gap:8px">
                    <i class="swatch" style="background:${esc(t.color.fill)}"></i>${esc(t.name)}
                  </h3>
                  <div class="section-sub">${esc(t.capital)} • ${esc(t.doctrine_name)} • Faith: ${esc(t.faith_short_name)} (${esc(t.faith_relation)}) • Route: ${esc(t.route_desc)}</div>
                </div>
                <button class="btn btn-sm" data-inspect-nation="${esc(t.id)}">Full Country Report</button>
              </div>
              <div>
                <div class="meter-head"><span>Diplomatic Relations</span><span class="num"><strong>${fmtSigned(t.relation)} / 100</strong></span></div>
                ${bipolarRelHTML(t.relation)}
              </div>
              <div class="stat-mini-grid">
                <div class="stat-mini"><span>Army / Train</span><strong>${fmtInt(t.standing_troops)} (${Math.round(t.army_training)})</strong></div>
                <div class="stat-mini"><span>Fleet / Forts</span><strong>${t.fleet} ships / ${Math.round(t.fortifications)}</strong></div>
                <div class="stat-mini"><span>Stability / Stage</span><strong>${Math.round(t.stability)} • ${esc(t.collapse_label)}</strong></div>
              </div>

              ${t.at_war && t.peace_eval ? `
                <div class="callout ${t.peace_eval.Score >= 0 ? "good" : "warn"}">
                  <strong>AT WAR — White Peace Outlook: ${t.peace_eval.Score >= 0 ? "Favorable" : "Resistant"}</strong>
                  (Score ${fmtSigned(t.peace_eval.Score, 1)}; need ≥ 0${t.peace_eval.Reasons?.length ? ` — ${esc(t.peace_eval.Reasons.join(", "))}` : ""})
                </div>
                <div class="form-row">
                  <button class="btn btn-sm" data-dip-action="gift" ${t.gift_used ? "disabled" : ""}>Appeasement Gifts (40 coin)</button>
                  <button class="btn btn-good btn-sm" data-dip-action="peace">Sue for White Peace</button>
                  <button class="btn btn-gold btn-sm" data-dip-action="peace_indemnity">Offer Peace + Indemnity (${Math.round(Math.max(60, t.peace_eval.RequiredIndemnity))} coin)</button>
                  ${t.peace_eval.WhiteScore >= 12 ? `<button class="btn btn-primary btn-sm" data-dip-action="peace_demand">Demand Victor's Peace</button>` : ""}
                </div>
              ` : `
                <div class="form-row">
                  <button class="btn btn-sm" data-dip-action="gift" ${t.gift_used ? "disabled" : ""}>${t.gift_used ? "Gifts Sent This Yr" : "Send Gifts (40 coin)"}</button>
                  ${!t.has_trade ? `<button class="btn btn-good btn-sm" data-dip-action="trade">Propose Trade Pact</button>` : `<span class="pill info">Trade Pact Active</span>`}
                  ${!t.is_allied ? `<button class="btn btn-good btn-sm" data-dip-action="alliance">Propose Alliance (Rel ≥ 35)</button>` : `<span class="pill good">Allied</span>`}
                  <button class="btn btn-danger btn-sm" data-dip-action="declare_war" ${t.truce_years > 0 ? "disabled" : ""}>${t.truce_years > 0 ? `Truce (${t.truce_years}y)` : "Declare War"}</button>
                </div>
              `}
            </div>

            ${t.has_captives ? `
              <div class="card stack-sm">
                <div class="card-title">
                  <span>Prisoner &amp; Priest Exchange / Ransom</span>
                  <span class="section-sub">${t.exchange_used ? "Negotiated this year" : "1 proposal/yr"}</span>
                </div>
                <div class="callout ${t.target_holds_priests > 0 ? "bad" : "info"}">
                  <strong>You hold:</strong> ${fmtInt(t.player_holds_mil)} soldiers, ${fmt1(t.player_holds_civ)}k civ, <strong>${t.player_holds_priests} priests</strong><br />
                  <strong>${esc(t.short_name)} holds:</strong> ${fmtInt(t.target_holds_mil)} soldiers, ${fmt1(t.target_holds_civ)}k civ, <strong>${t.target_holds_priests} of your priests</strong>
                </div>
                <div class="stack-sm">
                  ${(t.prisoner_modes || []).filter((m) => m.possible).map((m) => {
                    const summary = [];
                    if (m.ransom_coin > 0) summary.push(`+${Math.round(m.ransom_coin)} coin`);
                    if (m.player_pays_coin > 0) summary.push(`-${Math.round(m.player_pays_coin)} coin`);
                    if (m.mil_to_player > 0 || m.mil_to_target > 0) summary.push(`soldiers +${fmtInt(m.mil_to_player)} / -${fmtInt(m.mil_to_target)}`);
                    if (m.civ_to_player > 0 || m.civ_to_target > 0) summary.push(`civ +${fmt1(m.civ_to_player)}k / -${fmt1(m.civ_to_target)}k`);
                    if (m.priests_to_player > 0 || m.priests_to_target > 0) summary.push(`priests +${m.priests_to_player} / -${m.priests_to_target}`);
                    return `
                      <div class="form-row" style="justify-content:space-between;padding:8px 10px;background:var(--surface-alt);border-radius:6px;border:1px solid var(--border)">
                        <div>
                          <strong>${esc(m.name)}</strong>
                          <span class="pill ${m.accepted ? "good" : "bad"}">${m.accepted ? "Will Accept" : "Likely Refused"}</span>
                          <div class="section-sub">${esc(summary.join(" • "))} — ${esc(m.desc)}</div>
                        </div>
                        <button class="btn btn-sm ${m.id === "ransom_priests_from_them" ? "btn-gold" : "btn-primary"}" data-prisoner-mode="${esc(m.id)}" ${t.exchange_used ? "disabled" : ""}>Propose</button>
                      </div>`;
                  }).join("")}
                </div>
              </div>` : ""}

            <div class="card stack-sm">
              <div class="card-title">
                <span>Covert Operations &amp; Sabotage</span>
                <span class="section-sub">${t.covert_used ? "Agents already active here this year" : "Risk of exposure &amp; diplomatic blow-back"}</span>
              </div>
              ${(t.third_parties || []).length > 0 ? `
                <div class="form-row">
                  <label for="covert-third"><strong>Undermine Alliance Target:</strong></label>
                  <select id="covert-third" class="select">
                    ${t.third_parties.map((tp) => `<option value="${esc(tp.nation_id)}">${esc(tp.nation_name)} (${esc(tp.tie_label)}, Rel ${fmtSigned(tp.mutual_rel)})</option>`).join("")}
                  </select>
                </div>` : ""}
              <div class="stack-sm">
                ${(t.covert_ops || []).map((op) => `
                  <div class="form-row" style="justify-content:space-between;padding:8px 10px;background:var(--surface-alt);border-radius:6px;border:1px solid var(--border)">
                    <div style="flex:1">
                      <strong>${esc(op.name)}</strong> <span class="pill neutral num">${Math.round(op.cost)} coin</span>
                      <span class="pill ${op.success_pct >= 55 ? "good" : "warn"} num">Success ${op.success_pct}%</span>
                      <span class="pill bad num">Exposure ${op.detect_success_pct}% / ${op.detect_fail_pct}%</span>
                      <div class="section-sub">${esc(op.desc)}${!op.available ? ` (${esc(op.unavailable_note)})` : ""}</div>
                    </div>
                    <button class="btn btn-sm" data-covert-op="${esc(op.id)}" ${(!op.available || t.covert_used) ? "disabled" : ""}>Launch</button>
                  </div>
                `).join("")}
              </div>
            </div>
          `}
        </div>
      </div>`;
  }

  // --- Tab 7: Religion, Temples & Priesthood ---
  function renderReligionTab(ui) {
    const p = ui.player;
    const used = p.turn_actions_used || [];
    const donDone = used.includes("temple_donate");
    const projDone = used.includes("temple_project");
    const riteDone = p.rites_held_this_year || used.includes("sacred_rites");
    const missDone = used.includes("missionary");
    const adoptable = (p.faith_shares || []).filter((f) => f.adoptable);
    const faithPalette = ["#c99738", "#3b82a6", "#bf4d3b", "#4d8c5b", "#7c5c8e", "#9e3f6e"];

    return `
      <div class="section-header">
        <div>
          <h2>Religion, Temples &amp; Priesthood</h2>
          <div class="section-sub">State Faith: <strong>${esc(p.state_religion_name)}</strong> (${p.monotheistic ? "Monotheistic" : "Polytheistic"}; ${p.intolerant ? "Intolerant of rival faiths" : "Tolerant"})</div>
        </div>
      </div>

      ${p.captive_priests_total > 0 ? `
        <div class="callout bad" style="margin-bottom:14px">
          <strong>CAPTIVE PRIESTS ABROAD (${p.captive_priests_total}):</strong> Held by ${(p.captive_priests_holders || []).map((h) => `${h.nation_name} (${h.count})`).join(", ")}.
          Your priesthood loses Satisfaction &amp; Stability every year until you ransom them back!
          <button class="btn btn-sm btn-danger" style="margin-left:10px" data-goto-dip="${esc(p.captive_priests_holders[0]?.nation_id || "")}">Go Ransom Priests →</button>
        </div>` : ""}

      ${p.pending_request ? `
        <div class="callout ${p.pending_request.accepted ? "good" : "warn"}" style="margin-bottom:14px">
          <div class="form-row" style="justify-content:space-between">
            <div>
              <strong>${p.pending_request.accepted ? "ACTIVE SACRED MANDATE" : "PENDING PRIESTHOOD APPEAL"} (${p.pending_request.years_left} yr left): ${esc(p.pending_request.title)}</strong>
              <div>${esc(p.pending_request.description)}</div>
            </div>
            ${!p.pending_request.accepted ? `
              <div class="form-row">
                <button class="btn btn-good btn-sm" data-rel-req="accept">Accept</button>
                <button class="btn btn-danger btn-sm" data-rel-req="decline">Decline</button>
              </div>` : ""}
          </div>
        </div>` : ""}

      <div class="grid-2" style="margin-bottom:16px">
        <div class="card stack-sm">
          <div class="card-title"><span>${esc(p.priesthood_name)}</span></div>
          <p style="margin:0;color:var(--ink-muted)">${esc(p.state_religion_desc)}</p>
          ${meterHTML("Priesthood Satisfaction", `${Math.round(p.priesthood_satisfaction)} / 100`, p.priesthood_satisfaction, healthTone(p.priesthood_satisfaction, 50, 30))}
          ${meterHTML("Priesthood Influence", `${Math.round(p.priesthood_influence)} / 100`, p.priesthood_influence, "info")}
          ${meterHTML("Temple Network", `${Math.round(p.temple_network)} / 100`, p.temple_network, "good", `Temple Wealth: ${Math.round(p.temple_wealth)} (+${fmt1(p.last_popular_offerings)}/yr offerings)`)}
          <div class="section-sub">Battle Fervor: ${p.battle_fervor_pct}% • Seasonal/Plague Belief: ${p.seasonal_belief_pct}% • Scholars: ${esc(p.scholar_relation)}</div>

          <h4 style="margin-top:8px">Religious Composition of Realm</h4>
          <div class="stacked-bar">
            ${(p.faith_shares || []).map((f, i) => `<div class="stacked-seg" style="width:${f.share_pct}%;background:${faithPalette[i % faithPalette.length]}" title="${esc(f.name)} ${f.share_pct}%"></div>`).join("")}
          </div>
          <div class="legend-row">
            ${(p.faith_shares || []).map((f, i) => `<span class="legend-item"><i class="legend-dot" style="background:${faithPalette[i % faithPalette.length]}"></i>${esc(f.short_name)} ${f.share_pct}%${f.is_state ? " ★" : ""}</span>`).join("")}
          </div>
        </div>

        <div class="card stack-sm">
          <div class="card-title"><span>Religious Policy &amp; Sacred Actions</span></div>
          <div class="policy-box">
            <label for="rel-policy">State Religious Policy</label>
            <select id="rel-policy" class="select">
              <option value="patronize" ${p.religious_policy === "patronize" ? "selected" : ""}>Patronize Temples (${Math.round(p.patronize_cost)} coin/yr stipend) — boosts Satisfaction, Influence &amp; conversion</option>
              <option value="balanced" ${p.religious_policy === "balanced" ? "selected" : ""}>Balanced Stewardship (0 coin/yr) — respectful distance</option>
              <option value="restrain" ${p.religious_policy === "restrain" ? "selected" : ""}>Restrain Priesthood (0 coin/yr) — curbs influence &amp; medicine opposition; angers priests</option>
            </select>
          </div>

          <div class="form-row" style="justify-content:space-between;padding:8px 0;border-bottom:1px solid var(--border)">
            <div><strong>Donate to Temples</strong><div class="section-sub">35 coin → +10 Satisfaction, +3 Stability (1/yr)</div></div>
            <button class="btn btn-good btn-sm" data-rel-action="donate" ${donDone ? "disabled" : ""}>${donDone ? "Done" : "Donate"}</button>
          </div>
          <div class="form-row" style="justify-content:space-between;padding:8px 0;border-bottom:1px solid var(--border)">
            <div><strong>Sponsor Grand Temple Project</strong><div class="section-sub">85 coin, 3 timber → +10 Temples, +12 Sat, +4 Stab, +2 Cap (1/yr)</div></div>
            <button class="btn btn-good btn-sm" data-rel-action="project" ${projDone ? "disabled" : ""}>${projDone ? "Done" : "Sponsor"}</button>
          </div>
          <div class="form-row" style="justify-content:space-between;padding:8px 0;border-bottom:1px solid var(--border)">
            <div><strong>Perform Sacred Rites &amp; Sacrifices</strong><div class="section-sub">25 coin, 6k grain → battle fervor &amp; seasonal calm (1/yr)</div></div>
            <button class="btn btn-gold btn-sm" data-rel-action="rites" ${riteDone ? "disabled" : ""}>${riteDone ? "Held" : "Hold Rites"}</button>
          </div>
          <div class="form-row" style="justify-content:space-between;padding:8px 0">
            <div><strong>Sponsor Missionary Effort</strong><div class="section-sub">45 coin → slowly convert minorities to ${esc(p.state_religion_short)} (1/yr)</div></div>
            <button class="btn btn-sm" data-rel-action="missionary" ${missDone ? "disabled" : ""}>${missDone ? "Done" : "Sponsor"}</button>
          </div>

          ${adoptable.length > 0 ? `
            <div class="callout warn" style="margin-top:8px">
              <strong>Adopt New State Religion (Major Upheaval!):</strong>
              <div class="form-row" style="margin-top:6px">
                ${adoptable.map((f) => `<button class="btn btn-danger btn-sm" data-rel-adopt="${esc(f.religion_id)}">Adopt ${esc(f.short_name)} (${f.share_pct}%)</button>`).join("")}
              </div>
            </div>` : ""}
        </div>
      </div>`;
  }

  // --- Tab 8: Chronicle & Detailed Ledger ---
  function renderLedgerTab(ui) {
    const p = ui.player;
    const chron = (ui.chronicle || []).slice().reverse();
    return `
      <div class="section-header">
        <div>
          <h2>Detailed Realm Ledger &amp; Historical Chronicle</h2>
          <div class="section-sub">${esc(p.name)} — Year ${ui.world_meta.year}</div>
        </div>
      </div>
      <div class="grid-2" style="margin-bottom:16px">
        <div class="card">
          <div class="card-title"><span>Economic &amp; Demographic Breakdown</span></div>
          <table class="data-table">
            <tbody>
              <tr><th>Smallholders / Urban / Slaves</th><td class="num">${fmt1(p.smallholders)}k / ${fmt1(p.urban_free)}k / ${fmt1(p.slaves)}k (${fmt1(p.slave_ratio_pct)}%)</td></tr>
              <tr><th>Last Year Vital Stats</th><td class="num">Births +${fmt1(p.last_births_k)}k | Deaths -${fmt1(p.last_deaths_k)}k | Assim. Unrest ${fmt1(p.assimilation_unrest)}</td></tr>
              <tr><th>Grain Harvest / Trade+Sea</th><td class="num">+${fmt1(p.grain_harvest)}k / +${fmt1(p.grain_trade_sea)}k (Pacts +${fmt1(p.grain_trade_pacts)}k, Sea +${fmt1(p.grain_fisheries)}k)</td></tr>
              <tr><th>Grain Consumption</th><td class="num">Pop -${fmt1(p.grain_pop_need)}k | Army -${fmt1(p.grain_army_need)}k | Prisoners -${fmt1(p.grain_pris_need)}k</td></tr>
              <tr><th>Civic Output Drivers</th><td class="num">Agr ${fmt1(p.out_agrarian)} | Craft ${fmt1(p.out_craft)} | Cap ${fmt1(p.out_capital)} | Trade ${fmt1(p.out_trade)}</td></tr>
              <tr><th>Maintenance Drivers</th><td class="num">Base ${fmt1(p.maint_base)} | Complex ${fmt1(p.maint_complexity)} | Mil ${fmt1(p.maint_military)} (+${p.depletion_overhead_pct}% depl.)</td></tr>
              <tr><th>Last Year Mustering</th><td class="num">${fmtInt(p.last_short_term_muster)} short-term mustered | ${fmtInt(p.last_career_retired)} career retired</td></tr>
              <tr><th>Home Militia Capacity</th><td class="num">Prov max ${fmtInt(p.militia_cap_province.MaxTroops)} / Cap max ${fmtInt(p.militia_cap_capital.MaxTroops)} (${Math.round(p.militia_cap_province.MaxPopFraction * 100)}% cap)</td></tr>
            </tbody>
          </table>
        </div>
        <div class="card">
          <div class="card-title"><span>Historical Chronicle (${chron.length} entries)</span></div>
          <div style="max-height:420px;overflow-y:auto">
            ${chron.length === 0 ? `<p class="section-sub">No chronicle entries recorded yet.</p>` : `
              <ul class="chronicle-list">
                ${chron.map((c) => `<li class="chronicle-item">${esc(c)}</li>`).join("")}
              </ul>`}
          </div>
        </div>
      </div>`;
  }

  // --- Field Camp View (when Ruler is away on campaign) ---
  function renderFieldCampView(ui) {
    const p = ui.player;
    const camp = p.ruler_campaign;
    return `
      <div class="focus-container stack">
        <div class="card">
          <div class="card-title"><span>Field Camp Orders — Year ${ui.world_meta.year}</span><span class="pill warn">Away From Capital</span></div>
          ${(ui.deputy_report || []).length > 0 ? `
            <div class="callout info" style="margin-bottom:14px">
              <strong>Report from ${esc(p.deputy.title)} ${esc(p.deputy.name)} in ${esc(p.capital)}:</strong>
              ${ui.deputy_report.map((l) => `<div>${esc(l)}</div>`).join("")}
            </div>` : ""}
          ${camp ? `
            <p>Active Campaign <strong>${esc(camp.id)}</strong>: ${fmtInt(camp.troops_committed)} troops vs <strong>${esc(camp.defender_name)}</strong> (${esc(camp.objective_label)}, progress ${Math.round(camp.progress)}%).</p>
            <div class="form-row">
              <button class="btn btn-primary" data-field-camp="stay">Stay with Army &amp; Press Campaign (Command Round 1)</button>
              <button class="btn btn-gold" data-field-camp="ride_home">Ride Home to ${esc(p.capital)} (Leave to Gen. ${esc(camp.general_name)})</button>
              <button class="btn btn-danger" data-field-camp="recall">Recall Entire Campaign Home</button>
            </div>
          ` : `
            <p>You are riding back toward ${esc(p.capital)}. Your deputy manages domestic affairs this year.</p>
            <button class="btn btn-primary" data-field-camp="continue_return">Continue March Home &amp; Advance Year →</button>
          `}
        </div>
      </div>`;
  }

  // --- Mid-Year Interactive Prompt View ---
  function renderPromptView(ui) {
    const pr = ui.pending_prompt;
    if (!pr) return "";
    return `
      <div class="focus-container stack">
        ${(pr.alerts || []).map((a) => `<div class="callout bad"><strong>${esc(a)}</strong></div>`).join("")}
        ${(pr.briefing || []).map((b) => `<div class="callout info">${esc(b)}</div>`).join("")}

        <div class="card stack">
          <div class="card-title">
            <span style="font-size:20px">${esc(pr.title)}</span>
            <span class="pill warn">Decision Required</span>
          </div>
          ${pr.description ? `<p style="margin:0;font-size:15px">${esc(pr.description)}</p>` : ""}

          ${pr.kind === "transit" ? `
            <div class="form-row">
              <button class="btn btn-good" data-prompt-bool="true">Grant Military Passage</button>
              <button class="btn btn-danger" data-prompt-bool="false">Deny Passage</button>
            </div>
          ` : pr.kind === "militia" ? `
            <div class="callout warn">${esc(pr.militia_summary)}</div>
            <div class="form-row">
              <label for="prompt-militia-val"><strong>Militia Troops to Raise (0 or 200–${fmtInt(pr.militia_max)}):</strong></label>
              <input id="prompt-militia-val" class="input input-num" type="number" min="0" max="${pr.militia_max}" step="100" value="${esc(state.militiaInput)}" />
              <button class="btn btn-gold" id="btn-prompt-militia-submit">Raise Selected</button>
              <button class="btn btn-primary" data-prompt-int="${pr.militia_max}">Raise Max (${fmtInt(pr.militia_max)})</button>
              <button class="btn" data-prompt-int="0">Do Not Call Militia</button>
            </div>
          ` : pr.kind === "visit" ? `
            ${pr.distant_warning ? `<div class="callout warn">${esc(pr.distant_warning)}</div>` : ""}
            <div class="form-row">
              <button class="btn btn-primary" data-prompt-bool="true">Ride Out to Visit Battlefield (Command from Round 2)</button>
              <button class="btn" data-prompt-bool="false">Remain in Capital (General Commands)</button>
            </div>
          ` : pr.kind === "post_visit" ? `
            <div class="form-row">
              <button class="btn btn-primary" data-prompt-bool="true">Stay in Field with Army</button>
              <button class="btn btn-good" data-prompt-bool="false">Begin Journey Home to Capital</button>
            </div>
          ` : pr.kind === "tactic" ? renderBattleTacticPrompt(pr) : ""}
        </div>
      </div>`;
  }

  function renderBattleTacticPrompt(pr) {
    const me = pr.me;
    const foe = pr.enemy;
    const maxTroops = Math.max(1000, me.Troops, foe.Troops);
    const prev = (pr.prev_reports || []).slice(-1)[0];
    return `
      ${prev ? `<div class="callout info"><strong>Previous Round:</strong> ${esc(prev.Narrative)}</div>` : ""}
      <div class="grid-2">
        <div class="policy-box">
          <strong>YOUR HOST — ${esc(me.Name)}</strong>
          ${meterHTML("Troops", `${fmtInt(me.Troops)}${me.MilitiaTroops > 0 ? ` (${fmtInt(me.RegularTroops)} reg + ${fmtInt(me.MilitiaTroops)} mil)` : ""}`, (me.Troops / maxTroops) * 100, "good")}
          ${meterHTML("Morale", `${Math.round(me.Morale)}`, me.Morale, healthTone(me.Morale, 60, 40))}
          ${meterHTML("Training", `${Math.round(me.Training)}`, me.Training, "info", `Doctrine: ${esc(me.DoctrineID)}${me.Fortifications > 0 ? ` | Forts ${Math.round(me.Fortifications)}` : ""}`)}
        </div>
        <div class="policy-box">
          <strong>ENEMY HOST — ${esc(foe.Name)}</strong>
          ${meterHTML("Troops", `${fmtInt(foe.Troops)}${foe.MilitiaTroops > 0 ? ` (${fmtInt(foe.RegularTroops)} reg + ${fmtInt(foe.MilitiaTroops)} mil)` : ""}`, (foe.Troops / maxTroops) * 100, "bad")}
          ${meterHTML("Morale", `${Math.round(foe.Morale)}`, foe.Morale, healthTone(foe.Morale, 60, 40))}
          ${meterHTML("Training", `${Math.round(foe.Training)}`, foe.Training, "warn", `Doctrine: ${esc(foe.DoctrineID)}${foe.Fortifications > 0 ? ` | Forts ${Math.round(foe.Fortifications)}` : ""}`)}
        </div>
      </div>
      ${pr.is_militia_force ? `<div class="callout warn">Militia-led host: skilled formations (Heavy Line, Shield Wall, Flanking, Feigned Retreat) are unavailable.</div>` : ""}
      <div class="callout info">
        <strong>${esc(pr.advice_header)}</strong><br />"${esc(pr.advice_text)}"
      </div>
      <div class="tactics-grid">
        ${(pr.tactics || []).map((t) => `
          <button class="tactic-btn ${t.advised ? "advised" : ""}" data-prompt-tactic="${esc(t.id)}">
            <div class="nation-card-head">
              <strong>${esc(t.name)}</strong>
              ${t.advised ? `<span class="pill info">General Advises</span>` : ""}
            </div>
            <div style="font-size:13px">${esc(t.desc)}</div>
            ${t.hint ? `<div class="section-sub">${esc(t.hint)}</div>` : ""}
          </button>
        `).join("")}
      </div>`;
  }

  // --- Year Consequences Summary View ---
  function renderSummaryView(ui) {
    const s = ui.last_summary;
    if (!s) return "";
    const pID = ui.world_meta.player_id;
    const playerBattles = (s.battle_results || []).filter((b) => b.AttackerID === pID || b.DefenderID === pID);

    const toneForNote = (line) => {
      if (/CRISIS|DECLINE|CATABOLIC|FAMINE|PLAGUE|UPRISING|EMPTY|DISCORD|CAPTIVE PRIESTS|SURPRISE|WAR DECLARED/.test(line)) return "bad";
      if (/PRIESTHOOD APPEAL|SACRED MANDATE|TEMPLE RAIDED|Priest-scholar/.test(line)) return "warn";
      if (/HONORED|CONQUERED|LIBERATED|FULFILLED|PASSED/.test(line)) return "good";
      return "";
    };

    return `
      <div class="focus-container stack">
        <div class="card">
          <div class="section-header">
            <div>
              <h2>Chronicle of Year ${s.year} — Consequences</h2>
              ${s.climate_announcement ? `<div class="callout info" style="margin-top:8px">${esc(s.climate_announcement)}</div>` : ""}
            </div>
            <button class="btn btn-primary" id="btn-summary-continue">Continue to Year ${ui.world_meta.year} →</button>
          </div>

          ${(s.deputy_report || []).length > 0 ? `
            <div class="stack-sm" style="margin-bottom:14px">
              <h4>Deputy's Capital Report</h4>
              <ul class="chronicle-list">${s.deputy_report.map((l) => `<li class="chronicle-item">${esc(l)}</li>`).join("")}</ul>
            </div>` : ""}

          ${playerBattles.length > 0 ? `
            <div class="stack-sm" style="margin-bottom:14px">
              <h4>Battle Reports</h4>
              ${playerBattles.map((br) => `
                <div class="policy-box">
                  <strong>${br.IsMeetingEngagement ? "Meeting Engagement" : br.AttackerID === pID ? "Offensive Battle" : "Home Defense"} (${esc(br.Terrain.toUpperCase())})</strong>
                  ${br.ModifiersSummary ? `<div class="section-sub">${esc(br.ModifiersSummary)}</div>` : ""}
                  ${br.NavalReport ? `<div class="callout info">${esc(br.NavalReport)}</div>` : ""}
                  ${(br.RoundReports || []).map((r) => `<div style="font-size:13px">• ${esc(r.Narrative)}</div>`).join("")}
                  <div class="callout warn" style="margin-top:4px"><strong>${esc(br.Summary)}</strong></div>
                </div>
              `).join("")}
            </div>` : ""}

          ${(s.battle_notes || []).length > 0 ? `
            <div class="stack-sm" style="margin-bottom:14px">
              <h4>Campaign Outcomes</h4>
              <ul class="chronicle-list">${s.battle_notes.map((l) => `<li class="chronicle-item ${toneForNote(l)}">${esc(l)}</li>`).join("")}</ul>
            </div>` : ""}

          ${(s.player_notes || []).length > 0 ? `
            <div class="stack-sm" style="margin-bottom:14px">
              <h4>Realm Developments</h4>
              <ul class="chronicle-list">${s.player_notes.map((l) => `<li class="chronicle-item ${toneForNote(l)}">${esc(l)}</li>`).join("")}</ul>
            </div>` : ""}

          ${(s.world_news || []).length > 0 ? `
            <div class="stack-sm" style="margin-bottom:16px">
              <h4>News From Across Kalyria</h4>
              <ul class="chronicle-list">${s.world_news.slice(0, 10).map((l) => `<li class="chronicle-item">${esc(l)}</li>`).join("")}</ul>
            </div>` : ""}

          <div class="form-row" style="justify-content:flex-end">
            <button class="btn btn-primary" id="btn-summary-continue-bottom">Continue to Year ${ui.world_meta.year} →</button>
          </div>
        </div>
      </div>`;
  }

  // --- Endgame Chronicle ---
  function renderGameOverView(ui) {
    const p = ui.player;
    return `
      <div class="focus-container">
        <div class="card stack">
          <h2>End of the Chronicle — Year ${ui.world_meta.year}</h2>
          <p>${p.alive
            ? `${esc(p.name)} endured through the classical age with ${p.provinces} provinces, ${fmt1(p.total_pop)}k population, and ${Math.round(p.prestige)} prestige (${esc(p.collapse_stage_label)}).`
            : `${esc(p.name)} has fallen into history.`}</p>
          <div class="form-row">
            ${p.alive ? `<button class="btn btn-gold" id="btn-endless">Continue in Endless Mode →</button>` : ""}
            <button class="btn btn-primary" id="btn-gameover-title">Return to Title Screen</button>
          </div>
        </div>
      </div>`;
  }

  // --- Save / Load Modal ---
  function renderModal() {
    const mr = document.getElementById("modal-root");
    if (!state.modal || !state.ui) {
      mr.innerHTML = "";
      return;
    }
    const p = state.ui.player;
    const defName = p ? `${p.id}_yr${state.ui.world_meta.year}.json` : "kalyria_save.json";
    const saves = state.ui.save_files || [];

    mr.innerHTML = `
      <div class="modal-backdrop" id="modal-backdrop">
        <div class="modal-box stack">
          <div class="card-title">
            <span>${state.modal === "save" ? "Save Chronicle" : "Load Saved Chronicle"}</span>
            <button class="btn btn-sm" id="btn-close-modal">✕</button>
          </div>
          ${state.modal === "save" ? `
            <div class="form-row">
              <input id="save-filename" class="input" style="flex:1" value="${esc(defName)}" />
              <button class="btn btn-primary" id="btn-confirm-save">Save</button>
            </div>
            <div class="section-sub">Saved into the local saves directory as deterministic JSON.</div>
          ` : `
            ${saves.length === 0 ? `<p class="section-sub">No saved chronicles found.</p>` : `
              <div class="stack-sm" style="max-height:320px;overflow-y:auto">
                ${saves.map((f) => `
                  <div class="form-row" style="justify-content:space-between;padding:7px 10px;background:var(--surface-alt);border-radius:6px">
                    <strong>${esc(f)}</strong>
                    <button class="btn btn-primary btn-sm" data-modal-load="${esc(f)}">Load</button>
                  </div>
                `).join("")}
              </div>
            `}
          `}
        </div>
      </div>`;

    document.getElementById("btn-close-modal")?.addEventListener("click", () => { state.modal = null; renderModal(); });
    document.getElementById("modal-backdrop")?.addEventListener("click", (e) => {
      if (e.target.id === "modal-backdrop") { state.modal = null; renderModal(); }
    });
    document.getElementById("btn-confirm-save")?.addEventListener("click", () => {
      const fname = document.getElementById("save-filename").value;
      state.modal = null;
      api("POST", "/api/save-game", { filename: fname });
    });
    document.querySelectorAll("[data-modal-load]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const fname = btn.getAttribute("data-modal-load");
        state.modal = null;
        state.tab = "snapshot";
        api("POST", "/api/load-game", { filename: fname });
      });
    });
  }

  // --- Event Binding for Active Game ---
  function bindAppEvents() {
    document.getElementById("btn-open-save")?.addEventListener("click", () => { state.modal = "save"; renderModal(); });
    document.getElementById("btn-open-load")?.addEventListener("click", () => { state.modal = "load"; renderModal(); });
    document.getElementById("btn-return-title")?.addEventListener("click", () => { api("POST", "/api/title"); });
    document.getElementById("btn-end-year")?.addEventListener("click", () => { api("POST", "/api/end-year"); });
    document.getElementById("btn-dismiss-fb")?.addEventListener("click", () => { state.ui.feedback = null; render(); });

    document.querySelectorAll("[data-tab]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.tab = btn.getAttribute("data-tab");
        render();
        window.scrollTo(0, 0);
      });
    });
    document.querySelectorAll("[data-inspect-nation]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.selectedReportNation = btn.getAttribute("data-inspect-nation");
        state.tab = "reports";
        render();
      });
    });
    document.querySelectorAll("[data-select-report]").forEach((el) => {
      el.addEventListener("click", () => {
        state.selectedReportNation = el.getAttribute("data-select-report");
        render();
      });
    });
    document.querySelectorAll("[data-goto-dip]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const id = btn.getAttribute("data-goto-dip");
        if (id) state.selectedDipNation = id;
        state.tab = "diplomacy";
        render();
      });
    });

    // Domestic
    document.querySelectorAll("[data-policy-field]").forEach((sel) => {
      sel.addEventListener("change", () => {
        api("POST", "/api/domestic/policy", { field: sel.getAttribute("data-policy-field"), value: sel.value });
      });
    });
    document.getElementById("btn-buy-grain")?.addEventListener("click", () => {
      const amt = parseFloat(document.getElementById("buy-grain-amt").value);
      if (amt > 0) api("POST", "/api/domestic/buy-grain", { amount_k: amt });
    });
    document.querySelectorAll("[data-quick-grain]").forEach((btn) => {
      btn.addEventListener("click", () => {
        api("POST", "/api/domestic/buy-grain", { amount_k: parseFloat(btn.getAttribute("data-quick-grain")) });
      });
    });
    document.querySelectorAll("[data-dom-action]").forEach((btn) => {
      btn.addEventListener("click", () => {
        api("POST", "/api/domestic/action", { action: btn.getAttribute("data-dom-action") });
      });
    });

    // Tech
    document.querySelectorAll("[data-tech-focus]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/tech", { focus: btn.getAttribute("data-tech-focus") }));
    });
    document.querySelectorAll("[data-tech-patronage]").forEach((el) => {
      el.addEventListener("click", () => api("POST", "/api/tech", { patronage: el.getAttribute("data-tech-patronage") }));
    });

    // Military
    document.getElementById("btn-recruit")?.addEventListener("click", () => {
      const n = parseInt(document.getElementById("mil-recruit-amt").value, 10);
      if (n > 0) api("POST", "/api/military/action", { action: "recruit", amount: n });
    });
    document.getElementById("btn-disband")?.addEventListener("click", () => {
      const n = parseInt(document.getElementById("mil-recruit-amt").value, 10);
      if (n > 0) api("POST", "/api/military/action", { action: "disband", amount: n });
    });
    document.getElementById("btn-build-ships")?.addEventListener("click", () => {
      const n = parseInt(document.getElementById("mil-ships-amt").value, 10);
      if (n > 0) api("POST", "/api/military/action", { action: "build_ships", amount: n });
    });
    document.querySelectorAll("[data-mil-action]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/military/action", { action: btn.getAttribute("data-mil-action") }));
    });
    document.querySelectorAll("[data-service-term]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/military/action", { action: "service_term", value: btn.getAttribute("data-service-term") }));
    });
    document.getElementById("btn-raise-militia")?.addEventListener("click", () => {
      const n = parseInt(document.getElementById("mil-militia-amt").value, 10);
      api("POST", "/api/military/action", { action: "raise_militia", amount: n, value: state.ui.player.militia_threat_obj });
    });
    document.getElementById("camp-target")?.addEventListener("change", (e) => { state.campaignTarget = e.target.value; render(); });
    document.getElementById("camp-transit")?.addEventListener("change", (e) => { state.campaignTransit = e.target.value; });
    document.getElementById("camp-objective")?.addEventListener("change", (e) => { state.campaignObjective = e.target.value; render(); });
    document.getElementById("camp-troops")?.addEventListener("input", (e) => { state.campaignTroops = parseInt(e.target.value, 10) || 1000; });
    document.getElementById("camp-fleet")?.addEventListener("input", (e) => { state.campaignFleet = parseInt(e.target.value, 10) || 0; });
    document.getElementById("camp-ruler")?.addEventListener("change", (e) => { state.campaignRuler = e.target.checked; });

    const dispatchCamp = (forceTransit) => {
      const troops = parseInt(document.getElementById("camp-troops")?.value || "1000", 10);
      const fleet = parseInt(document.getElementById("camp-fleet")?.value || "0", 10);
      const transit = document.getElementById("camp-transit")?.value || "";
      api("POST", "/api/military/campaign", {
        target_id: state.campaignTarget,
        objective: state.campaignObjective,
        troops,
        fleet,
        ruler_leads: Boolean(document.getElementById("camp-ruler")?.checked),
        transit_id: transit,
        force_transit: forceTransit,
      });
    };
    document.getElementById("btn-launch-campaign")?.addEventListener("click", () => dispatchCamp(false));
    document.getElementById("btn-force-campaign")?.addEventListener("click", () => dispatchCamp(true));
    document.querySelectorAll("[data-recall-camp]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/military/action", { action: "recall_campaign", value: btn.getAttribute("data-recall-camp") }));
    });
    document.getElementById("btn-appoint-gen")?.addEventListener("click", () => {
      api("POST", "/api/military/action", { action: "appoint_general", amount: parseInt(document.getElementById("sel-general").value, 10) });
    });
    document.getElementById("btn-appoint-dep")?.addEventListener("click", () => {
      api("POST", "/api/military/action", { action: "appoint_deputy", amount: parseInt(document.getElementById("sel-deputy").value, 10) });
    });
    document.getElementById("btn-start-reform")?.addEventListener("click", () => {
      api("POST", "/api/military/action", { action: "reform", value: document.getElementById("sel-reform").value });
    });

    // Diplomacy, Covert & Prisoners
    document.querySelectorAll("[data-select-dip]").forEach((el) => {
      el.addEventListener("click", () => { state.selectedDipNation = el.getAttribute("data-select-dip"); render(); });
    });
    document.querySelectorAll("[data-dip-action]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/diplomacy/action", { target_id: state.selectedDipNation, action: btn.getAttribute("data-dip-action") }));
    });
    document.querySelectorAll("[data-covert-op]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const opID = btn.getAttribute("data-covert-op");
        const thirdID = opID === "undermine_alliance" ? (document.getElementById("covert-third")?.value || "") : "";
        api("POST", "/api/diplomacy/covert", { target_id: state.selectedDipNation, op_id: opID, third_party_id: thirdID });
      });
    });
    document.querySelectorAll("[data-prisoner-mode]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/diplomacy/prisoners", { target_id: state.selectedDipNation, mode_id: btn.getAttribute("data-prisoner-mode") }));
    });

    // Religion
    document.getElementById("rel-policy")?.addEventListener("change", (e) => {
      api("POST", "/api/religion/action", { action: "policy", value: e.target.value });
    });
    document.querySelectorAll("[data-rel-req]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/religion/action", { action: "answer_request", accept: btn.getAttribute("data-rel-req") === "accept" }));
    });
    document.querySelectorAll("[data-rel-action]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/religion/action", { action: btn.getAttribute("data-rel-action") }));
    });
    document.querySelectorAll("[data-rel-adopt]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/religion/action", { action: "adopt", value: btn.getAttribute("data-rel-adopt") }));
    });

    // Field camp, prompts, summary, gameover
    document.querySelectorAll("[data-field-camp]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/field-camp", { choice: btn.getAttribute("data-field-camp") }));
    });
    document.querySelectorAll("[data-prompt-bool]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/prompt/respond", { bool_val: btn.getAttribute("data-prompt-bool") === "true" }));
    });
    document.querySelectorAll("[data-prompt-int]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/prompt/respond", { int_val: parseInt(btn.getAttribute("data-prompt-int"), 10) }));
    });
    document.getElementById("btn-prompt-militia-submit")?.addEventListener("click", () => {
      const n = parseInt(document.getElementById("prompt-militia-val").value, 10) || 0;
      api("POST", "/api/prompt/respond", { int_val: n });
    });
    document.querySelectorAll("[data-prompt-tactic]").forEach((btn) => {
      btn.addEventListener("click", () => api("POST", "/api/prompt/respond", { string_val: btn.getAttribute("data-prompt-tactic") }));
    });
    document.getElementById("btn-summary-continue")?.addEventListener("click", () => api("POST", "/api/summary/continue"));
    document.getElementById("btn-summary-continue-bottom")?.addEventListener("click", () => api("POST", "/api/summary/continue"));
    document.getElementById("btn-endless")?.addEventListener("click", () => api("POST", "/api/endless"));
    document.getElementById("btn-gameover-title")?.addEventListener("click", () => api("POST", "/api/title"));
  }

  // Boot
  api("GET", "/api/state?catalogs=1");
})();
