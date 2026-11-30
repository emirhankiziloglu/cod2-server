"use strict";

// ------------------------------------------------------------------ icons (Lucide)
const ICONS = {
  dash: '<rect width="7" height="9" x="3" y="3" rx="1"/><rect width="7" height="5" x="14" y="3" rx="1"/><rect width="7" height="9" x="14" y="12" rx="1"/><rect width="7" height="5" x="3" y="16" rx="1"/>',
  flag: '<path d="M4 15s1-1 4-1 5 2 8 2 4-1 4-1V3s-1 1-4 1-5-2-8-2-4 1-4 1z"/><line x1="4" x2="4" y1="22" y2="15"/>',
  map: '<path d="M14.106 5.553a2 2 0 0 0 1.788 0l3.659-1.83A1 1 0 0 1 21 4.619v12.764a1 1 0 0 1-.553.894l-4.553 2.277a2 2 0 0 1-1.788 0l-4.212-2.106a2 2 0 0 0-1.788 0l-3.659 1.83A1 1 0 0 1 3 19.381V6.618a1 1 0 0 1 .553-.894l4.553-2.277a2 2 0 0 1 1.788 0z"/><path d="M15 5.764v15"/><path d="M9 3.236v15"/>',
  server: '<rect width="20" height="8" x="2" y="2" rx="2"/><rect width="20" height="8" x="2" y="14" rx="2"/><line x1="6" x2="6.01" y1="6" y2="6"/><line x1="6" x2="6.01" y1="18" y2="18"/>',
  ban: '<circle cx="12" cy="12" r="10"/><path d="m4.9 4.9 14.2 14.2"/>',
  target: '<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="6"/><circle cx="12" cy="12" r="2"/>',
  link: '<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>',
  log: '<path d="M15 12h-5"/><path d="M15 8h-5"/><path d="M19 17V5a2 2 0 0 0-2-2H4"/><path d="M8 21h12a2 2 0 0 0 2-2v-1a1 1 0 0 0-1-1H11a1 1 0 0 0-1 1v1a2 2 0 1 1-4 0V5a2 2 0 1 0-4 0v2a1 1 0 0 0 1 1h3"/>',
  term: '<polyline points="4 17 10 11 4 5"/><line x1="12" x2="20" y1="19" y2="19"/>',
  logout: '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" x2="9" y1="12" y2="12"/>',
  users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
  activity: '<path d="M22 12h-4l-3 9L9 3l-3 9H2"/>',
  restart: '<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/>',
  skip: '<polygon points="5 4 15 12 5 20 5 4"/><line x1="19" x2="19" y1="5" y2="19"/>',
  power: '<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.77.04"/>',
  send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
  userx: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><line x1="17" x2="22" y1="8" y2="13"/><line x1="22" x2="17" y1="8" y2="13"/>',
  copy: '<rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>',
  up: '<path d="m18 15-6-6-6 6"/>',
  down: '<path d="m6 9 6 6 6-6"/>',
  menu: '<line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="18" y2="18"/>',
  x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
  alert: '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
  plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
  trash: '<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>',
  cross: '<circle cx="12" cy="12" r="10"/><line x1="22" x2="18" y1="12" y2="12"/><line x1="6" x2="2" y1="12" y2="12"/><line x1="12" x2="12" y1="6" y2="2"/><line x1="12" x2="12" y1="22" y2="18"/>',
  play: '<polygon points="6 3 20 12 6 21 6 3"/>',
  key: '<circle cx="7.5" cy="15.5" r="5.5"/><path d="m21 2-9.6 9.6"/><path d="m15.5 7.5 3 3L22 7l-3-3"/>',
  eye: '<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>',
};
const ic = (n, cls = "") => `<svg class="i ${cls}" viewBox="0 0 24 24" aria-hidden="true">${ICONS[n] || ""}</svg>`;

// ------------------------------------------------------------------ utils
const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const stripColors = (s) => String(s ?? "").replace(/\^./g, "");

async function api(method, url, body) {
  const opt = { method, headers: { "X-Panel": "1" }, credentials: "same-origin" };
  if (body !== undefined) { opt.headers["Content-Type"] = "application/json"; opt.body = JSON.stringify(body); }
  let res;
  try { res = await fetch(url, opt); } catch { throw new Error("Panele ulaşılamadı. İnternet bağlantını kontrol et."); }
  let data = {};
  try { data = await res.json(); } catch { /* empty */ }
  if (res.status === 401 && url !== "/api/login") { state.authed = false; render(); throw new Error("Oturum süresi doldu"); }
  if (!res.ok) throw new Error(data.error || `Hata (${res.status})`);
  return data;
}

function toast(msg, bad = false) {
  const el = document.createElement("div");
  el.className = "toast" + (bad ? " bad" : "");
  el.innerHTML = (bad ? ic("alert") : "") + `<span>${esc(msg)}</span>`;
  $("#toasts").append(el);
  setTimeout(() => el.remove(), bad ? 6000 : 3500);
}

function confirmDialog({ title, text, confirm = "Onayla", danger = true }) {
  return new Promise((resolve) => {
    const d = document.createElement("dialog");
    d.innerHTML = `<form method="dialog" class="dlg">
      <div class="ico ${danger ? "" : "warn"}">${ic("alert")}</div>
      <h2>${esc(title)}</h2><p>${esc(text)}</p>
      <div class="acts"><button class="btn" value="no" autofocus>Vazgeç</button>
      <button class="btn ${danger ? "danger" : "primary"}" value="yes">${esc(confirm)}</button></div></form>`;
    document.body.append(d);
    d.addEventListener("close", () => { resolve(d.returnValue === "yes"); d.remove(); });
    d.showModal();
  });
}

async function busy(btn, fn) {
  if (!btn || btn.disabled) return;
  const html = btn.innerHTML;
  btn.disabled = true;
  btn.innerHTML = `<span class="spin" aria-hidden="true"></span>${btn.textContent.trim() ? `<span>${esc(btn.textContent.trim())}</span>` : ""}`;
  try { await fn(); } catch (e) { toast(e.message, true); } finally { btn.disabled = false; btn.innerHTML = html; }
}

function pingClass(p) {
  const n = parseInt(p, 10);
  if (isNaN(n)) return "muted";
  return n < 70 ? "ping-good" : n < 120 ? "ping-mid" : "ping-bad";
}
function sinceText(iso) {
  if (!iso) return "";
  const s = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000);
  if (s < 90) return "1 dk'dan az";
  if (s < 3600) return `${Math.round(s / 60)} dk`;
  if (s < 86400) return `${Math.floor(s / 3600)} sa ${Math.round((s % 3600) / 60)} dk`;
  return `${Math.floor(s / 86400)} gün`;
}

