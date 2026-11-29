// Radio 2.0 manifest creator. No framework, no network: the form builds the
// manifest, the reference validator (WebAssembly) checks it, and a draft is
// kept in localStorage. Nothing leaves the browser.
(function () {
  "use strict";
  var app = document.getElementById("app");
  if (!app) return;
  var $ = function (id) { return document.getElementById(id); };
  var form = $("form");
  var KEY = "radio2.creator.draft.v1";
  var WELL_KNOWN = "/.well-known/radio-manifest.json";

  var FORMATS = {
    mp3: { mime: "audio/mpeg", protocol: "icecast", hint: "MP3 plays everywhere, so it makes a good fallback. It needs more bitrate than Opus for the same quality." },
    aac: { mime: "audio/aac", protocol: "icecast", hint: "AAC sounds better than MP3 at the same bitrate and plays on nearly every phone and browser." },
    aacp: { mime: "audio/aacp", protocol: "icecast", hint: "AAC+ (HE-AAC) is built for low bitrates, 64 kbit/s and below, such as for mobile listeners." },
    opus: { mime: "audio/ogg; codecs=opus", protocol: "icecast", hint: "Opus gives the best quality per bit, in speech and in music. Put it first, with a fallback below." },
    flac: { mime: "audio/flac", protocol: "icecast", hint: "FLAC is lossless and uses a lot of bandwidth. Offer it as an extra for audiophiles, not as your only stream." },
    hls: { mime: "application/vnd.apple.mpegurl", protocol: "hls", hint: "HLS is a playlist of short segments (a .m3u8 address). It is robust on bad networks, with a longer delay." },
    other: { mime: "", protocol: "http", hint: "Any other audio type: enter its MIME type below. It is served over plain HTTP." }
  };
  var ORDER = ["specVersion", "guid", "manifestUrl", "locked", "name", "tagline", "description", "homepage", "language", "country", "location", "genres", "branding", "broadcast", "streams", "events", "schedule", "contact", "value", "videoStreams", "extensions"];
  var LISTS = { stream: $("streams"), social: $("social"), recipient: $("recipients"), trans: $("transmissions") };
  var TEMPLATES = { stream: "tpl-stream", social: "tpl-social", recipient: "tpl-recipient", trans: "tpl-trans" };
  var BASE_OF = { stream: "/streams", social: "/contact/social", recipient: "/value/recipients", trans: "/broadcast/transmissions" };
  var NAMES = { stream: "Stream", social: "Link", recipient: "Recipient", trans: "Transmission" };
  var ADD_BTN = { stream: "btn-add-stream", social: "btn-add-social", recipient: "btn-add-recipient", trans: "btn-add-trans" };
  var SLOTS = { "streams-err": "stream", "recipients-err": "recipient", "trans-err": "trans", "address-err": "address" };
  var BAND_NAMES = { fm: "FM", am: "AM", lw: "LW", sw: "SW", hd_fm: "HD Radio", hd_am: "HD Radio", dab: "DAB", dab_plus: "DAB+", drm: "DRM", drm_plus: "DRM+", satellite: "Satellite", cable: "Cable", dtv: "Digital TV" };
  // Members each band uses (spec section 2.6); the form shows only these.
  var BAND_FIELDS = {
    fm: ["frequencyMhz", "ecc", "rds/pi", "rds/ps"], am: ["frequencyKhz"], lw: ["frequencyKhz"], sw: ["frequencyKhz"],
    hd_fm: ["frequencyMhz", "subchannel"], hd_am: ["frequencyKhz", "subchannel"], dab: ["block", "serviceId", "ensembleId", "ecc"], dab_plus: ["block", "serviceId", "ensembleId", "ecc"],
    drm: ["frequencyKhz"], drm_plus: ["frequencyMhz"], satellite: ["channel", "provider"], cable: ["channel", "provider"], dtv: ["channel", "provider"]
  };
  var COMMON_TX = ["callSign", "licensedName", "area/city", "area/region", "area/country", "coverage/note", "coverage/url", "regulatorIds/0/authority", "regulatorIds/0/kind", "regulatorIds/0/id"];
  var UPPER = { callSign: 1, block: 1, serviceId: 1, ensembleId: 1, ecc: 1, "rds/pi": 1, "area/country": 1 };

  var state = { urlTouched: false, interacted: false, showAll: false, wasm: "loading", valid: false, genres: [], uid: 0, timer: 0 };
  var carryOf = new WeakMap(); // stream row -> { web, ids (transmission row uids), unknown }
  var extras = new WeakMap(); // members of an imported row that the form has no field for
  var rest = {};              // imported top-level members the form has no field for
  var restSub = {};           // the same, inside branding, events, schedule, contact and value
  var live = document.createElement("p");
  live.className = "sr-only"; live.setAttribute("role", "status"); live.setAttribute("aria-live", "polite");
  app.appendChild(live);
  function say(t) { live.textContent = ""; setTimeout(function () { live.textContent = t; }, 30); }

  // ---------- small helpers ----------
  function val(id) { return $(id).value.trim(); }
  function num(el) {
    var v = el.value.trim();
    return v === "" ? undefined : Number(v);
  }
  function put(o, k, v) { if (v !== undefined && v !== "" && v !== null) o[k] = v; }
  function uuid() {
    if (window.crypto && crypto.randomUUID) return crypto.randomUUID();
    var b = new Uint8Array(16); crypto.getRandomValues(b);
    b[6] = (b[6] & 15) | 64; b[8] = (b[8] & 63) | 128;
    var h = Array.prototype.map.call(b, function (x) { return (x + 256).toString(16).slice(1); }).join("");
    return [h.slice(0, 8), h.slice(8, 12), h.slice(12, 16), h.slice(16, 20), h.slice(20)].join("-");
  }
  function suggestedUrl() {
    try {
      var u = new URL(val("f-homepage"));
      if (u.protocol === "http:" || u.protocol === "https:") return u.origin + WELL_KNOWN;
    } catch (e) { /* not a URL yet */ }
    return "";
  }
  function leftover(obj, known) {
    var out = {}, any = false;
    Object.keys(obj || {}).forEach(function (k) { if (known.indexOf(k) < 0) { out[k] = obj[k]; any = true; } });
    return any ? out : null;
  }
  function isObj(x) { return x && typeof x === "object" && !Array.isArray(x); }

  // ---------- repeatable rows ----------
  function rows(kind) { return Array.prototype.slice.call(LISTS[kind].children); }
  function addRow(kind, data, focus) {
    var tpl = $(TEMPLATES[kind]).content.cloneNode(true);
    var id = ++state.uid;
    tpl.querySelectorAll("[id],[for],[aria-describedby]").forEach(function (el) {
      ["id", "for", "aria-describedby"].forEach(function (a) {
        if (el.hasAttribute(a)) el.setAttribute(a, el.getAttribute(a).replace(/@/g, id));
      });
    });
    var row = tpl.firstElementChild;
    row.dataset.uid = "u" + id;
    extras.set(row, {});
    LISTS[kind].appendChild(row);
    if (kind === "stream") {
      var air = airMode();
      carryOf.set(row, { web: !air, ids: air ? allTrans() : [], unknown: [] });
      fillStream(row, data || {});
    } else if (kind === "trans") fillTrans(row, data || {});
    else if (kind === "social") fillSocial(row, data || {});
    else if (data) fillSimple(row, data);
    if (kind === "stream" && !data && !document.querySelector("[data-role=default]:checked")) row.querySelector("[data-role=default]").checked = true;
    if (kind === "trans" && !data) addToStreams(row.dataset.uid);
    renumber(kind);
    if (focus) row.querySelector("input,select").focus();
    return row;
  }
  function renumber(kind) {
    var list = rows(kind);
    list.forEach(function (row, i) {
      row.dataset.base = BASE_OF[kind] + "/" + i;
      row.querySelector(".n").textContent = i + 1;
    });
    if (kind === "stream") $("streams-empty").hidden = list.length > 0;
    if (kind === "social") $("social-empty").hidden = list.length > 0;
    if (kind === "recipient") splitInfo();
    if (kind === "trans") { $("trans-empty").hidden = list.length > 0; syncCarries(); }
  }
  function airMode() { return $("f-mode-air").checked; }
  function allTrans() { return rows("trans").map(function (r) { return r.dataset.uid; }); }
  // A new transmission is carried by every stream by default: the common case.
  function addToStreams(uid) {
    rows("stream").forEach(function (r) {
      var c = carryOf.get(r); c.web = false;
      if (c.ids.indexOf(uid) < 0) c.ids.push(uid);
    });
  }
  var PLATFORMS = {
    facebook: "https://facebook.com/yourstation", instagram: "https://instagram.com/yourstation", x: "https://x.com/yourstation", threads: "https://threads.net/@yourstation",
    tiktok: "https://tiktok.com/@yourstation", youtube: "https://youtube.com/@yourstation", bluesky: "https://bsky.app/profile/yourstation.bsky.social", mastodon: "https://mastodon.social/@yourstation",
    linkedin: "https://linkedin.com/company/yourstation", snapchat: "https://snapchat.com/add/yourstation", telegram: "https://t.me/yourstation", whatsapp_channel: "https://whatsapp.com/channel/yourchannel",
    discord: "https://discord.gg/yourinvite", twitch: "https://twitch.tv/yourstation", spotify: "https://open.spotify.com/show/yourshow", apple_podcasts: "https://podcasts.apple.com/podcast/yourshow",
    soundcloud: "https://soundcloud.com/yourstation", mixcloud: "https://mixcloud.com/yourstation", website: "https://yourstation.example.com", other: "https://example.com/yourstation"
  };
  // Host suffix -> platform. Mastodon-style /@user URLs are not guessed: any server can host one.
  var HOSTS = { "instagram.com": "instagram", "x.com": "x", "twitter.com": "x", "facebook.com": "facebook", "fb.com": "facebook", "tiktok.com": "tiktok", "youtube.com": "youtube", "youtu.be": "youtube", "bsky.app": "bluesky", "threads.net": "threads", "threads.com": "threads", "t.me": "telegram", "discord.gg": "discord", "discord.com": "discord", "twitch.tv": "twitch", "open.spotify.com": "spotify", "podcasts.apple.com": "apple_podcasts", "soundcloud.com": "soundcloud", "mixcloud.com": "mixcloud", "linkedin.com": "linkedin", "snapchat.com": "snapchat" };
  function detectPlatform(raw) {
    var u;
    try { u = new URL(raw); } catch (e) { return ""; }
    var h = u.hostname.toLowerCase();
    if ((h === "whatsapp.com" || h === "www.whatsapp.com") && u.pathname.indexOf("/channel") === 0) return "whatsapp_channel";
    for (var k in HOSTS) if (h === k || h.slice(-k.length - 1) === "." + k) return HOSTS[k];
    return "";
  }
  function platformHint(row) {
    var v = row.querySelector("[data-role=platform]").value;
    row.querySelector("[data-sub=url]").placeholder = PLATFORMS[v] || "https://instagram.com/yourstation";
  }
  function fillSocial(row, d) {
    var sel = row.querySelector("[data-role=platform]");
    if (typeof d.platform === "string" && d.platform) {
      if (!Array.prototype.some.call(sel.options, function (o) { return o.value === d.platform; })) {
        var o = document.createElement("option"); o.value = d.platform; o.textContent = d.platform; sel.appendChild(o);
      }
      sel.value = d.platform;
    }
    setvEl(row.querySelector("[data-sub=url]"), d.url); setvEl(row.querySelector("[data-sub=label]"), d.label);
    var more = leftover(d, ["platform", "url", "label"]);
    if (more) extras.set(row, more);
    platformHint(row);
  }
  function setvEl(el, v) { if (typeof v === "string") el.value = v; }
  function fillSimple(row, data) {
    var known = [];
    row.querySelectorAll("[data-sub]").forEach(function (el) {
      known.push(el.dataset.sub);
      if (data[el.dataset.sub] !== undefined) el.value = data[el.dataset.sub];
    });
    var more = leftover(data, known.concat(row.dataset.row === "recipient" ? ["type"] : []));
    if (more) extras.set(row, more);
  }
  function formatOf(mime) {
    var m = String(mime || "").toLowerCase().replace(/\s+/g, "");
    if (m.indexOf("opus") >= 0) return "opus";
    if (m === "audio/mpeg" || m === "audio/mp3") return "mp3";
    if (m === "audio/aacp") return "aacp";
    if (m === "audio/aac" || m === "audio/aac+") return "aac";
    if (m === "audio/flac" || m === "audio/x-flac") return "flac";
    if (m === "application/vnd.apple.mpegurl" || m === "application/x-mpegurl") return "hls";
    return "other";
  }
  function fillStream(row, data) {
    var fmt = data.mimeType ? formatOf(data.mimeType) : "opus";
    row.querySelector("[data-role=format]").value = fmt;
    row.querySelector("[data-sub=mimeType]").value = fmt === "other" ? (data.mimeType || "") : "";
    ["url", "bitrate", "sampleRate", "channels"].forEach(function (k) {
      if (data[k] !== undefined) row.querySelector("[data-sub=" + k + "]").value = data[k];
    });
    row.querySelector("[data-role=default]").checked = data["default"] === true;
    if (Array.isArray(data.carries)) {
      var c = carryOf.get(row);
      c.web = data.carries.indexOf("web") >= 0; c.ids = []; c.unknown = data.carries.filter(function (x) { return x !== "web"; });
    }
    var more = leftover(data, ["url", "mimeType", "bitrate", "sampleRate", "channels", "default", "carries"]) || {};
    extras.set(row, more);
    formatChanged(row, true);
  }
  function formatChanged(row, keepProtocol) {
    var fmt = row.querySelector("[data-role=format]").value;
    row.querySelector("[data-role=mime-wrap]").hidden = fmt !== "other";
    row.querySelector(".fmt-hint").textContent = FORMATS[fmt].hint;
    if (!keepProtocol) delete extras.get(row).protocol;
  }
  // ---------- transmissions ----------
  function tget(row, sub) { var el = row.querySelector('[data-sub="' + sub + '"]'); return el ? el.value.trim() : ""; }
  function tfill(row, sub, v) { var el = row.querySelector('[data-sub="' + sub + '"]'); if (el && (typeof v === "string" || typeof v === "number")) el.value = v; }
  function fillTrans(row, d) {
    var band = BAND_FIELDS[d.band] ? d.band : "fm";
    row.querySelector("[data-role=band]").value = band;
    ["frequencyMhz", "frequencyKhz", "subchannel", "block", "channel", "provider", "callSign", "licensedName", "ecc", "serviceId", "ensembleId"].forEach(function (k) { tfill(row, k, d[k]); });
    if (isObj(d.rds)) { tfill(row, "rds/pi", d.rds.pi); tfill(row, "rds/ps", d.rds.ps); }
    if (isObj(d.area)) ["city", "region", "country"].forEach(function (k) { tfill(row, "area/" + k, d.area[k]); });
    if (isObj(d.coverage)) { tfill(row, "coverage/note", d.coverage.note); tfill(row, "coverage/url", d.coverage.url); }
    var more = leftover(d, ["band", "frequencyMhz", "frequencyKhz", "subchannel", "block", "channel", "provider", "callSign", "licensedName", "ecc", "serviceId", "ensembleId", "rds", "area", "coverage", "regulatorIds"]) || {};
    if (Array.isArray(d.regulatorIds) && isObj(d.regulatorIds[0])) {
      ["authority", "kind", "id"].forEach(function (k) { tfill(row, "regulatorIds/0/" + k, d.regulatorIds[0][k]); });
      more.regRest = d.regulatorIds.slice(1);
    }
    extras.set(row, more);
    bandChanged(row);
  }
  function bandChanged(row) {
    var band = row.querySelector("[data-role=band]").value;
    row.querySelectorAll("[data-bands]").forEach(function (el) {
      var on = el.dataset.bands.split(" ").indexOf(band) >= 0;
      el.hidden = !on;
    });
    updateLabel(row);
  }
  function mhz(v) { var n = Number(v); return isFinite(n) && v !== "" ? (Number.isInteger(n) ? n.toFixed(1) : String(n)) : ""; }
  function txLabel(row) {
    var band = row.querySelector("[data-role=band]").value, f = tget(row, "frequencyMhz"), k = tget(row, "frequencyKhz"), sub = tget(row, "subchannel");
    var m = mhz(f), t = "";
    switch (band) {
      case "fm": t = m ? m + " FM" : "FM"; break;
      case "am": t = k ? k + " AM" : "AM"; break;
      case "lw": t = k ? k + " kHz LW" : "Long wave"; break;
      case "sw": t = k ? k + " kHz SW" : "Short wave"; break;
      case "hd_fm": t = (m ? m + " " : "HD Radio ") + (sub ? "HD" + sub : "HD"); break;
      case "hd_am": t = (k ? k + " " : "HD Radio ") + (sub ? "HD" + sub : "HD"); break;
      case "dab": t = "DAB " + tget(row, "block"); break;
      case "dab_plus": t = "DAB+ " + tget(row, "block"); break;
      case "drm": t = k ? "DRM " + k + " kHz" : "DRM"; break;
      case "drm_plus": t = m ? "DRM+ " + m + " MHz" : "DRM+"; break;
      default: t = (tget(row, "provider") + " " + tget(row, "channel")).trim() || BAND_NAMES[band];
    }
    var id = tget(row, "callSign").toUpperCase() || tget(row, "licensedName");
    return (t.trim() + (id ? " " + id : "")).trim();
  }
  function updateLabel(row) { row.querySelector(".label-preview").textContent = txLabel(row); }
  function txBuild(row) {
    var band = row.querySelector("[data-role=band]").value, ex = extras.get(row) || {}, t = {};
    var id = ex.id;
    if (!id) {
      var sub = tget(row, "subchannel");
      var base = (band === "hd_fm" || band === "hd_am") ? "hd" + (sub || "") : band.replace("_", "");
      id = base; var n = 1;
      rows("trans").forEach(function (r) { if (r !== row && r.dataset.autoId === id) id = base + "-" + (++n); });
    }
    row.dataset.autoId = id;
    t.id = id; t.band = band;
    var put2 = function (o, k, sub) { var v = tget(row, sub || k); if (v !== "") o[k] = UPPER[sub || k] ? v.toUpperCase() : v; };
    BAND_FIELDS[band].forEach(function (sub) {
      if (sub.indexOf("rds/") === 0) return;
      var v = tget(row, sub);
      if (v === "") return;
      t[sub] = (/^(frequency|subchannel)/.test(sub)) ? Number(v) : (UPPER[sub] ? v.toUpperCase() : v);
    });
    put2(t, "callSign"); put2(t, "licensedName");
    if (band === "fm") { var r = {}; put2(r, "pi", "rds/pi"); put2(r, "ps", "rds/ps"); if (Object.keys(r).length) t.rds = r; }
    var area = {}; put2(area, "city", "area/city"); put2(area, "region", "area/region"); put2(area, "country", "area/country");
    if (Object.keys(area).length) t.area = area;
    var cov = {}; put2(cov, "note", "coverage/note"); put2(cov, "url", "coverage/url");
    if (Object.keys(cov).length) t.coverage = cov;
    var reg = {}; put2(reg, "authority", "regulatorIds/0/authority"); put2(reg, "kind", "regulatorIds/0/kind"); put2(reg, "id", "regulatorIds/0/id");
    var regs = Object.keys(reg).length ? [reg] : [];
    if (ex.regRest && ex.regRest.length) regs = regs.concat(ex.regRest);
    if (regs.length) t.regulatorIds = regs;
    Object.keys(ex).forEach(function (k) { if (k !== "regRest" && !(k in t)) t[k] = ex[k]; });
    return t;
  }
  // "This stream carries": a checkbox per transmission, kept in step with the transmission rows.
  function syncCarries() {
    var air = airMode(), trs = air ? rows("trans") : [];
    rows("stream").forEach(function (row) {
      var c = carryOf.get(row), box = row.querySelector(".carry-list");
      if (!c) return;
      var want = [{ key: "web", label: "Web only" }].concat(trs.map(function (r) { return { key: r.dataset.uid, label: txLabel(r) || "Transmission" }; }));
      var have = Array.prototype.map.call(box.querySelectorAll("input"), function (i) { return i.dataset.carry; });
      if (have.join("|") !== want.map(function (w) { return w.key; }).join("|")) {
        box.textContent = "";
        want.forEach(function (w) {
          var div = document.createElement("div"), inp = document.createElement("input"), lab = document.createElement("label");
          div.className = "check"; inp.type = "checkbox"; inp.id = "c-" + row.dataset.uid + "-" + w.key; inp.dataset.carry = w.key;
          lab.htmlFor = inp.id; div.appendChild(inp); div.appendChild(lab); box.appendChild(div);
        });
      }
      Array.prototype.forEach.call(box.querySelectorAll("input"), function (inp, i) {
        inp.checked = inp.dataset.carry === "web" ? c.web : c.ids.indexOf(inp.dataset.carry) >= 0;
        inp.nextElementSibling.textContent = want[i].label;
      });
    });
  }
  function carriesFor(row) {
    var c = carryOf.get(row), ids = [];
    if (c.web) return ["web"];
    rows("trans").forEach(function (r) { if (c.ids.indexOf(r.dataset.uid) >= 0) ids.push(r.dataset.autoId || txBuild(r).id); });
    return ids.concat(c.unknown);
  }
  function modeChanged() {
    var air = airMode();
    $("onair-fields").hidden = !air;
    rows("stream").forEach(function (r) {
      var c = carryOf.get(r);
      if (!air) { c.web = true; c.ids = []; c.unknown = []; }
      else if (c.web && rows("trans").length) { c.web = false; c.ids = allTrans(); }
    });
    syncCarries();
  }
  function moveRow(row, dir) {
    var list = row.parentNode, kind = row.dataset.row, sib = dir < 0 ? row.previousElementSibling : row.nextElementSibling;
    var act = dir < 0 ? "up" : "down", what = NAMES[kind].toLowerCase();
    if (!sib) { say("This " + what + " is already " + (dir < 0 ? "first" : "last") + "."); return; }
    list.insertBefore(row, dir < 0 ? sib : sib.nextElementSibling);
    renumber(kind);
    var btn = row.querySelector("[data-act=" + act + "]"); btn.focus();
    say(NAMES[kind] + " moved " + act + " to position " + (rows(kind).indexOf(row) + 1) + " of " + rows(kind).length + ".");
    changed();
  }
  function removeRow(row) {
    var kind = row.dataset.row, list = row.parentNode, i = rows(kind).indexOf(row);
    var next = row.nextElementSibling || row.previousElementSibling;
    list.removeChild(row);
    renumber(kind);
    var target = next ? next.querySelector("[data-act=remove]") : $(ADD_BTN[kind]);
    if (kind === "trans") rows("stream").forEach(function (r) { var c = carryOf.get(r), j = c.ids.indexOf(row.dataset.uid); if (j >= 0) c.ids.splice(j, 1); });
    target.focus();
    say(NAMES[kind] + " " + (i + 1) + " removed. " + rows(kind).length + " left.");
    changed();
  }

  // ---------- genres ----------
  function renderGenres() {
    var ul = $("genre-chips");
    ul.textContent = "";
    state.genres.forEach(function (g, i) {
      var li = document.createElement("li");
      li.appendChild(document.createTextNode(g));
      var b = document.createElement("button");
      b.type = "button"; b.dataset.genre = i; b.setAttribute("aria-label", "Remove genre " + g); b.textContent = "×";
      li.appendChild(b); ul.appendChild(li);
    });
  }
  function commitGenre() {
    var input = $("f-genre-input");
    var parts = input.value.split(",").map(function (s) { return s.trim(); }).filter(Boolean);
    parts.forEach(function (p) {
      var dup = state.genres.some(function (g) { return g.toLowerCase() === p.toLowerCase(); });
      if (!dup && state.genres.length < 10) state.genres.push(p);
    });
    if (parts.length) { input.value = ""; renderGenres(); changed(); }
  }

  // ---------- model -> manifest ----------
  function withRest(key, obj) {
    var extra = restSub[key];
    if (extra) Object.keys(extra).forEach(function (k) { if (!(k in obj)) obj[k] = extra[k]; });
    return obj;
  }
  function build() {
    var p = { specVersion: "0.2" };
    put(p, "guid", val("f-guid")); put(p, "manifestUrl", val("f-manifesturl"));
    if ($("f-locked").checked) p.locked = true;
    put(p, "name", val("f-name")); put(p, "tagline", val("f-tagline")); put(p, "description", val("f-description"));
    put(p, "homepage", val("f-homepage")); put(p, "language", val("f-language")); put(p, "country", val("f-country"));
    if (state.genres.length) p.genres = state.genres.slice();
    var br = {}; put(br, "logo", val("f-logo")); br = withRest("branding", br);
    if (Object.keys(br).length) p.branding = br;

    var seen = {};
    var air = airMode(), trs = air ? rows("trans").map(txBuild) : [];
    var bc = { mode: air ? "on_air" : "web_only" };
    if (trs.length) bc.transmissions = trs;
    p.broadcast = withRest("broadcast", bc);
    p.streams = rows("stream").map(function (row) {
      var fmt = row.querySelector("[data-role=format]").value, ex = extras.get(row) || {}, s = {};
      var sub = function (k) { return row.querySelector("[data-sub=" + k + "]"); };
      var bitrate = num(sub("bitrate")), mime = fmt === "other" ? sub("mimeType").value.trim() : FORMATS[fmt].mime;
      var id = ex.id || (fmt + (bitrate ? "-" + bitrate : ""));
      if (!ex.id) { var n = 1, base = id; while (seen[id]) id = base + "-" + (++n); }
      seen[id] = true;
      s.id = id; s.url = sub("url").value.trim(); s.mimeType = mime; s.protocol = ex.protocol || FORMATS[fmt].protocol;
      put(s, "bitrate", bitrate); put(s, "sampleRate", num(sub("sampleRate"))); put(s, "channels", num(sub("channels")));
      Object.keys(ex).forEach(function (k) { if (!(k in s)) s[k] = ex[k]; });
      if (row.querySelector("[data-role=default]").checked) s["default"] = true;
      s.carries = carriesFor(row);
      if (!s.carries.length) delete s.carries;
      return s;
    });

    var ev = {}; put(ev, "sse", val("f-sse")); put(ev, "poll", val("f-poll")); put(ev, "pollInterval", num($("f-interval")));
    if (Object.keys(ev).length) p.events = withRest("events", ev);
    var sc = {}; put(sc, "timeZone", val("f-tz")); put(sc, "json", val("f-sched-json")); put(sc, "ical", val("f-sched-ical"));
    if (Object.keys(sc).length) p.schedule = withRest("schedule", sc);
    var on = $("f-contact-on").checked, c = {};
    if (on) {
      put(c, "email", val("f-email")); put(c, "phone", val("f-phone")); put(c, "whatsapp", val("f-whatsapp")); put(c, "requestsUrl", val("f-requests"));
      var ad = {};
      put(ad, "label", val("f-addr-label"));
      put(ad, "street", $("f-addr-street").value.split("\n").map(function (x) { return x.trim(); }).filter(Boolean).join("\n"));
      put(ad, "locality", val("f-addr-locality")); put(ad, "region", val("f-addr-region")); put(ad, "postalCode", val("f-addr-postal")); put(ad, "country", val("f-addr-country").toUpperCase());
      ad = withRest("address", ad);
      if (Object.keys(ad).length) c.address = ad;
    }
    var soc = rows("social").map(function (row) {
      var l = {}; put(l, "platform", row.querySelector("[data-sub=platform]").value); put(l, "label", row.querySelector("[data-sub=label]").value.trim());
      l.url = row.querySelector("[data-sub=url]").value.trim();
      return Object.assign(l, extras.get(row) || {});
    });
    if (soc.length) c.social = soc;
    if (on || Object.keys(c).length) p.contact = withRest("contact", c);
    var recs = rows("recipient");
    if (recs.length) {
      var method = $("f-vmethod").value, v = { type: "lightning", method: method };
      put(v, "suggested", val("f-vsuggested"));
      v.recipients = recs.map(function (row) {
        var r = {}, sub = function (k) { return row.querySelector("[data-sub=" + k + "]"); };
        put(r, "name", sub("name").value.trim()); r.type = method === "keysend" ? "node" : "lnaddress";
        r.address = sub("address").value.trim(); put(r, "split", num(sub("split")));
        return Object.assign(r, extras.get(row) || {});
      });
      p.value = withRest("value", v);
    }
    var out = {};
    ORDER.forEach(function (k) { if (k in p) out[k] = p[k]; else if (k in rest) out[k] = rest[k]; });
    Object.keys(rest).forEach(function (k) { if (!(k in out)) out[k] = rest[k]; });
    return out;
  }

  // ---------- manifest -> model ----------
  function clearForm() {
    form.reset();
    ["stream", "social", "recipient", "trans"].forEach(function (k) { LISTS[k].textContent = ""; renumber(k); });
    $("f-mode-web").checked = true; $("onair-fields").hidden = true;
    state.genres = []; renderGenres();
    rest = {}; restSub = {}; state.urlTouched = false;
    form.querySelectorAll("[data-touched]").forEach(function (el) { delete el.dataset.touched; });
  }
  function setv(id, v) { if (typeof v === "string" || typeof v === "number") $(id).value = v; }
  function fill(m) {
    clearForm();
    var known = ["specVersion", "guid", "manifestUrl", "locked", "name", "tagline", "description", "homepage", "language", "country", "genres", "branding", "broadcast", "streams", "events", "schedule", "contact", "value"];
    rest = leftover(m, known) || {};
    setv("f-guid", m.guid); setv("f-manifesturl", m.manifestUrl); $("f-locked").checked = m.locked === true;
    setv("f-name", m.name); setv("f-tagline", m.tagline); setv("f-description", m.description);
    setv("f-homepage", m.homepage); setv("f-language", m.language); setv("f-country", m.country);
    state.urlTouched = !!m.manifestUrl && m.manifestUrl !== suggestedUrl();
    if (Array.isArray(m.genres)) state.genres = m.genres.filter(function (g) { return typeof g === "string"; }).slice(0, 10);
    renderGenres();
    if (isObj(m.branding)) { setv("f-logo", m.branding.logo); restSub.branding = leftover(m.branding, ["logo"]); }
    var bc = isObj(m.broadcast) ? m.broadcast : null;
    if (bc) {
      $(bc.mode === "on_air" ? "f-mode-air" : "f-mode-web").checked = true;
      $("onair-fields").hidden = bc.mode !== "on_air";
      restSub.broadcast = leftover(bc, ["mode", "transmissions"]);
    }
    if (Array.isArray(m.streams)) m.streams.forEach(function (s) { if (isObj(s)) addRow("stream", s); });
    if (bc && Array.isArray(bc.transmissions)) bc.transmissions.forEach(function (t) { if (isObj(t)) addRow("trans", t); });
    resolveCarries();
    if (isObj(m.events)) { setv("f-sse", m.events.sse); setv("f-poll", m.events.poll); setv("f-interval", m.events.pollInterval); restSub.events = leftover(m.events, ["sse", "poll", "pollInterval"]); }
    if (isObj(m.schedule)) { setv("f-tz", m.schedule.timeZone); setv("f-sched-json", m.schedule.json); setv("f-sched-ical", m.schedule.ical); restSub.schedule = leftover(m.schedule, ["timeZone", "json", "ical"]); }
    if (isObj(m.contact)) {
      var ct = m.contact, ad = isObj(ct.address) ? ct.address : null;
      $("f-contact-on").checked = !!(ct.email || ct.phone || ct.whatsapp || ct.requestsUrl || ad || leftover(ct, ["email", "phone", "whatsapp", "requestsUrl", "address", "social"]));
      setv("f-email", ct.email); setv("f-phone", ct.phone); setv("f-whatsapp", ct.whatsapp); setv("f-requests", ct.requestsUrl);
      if (ad) {
        setv("f-addr-label", ad.label); setv("f-addr-street", ad.street); setv("f-addr-locality", ad.locality); setv("f-addr-region", ad.region);
        setv("f-addr-postal", ad.postalCode); setv("f-addr-country", ad.country);
        restSub.address = leftover(ad, ["label", "street", "locality", "region", "postalCode", "country"]);
      }
      if (Array.isArray(ct.social)) ct.social.forEach(function (x) { if (isObj(x)) addRow("social", x); });
      restSub.contact = leftover(ct, ["email", "phone", "whatsapp", "requestsUrl", "address", "social"]);
    }
    if (isObj(m.value)) {
      if (m.value.method === "keysend" || m.value.method === "lnaddress") $("f-vmethod").value = m.value.method;
      setv("f-vsuggested", m.value.suggested);
      if (Array.isArray(m.value.recipients)) m.value.recipients.forEach(function (r) { if (isObj(r)) addRow("recipient", r); });
      restSub.value = leftover(m.value, ["type", "method", "suggested", "recipients"]);
      $("f-vmethod").closest("details").open = true;
    }
    if (!val("f-guid")) $("f-guid").value = uuid();
    syncSections();
  }
  // Imported carries name transmission ids; link them to the rows now that both exist.
  function resolveCarries() {
    var byId = {};
    rows("trans").forEach(function (r) { byId[(extras.get(r) || {}).id] = r.dataset.uid; });
    rows("stream").forEach(function (r) {
      var c = carryOf.get(r), keep = [];
      c.unknown.forEach(function (id) { if (byId[id]) c.ids.push(byId[id]); else keep.push(id); });
      c.unknown = keep;
    });
    syncCarries();
  }
  function syncSections() {
    $("contact-fields").hidden = !$("f-contact-on").checked;
    $("btn-url-reset").hidden = !state.urlTouched;
  }

  // ---------- validation display ----------
  function labelOf(el) {
    var row = el.closest("[data-row]"), l = el.id && document.querySelector('label[for="' + el.id + '"]');
    var t = l ? l.firstChild.textContent.trim() : el.getAttribute("aria-label") || "Field";
    if (row) t = NAMES[row.dataset.row] + " " + (rows(row.dataset.row).indexOf(row) + 1) + ", " + t.toLowerCase();
    return t;
  }
  function ptrOf(el) {
    if (el.dataset.ptr) return el.dataset.ptr;
    var row = el.closest("[data-row]");
    return row && el.dataset.sub ? row.dataset.base + "/" + el.dataset.sub : "";
  }
  function indexFields() {
    var idx = {};
    form.querySelectorAll("[data-ptr],[data-sub]").forEach(function (el) {
      var p = ptrOf(el);
      if (p && !el.closest("[hidden]")) idx[p] = el;
    });
    rows("stream").forEach(function (row) {
      var fmt = row.querySelector("[data-role=format]");
      if (fmt.value !== "other") { idx[row.dataset.base + "/mimeType"] = fmt; idx[row.dataset.base + "/protocol"] = fmt; }
      idx[row.dataset.base] = row.querySelector("[data-sub=url]");
    });
    rows("recipient").forEach(function (row) { idx[row.dataset.base] = row.querySelector("[data-sub=address]"); });
    idx["/schedule"] = $("f-sched-json"); idx["/events"] = $("f-sse"); idx["/value"] = $("f-vmethod");
    rows("stream").forEach(function (row) { var w = row.querySelector("[data-carry=web]"); if (w) idx[row.dataset.base + "/carries"] = w; });
    idx["/broadcast/mode"] = $("f-mode-web"); idx["/broadcast"] = $("trans-err"); idx["/broadcast/transmissions"] = $("trans-err");
    if (!$("contact-fields").hidden) idx["/contact/address"] = $("address-err");
    idx["/streams"] = $("streams-err"); idx["/value/recipients"] = $("recipients-err");
    return idx;
  }
  // One problem per missing member, in plain words.
  function expand(all) {
    var out = [];
    all.forEach(function (prob) {
      var ptr = prob.pointer || "";
      if (/^missing propert/i.test(prob.message)) {
        prob.message.replace(/'([^']+)'/g, function (_, n) { out.push({ pointer: ptr + "/" + n, message: "is required.", kind: prob.kind }); });
      } else if (/minItems/.test(prob.message) && ptr === "/streams") {
        out.push({ pointer: ptr, message: "Add at least one stream.", kind: prob.kind });
      } else if (/minItems/.test(prob.message) && ptr === "/value/recipients") {
        out.push({ pointer: ptr, message: "Add at least one recipient.", kind: prob.kind });
      } else if (/^band \w+ needs \w+/.test(prob.message)) {
        out.push({ pointer: ptr + "/" + prob.message.split(" ")[3], message: "is required for this band.", kind: prob.kind });
      } else if (/on_air needs at least one/.test(prob.message)) {
        out.push({ pointer: "/broadcast/transmissions", message: "Add at least one transmission, or choose Web only.", kind: prob.kind });
      } else out.push(prob);
    });
    return out;
  }
  function targetFor(idx, prob) {
    var p = prob.pointer || "";
    while (p && !idx[p]) p = p.slice(0, p.lastIndexOf("/"));
    return idx[p] || null;
  }
  function clearInline() {
    form.querySelectorAll("[aria-invalid]").forEach(function (el) {
      el.removeAttribute("aria-invalid");
      var d = el.dataset.baseDesc;
      if (d) el.setAttribute("aria-describedby", d); else el.removeAttribute("aria-describedby");
    });
    form.querySelectorAll(".err[data-auto]").forEach(function (p) { p.remove(); });
    Object.keys(SLOTS).forEach(function (id) { $(id).hidden = true; $(id).textContent = ""; });
  }
  function showInline(el, msg) {
    if (el.classList.contains("err")) { el.hidden = false; el.textContent = (el.textContent ? el.textContent + " " : "") + msg; return; }
    if (el.dataset.baseDesc === undefined) el.dataset.baseDesc = el.getAttribute("aria-describedby") || "";
    var wrap = el.closest(".field") || el.parentNode, p = wrap.querySelector(".err[data-auto]");
    if (!p) {
      p = document.createElement("p"); p.className = "err"; p.dataset.auto = "1"; p.id = "e-" + (++state.uid);
      wrap.appendChild(p);
    }
    p.textContent = (p.textContent ? p.textContent + " " : "") + msg;
    el.setAttribute("aria-invalid", "true");
    el.setAttribute("aria-describedby", ((el.dataset.baseDesc ? el.dataset.baseDesc + " " : "") + p.id));
  }
  function render(res) {
    clearInline();
    var idx = indexFields(), list = $("problems"), shown = 0, hidden = 0;
    list.textContent = "";
    var all = expand(res.errors.map(function (e) { e.kind = "error"; return e; }).concat((res.warnings || []).map(function (w) { w.kind = "warning"; return w; })));
    all.forEach(function (prob) {
      var el = targetFor(idx, prob), slot = el && el.classList.contains("err");
      var visible = state.showAll || !el || (slot ? (SLOTS[el.id] === "address" || rows(SLOTS[el.id]).length > 0) : el.dataset.touched);
      if (!visible) { if (prob.kind === "error") hidden++; return; }
      if (el) showInline(el, prob.message === "is required." ? "This is required." : prob.message);
      shown++;
      var li = document.createElement("li"); li.className = prob.kind;
      var text = (prob.kind === "warning" ? "Note: " : "") + (el && !slot ? labelOf(el) + (prob.message === "is required." ? " " : ": ") : "") + prob.message;
      if (el && !slot) {
        var b = document.createElement("button"); b.type = "button"; b.className = "linklike"; b.textContent = text;
        b.addEventListener("click", function () { var d = el.closest("details"); if (d) d.open = true; el.focus && el.focus(); });
        li.appendChild(b);
      } else li.textContent = text;
      list.appendChild(li);
    });
    list.hidden = shown === 0;
    var errs = all.filter(function (x) { return x.kind === "error"; }).length;
    state.valid = state.wasm === "ready" && errs === 0;
    var chip = $("status");
    chip.className = "status-chip";
    if (state.wasm === "failed") chip.textContent = "The validator could not load, so this file is not checked.";
    else if (state.wasm === "loading") chip.textContent = "Loading the validator…";
    else if (state.valid) { chip.textContent = "Valid. Ready to publish."; chip.classList.add("ok"); }
    else if (!state.interacted) chip.textContent = "Start by naming your station.";
    else { chip.textContent = errs + (errs === 1 ? " thing" : " things") + " to fix" + (hidden && !state.showAll ? " (keep going, we will show them as you fill each part in)" : "") + "."; chip.classList.add("bad"); }
    $("btn-download").setAttribute("aria-disabled", state.valid ? "false" : "true");
    $("dl-hint").textContent = state.valid ? "Valid according to the reference validator, running in your browser." : "Fix what is listed above first, then the download is ready.";
    $("btn-copy").setAttribute("aria-disabled", state.valid ? "false" : "true");
    renderPublish();
  }

  // ---------- publish panel ----------
  function hostSnippet(kind, header, link, streamHost) {
    var esc = function (s) { return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;"); };
    var value = link;
    var out = {
      icecast: ["<!-- icecast.xml: inside <icecast> (or inside one <mount>). Needs Icecast 2.4.1 or newer; restart after editing. -->\n<http-headers>\n    <header name=\"Link\" value=\"" + esc(value) + "\" />\n</http-headers>", "Icecast sends this header on every stream response, including HEAD."],
      nginx: ["# in the server or location block that serves or proxies your stream\nadd_header Link '" + value + "' always;", "Reload with nginx -s reload. If a location sets its own add_header, repeat the line there."],
      apache: ["# needs mod_headers\nHeader always set Link \"" + value.replace(/"/g, "\\\"") + "\"", "Put it in the virtual host or .htaccess that serves your stream, then reload Apache."],
      caddy: ["# in the site block that serves or proxies your stream\nheader Link `" + value + "`", "Reload with caddy reload."],
      cloudflare: ["Cloudflare dashboard > Rules > Transform Rules > Modify Response Header > Create rule\nWhen incoming requests match: Hostname equals " + (streamHost || "your-stream-host") + "\nThen: Set static\n  Header name:  Link\n  Value:        " + value, "Use this when your stream is proxied by Cloudflare. It adds the header at the edge."]
    };
    return out[kind];
  }
  function renderPublish() {
    var panel = $("publish");
    panel.hidden = !state.valid;
    if (!state.valid) return;
    var m = build(), url = m.manifestUrl, home = m.homepage, host = "";
    try { host = new URL(m.streams[0].url).host; } catch (e) { /* ignore */ }
    var link = "<" + url + ">; rel=\"radio-manifest\"; type=\"application/radio-manifest+json\"";
    $("pub-url").textContent = url;
    $("pub-link").textContent = "<link rel=\"alternate\" type=\"application/radio-manifest+json\" href=\"" + url + "\">";
    $("pub-header").textContent = "Link: " + link;
    var h = hostSnippet($("host-pick").value, "Link: " + link, link, host);
    $("pub-host").textContent = h[0]; $("pub-host-note").textContent = h[1];
    $("pub-check").textContent = "go install github.com/Tend-Stack/radio2/cmd/radio2@latest\nradio2 validate " + url + "\nradio2 discover " + home;
  }

  // ---------- refresh cycle ----------
  function changed() { state.interacted = true; schedule(); }
  function schedule() { clearTimeout(state.timer); state.timer = setTimeout(refresh, 120); }
  var lastText = "";
  function refresh() {
    rows("trans").forEach(updateLabel); syncCarries();
    var m = build(), text = JSON.stringify(m, null, 2);
    lastText = text;
    $("preview").textContent = text;
    save(text);
    if (state.wasm === "ready") {
      var res;
      try { res = JSON.parse(window.radio2Validate(text)); } catch (e) { res = { ok: false, errors: [{ pointer: "", message: "The validator failed: " + e.message }], warnings: [] }; }
      render(res);
    } else render({ errors: [], warnings: [] });
    $("split-total").textContent = "";
    splitInfo();
  }
  function splitInfo() {
    var list = rows("recipient"), total = 0;
    list.forEach(function (r) { total += Number(r.querySelector("[data-sub=split]").value) || 0; });
    list.forEach(function (r) {
      var s = Number(r.querySelector("[data-sub=split]").value) || 0;
      r.querySelector(".split-help").textContent = total > 0 ? "Gets " + (Math.round(s / total * 1000) / 10) + "% of each payment." : "Shares are relative: 90 and 10 give 90% and 10%.";
    });
    $("split-total").textContent = list.length ? "Total shares: " + total + "." : "";
  }
  function save(text) {
    try { localStorage.setItem(KEY, JSON.stringify({ manifest: text, urlTouched: state.urlTouched })); } catch (e) { /* storage unavailable */ }
  }
  function loadWasm() {
    var url = $("main").dataset.wasm, go = new Go();
    function ready(r) {
      go.run(r.instance);
      if (typeof window.radio2Validate !== "function") throw new Error("validator did not start");
      state.wasm = "ready"; refresh();
    }
    function fail() { state.wasm = "failed"; refresh(); }
    var req = fetch(url);
    (WebAssembly.instantiateStreaming ? WebAssembly.instantiateStreaming(req, go.importObject).catch(function () {
      return fetch(url).then(function (r) { return r.arrayBuffer(); }).then(function (b) { return WebAssembly.instantiate(b, go.importObject); });
    }) : req.then(function (r) { return r.arrayBuffer(); }).then(function (b) { return WebAssembly.instantiate(b, go.importObject); })).then(ready).catch(fail);
  }

  // ---------- events ----------
  form.addEventListener("input", function (e) {
    var t = e.target;
    t.dataset.touched = "1";
    if (t.id === "f-homepage" && !state.urlTouched) $("f-manifesturl").value = suggestedUrl();
    if (t.id === "f-manifesturl") { state.urlTouched = t.value.trim() !== "" && t.value.trim() !== suggestedUrl(); syncSections(); }
    if (t.id === "f-country" || t.id === "f-addr-country") t.value = t.value.toUpperCase();
    if (t.id === "f-contact-on") syncSections();
    if (t.id === "f-genre-input") { if (/,/.test(t.value)) commitGenre(); return; }
    if (t.dataset.role === "format") formatChanged(t.closest("[data-row]"));
    if (t.dataset.role === "band") bandChanged(t.closest("[data-row]"));
    if (t.dataset.role === "platform") { var pr = t.closest("[data-row]"); delete pr.dataset.autoPlatform; platformHint(pr); }
    if (t.dataset.role === "social-url") {
      var sr = t.closest("[data-row]"), ps = sr.querySelector("[data-role=platform]");
      if (!ps.value || sr.dataset.autoPlatform) {
        var g = detectPlatform(t.value.trim());
        if (g) { ps.value = g; sr.dataset.autoPlatform = "1"; platformHint(sr); }
      }
    }
    if (t.name === "broadcast-mode") modeChanged();
    if (t.dataset.carry) {
      var c = carryOf.get(t.closest("[data-row]")), key = t.dataset.carry, i;
      if (key === "web") { c.web = t.checked; if (t.checked) { c.ids = []; c.unknown = []; } }
      else { i = c.ids.indexOf(key); if (t.checked) { c.web = false; if (i < 0) c.ids.push(key); c.unknown = []; } else if (i >= 0) c.ids.splice(i, 1); }
      syncCarries();
    }
    changed();
  });
  form.addEventListener("focusout", function (e) {
    if (e.target.dataset) e.target.dataset.touched = "1";
    if (e.target.id === "f-genre-input") commitGenre();
    if (state.interacted) schedule();
  });
  form.addEventListener("keydown", function (e) {
    if (e.target.id === "f-genre-input") {
      if (e.key === "Enter") { e.preventDefault(); commitGenre(); }
      else if (e.key === "Backspace" && !e.target.value && state.genres.length) { state.genres.pop(); renderGenres(); changed(); }
    } else if (e.key === "Enter" && e.target.tagName === "INPUT") e.preventDefault();
  });
  form.addEventListener("submit", function (e) { e.preventDefault(); });
  form.addEventListener("click", function (e) {
    var b = e.target.closest("button");
    if (!b) return;
    if (b.dataset.genre !== undefined) { state.genres.splice(Number(b.dataset.genre), 1); renderGenres(); $("f-genre-input").focus(); changed(); return; }
    var row = b.closest("[data-row]");
    if (row && b.dataset.act === "up") moveRow(row, -1);
    else if (row && b.dataset.act === "down") moveRow(row, 1);
    else if (row && b.dataset.act === "remove") removeRow(row);
    else if (b.id === "btn-url-reset") { state.urlTouched = false; $("f-manifesturl").value = suggestedUrl(); syncSections(); changed(); $("f-manifesturl").focus(); }
  });
  $("btn-add-stream").addEventListener("click", function () { addRow("stream", null, true); changed(); });
  $("btn-add-social").addEventListener("click", function () { addRow("social", null, true); changed(); });
  $("btn-add-recipient").addEventListener("click", function () { addRow("recipient", null, true); changed(); });
  $("btn-add-trans").addEventListener("click", function () { addRow("trans", null, true); changed(); });
  $("host-pick").addEventListener("change", renderPublish);

  $("btn-download").addEventListener("click", function () {
    if (!state.valid && state.wasm !== "failed") {
      state.showAll = true; state.interacted = true; refresh();
      var first = $("problems").querySelector("button");
      say("The manifest is not valid yet. " + (first ? "Fix the problems listed." : ""));
      if (first) first.focus();
      return;
    }
    var a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([lastText + "\n"], { type: "application/radio-manifest+json" }));
    a.download = "radio-manifest.json";
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(function () { URL.revokeObjectURL(a.href); }, 1000);
    say("Downloaded radio-manifest.json.");
  });
  function copyText(text, btn, label) {
    var done = function () { var old = btn.textContent; btn.textContent = "Copied"; say((label || "Text") + " copied."); setTimeout(function () { btn.textContent = old; }, 1500); };
    if (navigator.clipboard) navigator.clipboard.writeText(text).then(done, function () { say("Copying is blocked in this browser. Select the text and copy it."); });
    else say("Copying is not available in this browser. Select the text and copy it.");
  }
  $("btn-copy").addEventListener("click", function () {
    if (!state.valid) { $("btn-download").click(); return; }
    copyText(lastText + "\n", $("btn-copy"), "Manifest");
  });
  document.querySelectorAll(".snippet").forEach(function (box) {
    var b = document.createElement("button");
    b.type = "button"; b.className = "copy"; b.textContent = "Copy"; b.setAttribute("aria-label", "Copy this snippet");
    b.addEventListener("click", function () { copyText(box.querySelector("code").textContent, b, "Snippet"); });
    box.appendChild(b);
  });

  // import, start over
  function toggleImport(open) {
    $("import-panel").hidden = !open;
    $("btn-import-toggle").setAttribute("aria-expanded", open ? "true" : "false");
    if (open) $("import-text").focus(); else $("btn-import-toggle").focus();
  }
  $("btn-import-toggle").addEventListener("click", function () { toggleImport($("import-panel").hidden); });
  $("btn-import-cancel").addEventListener("click", function () { toggleImport(false); });
  function importText(text) {
    var err = $("import-err"), m;
    err.hidden = true;
    try { m = JSON.parse(text); } catch (e) { err.textContent = "That is not valid JSON: " + e.message; err.hidden = false; return; }
    if (!isObj(m)) { err.textContent = "A manifest is one JSON object, starting with {."; err.hidden = false; return; }
    fill(m); state.interacted = true; state.showAll = true;
    $("import-text").value = ""; $("import-file").value = "";
    toggleImport(false); refresh(); say("Manifest loaded into the form.");
    $("f-name").focus();
  }
  $("btn-import").addEventListener("click", function () { importText($("import-text").value); });
  $("import-file").addEventListener("change", function (e) {
    var f = e.target.files[0];
    if (!f) return;
    if (f.size > 262144) { $("import-err").textContent = "That file is larger than 256 KiB, the limit for a manifest."; $("import-err").hidden = false; return; }
    var r = new FileReader();
    r.onload = function () { $("import-text").value = String(r.result); };
    r.readAsText(f);
  });
  $("btn-reset").addEventListener("click", function () {
    if (!window.confirm("Start over? This clears the form and your saved draft in this browser.")) return;
    try { localStorage.removeItem(KEY); } catch (e) { /* ignore */ }
    clearForm(); $("f-guid").value = uuid();
    state.interacted = false; state.showAll = false; syncSections(); refresh();
    $("draft-note").textContent = "Started over. A new station ID was generated.";
    $("f-name").focus();
  });

  // ---------- tabs: full file, or Station ID only ----------
  var TABS = ["tab-full", "tab-id"];
  var idState = { value: "" };
  function selectTab(id, focus, quiet) {
    TABS.forEach(function (t) {
      var on = t === id, tab = $(t);
      tab.setAttribute("aria-selected", on ? "true" : "false");
      tab.tabIndex = on ? 0 : -1;
      $(tab.getAttribute("aria-controls")).hidden = !on;
    });
    if (focus) $(id).focus();
    if (id === "tab-id" && !idState.value) newId();
    if (!quiet) try { history.replaceState(null, "", id === "tab-id" ? "#id" : location.pathname + location.search); } catch (e) { /* ignore */ }
  }
  function tabFromHash() { selectTab(location.hash === "#id" ? "tab-id" : "tab-full", false, true); }
  $("tabs").addEventListener("click", function (e) { var t = e.target.closest("[role=tab]"); if (t) selectTab(t.id, false); });
  $("tabs").addEventListener("keydown", function (e) {
    var i = TABS.indexOf(document.activeElement.id), n = -1;
    if (i < 0) return;
    if (e.key === "ArrowRight" || e.key === "ArrowDown") n = (i + 1) % TABS.length;
    else if (e.key === "ArrowLeft" || e.key === "ArrowUp") n = (i + TABS.length - 1) % TABS.length;
    else if (e.key === "Home") n = 0;
    else if (e.key === "End") n = TABS.length - 1;
    if (n < 0) return;
    e.preventDefault(); selectTab(TABS[n], true);
  });
  window.addEventListener("hashchange", tabFromHash);

  // ---------- Station ID maker. Nothing here is saved or sent. ----------
  var EXAMPLE_IDS = ["9b2f6c1e-4d3a-5b8e-9f10-2a6c7d8e9f01", "3f0c9a52-7e1b-5d24-8c6a-0b9e4f2d7a13", "6d1e2f30-8a4b-5c6d-9e7f-1a2b3c4d5e6f", "0e9d8c7b-6a5f-4e3d-8c2b-1a0f9e8d7c6b"];
  var UUID_RE = /^([0-9a-f]{8})-([0-9a-f]{4})-([0-9a-f])([0-9a-f]{3})-([0-9a-f])([0-9a-f]{3})-([0-9a-f]{12})$/i;
  // Returns { level: "ok"|"warn"|"bad", text } for a pasted ID.
  function inspectId(raw) {
    var s = raw.trim(), m = UUID_RE.exec(s);
    if (!s) return { level: "", text: "Paste an ID to check it." };
    if (!m) return { level: "bad", text: "This is not a UUID. A UUID has 32 hexadecimal digits in the pattern 8-4-4-4-12, for example 3f0c9a52-7e1b-5d24-8c6a-0b9e4f2d7a13." };
    var low = s.toLowerCase(), v = parseInt(m[3], 16), variant = parseInt(m[5], 16);
    if (/^[0-]+$/.test(low)) return { level: "bad", text: "This is the nil UUID (all zeros). Never use it for a station." };
    if (EXAMPLE_IDS.indexOf(low) >= 0) return { level: "warn", text: "This is one of the documentation-only IDs from the specification. Make your own: never reuse an example." };
    if (variant < 8 || variant > 11) return { level: "warn", text: "The shape is right, but the variant digit is not the one RFC 9562 uses, so this may not be a standard UUID." };
    var out = "Valid UUID, version " + v + (v === 4 ? " (random), the usual choice." : v === 5 ? " (name-based). The specification allows it." : ". The specification names versions 4 and 5; a version 4 ID is the simplest choice.");
    if (s !== low) out += " The manifest needs lowercase, so write it as " + low + ".";
    return { level: v === 4 || v === 5 ? (s === low ? "ok" : "warn") : "warn", text: out };
  }
  function newId() {
    idState.value = uuid();
    $("id-value").textContent = idState.value;
    $("id-line").textContent = "\"guid\": \"" + idState.value + "\"";
    $("id-starter").textContent = JSON.stringify({
      specVersion: "0.2", guid: idState.value, manifestUrl: "https://example.com/.well-known/radio-manifest.json",
      name: "Your station name", homepage: "https://example.com/", language: "en",
      streams: [{ id: "main", url: "https://stream.example.com/live", mimeType: "audio/mpeg" }]
    }, null, 2);
  }
  $("btn-id-new").addEventListener("click", function () { newId(); $("id-value").focus(); say("New Station ID made."); });
  $("btn-id-copy").addEventListener("click", function () { copyText(idState.value, $("btn-id-copy"), "Station ID"); });
  $("btn-id-full").addEventListener("click", function () {
    if (state.interacted && val("f-guid") && val("f-guid") !== idState.value && !window.confirm("Your draft already has a Station ID. Replace it with this one?")) return;
    $("f-guid").value = idState.value; $("f-guid").dataset.touched = "1";
    selectTab("tab-full", false); changed(); $("f-name").focus();
    say("Station ID added to the full form.");
  });
  $("id-check").addEventListener("input", function (e) {
    var r = inspectId(e.target.value), out = $("id-check-result");
    out.textContent = r.text; out.className = "id-result" + (r.level ? " " + r.level : "");
  });

  // ---------- start ----------
  var tzs = [];
  try { tzs = Intl.supportedValuesOf("timeZone"); } catch (e) { tzs = ["UTC", "America/New_York", "America/Chicago", "America/Los_Angeles", "America/Santo_Domingo", "Europe/London", "Europe/Madrid", "Europe/Berlin", "Asia/Tokyo", "Australia/Sydney"]; }
  tzs.forEach(function (z) { var o = document.createElement("option"); o.value = z; $("dl-tz").appendChild(o); });
  try { $("f-tz").placeholder = Intl.DateTimeFormat().resolvedOptions().timeZone || "America/New_York"; } catch (e) { /* keep default */ }

  var restored = false;
  try {
    var raw = localStorage.getItem(KEY);
    if (raw) {
      var d = JSON.parse(raw), m = JSON.parse(d.manifest);
      fill(m); state.urlTouched = !!d.urlTouched; syncSections(); restored = true;
      state.interacted = !!(m.name || m.homepage || (m.streams && m.streams.length));
    }
  } catch (e) { restored = false; }
  if (!restored) { clearForm(); $("f-guid").value = uuid(); }
  $("draft-note").textContent = restored ? "Your earlier draft was restored from this browser." : "Your draft is saved in this browser as you type.";
  app.hidden = false; $("id-app").hidden = false; $("tabs").hidden = false;
  if (!rows("stream").length) $("streams-empty").hidden = false;
  $("social-empty").hidden = rows("social").length > 0; $("trans-empty").hidden = rows("trans").length > 0; $("onair-fields").hidden = !airMode(); syncCarries();
  refresh();
  tabFromHash();
  loadWasm();
})();
