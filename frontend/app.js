(function () {
  const root = document.getElementById("app");
  const mockMode = new URLSearchParams(location.search).get("mock");
  const state = {
    screen: "boot",
    settings: { location_set: false, lat: 45.5017, lon: -73.5673, label: "Montréal, QC", radius_nm: 25, units: "aviation", refresh_s: 300 },
    snapshot: null,
    error: "",
    detectError: "",
    radius: 25,
    lat: "45.5017",
    lon: "-73.5673",
    city: "Montréal, QC",
    scroll: 0,
    countdown: 300,
    source: "adsb.lol",
    callsPerDay: 288,
    limitWarning: "",
    lastRefresh: 0,
    refreshing: false,
    updatedText: "",
  };

  const api = {
    async call(name, ...args) {
      if (window.FLIGHT_LOOKUP_MOCK) {
        return window.FLIGHT_LOOKUP_MOCK[name](...args);
      }
      const runtime = await import("/wails/runtime.js");
      return runtime.Call.ByName("main.App." + name, ...args);
    },
  };

  function badgeClass(code) {
    const c = (code || "").toUpperCase();
    if (c === "AC") return "b-ac";
    if (c === "TS") return "b-ts";
    if (c === "WS") return "b-ws";
    return "b-def";
  }

  function clock() {
    const d = new Date();
    return String(d.getHours()).padStart(2, "0") + ":" + String(d.getMinutes()).padStart(2, "0");
  }

  function intervalLabel(seconds) {
    const s = Number(seconds) || 300;
    if (s < 60) return s + " s";
    if (s % 60 === 0) return (s / 60) + " min";
    return s + " s";
  }

  function countdownLabel(seconds) {
    const s = Math.max(0, Number(seconds) || 0);
    if (s < 60) return s + " s";
    const m = Math.floor(s / 60);
    const r = String(s % 60).padStart(2, "0");
    return m + ":" + r;
  }

  function updateLine() {
    const every = intervalLabel(state.settings.refresh_s || 300);
    return `Next update in ${countdownLabel(state.countdown)} · every ${every}`;
  }

  function callsPerDay(seconds) {
    const s = Number(seconds) || 300;
    return Math.floor(86400 / s);
  }

  function refreshPresets() {
    return state.keySet ? [30, 60, 120, 180, 300, 600, 900] : [60, 120, 180, 300, 600, 900];
  }

  function limitWarning() {
    if (state.limitWarning) return state.limitWarning;
    const calls = callsPerDay(state.settings.refresh_s);
    if (state.source === "adsb.lol" && calls > 500) {
      return `About ${calls} calls/day exceeds adsb.lol's 500/day limit. Manual REFRESH also counts.`;
    }
    return "";
  }

  function flaps(code) {
    const chars = (code || "   ").toUpperCase().padEnd(3, " ").slice(0, 3).split("");
    return chars.map((ch) => `<span class="fl">${ch.trim() ? ch : ""}</span>`).join("");
  }

  function routeText(f) {
    if (f.origin && f.destination) return `${f.origin} → ${f.destination}`;
    return "—";
  }

  function render() {
    root.classList.remove("has-error");
    if (state.screen === "startup") return renderStartup();
    if (state.screen === "settings") return renderSettings();
    if (state.screen === "refresh") return renderRefresh();
    return renderBoard();
  }

  function renderBoard() {
    const snap = state.snapshot || { flights: [], radius_nm: state.settings.radius_nm, location_label: state.settings.label };
    const flights = snap.flights || [];
    const closest = flights[0];
    const scrollable = flights.length > 3;
    const start = scrollable ? state.scroll : 0;
    const visible = flights.slice(start, start + 3);
    const loc = snap.location_label || state.settings.label || "Location";
    const err = snap.error || state.error;
    const failing = Boolean(err);
    const hasData = flights.length > 0 || Boolean(state.updatedText);
    const liveClass = !failing ? "live" : (hasData && snap.stale ? "live stale" : "live offline");
    const liveLabel = !failing ? "LIVE" : (hasData && snap.stale ? "STALE" : "OFFLINE");
    root.dataset.screen = "board";
    root.classList.toggle("has-error", failing);
    root.innerHTML = `
      <div class="hd">
        <div class="loc"><svg><use href="#i-pin"/></svg><div><small>OVERHEAD · DEPARTURE BOARD</small>${escapeHtml(loc)}</div></div>
        <div class="sp"></div>
        <span class="${liveClass}"><i></i>${liveLabel}</span>
        <span class="clock">${clock()}</span>
        <button class="btn icon-btn ghost" data-act="settings" aria-label="Settings"><svg><use href="#i-gear"/></svg></button>
      </div>
      ${closest ? featured(closest) : emptyFeatured(err)}
      <div class="board-wrap ${scrollable ? "scrollable" : ""}">
        <div class="board ${scrollable ? "scrollable" : ""}">
          <div class="brow h"><span></span><span>FLIGHT</span><span>AIRLINE</span><span>ROUTE</span><span style="text-align:right">ALTITUDE</span><span style="text-align:right">DISTANCE</span></div>
          <div class="rows">${flights.length ? visible.map((f, i) => row(f, start + i === 0 && start === 0)).join("") : `<div class="empty">${err ? escapeHtml(boardError(err, false)) : "No flights overhead right now.<br>The board will refresh automatically."}</div>`}</div>
        </div>
        <div class="scroll-btns">
          <button class="btn" data-act="up" aria-label="Scroll up"><svg><use href="#i-up"/></svg></button>
          <button class="btn" data-act="down" aria-label="Scroll down"><svg><use href="#i-down"/></svg></button>
        </div>
      </div>
      <div class="banner ${err ? "show" : ""}">${err ? escapeHtml(boardError(err, flights.length > 0)) : ""}</div>
      <div class="foot">
        <div class="route2">${footerRoute(closest)}<span>${flights.length} flight${flights.length === 1 ? "" : "s"} within ${snap.radius_nm || state.settings.radius_nm} nm</span></div>
        <div class="sp"></div>
        <div class="upd"><b>${updateLine()}</b><br><span class="muted">${state.updatedText ? "Updated " + state.updatedText : "Waiting for first update"}</span></div>
        <button class="btn primary refresh" data-act="refresh"><svg><use href="#i-refresh"/></svg>REFRESH</button>
      </div>`;
  }

  function featured(f) {
    const airline = (f.airline_name || "UNKNOWN AIRLINE").toUpperCase();
    const metaTop = `<b>${escapeHtml(f.aircraft || "Aircraft")}</b>${f.registration ? " · " + escapeHtml(f.registration) : ""}`;
    const track = f.has_track ? ` · track ${String(Math.round(f.track_deg)).padStart(3, "0")}°` : "";
    const metaBot = `${escapeHtml(f.altitude_text)} · ${escapeHtml(f.speed_text)} · ${escapeHtml(f.distance_text)} ${escapeHtml(f.compass || "")}${track}`;
    return `<div class="feat"><div class="top">
      <span class="badge ${badgeClass(f.airline_code)}">${escapeHtml((f.airline_code || "--").slice(0, 2))}</span>
      <div><div class="al">${escapeHtml(airline)} · CLOSEST OVERHEAD</div><div class="fn">${escapeHtml(f.flight_number || f.callsign)}</div></div>
      <div class="meta">${metaTop}<br>${metaBot}</div>
    </div>
    <div class="flaps">${flaps(f.origin)}<span class="arrow">→</span>${flaps(f.destination)}</div></div>`;
  }

  function emptyFeatured(err) {
    const title = err ? "NO UPDATE · WAITING" : "NO FLIGHT · CLOSEST OVERHEAD";
    const code = err ? "WAIT" : "CLEAR";
    const meta = err ? "Updates are failing<br>retrying on the next tick" : `The sky is quiet<br>within ${state.settings.radius_nm} nm`;
    return `<div class="feat"><div class="top">
      <span class="badge b-def">--</span>
      <div><div class="al">${title}</div><div class="fn">${code}</div></div>
      <div class="meta">${meta}</div>
    </div>
    <div class="flaps">${flaps("")}<span class="arrow">→</span>${flaps("")}</div></div>`;
  }

  function row(f, selected) {
    return `<div class="brow ${selected ? "sel" : ""}">
      <span class="badge ${badgeClass(f.airline_code)}">${escapeHtml((f.airline_code || "--").slice(0, 2))}</span>
      <span class="f">${escapeHtml(f.flight_number || f.callsign)}</span>
      <span class="a">${escapeHtml(f.airline_name || f.callsign || "Unknown")}</span>
      <span class="rt">${escapeHtml(routeText(f))}</span>
      <span class="n">${escapeHtml(f.altitude_text)}</span>
      <span class="n">${escapeHtml(f.distance_text)}</span>
    </div>`;
  }

  function footerRoute(f) {
    if (!f || !f.origin || !f.destination) return `<span>No route</span>`;
    return `<span><b>${escapeHtml(f.origin)}</b> → <b>${escapeHtml(f.destination)}</b></span>`;
  }

  function renderStartup() {
    root.dataset.screen = "startup";
    root.innerHTML = `
      <div class="start-hd"><h1>CHOOSE YOUR LOCATION</h1><div class="brand"><svg width="22" height="22"><use href="#i-pin"/></svg>Flight Lookup</div></div>
      <div class="cards">
        <div class="card">
          <div class="bubble"><svg><use href="#i-gps"/></svg></div>
          <h2>DETECT<br>AUTOMATICALLY</h2>
          <p>Use this device's location. You can change it later in Settings.</p>
          <button class="primary" data-act="detect"><svg width="26" height="26"><use href="#i-gps"/></svg>USE MY LOCATION</button>
          <div class="err">${escapeHtml(state.detectError)}</div>
        </div>
        <div class="card hot">
          <div class="bubble"><svg><use href="#i-kb"/></svg></div>
          <h2>ENTER MANUALLY</h2>
          <div class="pair">
            <div><label class="lbl">LATITUDE</label><input id="lat" type="text" value="${escapeHtml(state.lat)}"></div>
            <div><label class="lbl">LONGITUDE</label><input id="lon" type="text" value="${escapeHtml(state.lon)}"></div>
          </div>
          <label class="lbl">OR CITY</label>
          <input id="city" type="text" value="${escapeHtml(state.city)}">
          <label class="lbl">RADIUS</label>
          <div class="radii">
            ${[10, 25, 50, 100].map((n) => `<button data-radius="${n}" class="${state.radius === n ? "on" : ""} ${n === 100 ? "wide" : ""}">${n} nm</button>`).join("")}
          </div>
          <button class="primary" data-act="save"><svg width="26" height="26"><use href="#i-check"/></svg>SAVE LOCATION</button>
          <div class="err" id="save-err"></div>
        </div>
      </div>`;
  }

  function renderSettings() {
    const s = state.settings;
    const unitLabel = s.units === "metric" ? "m · km/h · km" : s.units === "imperial" ? "ft · mph · mi" : s.units === "nautical" ? "ft · kt · nm" : "ft · kt · km";
    root.dataset.screen = "settings";
    root.innerHTML = `
      <div class="set-hd">
        <button class="btn back" data-act="back"><svg width="24" height="24"><use href="#i-back"/></svg>BACK</button>
        <h1>SETTINGS</h1>
        <div class="sp"></div>
        <div class="brand" style="display:flex;align-items:center;gap:8px;color:#f2b632;font-size:24px;font-weight:700"><svg width="22" height="22"><use href="#i-pin"/></svg>${escapeHtml(s.label || "No location")}</div>
      </div>
      <div class="set-grid">
        <div class="set-list">
          <div class="set-row"><div><div class="k">Location</div><div class="s">${s.location_set ? `Manual · ${Number(s.lat).toFixed(4)}, ${Number(s.lon).toFixed(4)}` : "Not set"}</div></div><div class="v">${escapeHtml(s.label || "—")}</div><button class="btn change" data-act="ch-loc">CHANGE</button></div>
          <div class="set-row"><div><div class="k">Search radius</div><div class="s">Flights within this distance</div></div><div class="v">${s.radius_nm} nm</div><button class="btn change" data-act="ch-rad">CHANGE</button></div>
          <div class="set-row"><div><div class="k">Auto-refresh</div><div class="s">About ${callsPerDay(s.refresh_s)} calls/day. Manual REFRESH also counts.</div></div><div class="v">${intervalLabel(s.refresh_s)}</div><button class="btn change" data-act="ch-ref">CHANGE</button></div>
          ${limitWarning() ? `<div class="warn">${escapeHtml(limitWarning())}</div>` : ""}
          <div class="set-row"><div><div class="k">Units</div><div class="s">Altitude and speed</div></div><div class="v">${unitLabel}</div><button class="btn change" data-act="ch-units">CHANGE</button></div>
        </div>
        <div class="side">
          <div class="info"><div class="lbl2">DATA</div><div class="big">${escapeHtml(state.sourceLabel || "Data: adsb.lol (free)")}</div><div class="s">adsbdb for airline and route</div></div>
          <label class="lbl" for="apikey">AIRPLANES.LIVE KEY</label>
          <input id="apikey" type="password" autocomplete="off" placeholder="${state.keySet ? "Key saved" : "Optional key"}">
          <div class="pair">
            <button class="btn change" data-act="save-key">SAVE KEY</button>
            <button class="btn change" data-act="clear-key">CLEAR KEY</button>
          </div>
          <button class="exit" data-act="exit"><svg width="28" height="28"><use href="#i-power"/></svg>EXIT APP</button>
          <div class="hint">Closes the app so it can be restarted.</div>
        </div>
      </div>`;
  }

  function renderRefresh() {
    const current = state.settings.refresh_s || 300;
    root.dataset.screen = "refresh";
    root.innerHTML = `
      <div class="set-hd">
        <button class="btn back" data-act="back-set"><svg width="24" height="24"><use href="#i-back"/></svg>BACK</button>
        <h1>AUTO-REFRESH</h1>
      </div>
      <div class="preset-wrap">
        <div class="preset-grid">
          ${refreshPresets().map((s) => `<button class="btn preset ${s === current ? "on" : ""}" data-act="pick-ref" data-refresh="${s}">${intervalLabel(s)}<small>${callsPerDay(s)}/day</small></button>`).join("")}
        </div>
        <div class="s">About ${callsPerDay(current)} calls/day at every ${intervalLabel(current)}. Manual REFRESH also counts toward the daily limit.</div>
        ${limitWarning() ? `<div class="warn">${escapeHtml(limitWarning())}</div>` : `<div class="s">${state.keySet ? "30 s is available with an airplanes.live key." : "30 s is available only with an airplanes.live key."}</div>`}
      </div>`;
  }

  function boardError(err, hasFlights) {
    const text = String(err || "");
    const lower = text.toLowerCase();
    const rejected = lower.includes("key rejected") || lower.includes("status 403") || lower.includes("api key");
    const unavailable = lower.includes("source unavailable") || lower.includes("status 429");
    let message = text;
    if (rejected) message = "airplanes.live key rejected";
    else if (unavailable) message = "source unavailable";
    if (hasFlights) return message + " Showing last data.";
    return message;
  }

  function escapeHtml(v) {
    return String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  }

  async function refresh(manual) {
    if (state.refreshing) return;
    const now = Date.now();
    if (manual && now - state.lastRefresh < 1000) return;
    state.refreshing = true;
    try {
      const snap = await api.call("RefreshBoard");
      state.snapshot = snap;
      state.error = snap.error || "";
      if (!snap.error) {
        const d = new Date();
        state.updatedText = d.toTimeString().slice(0, 8);
      }
      state.countdown = state.settings.refresh_s || 300;
      state.lastRefresh = Date.now();
      if (state.scroll > Math.max(0, (snap.flights || []).length - 3)) state.scroll = 0;
    } catch (err) {
      state.error = String(err.message || err);
    } finally {
      state.refreshing = false;
      if (state.screen === "board") render();
    }
  }

  async function boot() {
    try {
      const st = await api.call("GetState");
      state.settings = st.settings || st.Settings || state.settings;
      applyState(st);
      const need = st.need_location ?? st.NeedLocation;
      state.radius = state.settings.radius_nm || 25;
      if (need || mockMode === "startup") state.screen = "startup";
      else {
        await refresh(false);
        if (mockMode === "settings-presets") state.screen = "refresh";
        else if (mockMode && mockMode.startsWith("settings")) state.screen = "settings";
        else state.screen = "board";
      }
    } catch (err) {
      state.screen = "startup";
      state.detectError = String(err.message || err);
    }
    render();
  }

  root.addEventListener("click", async (ev) => {
    const radiusBtn = ev.target.closest("[data-radius]");
    if (radiusBtn) {
      state.radius = Number(radiusBtn.dataset.radius);
      render();
      return;
    }
    const btn = ev.target.closest("[data-act]");
    if (!btn) return;
    const act = btn.dataset.act;
    if (act === "settings") { state.screen = "settings"; render(); }
    if (act === "back") { state.screen = state.settings.location_set ? "board" : "startup"; render(); }
    if (act === "back-set") { state.screen = "settings"; render(); }
    if (act === "refresh") refresh(true);
    if (act === "up") { state.scroll = Math.max(0, state.scroll - 1); render(); }
    if (act === "down") {
      const max = Math.max(0, ((state.snapshot && state.snapshot.flights) || []).length - 3);
      state.scroll = Math.min(max, state.scroll + 1);
      render();
    }
    if (act === "detect") {
      try {
        const place = await api.call("DetectLocation");
        state.lat = String(place.Lat ?? place.lat);
        state.lon = String(place.Lon ?? place.lon);
        state.city = place.Label ?? place.label ?? "";
        await savePlace(Number(state.lat), Number(state.lon), state.city);
      } catch (err) {
        state.detectError = "Could not detect location. Enter it manually.";
        render();
      }
    }
    if (act === "save") {
      const latEl = document.getElementById("lat");
      const lonEl = document.getElementById("lon");
      const cityEl = document.getElementById("city");
      state.lat = latEl.value.trim();
      state.lon = lonEl.value.trim();
      state.city = cityEl.value.trim();
      let lat = Number(state.lat);
      let lon = Number(state.lon);
      let label = state.city;
      try {
        if ((!state.lat || !state.lon || Number.isNaN(lat) || Number.isNaN(lon)) && state.city) {
          const place = await api.call("GeocodeCity", state.city);
          lat = place.Lat ?? place.lat;
          lon = place.Lon ?? place.lon;
          label = place.Label ?? place.label ?? state.city;
        }
        await savePlace(lat, lon, label || `${lat.toFixed(4)}, ${lon.toFixed(4)}`);
      } catch (err) {
        const box = document.getElementById("save-err");
        if (box) box.textContent = String(err.message || err);
      }
    }
    if (act === "ch-loc") { state.screen = "startup"; render(); }
    if (act === "ch-rad") {
      const order = [10, 25, 50, 100];
      const next = order[(order.indexOf(state.settings.radius_nm) + 1) % order.length];
      state.settings = await api.call("UpdateSettings", next, state.settings.units, state.settings.refresh_s);
      render();
    }
    if (act === "ch-ref") { state.screen = "refresh"; render(); }
    if (act === "pick-ref") {
      const next = Number(btn.dataset.refresh);
      state.settings = await api.call("UpdateSettings", state.settings.radius_nm, state.settings.units, next);
      state.callsPerDay = callsPerDay(next);
      state.limitWarning = "";
      state.screen = "settings";
      render();
    }
    if (act === "ch-units") {
      const order = ["aviation", "metric", "imperial", "nautical"];
      const next = order[(Math.max(0, order.indexOf(state.settings.units)) + 1) % order.length];
      state.settings = await api.call("UpdateSettings", state.settings.radius_nm, next, state.settings.refresh_s);
      render();
    }
    if (act === "save-key") {
      const input = document.getElementById("apikey");
      const key = input ? input.value.trim() : "";
      const st = await api.call("SetAPIKey", key);
      applyState(st);
      render();
    }
    if (act === "clear-key") {
      const st = await api.call("SetAPIKey", "");
      applyState(st);
      render();
    }
    if (act === "exit") api.call("Quit");
  });

  function applyState(st) {
    if (!st) return;
    state.settings = st.settings || st.Settings || state.settings;
    state.sourceLabel = st.source_label || st.SourceLabel || state.sourceLabel;
    state.source = st.source || st.Source || state.source;
    state.keySet = Boolean(st.key_set ?? st.KeySet);
    if (st.refresh_s || st.RefreshS) state.settings.refresh_s = st.refresh_s || st.RefreshS;
    state.callsPerDay = st.calls_per_day || st.CallsPerDay || callsPerDay(state.settings.refresh_s);
    state.limitWarning = st.limit_warning || st.LimitWarning || "";
  }

  async function savePlace(lat, lon, label) {
    state.settings = await api.call("SaveLocation", lat, lon, label, state.radius);
    state.screen = "board";
    await refresh(false);
    render();
  }

  document.addEventListener("keydown", (ev) => {
    if (ev.key === "Escape") ev.preventDefault();
  });

  setInterval(() => {
    if (state.screen !== "board") return;
    state.countdown = Math.max(0, state.countdown - 1);
    const clockEl = document.querySelector(".clock");
    if (clockEl) clockEl.textContent = clock();
    const upd = document.querySelector(".upd b");
    if (upd) upd.textContent = updateLine();
    if (state.countdown <= 0) refresh(false);
  }, 1000);

  boot();
})();