// ------------------------------------------------------------------ state & routing
const state = { authed: null, meta: null, live: null, settings: null, logFilter: "all", consoleOut: "", consoleHist: [] };
const ROUTES = [
  { id: "", title: "Genel bakış", icon: "dash", group: "Sunucu" },
  { id: "mac", title: "Maç ayarları", icon: "flag", group: "Sunucu" },
  { id: "haritalar", title: "Harita rotasyonu", icon: "map", group: "Sunucu" },
  { id: "silahlar", title: "Silahlar", icon: "target", group: "Sunucu" },
  { id: "kayitlar", title: "Olay günlüğü", icon: "log", group: "İzleme" },
  { id: "yasaklar", title: "Yasaklar", icon: "ban", group: "Yönetim" },
  { id: "konsol", title: "Konsol", icon: "term", group: "Yönetim" },
  { id: "sunucu", title: "Sunucu ayarları", icon: "server", group: "Yönetim" },
];
const route = () => location.hash.replace(/^#\/?/, "").split("?")[0];
let dirty = false;
let pollTimer = null;

window.addEventListener("hashchange", () => {
  if (dirty && !window.confirm("Kaydedilmemiş değişiklikler var. Sayfadan çıkılsın mı?")) { history.back(); return; }
  dirty = false;
  render();
});
window.addEventListener("beforeunload", (e) => { if (dirty) { e.preventDefault(); e.returnValue = ""; } });

const gtName = (id) => state.meta?.gametypes.find((g) => g.id === id)?.name || (id || "").toUpperCase();
const gtShort = (id) => state.meta?.gametypes.find((g) => g.id === id)?.short || (id || "").toUpperCase();
const mapName = (id) => state.meta?.maps.find((m) => m.id === id)?.name || id;
const NATION = { american: "Amerikan", british: "İngiliz", russian: "Rus", german: "Alman" };

// ------------------------------------------------------------------ boot
async function boot() {
  try {
    state.meta = await api("GET", "/api/meta");
    state.authed = true;
  } catch { state.authed = false; }
  render();
}

function render() {
  clearInterval(pollTimer);
  if (!state.authed) return renderLogin();
  renderShell();
}

// ------------------------------------------------------------------ login
function renderLogin() {
  $("#app").innerHTML = `<div class="auth"><form class="card" id="login" novalidate>
    <div class="brand-mark">${ic("cross")}</div>
    <div><h1>CoD2 Sunucu Paneli</h1><p>Devam etmek için yönetici şifreni gir.</p></div>
    <div class="field"><label for="pw">Şifre</label>
      <input class="input" id="pw" type="password" autocomplete="current-password" required></div>
    <div class="err" id="lerr" role="alert"></div>
    <button class="btn primary block" type="submit">Giriş yap</button></form></div>`;
  $("#pw").focus();
  $("#login").addEventListener("submit", (e) => {
    e.preventDefault();
    const btn = $("#login button");
    busy(btn, async () => {
      $("#lerr").textContent = "";
      try {
        await api("POST", "/api/login", { password: $("#pw").value });
        await boot();
      } catch (err) { $("#lerr").textContent = err.message; $("#pw").select(); }
    });
  });
}

// ------------------------------------------------------------------ shell
function renderShell() {
  const cur = route();
  const r = ROUTES.find((x) => x.id === cur) || ROUTES[0];
  let groups = "";
  let last = "";
  for (const x of ROUTES) {
    if (x.group !== last) { groups += `<div class="nav-label">${esc(x.group)}</div>`; last = x.group; }
    groups += `<a href="#/${x.id}" ${x.id === r.id ? 'aria-current="page"' : ""}><span class="ib">${ic(x.icon)}</span>${esc(x.title)}</a>`;
  }
  $("#app").innerHTML = `<div class="shell">
    <aside class="sidebar" id="sidebar" aria-label="Ana menü">
      <div class="brand"><div class="brand-mark">${ic("cross")}</div><div><div class="brand-name">CoD2 Sunucu</div><div class="brand-sub">Yönetim paneli</div></div></div>
      <nav class="nav">${groups}</nav>
      <div class="side-foot"><div class="avatar">E</div><div class="who"><b>Yönetici</b><span>cod2.emirhankiziloglu.com</span></div>
        <button class="btn icon" id="logout" title="Çıkış yap" aria-label="Çıkış yap">${ic("logout", "sm")}</button></div>
    </aside>
    <div class="inset">
      <header class="topbar" id="topbar">
        <button class="btn icon menu-btn" id="menu" aria-label="Menüyü aç">${ic("menu", "sm")}</button>
        <div class="crumb">${esc(r.group)} › <b>${esc(r.title)}</b></div>
        <div class="spacer"></div><span id="livebadge"></span>
      </header>
      <main id="main" tabindex="-1"></main>
    </div></div>`;
  $("#logout").onclick = async () => { await api("POST", "/api/logout").catch(() => {}); state.authed = false; render(); };
  $("#menu").onclick = () => {
    const sb = $("#sidebar");
    sb.classList.add("open");
    const scrim = document.createElement("div");
    scrim.className = "scrim";
    scrim.onclick = () => { sb.classList.remove("open"); scrim.remove(); };
    document.body.append(scrim);
    $$("#sidebar a").forEach((a) => a.addEventListener("click", () => scrim.click(), { once: true }));
  };
  const main = $("#main");
  main.addEventListener("scroll", () => {}, { passive: true });
  window.onscroll = () => $("#topbar")?.classList.toggle("scrolled", window.scrollY > 4);
  const pages = { "": pageDashboard, mac: pageMatch, haritalar: pageMaps, silahlar: pageWeapons, kayitlar: pageLog, yasaklar: pageBans, konsol: pageConsole, sunucu: pageServer };
  (pages[r.id] || pageDashboard)(main);
  refreshLiveBadge();
}

async function loadLive() {
  state.live = await api("GET", "/api/state");
  refreshLiveBadge();
  return state.live;
}
function refreshLiveBadge() {
  const el = $("#livebadge");
  if (!el || !state.live) return;
  el.innerHTML = state.live.online
    ? `<span class="badge b-ok">Çevrimiçi · ${state.live.players.length}/${state.live.maxClients}</span>`
    : `<span class="badge b-bad">Çevrimdışı</span>`;
}
async function loadSettings() { state.settings = await api("GET", "/api/settings"); return state.settings; }

function pageHead(title, desc, actions = "") {
  return `<div class="page-head"><div class="grow"><h1>${esc(title)}</h1><p>${desc}</p></div>${actions}</div>`;
}

// ------------------------------------------------------------------ dashboard
function pageDashboard(main) {
  main.innerHTML = pageHead("Genel bakış", "Sunucunun anlık durumu · 3 saniyede bir yenilenir") + `<div id="dash">
    <div class="metrics">${[1, 2, 3, 4].map(() => `<div class="card metric"><div class="skel"></div><div class="skel"></div></div>`).join("")}</div></div>`;
  const tick = async () => {
    try { await loadLive(); drawDashboard(); } catch (e) { if (state.authed) drawDashboardError(e.message); }
  };
  tick();
  pollTimer = setInterval(tick, 3000);
}

function drawDashboardError(msg) {
  const d = $("#dash");
  if (d) d.innerHTML = `<div class="notice bad">${ic("alert")}<div><b>Durum alınamadı.</b> ${esc(msg)}</div></div>`;
}

function drawDashboard() {
  const s = state.live;
  const d = $("#dash");
  if (!d) return;
  // First draw builds the layout; later ticks only replace tiles + table so
  // open selects, typed messages and focus in "quick actions" survive.
  if (!$("#dTiles")) {
    d.innerHTML = `<div id="dNotice"></div><div id="dTiles"></div><div class="cols"><div class="stack"><div id="dTable"></div><div id="dConnect"></div></div><div id="dQa"></div></div>`;
    $("#dQa").innerHTML = quickActionsHtml(s);
    wireQuickActions();
  }
  const lim = s.limit || {};
  const limTxt = s.gametype === "sd"
    ? `${lim.score || "∞"} raund · raund ${lim.roundLength || "?"} dk`
    : `${lim.time ? lim.time + " dk" : "süresiz"} · ${lim.score ? lim.score + " skor" : "skor sınırı yok"}`;
  const tiles = `<div class="metrics">
    <div class="card metric"><div class="metric-top">Durum<span class="ib strong">${ic("server", "sm")}</span></div>
      <div class="metric-value">${s.online ? "Çevrimiçi" : "Çevrimdışı"}</div>
      <div class="metric-ctx">${s.online ? (s.onlineSince ? `Kesintisiz yanıt: ${sinceText(s.onlineSince)}` : "") : esc(s.error || "")}</div></div>
    <div class="card metric"><div class="metric-top">Oyuncular<span class="ib">${ic("users", "sm")}</span></div>
      <div class="metric-value">${s.players.length}<span class="muted"> / ${s.maxClients || "–"}</span></div>
      <div class="metric-ctx">${s.password ? "Giriş şifreli" : "Şifresiz, herkese açık"}</div></div>
    <div class="card metric"><div class="metric-top">Harita ve mod<span class="ib">${ic("flag", "sm")}</span></div>
      <div class="metric-value" title="${esc(mapName(s.map))}">${esc((mapName(s.map) || "–").split(",")[0])}</div>
      <div class="metric-ctx">${esc(gtShort(s.gametype))} · ${esc(limTxt)}</div></div>
    <div class="card metric"><div class="metric-top">Ping<span class="ib">${ic("activity", "sm")}</span></div>
      <div class="metric-value ${s.players.length ? pingClass(s.avgPing) : ""}">${s.players.length ? s.avgPing + " ms" : "–"}</div>
      <div class="metric-ctx">${s.players.length ? `ortalama · en yüksek ${s.maxPing} ms` : "oyuncu yokken ölçülmez"}</div></div>
  </div>`;

  const rows = s.players.slice().sort((a, b) => b.score - a.score).map((p) => `<tr>
      <td><div class="name">${esc(stripColors(p.name))}</div><div class="sub mono">${esc(p.ip || "")}</div></td>
      <td class="n">${p.score}</td>
      <td class="n"><span class="${pingClass(p.ping)}">${esc(p.ping)}</span></td>
      <td class="n hide-sm">${p.rate || ""}</td>
      <td><div class="row-actions">${p.num >= 0 ? `
        <button class="btn icon" data-kick="${p.num}" title="At (kick)" aria-label="${esc(stripColors(p.name))} oyuncusunu at">${ic("userx", "sm")}</button>
        <button class="btn icon danger-outline" data-ban="${p.num}" title="Yasakla" aria-label="${esc(stripColors(p.name))} oyuncusunu yasakla">${ic("ban", "sm")}</button>` : ""}</div></td></tr>`).join("");
  const table = `<div class="card"><div class="card-head"><div class="grow"><h2>Oyuncular</h2><p>Skora göre sıralı · ping 70 ms altı yeşil, 120 ms üstü kırmızı</p></div></div>
    ${s.players.length ? `<div class="tbl-wrap"><table><thead><tr><th>Oyuncu</th><th class="n">Skor</th><th class="n">Ping</th><th class="n hide-sm">Rate</th><th class="n"><span class="hide-sm">İşlem</span></th></tr></thead><tbody>${rows}</tbody></table></div>`
      : `<div class="empty"><b>Sunucuda kimse yok</b>Arkadaşların konsoldan <span class="mono">/connect ${esc(state.meta.address)}</span> yazarak katılabilir.</div>`}</div>`;

  const connect = `<div class="card card-pad connect"><b>Bağlanma adresi</b><code class="mono">/connect ${esc(state.meta.address)}</code>
    <button class="btn sm" id="copyConn">${ic("copy", "sm")}Kopyala</button>
    <button class="btn sm" id="copyInvite" title="Arkadaşların bu linkten tek tıkla katılır">${ic("link", "sm")}Davet linkini kopyala</button><span class="muted">${s.password ? "Önce konsola /password &lt;şifre&gt; yazılmalı" : ""}</span></div>`;

  $("#dNotice").innerHTML = s.online && s.error ? `<div class="notice warn">${ic("alert")}<div>${esc(s.error)}</div></div>` : "";
  $("#dTiles").innerHTML = tiles;
  $("#dTable").innerHTML = table;
  $("#dConnect").innerHTML = connect;
  wirePlayers();
}

function quickActionsHtml(s) {
  const mapOpts = state.meta.maps.map((m) => `<option value="${m.id}" ${m.id === s.map ? "selected" : ""}>${esc(m.name)}</option>`).join("");
  const gtOpts = state.meta.gametypes.map((g) => `<option value="${g.id}" ${g.id === s.gametype ? "selected" : ""}>${esc(g.short)} · ${esc(g.name)}</option>`).join("");
  return `<div class="card" id="qaPanel"><div class="card-head"><div class="grow"><h2>Hızlı işlemler</h2><p>Oyun sırasında anında uygulanır</p></div></div>
    <ul class="qa">
      <li><button class="qa-row" data-act="restart_map"><span class="ib">${ic("restart", "sm")}</span><span class="t"><b>Haritayı yeniden başlat</b><span>Skorlar sıfırlanır, oyuncular kalır</span></span></button></li>
      <li><button class="qa-row" data-act="next_map"><span class="ib">${ic("skip", "sm")}</span><span class="t"><b>Sonraki haritaya geç</b><span>Rotasyondaki sıradaki harita</span></span></button></li>
    </ul>
    <div class="qa-form">
      <div class="field"><label class="lbl" for="qmMap">Harita değiştir</label>
        <select class="input" id="qmMap">${mapOpts}</select>
        <select class="input" id="qmGt" aria-label="Oyun modu">${gtOpts}</select>
        <button class="btn" id="qmGo">${ic("play", "sm")}Şimdi yükle</button></div>
      <div class="field"><label class="lbl" for="qfMode">Eğlence modu</label>
        <div class="inline"><select class="input" id="qfMode">${state.meta.funModes.map((f) => `<option value="${f.id}">${esc(f.name)}</option>`).join("")}</select><button class="btn" id="qfGo">Uygula</button></div>
        <span class="hint">Harita hemen yeniden yüklenir.</span></div>
      <div class="field"><label class="lbl" for="sayText">Oyunculara mesaj</label>
        <div class="inline"><input class="input" id="sayText" maxlength="150" placeholder="Örn. 5 dk sonra harita değişiyor"><button class="btn icon" id="sayGo" aria-label="Mesajı gönder">${ic("send", "sm")}</button></div></div>
    </div></div>`;
}

function wireQuickActions() {
  $$("[data-act]").forEach((b) => b.onclick = async () => {
    const t = b.dataset.act;
    if (t === "restart_map" && !(await confirmDialog({ title: "Harita yeniden başlatılsın mı?", text: "Bu maçın skorları sıfırlanır. Oyuncular sunucuda kalır.", confirm: "Yeniden başlat", danger: false }))) return;
    if (t === "next_map" && !(await confirmDialog({ title: "Sonraki haritaya geçilsin mi?", text: "Mevcut maç biter ve rotasyondaki sıradaki harita yüklenir.", confirm: "Geç", danger: false }))) return;
    busy(b, async () => { await api("POST", "/api/action", { type: t }); toast("Komut gönderildi"); });
  });
  $("#qmGo").onclick = async (e) => {
    const m = $("#qmMap").value, g = $("#qmGt").value;
    if (!(await confirmDialog({ title: `${mapName(m)} yüklensin mi?`, text: `Mod: ${gtName(g)}. Mevcut maç hemen biter.`, confirm: "Yükle", danger: false }))) return;
    busy(e.target.closest("button"), async () => { await api("POST", "/api/map", { map: m, gametype: g }); toast("Harita yükleniyor…"); });
  };
  loadSettings().then((st) => { $("#qfMode").value = st.funMode || ""; }).catch(() => {});
  $("#qfGo").onclick = async (e) => {
    const v = $("#qfMode").value;
    const name = state.meta.funModes.find((f) => f.id === v)?.name || v;
    if (!(await confirmDialog({ title: `Eğlence modu: ${name}`, text: "Harita hemen yeniden yüklenir ve bu maçın skoru sıfırlanır.", confirm: "Uygula", danger: false }))) return;
    busy(e.target.closest("button"), () => saveSettings((x) => { x.funMode = v; }, true));
  };
  const say = () => {
    const v = $("#sayText").value.trim();
    if (!v) return;
    busy($("#sayGo"), async () => { await api("POST", "/api/action", { type: "say", text: v }); $("#sayText").value = ""; toast("Mesaj gönderildi"); });
  };
  $("#sayGo").onclick = say;
  $("#sayText").onkeydown = (e) => { if (e.key === "Enter") say(); };
}

function wirePlayers() {
  $("#copyConn").onclick = () => navigator.clipboard?.writeText(`/connect ${state.meta.address}`).then(() => toast("Kopyalandı"));
  $("#copyInvite").onclick = (e) => busy(e.currentTarget, async () => {
    const r = await api("GET", "/api/invite");
    const url = location.origin + r.path;
    try { await navigator.clipboard.writeText(url); toast("Davet linki kopyalandı. Arkadaşlarına gönder; şifre değişirse eski link kapanır."); }
    catch { window.prompt("Davet linki:", url); }
  });
  $$("[data-kick]").forEach((b) => b.onclick = () => busy(b, async () => {
    await api("POST", `/api/players/${b.dataset.kick}/kick`); toast("Oyuncu atıldı");
  }));
  $$("[data-ban]").forEach((b) => b.onclick = async () => {
    const p = state.live.players.find((x) => String(x.num) === b.dataset.ban);
    if (!(await confirmDialog({ title: `${stripColors(p?.name)} yasaklansın mı?`, text: `IP adresi (${p?.ip}) kalıcı olarak engellenir ve oyuncu atılır. Yasaklar sayfasından kaldırabilirsin.`, confirm: "Yasakla" }))) return;
    busy(b, async () => { await api("POST", `/api/players/${b.dataset.ban}/ban`); toast("Oyuncu yasaklandı"); });
  });
}

// ------------------------------------------------------------------ settings save bar
function saveBar({ reloadOption }) {
  return `<div class="actionbar">
    ${reloadOption ? `<label class="check"><input type="checkbox" id="reloadNow"> Haritayı hemen yeniden yükle <span class="muted hide-sm">(işaretli değilse sonraki haritada)</span></label>` : ""}
    <span class="dirty" id="dirtyMark" hidden>Kaydedilmemiş değişiklik var</span>
    <span class="spacer"></span>
    <button class="btn" id="resetBtn" type="button">Vazgeç</button>
    <button class="btn primary" id="saveBtn" type="submit">Kaydet</button></div>`;
}
function trackDirty(form) {
  const mark = () => { dirty = true; $("#dirtyMark").hidden = false; };
  form.addEventListener("input", mark);
  form.addEventListener("change", (e) => { if (e.target.id !== "reloadNow") mark(); });
  $("#resetBtn").onclick = () => { dirty = false; render(); };
}
async function saveSettings(mutate, reloadNow) {
  const s = structuredClone(await loadSettings());
  mutate(s);
  const r = await api("PUT", "/api/settings", { settings: s, reloadNow });
  dirty = false;
  if (r.warning) toast(r.warning, true); else toast(reloadNow ? "Kaydedildi, harita yeniden yükleniyor" : "Kaydedildi ve uygulandı");
}

// ------------------------------------------------------------------ match settings
async function pageMatch(main) {
  main.innerHTML = pageHead("Maç ayarları", "Oyun modu, süre ve skor sınırları, oynanış kuralları") + `<div class="card card-pad"><div class="skel"></div></div>`;
  let s;
  try { s = await loadSettings(); await loadLive().catch(() => {}); } catch (e) { main.innerHTML += `<div class="notice bad">${esc(e.message)}</div>`; return; }
  const gtChoices = state.meta.gametypes.map((g) => `<label class="choice"><input type="radio" name="gt" value="${g.id}" ${g.id === s.gametype ? "checked" : ""}><b>${esc(g.name)}</b><span>${esc(g.short)}${g.teams ? " · takımlı" : " · herkes tek"}</span></label>`).join("");
  const limRows = state.meta.gametypes.map((g) => {
    const l = s.limits[g.id] || {};
    return `<tr><td><div class="name">${esc(g.name)}</div><div class="sub">${esc(g.short)}</div></td>
      <td class="n"><input class="input narrow num" type="number" min="0" max="240" name="t_${g.id}" value="${l.time ?? 0}" aria-label="${esc(g.short)} süre (dakika)"></td>
      <td class="n"><input class="input narrow num" type="number" min="0" max="10000" name="s_${g.id}" value="${l.score ?? 0}" aria-label="${esc(g.short)} skor sınırı"></td>
      <td class="n">${g.id === "sd" ? `<input class="input narrow num" type="number" min="1" max="10" step="0.5" name="r_sd" value="${l.roundLength ?? 3}" aria-label="S&D raund süresi">` : '<span class="muted">–</span>'}</td></tr>`;
  }).join("");
  const sw = (name, title, desc, on) => `<div class="setrow"><div class="t"><b>${esc(title)}</b><span>${esc(desc)}</span></div><div class="ctl"><label class="switch"><input type="checkbox" name="${name}" ${on ? "checked" : ""} aria-label="${esc(title)}"><span></span></label></div></div>`;
  const live = state.live?.gametype && state.live.gametype !== s.gametype ? `<div class="notice info">${ic("alert")}<div>Kayıtlı mod <b>${esc(gtName(s.gametype))}</b>, ama şu an oynanan <b>${esc(gtName(state.live.gametype))}</b>. Kayıtlı mod sonraki haritada başlar.</div></div>` : "";
  main.innerHTML = pageHead("Maç ayarları", "Oyun modu, süre ve skor sınırları, oynanış kuralları") + live + `<form id="mf" class="card" novalidate>
    <div class="section"><h3>Oyun modu</h3><p class="hint">Rotasyondaki tüm haritalar bu modla oynanır.</p><div class="choices">${gtChoices}</div></div>
    <div class="section"><h3>Süre ve skor sınırları</h3><p class="hint">0 = sınırsız. Süre ve skor değişiklikleri devam eden maça hemen yansır.</p>
      <div class="tbl-wrap"><table><thead><tr><th>Mod</th><th class="n">Süre (dk)</th><th class="n">Skor sınırı</th><th class="n">Raund (dk)</th></tr></thead><tbody>${limRows}</tbody></table></div></div>
    <div class="section"><h3>Oynanış</h3>
      <div class="setrow"><div class="t"><b>Dost ateşi</b><span>Takım arkadaşına hasar verilip verilmeyeceği</span></div><div class="ctl">
        <select class="input" name="ff"><option value="0">Kapalı</option><option value="1">Açık</option><option value="2">Yansıtmalı (hasar atana döner)</option><option value="3">Paylaşımlı</option></select></div></div>
      ${sw("killcam", "Ölüm kamerası", "Ölünce seni vuranın bakış açısını gösterir", s.killcam)}
      ${sw("teamBalance", "Otomatik takım dengesi", "Takımlar arasında 2+ kişi fark olursa dengeler", s.teamBalance)}
      ${sw("forceRespawn", "Zorunlu yeniden doğma", "Ölen oyuncu tuşa basmadan otomatik doğar", s.forceRespawn)}
      ${sw("allowVote", "Oylamaya izin ver", "Oyuncular harita/mod oylaması başlatabilir", s.allowVote)}
    </div>
    <div class="section"><h3>Vuruş hissi</h3><p class="hint">Oyunun kendi ses ve görselleriyle çalışır, oyunculara bir şey indirtmez. Açıp kapatmak devam eden maça hemen yansır.</p>
      ${sw("fxHits", "Gelişmiş vuruş işaretleri", "Kafadan vuruşta kırmızı işaret ve ayrı kafa sesi, öldürünce büyük kırmızı işaret", s.fxHits)}
      ${sw("fxAnnounce", "Öldürme yazıları", "Nişangâhın altında küçük HEADSHOT, DOUBLE KILL, seri yazıları; ilk kan ve seriler sol alttaki akışta", s.fxAnnounce)}
      ${sw("fxStats", "TAB'da kişisel istatistikler", "Skor tablosunun üst satırında herkesin kendi öldürme, ölüm, asist, kafa vuruşu, en uzun seri ve (CTF'te) bayrak sayıları", s.fxStats)}
      ${sw("fxAwards", "Maç sonu ödülleri", "Maç sonu skor tablosunun üst satırında kazanan, MVP, en çok öldüren, kafa vuruşu, en uzun seri ve en çok ölen", s.fxAwards)}
    </div>
    <div class="section"><h3>Eğlence modu</h3><p class="hint">Mod bir sonraki haritada başlar; hemen başlasın istersen alttaki "Haritayı hemen yeniden yükle"yi işaretle. Yerçekimi ve hız anında değişir.</p>
      <div class="choices">${state.meta.funModes.map((f) => `<label class="choice"><input type="radio" name="fun" value="${f.id}" ${f.id === (s.funMode || "") ? "checked" : ""}><b>${esc(f.name)}</b><span>${esc(f.short || "Herkes kendi seçtiği silahla oynar")}</span></label>`).join("")}</div>
      <div class="mt24">
      ${sw("lowGravity", "Düşük yerçekimi", "Daha yükseğe ve uzağa zıplanır", s.lowGravity)}
      ${sw("fastMove", "Hızlı koşu", "Herkes yaklaşık üçte bir daha hızlı koşar", s.fastMove)}
      ${sw("sprint", "Depar (Shift ile koşma)", "Shift'e basılı tutup ileri koşunca birkaç saniye daha hızlı koşulur, sonra dolması gerekir; bayrak taşıyan depar atamaz. Kalan dayanıklılık ekranın alt ortasındaki çubukta görünür. Oyuncuların bir kez Shift'i +holdbreath'e bağlaması gerekir (davet sayfasında komutu var). Anında açılıp kapanır.", s.sprint)}
      <div class="setrow"><div class="t"><b>Depar hız artışı (%)</b><span>Gerçeğe ve yeni CoD oyunlarına yakın değer 50 (normal koşunun 1,5 katı)</span></div><div class="ctl"><input class="input narrow num" type="number" min="10" max="100" name="sprintPct" value="${s.sprintPct ?? 50}" aria-label="Depar hız artışı yüzde"></div></div>
      <div class="setrow"><div class="t"><b>Depar süresi (saniye)</b><span>Dolması bunun yaklaşık iki katı sürer. Ateş edince depar kesilir, Shift'e yeniden basmak gerekir.</span></div><div class="ctl"><input class="input narrow num" type="number" min="2" max="10" name="sprintSecs" value="${s.sprintSecs ?? 5}" aria-label="Depar süresi saniye"></div></div>
      </div>
    </div>
    <div class="section"><h3>Ses</h3><p class="hint">7.1 / surround her oyuncunun kendi bilgisayarında ayarlanır; sunucu değiştiremez. Bu iki ayar ayak seslerini duymayı kolaylaştırır.</p>
      ${sw("quietAmbient", "Ortam sesini kapat", "Haritalardaki rüzgâr ve uzak savaş sesi döngüsü çalmaz, ayak sesleri belirginleşir. Bir sonraki haritada geçerli olur.", s.quietAmbient)}
      ${sw("hifiSound", "Ses kalitesi 44 kHz", "Oyuncuların ses kalitesi 22 kHz'ten 44 kHz'e çıkar (ayak sesleri daha net). Oyuncunun ayarlarına kaydedilir, oyunu bir sonraki açışında geçerli olur.", s.hifiSound)}
    </div>
    ${saveBar({ reloadOption: true })}</form>`;
  $('#mf [name="ff"]').value = String(s.friendlyFire);
  const form = $("#mf");
  trackDirty(form);
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const fd = new FormData(form);
    busy($("#saveBtn"), () => saveSettings((x) => {
      x.gametype = fd.get("gt");
      for (const g of state.meta.gametypes) {
        x.limits[g.id] = { time: +fd.get("t_" + g.id) || 0, score: +fd.get("s_" + g.id) || 0 };
        if (g.id === "sd") x.limits.sd.roundLength = +fd.get("r_sd") || 3;
      }
      x.friendlyFire = +fd.get("ff");
      x.killcam = fd.has("killcam"); x.teamBalance = fd.has("teamBalance");
      x.forceRespawn = fd.has("forceRespawn"); x.allowVote = fd.has("allowVote");
      x.fxHits = fd.has("fxHits"); x.fxAnnounce = fd.has("fxAnnounce"); x.fxAwards = fd.has("fxAwards"); x.fxStats = fd.has("fxStats");
      x.funMode = fd.get("fun") || ""; x.lowGravity = fd.has("lowGravity"); x.fastMove = fd.has("fastMove");
      x.quietAmbient = fd.has("quietAmbient"); x.hifiSound = fd.has("hifiSound"); x.sprint = fd.has("sprint"); x.sprintPct = +fd.get("sprintPct") || 50; x.sprintSecs = +fd.get("sprintSecs") || 5;
    }, $("#reloadNow").checked).then(() => { $("#dirtyMark").hidden = true; }));
  });
}

