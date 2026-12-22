/* Kalyria web interface — title and the two steps before a chronicle begins. */
(() => {
  const { state, screens, actions, esc, choice, page, keys, words, post, render, list } = K;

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

  function titleView(ui) {
    const saves = ui.save_files || [];
    const key = keys();
    return page({
      head: `<h1 class="title-mark">KALYRIA</h1><p class="title-sub">Chronicles of the long descent</p>`,
      body: `
        <p class="premise">Seven classical powers contend around the Gulf of Saron, each raising roads, fleets, temples, and cities whose yearly upkeep presses ever harder upon soil, forest, and mine.</p>
        <p class="premise">Guide your state through fifty years of growth, war, and retrenchment; the chronicle will record how it stood when your rule was done.</p>
        ${ui.feedback && !ui.feedback.ok ? `<div class="result err">${esc(ui.feedback.message)}</div>` : ""}
        <div role="list" class="choices" style="margin-top:auto">
          ${choice({ key: key(), label: "Begin a new chronicle", act: "setupView", a: "realm" })}
          ${choice({ key: key(), label: "Load a saved chronicle", note: saves.length ? `${saves.length} saved` : "None saved yet", act: "setupView", a: "load", disabled: !saves.length })}
          ${choice({ key: key(), label: "Keyboard shortcuts", note: "Every key the game answers to", act: "overlay", a: "help" })}
        </div>`,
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
          <p>${n.total_pop}k souls, ${n.slave_pct}% in bondage. Its soil is ${words.soil(n.soil)}, its public works ${words.works(n.capital_level)}, and its people ${temper(n)} by character.</p>
          <p>Its army fights in the ${esc(d.name)} tradition${changed ? ", by your choice" : ""}.</p>
        </div>`,
      foot: `
        <button type="button" class="btn" data-act="setupView" data-a="title">Back</button>
        <button type="button" class="btn" data-act="setupView" data-a="tradition">Change military tradition</button>
        <span class="spacer"></span>
        <button type="button" class="btn primary" data-act="beginChronicle" data-primary>Rule ${esc(n.short_name)}</button>`,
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

  function loadView(ui) {
    const saves = ui.save_files || [];
    const key = keys();
    return page({
      head: `<h1>Load a saved chronicle</h1>`,
      body: saves.length
        ? `<div role="list" class="choices">${saves.map((f) => choice({ key: key(), label: f.replace(/\.json$/, ""), act: "loadSave", a: f })).join("")}</div>`
        : `<p class="soft">No saved chronicles were found. Begin a new chronicle, then record your progress from the menu.</p>`,
      foot: `<button type="button" class="btn" data-act="setupView" data-a="title">Back</button>`,
    });
  }

  screens.setup = (ui) => {
    const v = state.setup.view;
    const pageHTML = v === "realm" ? realmView() : v === "tradition" ? traditionView() : v === "load" ? loadView(ui) : titleView(ui);
    const caption = v === "realm" ? "Click a realm on the map to choose it." : "The continent of Kalyria";
    return {
      mode: "beside", caption, html: pageHTML,
      mapClick: v === "realm" ? (owner) => actions.pickNation({ a: owner }) : null,
    };
  };

  screens.setupBack = () => (state.setup.view === "tradition" ? "realm" : "title");

  actions.setupView = (d) => { state.setup.view = d.a; render(); };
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
    post("/api/new-game", {
      nation_id: n.id,
      doctrine_id: state.setup.doctrine || n.native_doctrine,
      seed: state.catalogs?.default_seed ?? null,
    });
  };
  actions.loadSave = (d) => { state.overlay = null; post("/api/load-game", { filename: d.a }); };
})();
