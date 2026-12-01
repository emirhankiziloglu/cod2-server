"use strict";
(() => {
  const $ = (s) => document.querySelector(s);
  const token = location.pathname.split("/").filter(Boolean)[1] || "";
  $("#bat").href = `/davet/${encodeURIComponent(token)}/baglan.bat`;

  let cmd = "";
  $("#copy").onclick = async () => {
    try { await navigator.clipboard.writeText(cmd); $("#copy").textContent = "Kopyalandı"; }
    catch { const r = document.createRange(); r.selectNodeContents($("#cmd")); getSelection().removeAllRanges(); getSelection().addRange(r); }
    setTimeout(() => { $("#copy").textContent = "Kopyala"; }, 1800);
  };

  $("#copySprint").onclick = async () => {
    try { await navigator.clipboard.writeText($("#sprintcmd").textContent); $("#copySprint").textContent = "Kopyalandı"; } catch {}
    setTimeout(() => { $("#copySprint").textContent = "Kopyala"; }, 1800);
  };
  $("#copySnd").onclick = async () => {
    try { await navigator.clipboard.writeText($("#sndcmd").textContent); $("#copySnd").textContent = "Kopyalandı"; } catch {}
    setTimeout(() => { $("#copySnd").textContent = "Kopyala"; }, 1800);
  };

  // Performance line; r_displayRefresh only when the player picked their
  // monitor's rate (a wrong value can leave the screen black).
  const perf = () => {
    const hz = $("#hz").value;
    const parts = ["/com_maxfps 250", "r_swapInterval 0"];
    if (hz) parts.push(`r_displayRefresh ${hz}`);
    parts.push("rate 25000", "cl_maxpackets 100", "snaps 30", "r_texFilterAnisoMax 8", "r_aaSamples 2", "vid_restart");
    $("#perfcmd").textContent = parts.join("; ");
  };
  try { const saved = localStorage.getItem("cod2hz"); if (saved !== null) $("#hz").value = saved; } catch {}
  $("#hz").onchange = () => { try { localStorage.setItem("cod2hz", $("#hz").value); } catch {} perf(); };
  perf();
  $("#copyPerf").onclick = async () => {
    try { await navigator.clipboard.writeText($("#perfcmd").textContent); $("#copyPerf").textContent = "Kopyalandı"; } catch {}
    setTimeout(() => { $("#copyPerf").textContent = "Kopyala"; }, 1800);
  };

  async function load() {
    let d;
    try {
      const r = await fetch(`/api/invite/${encodeURIComponent(token)}`, { cache: "no-store" });
      if (!r.ok) throw new Error();
      d = await r.json();
    } catch {
      $("#status").className = "status off";
      $("#status").lastChild.textContent = "Sunucu bilgisi alınamadı, biraz sonra tekrar dene.";
      return;
    }
    $("#host").textContent = d.hostname || "CoD2 sunucusu";
    document.title = `${d.hostname || "CoD2"} · katıl`;
    $("#addr").textContent = d.address;
    cmd = d.password ? `/password "${d.password}"; connect ${d.address}` : `/connect ${d.address}`;
    $("#cmd").textContent = cmd;
    $("#pwline").hidden = !d.password;
    $("#pw").textContent = d.password || "";
    const st = $("#status");
    if (d.online) {
      st.className = "status on";
      st.lastChild.textContent = `Açık · ${d.players.length}/${d.maxClients} oyuncu · ${d.map} · ${d.gametype}`;
    } else {
      st.className = "status off";
      st.lastChild.textContent = "Sunucu şu an yanıt vermiyor.";
    }
    const list = $("#players");
    list.replaceChildren(...d.players.sort((a, b) => b.score - a.score).map((p) => {
      const li = document.createElement("li");
      const n = document.createElement("span"); n.textContent = p.name;
      const s = document.createElement("span"); s.className = "sc"; s.textContent = `${p.score} puan`;
      li.append(n, s);
      return li;
    }));
    $("#playersCard").hidden = d.players.length === 0;
  }
  load();
  setInterval(load, 15000);
})();