// ------------------------------------------------------------------ map rotation
async function pageMaps(main) {
  main.innerHTML = pageHead("Harita rotasyonu", "Hangi haritaların hangi sırayla oynanacağı") + `<div class="card card-pad"><div class="skel"></div></div>`;
  let s;
  try { s = await loadSettings(); await loadLive().catch(() => {}); } catch (e) { main.innerHTML += `<div class="notice bad">${esc(e.message)}</div>`; return; }
  let order = s.rotation.slice();
  const allies = { ...(s.allies || {}) };
  const axis = { ...(s.axis || {}) };
  const sideSelect = (m, side) => {
    const isAx = side === "axis";
    const stock = isAx ? "german" : m.allies;
    const picked = isAx ? axis : allies;
    const cur = picked[m.id] || stock;
    const list = isAx ? state.meta.axisNations : state.meta.nations;
    const opts = list.map((n) => `<option value="${n}" ${n === cur ? "selected" : ""}>${NATION[n]}${n === stock ? " (orijinal)" : ""}</option>`).join("");
    const what = isAx ? "Mihver" : "Müttefik";
    return `<select class="input team ${picked[m.id] ? "changed" : ""}" data-side="${side}" data-map="${m.id}" aria-label="${esc(m.name)} ${what.toLowerCase()} takımı" title="${what} takımı">${opts}</select>`;
  };
  const teamSelect = (m) => `<div class="teams">${sideSelect(m, "allies")}<span class="vs" aria-hidden="true">vs</span>${sideSelect(m, "axis")}</div>`;
  const clash = (id) => {
    const m = state.meta.maps.find((x) => x.id === id);
    return (allies[id] || m.allies) === (axis[id] || "german");
  };
  const rest = state.meta.maps.map((m) => m.id).filter((id) => !order.includes(id));
  let all = order.concat(rest);
  const draw = () => {
    const rows = all.map((id) => {
      const on = order.includes(id);
      const pos = on ? order.indexOf(id) + 1 : "";
      return `<div class="maprow ${on ? "" : "off"}">
        <input type="checkbox" data-on="${id}" ${on ? "checked" : ""} aria-label="${esc(mapName(id))} rotasyonda">
        <span class="pos">${pos}</span>
        <div class="t"><b>${esc(mapName(id))}</b><span class="mono">${esc(id)}</span></div>
        ${teamSelect(state.meta.maps.find((m) => m.id === id) || { id, name: id, allies: "american" })}
        <button type="button" class="btn icon" data-up="${id}" ${!on || pos === 1 ? "disabled" : ""} aria-label="${esc(mapName(id))} yukarı taşı">${ic("up", "sm")}</button>
        <button type="button" class="btn icon" data-down="${id}" ${!on || pos === order.length ? "disabled" : ""} aria-label="${esc(mapName(id))} aşağı taşı">${ic("down", "sm")}</button>
        <button type="button" class="btn sm" data-play="${id}" title="Bu haritayı şimdi yükle">${ic("play", "sm")}<span class="hide-sm">Şimdi oyna</span></button></div>`;
    }).join("");
    $("#rotList").innerHTML = rows;
    $("#rotCount").textContent = `${order.length} harita · mod: ${gtName(s.gametype)}`;
    $$("[data-on]").forEach((c) => c.onchange = () => {
      const id = c.dataset.on;
      if (c.checked) order.push(id); else if (order.length > 1) order = order.filter((x) => x !== id); else { c.checked = true; toast("En az bir harita seçili kalmalı", true); return; }
      all = order.concat(all.filter((x) => !order.includes(x)));
      markDirty(); draw();
    });
    $$("[data-side]").forEach((sel) => sel.onchange = () => {
      const m = state.meta.maps.find((x) => x.id === sel.dataset.map);
      const isAx = sel.dataset.side === "axis";
      const picked = isAx ? axis : allies;
      if (sel.value === (isAx ? "german" : m.allies)) delete picked[m.id]; else picked[m.id] = sel.value;
      sel.classList.toggle("changed", !!picked[m.id]);
      const bad = clash(m.id);
      sel.closest(".teams").classList.toggle("clash", bad);
      sel.closest(".teams").title = bad ? "İki taraf aynı ulus olamaz" : "";
      markDirty();
    });
    const move = (id, d) => { const i = order.indexOf(id); const j = i + d; if (j < 0 || j >= order.length) return; [order[i], order[j]] = [order[j], order[i]]; all = order.concat(all.filter((x) => !order.includes(x))); markDirty(); draw(); $(`[data-${d < 0 ? "up" : "down"}="${id}"]`)?.focus(); };
    $$("[data-up]").forEach((b) => b.onclick = () => move(b.dataset.up, -1));
    $$("[data-down]").forEach((b) => b.onclick = () => move(b.dataset.down, 1));
    $$("[data-play]").forEach((b) => b.onclick = async () => {
      if (!(await confirmDialog({ title: `${mapName(b.dataset.play)} şimdi yüklensin mi?`, text: `Mod: ${gtName(s.gametype)}. Mevcut maç hemen biter.`, confirm: "Yükle", danger: false }))) return;
      busy(b, async () => { await api("POST", "/api/map", { map: b.dataset.play, gametype: s.gametype }); toast("Harita yükleniyor…"); });
    });
  };
  const markDirty = () => { dirty = true; $("#dirtyMark").hidden = false; };
  main.innerHTML = pageHead("Harita rotasyonu", "Hangi haritaların hangi sırayla oynanacağı") + `<form id="rf" class="card">
    <div class="card-head"><div class="grow"><h2>Orijinal çok oyunculu haritalar</h2><p id="rotCount"></p></div>
      <button type="button" class="btn sm" id="allOn">Tümünü seç</button></div>
    <p class="hint card-hint">Her harita için iki tarafın ulusunu seç. Askerler, silahlar, telsiz sesleri, bayraklar ve skor tablosu seçilen ulusa göre değişir. İki taraf aynı ulus olamaz. Değişiklik o harita bir sonraki yüklendiğinde geçerli olur; oyunculara bir şey kurdurmaz.</p>
    <div id="rotList"></div>
    <div class="section">${saveBar({ reloadOption: false })}</div></form>`;
  draw();
  $("#allOn").onclick = () => { order = order.concat(state.meta.maps.map((m) => m.id).filter((x) => !order.includes(x))); all = order.slice(); markDirty(); draw(); };
  $("#resetBtn").onclick = () => { dirty = false; render(); };
  $("#rf").addEventListener("submit", (e) => {
    e.preventDefault();
    const curMap = state.live?.map;
    const bad = state.meta.maps.filter((m) => clash(m.id));
    if (bad.length) { toast(`${bad[0].name}: iki taraf aynı ulus olamaz`, true); return; }
    const teamChangedHere = curMap && (((s.allies || {})[curMap] || "") !== (allies[curMap] || "") || ((s.axis || {})[curMap] || "") !== (axis[curMap] || ""));
    busy($("#saveBtn"), () => saveSettings((x) => { x.rotation = order.slice(); x.allies = { ...allies }; x.axis = { ...axis }; }, false).then(() => {
      $("#dirtyMark").hidden = true;
      s.allies = { ...allies };
      s.axis = { ...axis };
      if (teamChangedHere) toast(`${mapName(curMap)} şu an oynanıyor: yeni takımı görmek için “Şimdi oyna” ile yeniden yükle.`);
    }));
  });
}

