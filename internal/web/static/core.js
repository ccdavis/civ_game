/* Kalyria web interface — core: state, server calls, rendering, keyboard and the map. */
window.K = (() => {
  function noCamp() {
    return { target: "", transit: "", objective: "", troops: 0, fleet: 0, leads: false };
  }
  const state = {
    ui: null,
    game: "", // id of the game being played, "" on the title
    catalogs: null,
    door: null, // null (council hall) | steward | scholars | marshal | envoys | temple
    sub: null, // sub-screen inside a door
    envoy: null, // realm id shown in the envoys' audience
    overlay: null, // null | overview | chronicle | menu | games | save | help
    overlayParent: null, // "menu" when a dialog was opened from the menu, so that going back returns there
    armed: null, // key of a two-step button waiting for its second press
    chapter: 0, // page of the year-end chronicle
    briefAll: false,
    games: [], // the player's saved games, as last heard from the server
    login: { view: "form", token: "" }, // form | sent | confirm
    setup: { view: "title", nation: "orestia", doctrine: "" },
    camp: noCamp(),
    counsel: null, // the general's advice on the current plan of campaign, fetched from the engine
    form: {}, // values of text inputs, kept across re-renders
    mapSVG: "",
    mapVer: "",
    startMapSVG: "",
    mapOpen: false, // small windows only: the map shown full-screen on request
    mapCaption: "",
    caption: "", // resting text under the map
    mapClick: null, // what clicking a realm on the map does on the current screen
    busy: false,
    // Turning-of-the-year hemicycle sundial interlude & immediate battle aftermath dispatches.
    sundial: null,
    dispatches: [],
    seasonReached: -1,
    pendingSundialAfterDispatches: null,
    toasts: [],
    prefs: {
      sundial: (() => { try { return localStorage.getItem("kalyria_sundial") !== "off"; } catch (_) { return true; } })(),
    },
  };

  const screens = {}; // filled in by the other files
  const actions = {};

  // ---------- Formatting ----------
  const esc = (v) => String(v ?? "")
    .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
  const int = (n) => Math.round(Number(n || 0)).toLocaleString("en-US");
  const kilo = (n) => {
    const v = Number(n || 0);
    return v >= 999.5 ? `${(v / 1000).toFixed(2)}M` : `${int(v)}k`;
  };
  const signed = (n) => {
    const v = Math.round(Number(n || 0));
    return (v > 0 ? "+" : v < 0 ? "−" : "") + Math.abs(v).toLocaleString("en-US");
  };
  const list = (names) => {
    const a = names.filter(Boolean);
    if (a.length <= 1) return a[0] || "";
    return `${a.slice(0, -1).join(", ")} and ${a[a.length - 1]}`;
  };
  const cap = (s) => (s ? s.charAt(0).toUpperCase() + s.slice(1) : "");
  const aOrAn = (s) => {
    const t = String(s || "").trim();
    if (!t) return "";
    return `${/^[aeiou]/i.test(t) ? "an" : "a"} ${t}`;
  };

  // Words for quantities: the interface prefers a word to a number wherever the word is enough.
  const pick = (v, steps, last) => {
    for (const [min, word] of steps) if (v >= min) return word;
    return last;
  };
  const words = {
    granary: (stores, capK) => pick(stores / Math.max(1, capK), [[0.9, "full"], [0.6, "well stocked"], [0.3, "half full"], [0.1, "low"]], "nearly empty"),
    order: (v) => pick(v, [[75, "content"], [55, "steady"], [40, "restless"], [25, "angry"]], "close to revolt"),
    unrest: (v) => pick(v, [[60, "close to rising"], [45, "dangerous"], [30, "simmering"]], "quiet"),
    drill: (v) => pick(v, [[85, "elite"], [70, "well drilled"], [55, "trained"], [40, "green"]], "raw"),
    forts: (v) => pick(v, [[80, "formidable"], [60, "strong"], [40, "adequate"], [20, "weak"]], "crumbling"),
    relation: (v) => pick(v, [[60, "devoted friends"], [30, "friendly"], [10, "cordial"], [-9, "neutral"], [-29, "cool"], [-59, "hostile"]], "bitter enemies"),
    soil: (v) => pick(v, [[90, "rich"], [75, "good"], [60, "fair"]], "thin"),
    works: (v) => pick(v, [[85, "vast"], [65, "extensive"], [45, "moderate"]], "modest"),
    mood: (v) => pick(v, [[70, "content"], [50, "watchful"], [30, "displeased"]], "angry"),
    sway: (v) => pick(v, [[75, "commanding"], [55, "strong"], [35, "moderate"]], "slight"),
    purity: (v) => pick(v, [[90, "sound"], [75, "clipped"], [60, "debased"]], "nearly worthless"),
    loyalty: (v) => pick(v, [[82, "devoted"], [64, "loyal"], [46, "steady"], [30, "wavering"]], "disloyal"),
  };

  const terrainWords = {
    plain: "open plain", pass: "mountain passes", hills: "hill country", river: "river crossings",
    coastal: "coast", siege: "city walls", sea: "open sea",
  };

  // ---------- Building blocks ----------
  function keys() {
    let n = 0;
    return () => (n < 9 ? String(++n) : "");
  }

  let uidCount = 0;
  const uid = () => `k${++uidCount}`;

  // One row of a menu. Only the short label is the button; the explanation beside it is plain
  // text tied to the button as its description, so a screen reader says "The steward, button"
  // once and then reads the explanation, instead of treating the whole row as one long button.
  //   toggle: the row is one of a set where one is in force (announced as pressed / not pressed).
  function choice(o) {
    const cls = ["choice", o.selected && "selected", o.stacked && "stacked", o.disabled && "disabled", o.cls].filter(Boolean).join(" ");
    const hasNote = Boolean(o.noteHTML || o.note);
    const noteId = hasNote ? uid() : "";
    const attrs = [
      o.act ? `data-act="${esc(o.act)}"` : "",
      o.a !== undefined ? `data-a="${esc(o.a)}"` : "",
      o.b !== undefined ? `data-b="${esc(o.b)}"` : "",
      o.key ? `data-key="${esc(o.key)}"` : "",
      o.fid ? `data-fid="${esc(o.fid)}"` : "",
      o.disabled ? `aria-disabled="true"` : "",
      o.toggle ? `aria-pressed="${o.selected ? "true" : "false"}"` : "",
      noteId ? `aria-describedby="${noteId}"` : "",
    ].filter(Boolean).join(" ");
    const lead = `<span class="key" aria-hidden="true">${esc(o.key || "")}</span>`;
    const flag = o.flag ? ` <span class="flag">${esc(o.flag)}</span>` : "";
    const note = hasNote ? `<span class="note" id="${noteId}">${o.noteHTML || esc(o.note)}</span>` : `<span class="note"></span>`;
    return `<div role="listitem" class="${cls}">${lead}<button type="button" class="choice-btn" ${attrs}>${esc(o.label)}${flag}</button>${note}</div>`;
  }

  // A button that needs two presses for something that cannot be undone.
  function sure(key, label, act, a, extra = "") {
    const armed = state.armed === key;
    return `<button type="button" class="btn danger ${armed ? "armed" : ""}" data-fid="${esc(key)}" data-act="${armed ? act : "arm"}" data-a="${esc(armed ? a : key)}" ${extra}>${esc(armed ? `Press again to confirm: ${label}` : label)}</button>`;
  }

  // dialog: the page is a dialog with this name (used for the overview and the save screen).
  function page({ cls = "", head = "", body = "", foot = "", dialog = "" }) {
    const role = dialog ? ` role="dialog" aria-modal="true" aria-label="${esc(dialog)}"` : "";
    // Plain divs, not header and footer elements: inside a dialog those would be announced as
    // the page's banner and footer landmarks, which they are not.
    return `<section class="page ${cls}"${role}><div class="page-head">${head}</div><div class="page-body">${body}</div>${foot ? `<div class="page-foot">${foot}</div>` : "<span></span>"}</section>`;
  }

  // A picture in the manner of an ancient tradition, with its description for those who cannot see
  // it. By default it takes only the room a page has left over, and gives way when there is none.
  function frieze(name, cls = "") {
    const pic = state.ui?.pictures?.[name];
    if (!pic) return "";
    return `<figure class="frieze ${cls}"><img src="${esc(pic.src)}" alt="${esc(pic.alt)}" /></figure>`;
  }

  function resultLine(ui) {
    const f = ui.feedback;
    return f ? `<div class="result ${f.ok ? "" : "err"}">${esc(f.message)}</div>` : "";
  }

  // ---------- Floating Toast Notifications ----------
  let toastSeq = 0;
  function renderToasts() {
    const root = document.getElementById("toast-root");
    if (!root) return;
    root.innerHTML = state.toasts.map((t) => `
      <div class="toast ${esc(t.tone || "")}" role="status">
        <div class="toast-body">
          ${t.title ? `<div class="toast-title">${esc(t.title)}</div>` : ""}
          <div class="toast-text">${esc(t.text)}</div>
        </div>
        <button type="button" class="toast-close" data-act="dismissToast" data-a="${t.id}" aria-label="Dismiss notification">&times;</button>
      </div>`).join("");
  }

  function notify({ tone = "", title = "", text = "", ttl = 5200 } = {}) {
    if (!text && !title) return;
    // Avoid exact duplicate currently visible
    if (state.toasts.some((t) => t.title === title && t.text === text)) return;
    const id = ++toastSeq;
    const item = { id, tone, title, text, timer: 0 };
    state.toasts.push(item);
    while (state.toasts.length > 3) {
      const old = state.toasts.shift();
      if (old && old.timer) clearTimeout(old.timer);
    }
    if (ttl > 0) {
      item.timer = setTimeout(() => dismissToast(id), ttl);
    }
    renderToasts();
  }

  function dismissToast(id) {
    const idx = state.toasts.findIndex((t) => t.id === id);
    if (idx < 0) return;
    const [removed] = state.toasts.splice(idx, 1);
    if (removed && removed.timer) clearTimeout(removed.timer);
    renderToasts();
  }

  function clearToasts() {
    state.toasts.forEach((t) => { if (t.timer) clearTimeout(t.timer); });
    state.toasts = [];
    renderToasts();
  }

  function notifyArrival(prev, data) {
    if (!data) return;
    // Order feedback toast
    if (data.feedback && data.feedback.message && (!prev || prev.feedback?.message !== data.feedback.message)) {
      notify({
        tone: data.feedback.ok ? "good" : "bad",
        title: data.feedback.ok ? "Order Executed" : "Order Refused",
        text: data.feedback.message,
        ttl: data.feedback.ok ? 4400 : 6200,
      });
    }
    if (!prev || prev.game_id !== data.game_id) return;

    // Entering a new Spring in the Council Hall after a year ends
    if (prev.phase === "summary" && data.phase === "council" && data.world_meta) {
      const warns = data.end_year_warnings || [];
      const urgentBrief = (data.briefing || []).filter((b) => b.tone === "bad" || b.tone === "warn");
      if (warns.length > 0) {
        warns.slice(0, 2).forEach((w) => notify({ tone: w.tone || "warn", title: w.title, text: w.text, ttl: 7000 }));
      } else if (urgentBrief.length > 0) {
        const b = urgentBrief[0];
        notify({ tone: b.tone, title: `Spring, Year ${data.world_meta.year}`, text: b.text, ttl: 6200 });
      } else {
        notify({ tone: "good", title: `Spring, Year ${data.world_meta.year}`, text: "The council convenes; the realm stands in fair order.", ttl: 4000 });
      }
    }

    // Mid-year dispatches arriving
    if (data.phase === "prompt" && data.pending_prompt && (!prev.pending_prompt || prev.pending_prompt.title !== data.pending_prompt.title || prev.pending_prompt.kind !== data.pending_prompt.kind)) {
      const pr = data.pending_prompt;
      const titles = {
        envoy: "Foreign Envoys Arrive",
        transit: "Military Passage Requested",
        militia: "Invasion Alert — Call Out Militia",
        visit: pr.is_surprise ? "Surprise Attack!" : "Battle Joined",
      };
      if (titles[pr.kind]) {
        notify({
          tone: pr.kind === "militia" || pr.is_surprise ? "bad" : "warn",
          title: titles[pr.kind],
          text: pr.title,
          ttl: 5200,
        });
      }
    }
  }

  function notifySummaryHighlights(data) {
    const st = data?.last_summary?.story;
    if (!st) return;
    if (st.announcements && st.announcements.length > 0) {
      const top = st.announcements[0];
      notify({ tone: top.tone || "warn", title: top.title, text: top.text, ttl: 6500 });
    } else if (st.headline) {
      notify({ tone: "", title: `Year ${data.last_summary.year} Closes`, text: st.headline, ttl: 4800 });
    }
  }
  // ---------- Server ----------
  // Every address is relative to the page, so that the game can be served from any path.
  const gamePath = (path) => `api/games/${state.game}/${path}`;

  async function call(method, path, body) {
    if (state.busy && method !== "GET") return;
    state.busy = true;
    try {
      const opts = { method, headers: {} };
      if (body !== undefined) {
        opts.headers["Content-Type"] = "application/json";
        opts.body = JSON.stringify(body);
      }
      const res = await fetch(path, opts);
      const data = await res.json();
      state.busy = false;
      if (res.status === 401 || res.status === 404) return goTitle(data.error); // signed out, or not a game of ours
      if (!res.ok) {
        const message = data.error || `The server answered ${res.status}.`;
        if (state.ui) {
          state.ui.feedback = { ok: false, message };
          render();
        } else if (path !== "api/state") {
          await goTitle(message); // the page was opened on a game that cannot be had just now
        } else {
          document.getElementById("page-root").innerHTML = `<div class="loading" role="alert">${esc(message)}</div>`;
        }
        return;
      }
      applyUI(data);
    } catch (err) {
      console.error(err);
      state.busy = false;
      const message = "Unable to reach the server. It may be restarting, or your connection may be down. Please try again in a moment.";
      if (state.ui) {
        state.ui.feedback = { ok: false, message };
        render();
      } else {
        document.getElementById("page-root").innerHTML = `<div class="loading" role="alert">${esc(message)}</div>`;
      }
    }
  }
  // An order in the game being played.
  const post = (path, body = {}) => call("POST", gamePath(path), body);

  // To the title, or to the sign-in page if the player is not signed in.
  async function goTitle(trouble) {
    state.overlay = null;
    await call("GET", "api/state");
    if (trouble && state.ui) {
      state.ui.feedback = { ok: false, message: trouble };
      render();
    }
  }
  const openGame = (id) => { state.overlay = null; return call("GET", `api/games/${encodeURIComponent(id)}/state?catalogs=1`); };

  // The game being played is named in the page's address, so that reloading the page, or going back
  // in the browser, returns to it.
  const addressed = () => (/^#game=([a-z0-9]+)$/.exec(location.hash) || [])[1] || "";
  const goToAddress = () => (addressed() ? openGame(addressed()) : goTitle());
  window.addEventListener("popstate", () => { if (addressed() !== state.game || !state.ui) goToAddress(); });

  function applyUI(data) {
    const prev = state.ui;
    state.ui = data;
    state.armed = null;
    state.counsel = null; // Any order or new year may change troop counts, treaties, or enemy strength.
    if (data.catalogs) state.catalogs = data.catalogs;
    if (data.phase === "title") state.games = data.games || [];

    const otherGame = (data.game_id || "") !== state.game;
    if (otherGame) {
      state.game = data.game_id || "";
      state.door = null;
      state.sub = null;
      state.envoy = null;
      state.overlay = null;
      state.counsel = null;
      state.camp = noCamp();
      state.form = {};
      state.startMapSVG = "";
      state.dispatches = [];
      state.seasonReached = -1;
      state.pendingSundialAfterDispatches = null;
      stopSundial();
      clearToasts();
    }
    if (addressed() !== state.game) {
      history.pushState(null, "", state.game ? `#game=${state.game}` : location.pathname);
    }

    const newTurn = otherGame || !prev || prev.phase !== data.phase || prev.world_meta?.year !== data.world_meta?.year
      || prev.world_meta?.player_id !== data.world_meta?.player_id;
    if (newTurn) {
      state.chapter = 0;
      state.briefAll = false;
      if (data.phase !== "council" || !prev || prev.phase !== "council") {
        state.door = null;
        state.sub = null;
      }
      if (["menu", "save", "games", "end_year_warn"].includes(state.overlay)) state.overlay = null;
    }
    if (data.phase === "title" && (!prev || prev.phase !== "title")) {
      state.setup.view = "title";
      state.overlay = null;
      state.dispatches = [];
      state.seasonReached = -1;
      stopSundial();
    }
    if (data.phase === "council" || data.phase === "field_camp") {
      state.seasonReached = -1;
      state.dispatches = [];
      state.pendingSundialAfterDispatches = null;
    }
    if (data.phase === "login") screens.loginArrive(data);

    const ver = `${state.game}:${data.world_meta ? data.world_meta.map_version : 0}`;
    if (ver !== state.mapVer) loadMap(ver);
    if (data.phase === "gameover" && !state.startMapSVG) loadStartMap();
    if (data.phase !== "gameover") state.startMapSVG = "";

    // Queue immediate battle dispatches & seasonal sundial interlude when advancing through a year.
    const incomingDispatches = Array.isArray(data.battle_dispatches) && data.battle_dispatches.length
      ? data.battle_dispatches.slice()
      : [];
    const sundialPlan = !otherGame && prev ? planSundial(prev, data) : null;

    if (incomingDispatches.length > 0) {
      state.dispatches = incomingDispatches;
      state.pendingSundialAfterDispatches = sundialPlan;
      render();
      return;
    }
    if (sundialPlan) {
      startSundial(sundialPlan);
      return;
    }
    notifyArrival(prev, data);
    if (!otherGame && prev && prev.phase !== "summary" && data.phase === "summary") {
      notifySummaryHighlights(data);
    }
    render();
  }

  function buildSeasonalStages(next, interruptNote) {
    const stages = [
      "Weather, envoys & foreign courts…",
      "Marches, fleets & campaigns…",
      "Harvest, trade & granaries…",
      "Temples, laws & year-end reckoning…",
    ];
    const st = next?.last_summary?.story;
    if (st) {
      if (st.climate) stages[0] = st.climate;
      if (st.battles && st.battles.length > 0) {
        stages[1] = `Battle joined: ${st.battles[0].title}…`;
      }
      if (st.announcements && st.announcements.length > 0) {
        const domestic = st.announcements.find((a) => ["breakthrough", "reform", "calamity", "mutiny", "blockade"].includes(a.kind));
        if (domestic) stages[2] = `${domestic.title}…`;
      }
      if (st.headline) stages[3] = `${st.headline}.`;
    }
    if (interruptNote && next?.phase === "prompt") {
      const idx = next.pending_prompt?.season === "spring" ? 0 : 1;
      stages[idx] = interruptNote;
    }
    return stages;
  }

  // Decide whether a seasonal sundial interlude should play for this phase transition.
  function planSundial(prev, next) {
    if (!state.prefs.sundial || !prev || !next || !next.world_meta) return null;
    const reduced = Boolean(window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches);
    const fromSpring = prev.phase === "council" || prev.phase === "field_camp";
    const fromPrompt = prev.phase === "prompt";
    const year = next.phase === "summary" && next.last_summary
      ? next.last_summary.year
      : (prev.world_meta ? prev.world_meta.year : next.world_meta.year);

    if (fromSpring && next.phase === "summary") {
      state.seasonReached = 3;
      return { year, fromSeason: 0, toSeason: 3, reduced, stages: buildSeasonalStages(next, ""), afterPhase: "summary" };
    }
    if (fromSpring && next.phase === "prompt") {
      const target = next.pending_prompt?.season === "spring" ? 0 : 1;
      state.seasonReached = target;
      const note = target === 0 ? "Envoys & dispatches arrive at court…" : "War horns sound across the frontier…";
      return { year, fromSeason: 0, toSeason: target, reduced, stages: buildSeasonalStages(next, note), afterPhase: "prompt" };
    }
    if (fromPrompt && next.phase === "prompt") {
      const target = next.pending_prompt?.season === "spring" ? 0 : 1;
      if (target > state.seasonReached) {
        const start = Math.max(0, state.seasonReached + 1);
        state.seasonReached = target;
        return { year, fromSeason: start, toSeason: target, reduced, stages: buildSeasonalStages(next, "Campaigns & battles join…"), afterPhase: "prompt" };
      }
      return null;
    }
    if (fromPrompt && next.phase === "summary") {
      const start = Math.max(2, state.seasonReached + 1);
      state.seasonReached = 3;
      return { year, fromSeason: Math.min(start, 3), toSeason: 3, reduced, stages: buildSeasonalStages(next, ""), afterPhase: "summary" };
    }
    return null;
  }

  function stopSundial() {
    if (state.sundial && state.sundial.timer) clearInterval(state.sundial.timer);
    state.sundial = null;
  }

  function startSundial(plan) {
    stopSundial();
    const stepInc = plan.reduced ? 3 : 1;
    const firstStep = plan.reduced ? plan.fromSeason * 3 + 1 : plan.fromSeason * 3;
    const lastStep = plan.reduced ? plan.toSeason * 3 + 1 : plan.toSeason * 3 + 2;
    const intervalMs = plan.reduced ? 580 : 210;
    state.sundial = {
      year: plan.year,
      fromSeason: plan.fromSeason,
      toSeason: plan.toSeason,
      step: firstStep,
      lastStep,
      stages: plan.stages || [],
      afterPhase: plan.afterPhase || "",
      startedAt: Date.now(),
      timer: 0,
    };
    say(`Year ${plan.year}: the seasons turn.`);
    render();
    state.sundial.timer = setInterval(() => {
      if (!state.sundial) return;
      if (state.sundial.step >= state.sundial.lastStep) {
        finishSundial(true);
        return;
      }
      state.sundial.step = Math.min(state.sundial.lastStep, state.sundial.step + stepInc);
      if (screens.updateSundial) screens.updateSundial(state.sundial);
      else render();
    }, intervalMs);
  }

  function finishSundial(force = false) {
    if (!state.sundial) return;
    if (!force && Date.now() - state.sundial.startedAt < 220) return;
    const finished = state.sundial;
    stopSundial();
    if (finished.afterPhase === "summary") {
      notifySummaryHighlights(state.ui);
    } else if (finished.afterPhase === "prompt" && state.ui?.pending_prompt) {
      notifyArrival({ phase: "council", game_id: state.game }, state.ui);
    }
    render();
  }

  async function loadMap(ver) {
    try {
      state.mapVer = ver;
      const res = await fetch(`${state.game ? gamePath("map.svg") : "api/map.svg"}?t=${Date.now()}`);
      if (!res.ok) throw new Error(res.status);
      const svg = await res.text();
      if (state.mapVer !== ver) return; // the map has changed again meanwhile
      state.mapSVG = svg;
      placeMaps();
    } catch (_) { state.mapVer = ""; /* the map is decoration; ask for it again after the next order */ }
  }

  async function loadStartMap() {
    try {
      const res = await fetch(`${gamePath("map.svg")}?start=1&t=${Date.now()}`);
      if (!res.ok) return;
      state.startMapSVG = await res.text();
      placeMaps();
    } catch (_) { /* as above */ }
  }

  // ---------- The map ----------
  // The map is a fixed part of the stage. It is drawn once per change and never re-created by a
  // screen change, so nothing jumps when an order is given.
  let placedMap = null;
  let placedStart = null;
  function placeMaps() {
    const box = document.getElementById("map-box");
    if (box && state.mapSVG && placedMap !== state.mapSVG) {
      box.innerHTML = state.mapSVG;
      placedMap = state.mapSVG;
      bindMap(box);
    }
    const start = document.getElementById("map-start");
    if (start && placedStart !== state.startMapSVG) {
      start.innerHTML = state.startMapSVG;
      placedStart = state.startMapSVG;
    }
  }

  function bindMap(box) {
    const captionEl = document.getElementById("map-caption");
    box.querySelectorAll(".kalyria-province").forEach((poly) => {
      const owner = poly.getAttribute("data-owner-id");
      poly.addEventListener("mouseenter", () => {
        const prov = poly.getAttribute("data-province-name");
        const kind = poly.getAttribute("data-province-kind");
        const ownerName = poly.getAttribute("data-owner-name");
        const rep = state.ui?.nations?.find((n) => n.id === owner);
        let tail = "";
        if (rep && !rep.is_player) tail = rep.alive ? (rep.at_war ? ", with whom we are at war" : `, ${words.relation(rep.relation)}`) : ", a fallen realm";
        if (rep && rep.is_player) tail = ", ours";
        captionEl.textContent = `${prov}${kind ? ` (${kind})` : ""}, held by ${ownerName}${tail}`;
      });
      poly.addEventListener("mouseleave", () => { captionEl.textContent = state.caption; });
      poly.addEventListener("click", () => {
        if (!owner || !state.mapClick) return;
        state.mapOpen = false;
        state.mapClick(owner);
      });
    });
  }

  // ---------- Rendering ----------
  function topBar(ui) {
    const p = ui.player;
    const m = ui.world_meta;
    const where = p.ruler_location === "capital" ? "" : p.ruler_location === "returning" ? "Riding home" : "With the army";
    const yearText = ui.phase === "gameover" ? "The chronicle is closed"
      : m.endless_mode || m.year > m.max_years ? `Year ${m.year}` : `Year ${m.year} of ${m.max_years}`;
    return `
      <span class="wordmark hide-narrow">KALYRIA</span>
      <span class="realm"><i class="swatch" aria-hidden="true" style="background:${esc(p.color.fill)}"></i>${esc(p.name)}</span>
      <span class="muted">${yearText}</span>
      ${where ? `<span class="muted hide-narrow">${where}</span>` : ""}
      <span class="spacer"></span>
      <span class="purse">Treasury <strong>${int(p.treasury)}</strong> <span class="hide-narrow">${esc(p.currency_name)}</span></span>
      <button type="button" class="bar-btn only-narrow" data-act="toggleMap">Map</button>
      <button type="button" class="bar-btn" data-act="overlay" data-a="overview">Overview<kbd aria-hidden="true">O</kbd></button>
      <button type="button" class="bar-btn" data-act="overlay" data-a="menu">Menu<kbd aria-hidden="true">M</kbd></button>`;
  }

  // Every screen returns { mode, html, caption, mapClick, key }:
  //   mode "beside": the map at full strength with the page beside it;
  //   mode "over":   the page laid over a dimmed map;
  //   mode "epitaph": two maps, then and now, beside the page.
  let lastKey = "";
  function render() {
    const ui = state.ui;
    if (!ui) return;
    // Remember what had focus before anything is redrawn, so it can be given back afterwards.
    const hadFocus = focusSig(document.activeElement);
    const app = document.getElementById("app");
    const bar = document.getElementById("bar");
    const stage = document.getElementById("stage");
    const pageRoot = document.getElementById("page-root");

    let view;
    if (state.sundial && screens.sundial) view = screens.sundial(ui, state.sundial);
    else if (state.dispatches.length > 0 && screens.battleDispatch) view = screens.battleDispatch(ui, state.dispatches[0]);
    else if (ui.phase === "login") view = screens.login(ui);
    else if (ui.phase === "title") view = screens.setup(ui);
    else if (ui.phase === "prompt") view = screens.prompt(ui);
    else if (ui.phase === "summary") view = screens.summary(ui);
    else if (ui.phase === "gameover") view = screens.epitaph(ui);
    else if (ui.phase === "field_camp") view = screens.fieldCamp(ui);
    else view = state.door ? screens.door(ui) : screens.hall(ui);

    const inGame = Boolean(ui.world_meta);
    app.className = `app-shell${inGame ? "" : " no-bar"}${state.mapOpen ? " map-open" : ""}`;
    document.body.classList.toggle("no-bar", !inGame);
    bar.innerHTML = inGame ? topBar(ui) : "";
    stage.className = `stage ${view.mode}`;

    uidCount = 0;

    // Keep the reader's place when the same screen is redrawn after an order.
    const key = state.sundial
      ? `sundial|${state.sundial.year}|${state.sundial.fromSeason}|${state.sundial.toSeason}`
      : state.dispatches.length > 0
        ? `dispatch|${state.dispatches.length}|${state.dispatches[0].title}`
        : `${ui.phase}|${state.door}|${state.sub}|${state.setup.view}|${state.login.view}|${state.chapter}|${state.envoy}|${ui.pending_prompt ? `${ui.pending_prompt.kind} ${ui.pending_prompt.title}` : ""}`;
    const oldBody = pageRoot.querySelector(".page-body");
    const keep = key === lastKey && oldBody ? oldBody.scrollTop : 0;
    pageRoot.innerHTML = view.html;
    if (keep) {
      const body = pageRoot.querySelector(".page-body");
      if (body) body.scrollTop = keep;
    }

    state.caption = view.caption || "";
    state.mapClick = view.mode === "beside" ? view.mapClick || null : null;
    document.getElementById("map-caption").textContent = state.caption;

    const over = document.getElementById("overlay-root");
    const showOverlay = Boolean(state.overlay && (inGame || state.overlay === "help"));
    over.innerHTML = showOverlay ? screens.overlay(ui) : "";
    app.inert = showOverlay; // while a dialog is open, nothing behind it can be reached
    placeMaps();
    fitList();

    // ----- Focus and speech -----
    // A redraw replaces the buttons, which would drop keyboard focus to the top of the document.
    // So: on a new screen or dialog, focus goes to its heading (a screen reader reads it out);
    // on the same screen, focus returns to the control that was used; when a dialog closes,
    // focus returns to the button that opened it.
    const layer = showOverlay ? over.querySelector(".page") : pageRoot;
    const layerKey = `${key}|${showOverlay ? state.overlay : ""}`;
    const heading = layer.querySelector("h1");
    if (heading) {
      heading.setAttribute("tabindex", "-1");
      document.title = `${heading.textContent.trim()} · Kalyria`;
    }
    const find = (sig) => sig && [...document.querySelectorAll("[data-act], [data-fid], [data-model]")]
      .find((el) => focusSig(el) === sig && !el.closest("[inert]") && el.offsetParent !== null);
    let target = null;
    if (layerKey === lastLayerKey) {
      target = find(hadFocus);
    } else if (!showOverlay && lastOverlay && key === lastKey) {
      target = find(openerSig); // a dialog just closed
    } else if (showOverlay && state.overlay === "menu" && lastOverlay) {
      target = find(lastOverlayName === "games" ? "showGames||" : `overlay|${lastOverlayName}|`); // back from one of the menu's own dialogs
    }
    if (showOverlay && !lastOverlay) openerSig = hadFocus;
    lastOverlayName = showOverlay ? state.overlay : "";
    (target || heading || layer).focus({ preventScroll: true });
    lastKey = key;
    lastLayerKey = layerKey;
    lastOverlay = showOverlay;

    // Speak the result of the last order.
    const said = ui.feedback ? ui.feedback.message : "";
    if (said !== lastSaid) {
      if (said) say(said);
      lastSaid = said;
    }
  }

  // A list marked "fit" must not run past the bottom of its page. When the window is too short
  // for all of it, lines from the middle are no longer drawn, so that none is cut in half. They
  // stay in the document for a screen reader. The last line is always shown, and the first
  // is the last to go.
  function fitList() {
    const body = document.querySelector("#page-root .page-body");
    const items = body ? [...body.querySelectorAll(".chronicle-list.fit > li")] : [];
    items.forEach((li) => li.classList.remove("sr-only"));
    for (let i = items.length - 2; i >= 0 && body.scrollHeight > body.clientHeight + 1; i--) {
      items[i].classList.add("sr-only");
    }
  }
  window.addEventListener("resize", fitList);

  // Speak a line through the live region without moving focus.
  let sayTimer = 0;
  function say(text) {
    const live = document.getElementById("announce");
    live.textContent = "";
    clearTimeout(sayTimer);
    if (!text) return;
    setTimeout(() => { live.textContent = text; }, 60);
    // Cleared once spoken, so it is not met a second time when reading down the page.
    sayTimer = setTimeout(() => { live.textContent = ""; }, 6000);
  }

  // "Chief Ephor" + "Ephor Theron" should not be read as "Chief Ephor Ephor Theron".
  function titled(officer) {
    const title = String(officer.title || "").trim();
    const name = String(officer.name || "").trim();
    const last = title.split(" ").pop();
    return last && name.startsWith(`${last} `) ? `${title} ${name.slice(last.length + 1)}` : `${title} ${name}`.trim();
  }

  let lastLayerKey = null;
  let lastOverlay = false;
  let lastOverlayName = "";
  let openerSig = "";
  let lastSaid = "";
  function focusSig(el) {
    if (!el || !el.dataset) return "";
    if (el.dataset.fid) return `fid:${el.dataset.fid}`;
    if (el.dataset.act) return `${el.dataset.act}|${el.dataset.a ?? ""}|${el.dataset.b ?? ""}`;
    if (el.dataset.model) return `model:${el.dataset.model}`;
    return "";
  }

  // ---------- Input ----------
  document.addEventListener("click", (e) => {
    const el = e.target.closest("[data-act]");
    if (!el || el.disabled || el.getAttribute("aria-disabled") === "true") return;
    const fn = actions[el.dataset.act];
    if (fn) fn(el.dataset, el, e);
  });

  document.addEventListener("input", (e) => {
    const el = e.target;
    if (el.dataset && el.dataset.model) state.form[el.dataset.model] = el.value;
  });

  document.addEventListener("keydown", (e) => {
    if (!state.ui || e.ctrlKey || e.metaKey || e.altKey) return;
    const typing = /^(INPUT|SELECT|TEXTAREA)$/.test(e.target.tagName);
    const layer = document.querySelector("#overlay-root .page") || document.getElementById("page-root");

    if (state.sundial) {
      if (e.key === "Escape" || e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        finishSundial();
      }
      return;
    }
    if (e.key === "Escape") {
      e.preventDefault();
      actions.back();
      return;
    }
    if (typing) {
      if (e.key === "Enter") {
        const go = layer.querySelector("[data-enter]");
        if (go) go.click();
      }
      return;
    }
    if (/^[0-9]$/.test(e.key)) {
      const el = layer.querySelector(`[data-key="${e.key}"]:not(:disabled):not([aria-disabled="true"])`);
      if (el) { e.preventDefault(); el.click(); }
      return;
    }
    if (e.key === "Enter") {
      if (document.activeElement && document.activeElement.tagName === "BUTTON") return; // let the focused button act
      const el = layer.querySelector("[data-primary]:not(:disabled)");
      if (el) { e.preventDefault(); el.click(); }
      return;
    }
    // Keep these in step with the list of keys shown in the menu's keyboard help (hall.js).
    const inGame = Boolean(state.ui.world_meta);
    if ((e.key === "o" || e.key === "O") && inGame) actions.overlay({ a: "overview" });
    else if ((e.key === "m" || e.key === "M") && inGame) actions.overlay({ a: "menu" });
    else if (e.key === "?") actions.overlay({ a: "help" });
  });

  // ---------- Navigation shared by every screen ----------
  actions.arm = (d, el) => {
    state.armed = d.a;
    // Pop a clear warning notification explaining what is being confirmed.
    let warnText = d.warn || "";
    if (!warnText && el) {
      const row = el.closest(".choice");
      const note = row ? row.querySelector(".note") : null;
      const noteTxt = note ? note.textContent.trim() : "";
      const btnTxt = el.textContent.trim();
      warnText = noteTxt ? `${btnTxt}: ${noteTxt} Press again to confirm.` : `Press "${btnTxt}" again to confirm this decision.`;
    }
    notify({ tone: "warn", title: "Warning — Confirm Decision", text: warnText, ttl: 6000 });
    render();
  };
  actions.dismissToast = (d) => dismissToast(Number(d.a));
  actions.toggleSundialPref = () => {
    state.prefs.sundial = !state.prefs.sundial;
    try { localStorage.setItem("kalyria_sundial", state.prefs.sundial ? "on" : "off"); } catch (_) {}
    notify({ tone: "good", title: "Inter-Year Scene", text: state.prefs.sundial ? "The seasonal sundial scene will play between years." : "Inter-year seasonal scene turned off.", ttl: 3500 });
    render();
  };
  actions.overlay = (d) => {
    const from = state.overlay;
    state.overlay = from === d.a ? null : d.a;
    if (from === "menu" && state.overlay && state.overlay !== "menu") state.overlayParent = "menu";
    else if (state.overlay !== "menu") state.overlayParent = null;
    state.armed = null;
    if (state.ui) state.ui.feedback = null;
    render();
  };
  actions.closeOverlay = () => {
    state.overlay = null;
    state.overlayParent = null;
    state.armed = null;
    if (state.ui) state.ui.feedback = null;
    render();
  };
  actions.door = (d) => {
    state.door = d.a || null;
    state.sub = d.b || null;
    state.armed = null;
    if (state.ui) state.ui.feedback = null;
    render();
  };
  actions.sub = (d) => {
    state.sub = d.a || null;
    if (d.b !== undefined) state.envoy = d.b;
    state.armed = null;
    if (state.ui) state.ui.feedback = null;
    render();
  };
  actions.hall = () => actions.door({});
  // Clicking a realm on the council map: ours opens the overview, another opens its envoys.
  function openRealm(owner) {
    const ui = state.ui;
    if (ui.phase !== "council") return;
    if (owner === ui.player.id) {
      state.overlay = "overview";
    } else {
      state.door = "envoys";
      state.sub = "audience";
      state.envoy = owner;
      ui.feedback = null;
    }
    render();
  }

  actions.skipSundial = () => finishSundial();
  actions.nextDispatch = () => {
    state.dispatches.shift();
    if (state.dispatches.length === 0 && state.pendingSundialAfterDispatches) {
      const plan = state.pendingSundialAfterDispatches;
      state.pendingSundialAfterDispatches = null;
      startSundial(plan);
      return;
    }
    render();
  };
  actions.toggleMap = () => { state.mapOpen = !state.mapOpen; render(); };
  actions.back = () => {
    if (state.mapOpen) return actions.toggleMap();
    if (state.overlay && state.overlayParent === "menu" && state.overlay !== "menu") return actions.overlay({ a: "menu" });
    if (state.overlay) return actions.closeOverlay();
    const ui = state.ui;
    if (ui.phase === "login") return undefined;
    if (ui.phase === "title") return actions.setupView({ a: screens.setupBack() });
    if (ui.phase !== "council" || !state.door) return undefined;
    if (state.sub) return actions.sub({ a: screens.subParent(state.sub) });
    return actions.hall();
  };

  return {
    state, screens, actions, esc, int, kilo, signed, list, cap, aOrAn, words, terrainWords,
    keys, uid, say, titled, choice, sure, page, frieze, resultLine, post, call, render, openRealm,
    gamePath, goTitle, goToAddress, openGame, startSundial, finishSundial, notify, dismissToast, clearToasts,
  };
})();
