/* Kalyria web interface — signing in with a link sent by email. */
(() => {
  const { state, screens, actions, esc, page, resultLine, render } = K;

  const title = `<h1 class="title-mark">KALYRIA</h1><p class="title-sub">Chronicles of the long descent</p>`;

  function formView(ui) {
    return page({
      head: title,
      body: `
        <p class="premise">Guide one of seven classical powers through fifty years of growth, war, and retrenchment.</p>
        ${resultLine(ui)}
        <h2 class="group-title">Sign in to play</h2>
        <label for="email">Your email address</label>
        <input class="field wide" id="email" type="email" data-model="email" value="${esc(state.form.email ?? "")}" autocomplete="email" aria-describedby="email-hint" />
        <p class="soft" id="email-hint">There is no password. We send you a link that signs you in, and your games are kept under this address.</p>`,
      foot: `<span class="spacer"></span><button type="button" class="btn primary" data-act="askLink" data-primary data-enter>Email me a sign-in link</button>`,
    });
  }

  function sentView(ui) {
    return page({
      head: `<h1>Check your email</h1>`,
      body: `
        ${resultLine(ui)}
        <p class="sentence">Open the link in it within 15 minutes, on whatever device you want to play on. It works once. If nothing has come, look among the junk mail.</p>`,
      foot: `<button type="button" class="btn" data-act="loginForm">Use another address, or send it again</button>`,
    });
  }

  function confirmView(ui) {
    return page({
      head: `<h1>Sign in as ${esc(ui.link_email)}?</h1>`,
      body: `<p class="sentence">You will stay signed in on this device for 30 days, or until you sign out.</p>`,
      foot: `<button type="button" class="btn" data-act="loginForm">Use another address</button><span class="spacer"></span>
        <button type="button" class="btn primary" data-act="finishLogin" data-primary>Sign in</button>`,
    });
  }

  screens.login = (ui) => ({
    mode: "beside",
    caption: "The continent of Kalyria",
    html: { form: formView, sent: sentView, confirm: confirmView }[state.login.view](ui),
  });

  // The server has answered with the sign-in page: which face of it to show?
  screens.loginArrive = (ui) => {
    const asked = state.login.asked;
    state.login.asked = false;
    state.login.view = ui.link_email ? "confirm" : asked && ui.feedback?.ok ? "sent" : "form";
  };

  // If the page was opened from a sign-in link, take the token out of the address and ask whose it is.
  screens.loginFromLink = () => {
    const token = new URLSearchParams(location.search).get("sign-in");
    if (!token) return false;
    state.login.token = token;
    history.replaceState(null, "", location.pathname);
    K.call("POST", "api/login/check", { token });
    return true;
  };

  actions.askLink = () => {
    state.login.asked = true;
    K.call("POST", "api/login", { email: state.form.email ?? "" });
  };
  actions.finishLogin = () => K.call("POST", "api/login/finish", { token: state.login.token });
  actions.loginForm = () => { state.login.view = "form"; state.ui.feedback = null; render(); };
  actions.signOut = () => K.call("POST", "api/logout", {});
})();