// ------------------------------------------------------------------ weapons
const NATION_ALL = { american: "Amerikan", british: "İngiliz", russian: "Rus", german: "Alman", all: "Herkes" };
const WEAPON_CLASSES = ["Keskin nişancı", "Tüfek", "Hafif makineli", "Ağır makineli", "Pompalı", "Bomba"];
async function pageWeapons(main) {
  const head = pageHead("Silahlar", "Oyuncuların seçebileceği silahlar ve bombalar");
  main.innerHTML = head + `<div class="card card-pad"><div class="skel"></div></div>`;
  let s;
  try { s = await loadSettings(); } catch (e) { main.innerHTML += `<div class="notice bad">${esc(e.message)}</div>`; return; }
  const off = new Set(s.disabledWeapons || []);
  const groups = WEAPON_CLASSES.map((cls) => ({ cls, items: state.meta.weapons.filter((w) => w.class === cls) })).filter((g) => g.items.length);
  const row = (w) => `<div class="setrow"><div class="t"><b>${esc(w.name)}</b><span>${esc(NATION_ALL[w.nation] || w.nation)}</span></div>
    <div class="ctl"><label class="switch"><input type="checkbox" data-w="${w.id}" ${off.has(w.id) ? "" : "checked"} aria-label="${esc(w.name)} seçilebilir"><span></span></label></div></div>`;
  main.innerHTML = head + `<form id="wf" class="card" novalidate>
    <div class="section"><p class="hint">Kapatılan silah, silah seçim menüsünden hemen kalkar. O silahı zaten seçmiş olan oyuncu, başka bir silah seçene kadar onunla doğmaya devam eder. Müttefik tarafta hangi ulusun silahları çıkacağı, haritanın takımına bağlı (Harita rotasyonu sayfası); Mihver her zaman Alman silahlarını kullanır.</p></div>
    ${groups.map((g) => `<div class="section"><div class="sec-head"><h3>${esc(g.cls)}</h3><button type="button" class="btn sm" data-grp="${esc(g.cls)}"></button></div>${g.items.map(row).join("")}</div>`).join("")}
    ${saveBar({ reloadOption: false })}</form>`;
  const form = $("#wf");
  trackDirty(form);
  const boxes = (cls) => state.meta.weapons.filter((w) => w.class === cls).map((w) => $(`[data-w="${w.id}"]`));
  const label = () => $$("[data-grp]").forEach((b) => { b.textContent = boxes(b.dataset.grp).every((c) => c.checked) ? "Hepsini kapat" : "Hepsini aç"; });
  label();
  form.addEventListener("change", label);
  $$("[data-grp]").forEach((b) => b.onclick = () => {
    const bs = boxes(b.dataset.grp);
    const on = !bs.every((c) => c.checked);
    bs.forEach((c) => { c.checked = on; });
    form.dispatchEvent(new Event("change"));
  });
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const disabled = $$("[data-w]").filter((c) => !c.checked).map((c) => c.dataset.w);
    if (disabled.length === state.meta.weapons.length) { toast("En az bir silah açık kalmalı", true); return; }
    busy($("#saveBtn"), () => saveSettings((x) => { x.disabledWeapons = disabled; }, false).then(() => { $("#dirtyMark").hidden = true; }));
  });
}

