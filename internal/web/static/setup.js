/* Kalyria web interface — title and the two steps before a chronicle begins. */
(() => {
  const { state, screens, actions, esc, choice, page, keys, words, resultLine, render, list } = K;

  const nations = () => state.catalogs?.setup_nations || [];
  const doctrines = () => state.catalogs?.doctrines || [];
  const picked = () => nations().find((n) => n.id === state.setup.nation) || nations()[0];
  const pickedDoctrine = () => {
    const n = picked();
    return doctrines().find((d) => d.id === (state.setup.doctrine || n?.native_doctrine)) || doctrines()[0];
  };

  function temper(n) {
    const t = [];
    if (n.warlikeness >= 7) t.push("warlike"); else if (n.warlikeness <= 3) t.push("peaceable");
    if (n.friendliness >= 7) t.push("friendly"); else if (n.friendliness <= 3) t.push("aloof");
    if (n.industriousness >= 8) t.push("industrious");
    if (n.attractiveness >= 8) t.push("admired abroad");
    if (n.guile >= 7) t.push("cunning"); else if (n.guile <= 3) t.push("plain-dealing");
    return t.length ? list(t) : "even-tempered";
  }

  // One saved game: who rules where, and how far they have come.
  function gameRow(g, key) {
    const when = new Date(g.updated * 1000).toLocaleDateString(undefined, { day: "numeric", month: "long", year: "numeric" });
    const year = g.over ? `${g.outcome}. Ended in year ${g.year}` : g.max_years ? `Year ${g.year} of ${g.max_years}` : `Year ${g.year}`;
    const now = g.id === state.game;
    return choice({
      key: key(), label: g.ruler_name ? `${g.ruler_name} of ${g.realm}` : g.realm,
      note: `${year}. ${now ? (g.over ? "You are viewing this one now" : "You are playing this one now") : `Last played ${when}`}`,
      act: now ? "closeOverlay" : "openGame", a: g.id,
    });
  }
  // The player's games: those to continue, then those to look back on. Used by the title and the menu.
  K.gameLists = (key) => {
    const group = (title, games) => (games.length
      ? `<h2 class="group-title">${title}</h2><div role="list" class="choices">${games.map((g) => gameRow(g, key)).join("")}</div>` : "");
    return group("Continue a game", state.games.filter((g) => !g.over)) + group("View a completed game", state.games.filter((g) => g.over));
  };
  actions.openGame = (d) => K.openGame(d.a);

  function titleView(ui) {
    const key = keys();
    const played = state.games.length > 0;
    const start = choice({ key: key(), label: "Start a new game", act: "setupView", a: "realm" });
    const games = K.gameLists(key);
    const help = choice({ key: key(), label: "Keyboard shortcuts", note: "Every key the game answers to", act: "overlay", a: "help" });
    const email = ui.account?.email;
    return page({
      head: `<h1 class="title-mark">KALYRIA</h1><p class="title-sub">Chronicles of the long descent</p>`,
      body: `
        ${resultLine(ui)}
        ${played ? "" : `
        <p class="premise">Seven classical powers contend around the Gulf of Saron, each raising roads, fleets, temples, and cities whose yearly upkeep presses ever harder upon soil, forest, and mine.</p>
        <p class="premise">Guide your state through fifty years of growth, war, and retrenchment; the chronicle will record how it stood when your rule was done.</p>`}
        <div role="list" class="choices"${played ? "" : ` style="margin-top:auto"`}>
          ${start}
          ${played ? "" : help}
        </div>
        ${games}
        ${played ? `<h2 class="group-title">Help</h2><div role="list" class="choices">${help}</div>` : ""}`,
      foot: email ? `<span class="soft">Signed in as ${esc(email)}</span><span class="spacer"></span><button type="button" class="btn" data-act="signOut">Sign out</button>` : "",
    });
  }

  function rulerView(ui) {
    const n = picked();
    const name = state.form.rulerName ?? ui.account?.ruler_name ?? "";
    return page({
      head: `<h1>What will you be called?</h1><p class="status">You are about to take up the rule of ${esc(n.short_name)}.</p>`,
      body: `
        ${resultLine(ui)}
        <label for="ruler-name">Your name as ruler</label>
        <input class="field wide" id="ruler-name" data-model="rulerName" value="${esc(name)}" maxlength="40" autocomplete="off" spellcheck="false" aria-describedby="ruler-hint" />
        <p class="soft" id="ruler-hint">Any name or title you like, such as Empress Livia or simply Alex. You may choose another for your next game.</p>`,
      foot: `
        <button type="button" class="btn back" data-act="setupView" data-a="realm">Back</button>
        <span class="spacer"></span>
        <button type="button" class="btn primary" data-act="beginChronicle" data-primary data-enter>Begin your rule</button>`,
    });
  }

  function realmView() {
    const n = picked();
    const d = pickedDoctrine();
    const key = keys();
    const changed = state.setup.doctrine && state.setup.doctrine !== n.native_doctrine;
    return page({
      head: `<h1>Choose your realm</h1>`,
      body: `
        <div role="list" class="choices">
          ${nations().map((x) => choice({
            key: key(), label: x.name, note: `${x.provinces} provinces`,
            act: "pickNation", a: x.id, selected: x.id === n.id, toggle: true,
          })).join("")}
        </div>
        <div class="dossier">
          <h2 class="sr-only">About ${esc(n.name)}</h2>
          <p>${esc(n.society_desc)}</p>
          <p class="soft">${esc(n.capital)}. ${esc(n.region_desc)}.</p>
          <p>${K.kilo(n.total_pop)} souls, ${n.slave_pct}% in bondage. Its soil is ${words.soil(n.soil)}, its public works ${words.works(n.capital_level)}, and its people ${temper(n)} by character.</p>
          <p>Its army fights in the ${esc(d.name)} tradition${changed ? ", by your choice" : ""}.</p>
        </div>`,
      foot: `
        <button type="button" class="btn back" data-act="setupView" data-a="title">Back</button>
        <button type="button" class="btn" data-act="setupView" data-a="tradition">Change military tradition</button>
        <span class="spacer"></span>
        <button type="button" class="btn primary" data-act="setupView" data-a="ruler" data-primary>Rule ${esc(n.short_name)}</button>`,
    });
  }

  function traditionView() {
    const n = picked();
    const d = pickedDoctrine();
    const key = keys();
    return page({
      head: `<h1>Military tradition</h1><p class="status">The manner of war practiced by ${esc(n.short_name)}. Reforming the army once your reign has begun demands years of drill and heavy treasure.</p>`,
      body: `
        <div role="list" class="choices">
          ${doctrines().map((x) => choice({
            key: key(), label: x.name, note: x.id === n.native_doctrine ? "Native to this realm" : "",
            act: "pickDoctrine", a: x.id, selected: x.id === d.id, toggle: true,
          })).join("")}
        </div>
        <div class="dossier">
          <h2 class="sr-only">About ${esc(d.name)}</h2>
          <p class="long">${esc(d.description)}</p>
          <p class="t-good">${esc(d.strengths)}</p>
          <p class="t-bad">${esc(d.weaknesses)}</p>
        </div>`,
      foot: `<span class="spacer"></span><button type="button" class="btn primary" data-act="setupView" data-a="realm" data-primary>Keep this tradition</button>`,
    });
  }

  screens.setup = (ui) => {
    const v = state.setup.view;
    const pageHTML = v === "realm" ? realmView() : v === "tradition" ? traditionView() : v === "ruler" ? rulerView(ui) : titleView(ui);
    const caption = v === "realm" ? "Click a realm on the map to choose it." : "The continent of Kalyria";
    return {
      mode: "beside", caption, html: pageHTML,
      mapClick: v === "realm" ? (owner) => actions.pickNation({ a: owner }) : null,
    };
  };

  screens.setupBack = () => (["tradition", "ruler"].includes(state.setup.view) ? "realm" : "title");

  actions.setupView = (d) => { state.setup.view = d.a; state.ui.feedback = null; render(); };
  actions.pickNation = (d) => {
    state.setup.nation = d.a;
    state.setup.doctrine = "";
    render();
    K.say(`${picked().name} chosen. Its description follows the list of realms.`);
  };
  actions.pickDoctrine = (d) => {
    state.setup.doctrine = d.a;
    render();
    K.say(`${pickedDoctrine().name} chosen. Its strengths and weaknesses follow the list.`);
  };
  actions.beginChronicle = () => {
    const n = picked();
    K.call("POST", "api/games", {
      nation_id: n.id,
      doctrine_id: state.setup.doctrine || n.native_doctrine,
      ruler_name: state.form.rulerName ?? state.ui.account?.ruler_name ?? "",
      seed: state.catalogs?.default_seed ?? null,
    });
  };
})();