// ------------------------------------------------------------------ server settings
async function pageServer(main) {
  main.innerHTML = pageHead("Sunucu ayarları", "Sunucu adı, giriş şifresi, oyuncu sınırı ve panel güvenliği") + `<div class="card card-pad"><div class="skel"></div></div>`;
  let s;
  try { s = await loadSettings(); } catch (e) { main.innerHTML += `<div class="notice bad">${esc(e.message)}</div>`; return; }
  main.innerHTML = pageHead("Sunucu ayarları", "Sunucu adı, giriş şifresi, oyuncu sınırı ve panel güvenliği") + `
  <form id="sf" class="card" novalidate><div class="section"><h3>Sunucu</h3><p class="hint">Kaydedince hemen uygulanır. Oyuncu sınırı sonraki haritada geçerli olur.</p>
    <div class="setrow"><div class="t"><b>Sunucu adı</b><span>Sunucu listesinde görünen ad. ^1 kırmızı, ^7 beyaz gibi renk kodları kullanılabilir.</span></div>
      <div class="ctl"><input class="input" name="hostname" maxlength="60" value="${esc(s.hostname)}" required></div></div>
    <div class="setrow"><div class="t"><b>Giriş şifresi</b><span>Boş bırakılırsa sunucu herkese açık olur. Arkadaşların konsola /password &lt;şifre&gt; yazar.</span></div>
      <div class="ctl"><div class="inline"><input class="input" name="joinPassword" id="jp" type="password" maxlength="32" value="${esc(s.joinPassword)}" autocomplete="off"><button type="button" class="btn icon" id="showJp" aria-label="Şifreyi göster">${ic("eye", "sm")}</button></div></div></div>
    <div class="setrow"><div class="t"><b>Oyuncu sınırı</b><span>8 kişi için 12–16 rahat bir sınır.</span></div>
      <div class="ctl"><input class="input narrow num" type="number" min="2" max="32" name="maxClients" value="${s.maxClients}"></div></div>
    <div class="setrow"><div class="t"><b>Karşılama mesajı</b><span>Bağlanırken yükleme ekranında görünür.</span></div>
      <div class="ctl"><input class="input" name="motd" maxlength="120" value="${esc(s.motd)}"></div></div>
    ${saveBar({ reloadOption: false })}</div></form>
  <div class="card mt24">
    <form id="pf" class="section" novalidate><h3>Panel şifresi</h3><p class="hint">Değiştirince diğer tüm oturumlar kapanır.</p>
      <div class="setrow"><div class="t"><b>Mevcut şifre</b></div><div class="ctl"><input class="input" type="password" name="current" autocomplete="current-password" required></div></div>
      <div class="setrow"><div class="t"><b>Yeni şifre</b><span>En az 10 karakter</span></div><div class="ctl"><input class="input" type="password" name="new" minlength="10" autocomplete="new-password" required></div></div>
      <div class="setrow"><div class="t"></div><div class="ctl"><button class="btn" type="submit">${ic("key", "sm")}Şifreyi değiştir</button></div></div>
    </form>
    <div class="section"><h3 class="ping-bad">Tehlikeli bölge</h3>
      <div class="setrow"><div class="t"><b>Oyun sunucusunu yeniden başlat</b><span>Herkesin bağlantısı kopar, sunucu ~20 saniyede geri gelir. Takılma veya donma olursa kullan.</span></div>
        <div class="ctl"><button class="btn danger-outline" id="restartSrv" type="button">${ic("power", "sm")}Yeniden başlat</button></div></div></div>
  </div>`;
  $("#showJp").onclick = () => { const i = $("#jp"); i.type = i.type === "password" ? "text" : "password"; };
  const form = $("#sf");
  trackDirty(form);
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const fd = new FormData(form);
    busy($("#saveBtn"), () => saveSettings((x) => {
      x.hostname = fd.get("hostname"); x.joinPassword = fd.get("joinPassword");
      x.maxClients = +fd.get("maxClients"); x.motd = fd.get("motd");
    }, false).then(() => { $("#dirtyMark").hidden = true; }));
  });
  $("#pf").addEventListener("submit", (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    busy($("#pf button"), async () => {
      await api("POST", "/api/password", { current: fd.get("current"), new: fd.get("new") });
      e.target.reset(); toast("Panel şifresi değişti");
    });
  });
  $("#restartSrv").onclick = async () => {
    if (!(await confirmDialog({ title: "Oyun sunucusu yeniden başlatılsın mı?", text: "Bağlı oyuncuların hepsi düşer. Sunucu yaklaşık 20 saniye içinde aynı ayarlarla geri gelir.", confirm: "Yeniden başlat" }))) return;
    busy($("#restartSrv"), async () => { await api("POST", "/api/action", { type: "restart_server" }); toast("Sunucu yeniden başlatılıyor…"); });
  };
}

// ------------------------------------------------------------------ bans
async function pageBans(main) {
  const head = pageHead("Yasaklar", "IP adresiyle engellenen oyuncular. CD key kontrolü kapalı olduğu için yasaklar IP üzerinden çalışır.");
  main.innerHTML = head + `<div class="card card-pad"><div class="skel"></div></div>`;
  let s;
  try { s = await loadSettings(); } catch (e) { main.innerHTML += `<div class="notice bad">${esc(e.message)}</div>`; return; }
  const rows = s.bans.map((ip) => `<tr><td class="mono">${esc(ip)}</td><td><div class="row-actions"><button class="btn sm" data-unban="${esc(ip)}">${ic("trash", "sm")}Kaldır</button></div></td></tr>`).join("");
  main.innerHTML = head + `<div class="card">
    <div class="card-head"><div class="grow"><h2>Yasaklı IP'ler</h2><p>${s.bans.length} kayıt · en fazla 60</p></div></div>
    <form id="bf" class="qa-form" novalidate><label class="lbl" for="banIp">IP ekle</label>
      <div class="inline"><input class="input mono" id="banIp" placeholder="85.100.12.34" inputmode="decimal"><button class="btn" type="submit">${ic("plus", "sm")}Yasakla</button></div>
      <p class="hint">Oyunda olan birini yasaklamak için Genel bakış sayfasındaki yasakla düğmesini kullan.</p></form>
    ${s.bans.length ? `<div class="tbl-wrap"><table><thead><tr><th>IP adresi</th><th class="n">İşlem</th></tr></thead><tbody>${rows}</tbody></table></div>` : `<div class="empty"><b>Yasaklı kimse yok</b>Yasakladığın IP'ler burada listelenir.</div>`}</div>`;
  $("#bf").addEventListener("submit", (e) => {
    e.preventDefault();
    busy($("#bf button"), async () => { await api("POST", "/api/bans", { ip: $("#banIp").value }); toast("IP yasaklandı"); render(); });
  });
  $$("[data-unban]").forEach((b) => b.onclick = () => busy(b, async () => {
    await api("DELETE", `/api/bans/${encodeURIComponent(b.dataset.unban)}`); toast("Yasak kaldırıldı"); render();
  }));
}

// ------------------------------------------------------------------ game log
const KINDS = { all: "Tümü", kill: "Öldürmeler", chat: "Sohbet", join: "Giriş / çıkış", game: "Maç" };
const KIND_BADGE = { kill: ["b-bad", "Öldürme"], chat: ["b-info", "Sohbet"], join: ["b-ok", "Giriş"], quit: ["b-neu", "Çıkış"], game: ["b-warn", "Maç"], other: ["b-neu", "Diğer"] };
function pageLog(main) {
  main.innerHTML = pageHead("Olay günlüğü", "Öldürmeler, sohbet, giriş-çıkış ve maç olayları · en yeni üstte, 5 saniyede bir yenilenir") + `<div class="card">
    <div class="tabs" role="tablist">${Object.entries(KINDS).map(([k, v]) => `<button class="tab" role="tab" data-k="${k}" aria-selected="${k === state.logFilter}">${v}</button>`).join("")}</div>
    <ul class="log" id="log"><li><div class="skel"></div></li></ul></div>`;
  $$(".tab").forEach((t) => t.onclick = () => { state.logFilter = t.dataset.k; $$(".tab").forEach((x) => x.setAttribute("aria-selected", x === t)); tick(); });
  const tick = async () => {
    try {
      const { events } = await api("GET", "/api/log");
      const f = state.logFilter;
      const list = events.filter((e) => f === "all" || e.kind === f || (f === "join" && e.kind === "quit"));
      const el = $("#log");
      if (!el) return;
      el.innerHTML = list.length ? list.map((e) => {
        const [cls, label] = KIND_BADGE[e.kind] || KIND_BADGE.other;
        return `<li><time>${esc(e.t)}</time><span class="badge ${cls}">${label}</span><span class="txt">${esc(e.text)}</span></li>`;
      }).join("") : `<li class="empty"><b>Henüz kayıt yok</b>Oyun başladığında olaylar burada görünür.</li>`;
    } catch (e) { const el = $("#log"); if (el) el.innerHTML = `<li class="empty"><b>Günlük okunamadı</b>${esc(e.message)}</li>`; }
  };
  tick();
  pollTimer = setInterval(tick, 5000);
}

// ------------------------------------------------------------------ console
function pageConsole(main) {
  const quick = ["status", "serverinfo", "g_gametype", "sv_maprotation", "listip", "dumpuser 0"];
  main.innerHTML = pageHead("Konsol", "Sunucuya doğrudan RCON komutu gönder. Tüm komutlar panel kaydına yazılır.") + `<div class="card">
    <form id="cf" class="qa-form" novalidate><label class="lbl" for="cmd">Komut</label>
      <div class="inline"><input class="input mono" id="cmd" autocomplete="off" placeholder="örn. status" maxlength="300"><button class="btn primary" type="submit">${ic("send", "sm")}Gönder</button></div>
      <div class="chips">${quick.map((q) => `<button type="button" class="chip mono" data-q="${esc(q)}">${esc(q)}</button>`).join("")}</div></form>
    <pre class="console-out" id="out" aria-live="polite">${esc(state.consoleOut || "Çıktı burada görünür.")}</pre></div>`;
  const run = (cmd) => busy($("#cf button[type=submit]"), async () => {
    const r = await api("POST", "/api/rcon", { cmd });
    state.consoleOut = `> ${cmd}\n${r.output || "(çıktı yok)"}\n\n` + state.consoleOut;
    state.consoleOut = state.consoleOut.slice(0, 20000);
    $("#out").textContent = state.consoleOut;
    state.consoleHist.unshift(cmd);
  });
  let hi = -1;
  $("#cmd").onkeydown = (e) => {
    if (e.key === "ArrowUp" && state.consoleHist.length) { hi = Math.min(hi + 1, state.consoleHist.length - 1); e.target.value = state.consoleHist[hi]; e.preventDefault(); }
    if (e.key === "ArrowDown") { hi = Math.max(hi - 1, -1); e.target.value = hi >= 0 ? state.consoleHist[hi] : ""; e.preventDefault(); }
  };
  $("#cf").addEventListener("submit", (e) => { e.preventDefault(); const c = $("#cmd").value.trim(); if (c) { run(c); $("#cmd").value = ""; hi = -1; } });
  $$("[data-q]").forEach((b) => b.onclick = () => run(b.dataset.q));
  $("#cmd").focus();
}

boot();
