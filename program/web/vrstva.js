(async () => {
  while (!document.querySelector("#kr form") || typeof Praha === "undefined" || typeof ZivaDoprava === "undefined") await new Promise((r) => setTimeout(r, 100));
  const D = ZivaDoprava.dlazdice, lista = document.getElementById("znacka"), HLAVNI = "http://127.0.0.1:" + location.port, cti = (k) => {
    try {
      return localStorage.getItem(k);
    } catch {
      return null;
    }
  }, pis = (k, h) => {
    try {
      localStorage.setItem(k, h);
    } catch {
    }
  };
  const jaz = () => document.documentElement.lang === "en" ? "en" : "cs";
  const T = {
    cs: { deje: "Co se děje", zal: ["O čem víme", "Na co čekáme", "Na čem děláme"], zavri: "Zavřít", znacky: "Ukazovat chyby v mapě", kde: "Ukázat v mapě", taky: "Potvrdit chybu", diky: "Díky, máme to", odeslano: "Odesláno.", vic: (n) => `Potvrdilo ${n} lidí`, chyby: "Nahlášené chyby", zadna: "Zatím žádná. Najdi první!", ostatni: "Víme i o tomto", do: "Odpověď má přijít do", k: "Stav k", nic: "Nestáhlo se to. Zkusíme to za chvíli znovu.", prehled: "Přehled", moje: "Moje hlášení", nova: "Je to něco jiného? Zakresli to.", oprava: (n, b) => `Máme opravenou mapu (${n} km², ${b}).`, aktOdkaz: "Aktualizovat v přehledu", novaVerze: (v) => `Je venku nová verze ${v}.`, stahnoutVerzi: "Stáhnout novou verzi", slaby: "Hodně se ti to trhá, co? Na webu jsou dvě podobné mapy, ty pojedou líp:", radi: "Jmenují se stejně, ale každou dělá někdo jiný. Máme je rádi obě :)", stavy: { nahlaseno: "Nahlášeno", vime: "Víme o tom", opravujeme: "Opravujeme", opraveno: "Opravené ve verzi" }, prace: { hotovo: "Hotové", pripraveno: "Data máme, v mapě ještě není", delame: "Děláme na tom" } },
    en: { deje: "What's going on", zal: ["Known issues", "Waiting for", "Working on"], zavri: "Close", znacky: "Show errors on the map", kde: "Show on the map", taky: "Confirm error", diky: "Thanks, noted", odeslano: "Sent.", vic: (n) => `Confirmed by ${n} people`, chyby: "Reported errors", zadna: "None yet. Find the first one!", ostatni: "We know about this too", do: "Reply due by", k: "Status as of", nic: "This did not download. We will try again in a while.", prehled: "Overview", moje: "My reports", nova: "Something else? Draw it.", oprava: (n, b) => `The map got fixes (${n} km², ${b}).`, aktOdkaz: "Update in overview", novaVerze: (v) => `Version ${v} is out.`, stahnoutVerzi: "Download the new version", slaby: "Pretty choppy, right? There are two similar maps on the web that will run better:", radi: "They share a name, but different people make them. We love them both :)", stavy: { nahlaseno: "Reported", vime: "We know", opravujeme: "Being fixed", opraveno: "Fixed in version" }, prace: { hotovo: "Done", pripraveno: "Data ready, not in the map yet", delame: "In progress" } }
  };
  const MB = (b) => b >= 1e9 ? (b / 1e9).toFixed(1).replace(".", ",") + " GB" : Math.max(1, Math.round(b / 1e6)) + " MB";
  const t = () => T[jaz()], el = (z, tr, x) => {
    const e = document.createElement(z);
    if (tr) e.className = tr;
    if (x != null) e.textContent = x;
    return e;
  };
  const datum = (d) => jaz() === "cs" ? d.split("-").reverse().map(Number).join(". ") : new Date(d).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });
  const styl = el("style");
  styl.textContent = `#zk,#znacka>div:not([id]){display:none}#znacka{width:max-content;flex-wrap:wrap;justify-content:center;max-width:calc(100vw - 24px);box-sizing:border-box;gap:8px}
#chyby{position:fixed;inset:0;overflow:hidden;pointer-events:none;z-index:3}#chyby button{all:unset;position:absolute;left:0;top:0;width:44px;height:44px;margin:-42px 0 0 -22px;display:none;place-items:center;pointer-events:auto;cursor:pointer;will-change:transform}
#chyby i{display:grid;place-items:center;width:28px;height:28px;border-radius:50% 50% 50% 4px;transform:rotate(-45deg);background:#b8342c;border:2px solid #fff;box-shadow:0 2px 5px #0007;box-sizing:border-box}#chyby i::after{content:"!";font:800 15px system-ui;color:#fff;transform:rotate(45deg)}#chyby .opravujeme i{background:#ffd24a}#chyby .opravujeme i::after{color:#1b222c}#chyby .opraveno i{background:#22793b}#chyby .opraveno i::after{content:"✓"}#chyby .vime i{background:#1f5fae}
#chyby button:hover i,#chyby .je i{outline:3px solid #14181e}#chyby button:focus-visible i{outline:3px solid #1f6fd1;outline-offset:2px}
.okno51{position:fixed;z-index:31;background:#fbfaf6;color:#1b2733;border-radius:12px;box-shadow:0 6px 28px #0006;font:500 15px/1.45 system-ui,-apple-system,"Segoe UI",sans-serif;box-sizing:border-box}.okno51[hidden]{display:none!important}.okno51 p{margin:0 0 8px}.okno51 h3{font:700 15px/1.3 system-ui,sans-serif;margin:0 34px 6px 0}.okno51 button,.okno51 .o{font:600 14px system-ui,"Segoe UI",sans-serif;min-height:44px;padding:0 14px;border-radius:8px;border:1.5px solid #1b2733;background:#fff;color:#1b2733;cursor:pointer;text-decoration:none;display:inline-flex;align-items:center;box-sizing:border-box}.okno51 button:hover,.okno51 .o:hover{background:#ebe7dc}.okno51 button:disabled{opacity:.65;cursor:default}.okno51 .h{background:#b8342c;border-color:#b8342c;color:#fff}.okno51 .h:hover{background:#9c2821}.okno51 :focus-visible{outline:3px solid #1f6fd1;outline-offset:2px}
.okno51 .x{position:absolute;right:4px;top:4px;border:0;background:none;width:44px;padding:0;justify-content:center;font-size:20px}.okno51 .s{display:inline-block;font:700 12.5px/1 system-ui,sans-serif;padding:5px 8px;border-radius:6px;background:#e6e2d6;margin:0 6px 6px 0}.okno51 .s.opravujeme,.okno51 .s.delame{background:#ffd24a}.okno51 .s.opraveno,.okno51 .s.hotovo{background:#22793b;color:#fff}.okno51 .s.vime{background:#1f5fae;color:#fff}.okno51 .s.nahlaseno{background:#b8342c;color:#fff}.okno51 .m{color:#56616d;font-size:13.5px}
#karta51{width:300px;padding:14px 16px 16px;max-width:calc(100vw - 20px)}#info51{left:14px;top:94px;width:380px;max-width:calc(100vw - 28px);max-height:min(600px,calc(100vh - 250px));display:flex;flex-direction:column}#info51 [role=tablist]{display:flex;gap:2px;padding:8px 48px 0 8px;border-bottom:1.5px solid #d8d3c5}#info51 [role=tab]{border:0;border-radius:8px 8px 0 0;background:none;padding:0 9px;white-space:nowrap;font-size:13.5px}#info51 [aria-selected=true]{background:#1b2733;color:#fff}#info51 [role=tabpanel]{overflow:auto;padding:14px 16px;overscroll-behavior:contain}#info51 article{padding:0 0 12px;margin:0 0 12px;border-bottom:1px solid #e2ddd0}#info51 article:last-of-type{border:0;margin:0}#info51 h2{font:700 13.5px system-ui,sans-serif;color:#56616d;margin:4px 0 10px}#info51 label{display:flex;gap:8px;align-items:center;min-height:44px;padding:0 16px;border-top:1.5px solid #d8d3c5}#info51 input{width:18px;height:18px}
#slaby51{left:50%;transform:translateX(-50%);top:70px;width:min(460px,calc(100vw - 28px));padding:16px 52px 14px 16px}#slaby51 a{color:#8e251e}#akt51{left:50%;transform:translateX(-50%);top:70px;width:min(540px,calc(100vw - 28px));padding:14px 52px 14px 16px;background:#fff3c4}#akt51 .r51{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between}#akt51 .r51+.r51{margin-top:10px;padding-top:10px;border-top:1px solid #d8d3c5}#akt51 p{margin:0;flex:1;min-width:180px}.jizda #chyby,.jizda #akt51,.ciste #akt51{display:none}#znacka a.novinka{position:relative}#znacka a.novinka::after{content:"";position:absolute;top:-3px;right:-3px;width:10px;height:10px;border-radius:50%;background:#b8342c;border:2px solid #14181e}
#b33pocasi{width:330px}#b33pocasi,#b51prohl,#b20vrstvy{position:relative}.x51{position:absolute!important;right:2px;top:2px;width:44px!important;height:44px;min-height:44px!important;padding:0!important;display:grid!important;grid-template-columns:none!important;place-items:center;border:0;background:none;color:inherit;font:600 20px system-ui,sans-serif;cursor:pointer;border-radius:8px;text-align:center!important}.x51:hover{background:#edf0f4}.x51:focus-visible{outline:3px solid #1f6fd1;outline-offset:-3px}#b51prohl,#b20vrstvy{padding-top:44px!important}.b33v label:has(:checked) span::before,#b20cas button[aria-pressed=true]::before,#b20jizda button[aria-pressed=true]::before{content:"✓ ";font-weight:800}#b20jizda button[aria-pressed=true]{background:#1d4a93!important;color:#fff!important}#b51info[aria-expanded=true]{background:#fff}
@media(max-width:1020px){#b33pocasi,#b51prohl,#b20vrstvy,#b33trasa{position:absolute!important;right:58px;top:54px;max-width:calc(100vw - 78px);max-height:calc(100vh - 80px);overflow:auto;box-sizing:border-box;margin:0!important}}
@media(min-width:701px) and (max-width:1020px) and (max-height:660px){#b20uzky{position:absolute;right:142px;top:54px}#b33pocasi,#b51prohl,#b20vrstvy,#b33trasa{right:200px;max-width:calc(100vw - 220px)}dialog.b20{margin-left:14px}}
@media(max-width:700px){#b33pocasi,#b51prohl,#b20vrstvy,#b33trasa{top:72px}dialog.b20{width:calc(100vw - 72px);margin-left:10px}#znacka{bottom:112px!important}#info51{left:10px;right:10px;top:auto;width:auto;max-width:none}#info51 [role=tab]{padding:0 7px;font-size:13px}}`;
  document.head.append(styl);
  const prehled = lista.querySelector('a[href="/"]');
  prehled.href = HLAVNI + "/";
  const odkaz = (id, f) => {
    const a = el("a");
    a.id = id;
    a.href = "#";
    lista.append(a);
    f(a);
    return a;
  };
  const bInfo = odkaz("b51info", (a) => {
    a.setAttribute("role", "button");
    a.onclick = (e) => {
      e.preventDefault();
      info.hidden ? otevriInfo() : zavriInfo();
    };
  }), bMoje = odkaz("b51moje", (a) => {
    a.href = HLAVNI + "/hlaseni";
    a.target = "_blank";
    a.rel = "noopener";
  });
  const vrstva = el("div");
  vrstva.id = "chyby";
  const karta = el("div", "okno51"), info = el("section", "okno51"), akt = el("div", "okno51");
  karta.id = "karta51";
  info.id = "info51";
  akt.id = "akt51";
  karta.hidden = info.hidden = akt.hidden = true;
  akt.setAttribute("role", "status");
  karta.setAttribute("role", "dialog");
  document.body.append(vrstva, karta, info, akt);
  for (const o of [karta, info, akt]) for (const k of ["keydown", "wheel", "pointerdown"]) o.addEventListener(k, (e) => {
    if (e.key === "Escape") esc();
    e.stopPropagation();
  });
  const krizky = [];
  let S = null, A = null, taky = /* @__PURE__ */ new Set(), zal = 0, vybrana = null, ukaz = cti("praha.chyby") !== "0", body = [];
  const stitek = (c, st) => el("span", "s " + st, t().stavy[st] + (c && c.verze ? " " + c.verze : "")), kriz = (f) => {
    const b = el("button", "x", "×");
    b.setAttribute("aria-label", t().zavri);
    b.onclick = f;
    return b;
  };
  function tlacitkoTaky(c) {
    if (c.stav === "opraveno") return null;
    const b = el("button", "h", taky.has(c.id) ? t().diky : t().taky);
    b.disabled = taky.has(c.id);
    b.onclick = async () => {
      b.disabled = true;
      try {
        const r = await fetch("/taky", { method: "POST", body: JSON.stringify({ id: c.id }) });
        if (!r.ok) throw Error((await r.text()).trim());
        taky.add(c.id);
        b.textContent = t().diky;
      } catch (e) {
        b.disabled = false;
        const p = b.parentNode.querySelector(".ch") || el("p", "m ch");
        p.textContent = e.message;
        b.after(p);
      }
    };
    return b;
  }
  function zavriKartu() {
    const v = vybrana;
    vybrana = null;
    karta.hidden = true;
    body.forEach((q) => q.b.classList.remove("je"));
    if (v && karta.contains(document.activeElement)) v.b.focus();
  }
  function otevriKartu(q) {
    zavriKartu();
    vybrana = q;
    q.b.classList.add("je");
    const c = q.c, r = el("div");
    r.style.cssText = "display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin-top:10px";
    const b = tlacitkoTaky(c);
    if (b) r.append(b);
    karta.replaceChildren(el("h3", "", c.misto[jaz()]), stitek(c, c.stav), el("p", "", c.text[jaz()]), ...c.taky > 1 ? [el("p", "m", t().vic(c.taky))] : [], r, kriz(zavriKartu));
    karta.setAttribute("aria-label", c.misto[jaz()]);
    karta.hidden = false;
    umisti();
    (b && !b.disabled ? b : karta.querySelector(".x")).focus({ preventScroll: true });
  }
  function kde(c) {
    const x = c.x - D.cx, z = D.cy - c.y, v = Praha.volna;
    if (Math.max(Math.abs(x), Math.abs(z)) < 560) {
      Object.assign(v, { cil: [x, c.h, z], dal: 170, pitch: 0.62 });
      Praha.pohledHned();
      const q = body.find((q2) => q2.c.id === c.id);
      if (innerWidth < 700) zavriInfo();
      if (q) setTimeout(() => otevriKartu(q), 60);
      return;
    }
    open(`${HLAVNI}/stranky/e${Math.floor(c.x / 1e3)}_n${Math.floor(c.y / 1e3)}.html?x=${c.x}&y=${c.y}&h=${c.h}&d=170&p=0.62&s=${v.yaw.toFixed(3)}&c=13`, "_top");
  }
  function obsah() {
    const p = el("div");
    p.setAttribute("role", "tabpanel");
    p.id = "p51";
    p.tabIndex = 0;
    p.setAttribute("aria-labelledby", "z51" + zal);
    const j = jaz();
    if (!S) {
      p.append(el("p", "", t().nic));
      return p;
    }
    const cl = (...d) => {
      const a = el("article");
      a.append(...d.filter(Boolean));
      p.append(a);
    };
    if (zal === 0) {
      p.append(el("h2", "", t().chyby));
      if (!S.chyby.length) {
        const b = el("button", "h", jaz() === "en" ? "Draw an error" : "Zakreslit chybu");
        b.onclick = () => {
          zavriInfo();
          document.getElementById("zn").click();
        };
        cl(el("p", "", t().zadna), b);
      }
      for (const c of S.chyby) {
        const b = el("button", "", t().kde);
        b.setAttribute("aria-label", `${t().kde}: ${c.misto[j]}`);
        b.onclick = () => kde(c);
        cl(el("h3", "", c.misto[j]), stitek(c, c.stav), el("p", "", c.text[j]), b);
      }
      p.append(el("h2", "", t().ostatni));
      for (const v of S.vime) cl(el("p", "", v[j]));
    } else if (zal === 1) for (const v of S.cekame) cl(el("h3", "", v.od[j]), el("p", "", v.co[j]), v.stav && el("p", "", v.stav[j]), v.do && (() => {
      const b = el("p");
      b.append(el("b", "", `${t().do} ${datum(v.do)}.`));
      return b;
    })(), v.pozn && el("p", "m", v.pozn[j]));
    else {
      if (S.pripravujeme.length) {
        const en = j === "en", vycet = (l) => l.length > 12 ? l.slice(0, 10).join(", ") + (en ? ` and ${l.length - 10} more parts of Prague.` : ` a dalších ${l.length - 10} částí Prahy.`) : l.join(", ") + ".";
        p.append(el("h2", "", en ? "Parts of the map" : "Části mapy"));
        cl(el("span", "s hotovo", en ? "Out now" : "Už venku"), el("p", "", vycet(S.hotove)));
        p.append(el("h2", "", t().zal[2]));
      }
      for (const v of S.delame) cl(el("span", "s " + v.stav, t().prace[v.stav]), el("p", "", v[j]));
    }
    p.append(el("p", "m", `${t().k} ${datum(S.k)}.`));
    return p;
  }
  function kresliInfo(zaostri) {
    const l = el("div");
    l.setAttribute("role", "tablist");
    l.setAttribute("aria-label", t().deje);
    info.setAttribute("aria-label", t().deje);
    t().zal.forEach((n, i) => {
      const b = el("button", "", n);
      b.id = "z51" + i;
      b.setAttribute("role", "tab");
      b.setAttribute("aria-selected", i === zal);
      b.setAttribute("aria-controls", "p51");
      b.tabIndex = i === zal ? 0 : -1;
      b.onclick = () => {
        zal = i;
        kresliInfo(true);
      };
      b.onkeydown = (e) => {
        const k = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
        if (k && !e.metaKey) {
          e.preventDefault();
          zal = (i + k + 3) % 3;
          kresliInfo(true);
        }
      };
      l.append(b);
    });
    const m = el("label"), z = el("input");
    z.type = "checkbox";
    z.checked = ukaz;
    z.onchange = () => {
      ukaz = z.checked;
      pis("praha.chyby", ukaz ? "1" : "0");
      if (!ukaz) zavriKartu();
      umisti();
    };
    m.append(z, t().znacky);
    info.replaceChildren(l, obsah(), m, kriz(zavriInfo));
    if (zaostri) info.querySelector("#z51" + zal).focus({ preventScroll: true });
  }
  function misto() {
    const v = lista.getBoundingClientRect().top;
    Object.assign(info.style, innerWidth <= 700 ? { bottom: innerHeight - v + 8 + "px", maxHeight: v - 92 + "px" } : { bottom: "", maxHeight: "" });
  }
  addEventListener("resize", misto);
  function otevriInfo() {
    misto();
    info.hidden = false;
    bInfo.setAttribute("aria-expanded", "true");
    kresliInfo(true);
  }
  function zavriInfo() {
    info.hidden = true;
    bInfo.setAttribute("aria-expanded", "false");
    bInfo.focus({ preventScroll: true });
  }
  function esc() {
    const s = document.getElementById("slaby51");
    if (document.querySelector("#kr:not([hidden])")) return;
    if (vybrana) zavriKartu();
    else if (!info.hidden) zavriInfo();
    else if (!akt.hidden) akt.querySelector(".x")?.click();
    else if (s) s.querySelector(".x").click();
  }
  addEventListener("keydown", (e) => {
    if (e.key === "Escape") esc();
  });
  for (const [p, t1] of [["b33pocasi", "b33tlPocasi"], ["b51prohl", "b51tl"], ["b20vrstvy", ""]]) {
    const o = document.getElementById(p);
    if (!o) continue;
    const x = kriz(() => {
      B20.ui.zavriVrstvy();
      const z = [t1, t1 + "U"].map((i) => i && document.getElementById(i)).concat([...document.querySelectorAll("#b20vpravo .b20r button")].filter((b) => !t1 && !b.id)).find((b) => b && b.checkVisibility());
      if (z) z.focus({ preventScroll: true });
    });
    x.className = "x51";
    o.append(x);
    krizky.push(x);
  }
  const form = document.querySelector("#kr form");
  if (form) {
    const b = el("button"), p = el("div");
    b.type = "button";
    p.hidden = true;
    p.id = "co51";
    p.style.cssText = "flex-basis:100%;font:500 14px/1.45 system-ui,sans-serif;background:#fff;color:#1b2733;border-radius:10px;padding:10px 14px;max-height:34vh;overflow:auto;user-select:text;-webkit-user-select:text;touch-action:auto";
    b.setAttribute("aria-controls", "co51");
    const kr51 = document.getElementById("kr"), napln = () => {
      const q = form.querySelector("textarea").value.trim(), en = jaz() === "en", l = el("ul");
      l.style.cssText = "margin:4px 0 0;padding-left:20px";
      for (const x of en ? ["what you see, with your marks and without them", `your text: ${q ? `"${q}"` : "none"}`, "where you are on the map, where you look and what time it is there", "what you have on: layers, weather, season", "map version and window size"] : ["obrázek, co vidíš, s tvými značkami i bez nich", `tvůj text: ${q ? `„${q}“` : "žádný"}`, "kde v mapě jsi, kam koukáš a kolik je tam hodin", "co máš zapnuté: vrstvy, počasí, roční období", "verze mapy a velikost okna"]) l.append(el("li", "", x));
      p.replaceChildren(el("b", "", en ? "This is sent:" : "Toto odejde:"), l, el("p", "", en ? "Nothing else, not even who you are. We do not store your IP address. Links and contacts in the text get removed." : "Nic dalšího, ani kdo jsi. IP adresu si neukládáme. Odkazy a kontakty z textu mažeme."));
      p.lastChild.style.margin = "6px 0 0";
    };
    const popis = () => {
      b.textContent = jaz() === "en" ? "What is sent?" : "Co se pošle?";
      b.setAttribute("aria-expanded", !p.hidden);
    };
    b.onclick = () => {
      p.hidden = !p.hidden;
      if (!p.hidden) napln();
      popis();
    };
    form.addEventListener("input", () => {
      if (!p.hidden) napln();
    });
    p.addEventListener("wheel", (e) => e.stopPropagation());
    new MutationObserver(() => {
      popis();
      if (kr51.hidden) p.hidden = true;
    }).observe(kr51, { attributes: true, attributeFilter: ["hidden"] });
    new MutationObserver(() => {
      popis();
      if (!p.hidden) napln();
    }).observe(document.documentElement, { attributes: true, attributeFilter: ["lang"] });
    popis();
    form.querySelector(".ok").before(b);
    form.append(p);
  }
  const jed = (a) => {
    const l = Math.hypot(...a);
    return a.map((q) => q / l);
  }, kr = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]], sk = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  function umisti() {
    const o = [...Kamera.oko], F = jed(Kamera.cil.map((q, i) => q - o[i])), R = jed(kr(F, [0, 1, 0])), N = kr(R, F), tg = Math.tan(Kamera.fov * Math.PI / 360), W = innerWidth, H = innerHeight;
    for (const q of body) {
      const d = [q.c.x - D.cx - o[0], q.c.h + 3 - o[1], D.cy - q.c.y - o[2]], z = sk(d, F), X = W / 2 + sk(d, R) / (z * tg) * H / 2, Y = H / 2 - sk(d, N) / (z * tg) * H / 2, je = ukaz && z > 1 && z < 2600 && X > -20 && X < W + 20 && Y > 0 && Y < H + 40;
      if (je !== q.je) {
        q.je = je;
        q.b.style.display = je ? "grid" : "none";
      }
      if (je) {
        q.b.style.transform = `translate(${X.toFixed(1)}px,${Y.toFixed(1)}px)`;
        q.b.style.zIndex = 9999 - Math.round(z / 3);
      }
      if (q === vybrana) {
        const w = karta.offsetWidth, h = karta.offsetHeight;
        karta.style.visibility = je ? "" : "hidden";
        if (je) {
          karta.style.left = Math.min(W - w - 10, Math.max(10, X - w / 2)) + "px";
          karta.style.top = (Y - 54 - h > 8 ? Y - 54 - h : Math.min(H - h - 8, Y + 12)) + "px";
        }
      }
    }
  }
  const popisZnacky = (q) => q.b.setAttribute("aria-label", `${q.c.misto[jaz()]}: ${t().stavy[q.c.stav]}`);
  function kresliAkt() {
    const maMapu = !!(A && A.aktualizace && A.aktualizace.ctvercu > 0 && !(A.prace && A.prace.bezi));
    const maProg = !!(A && A.nova && A.nova.verze);
    prehled.classList.toggle("novinka", maMapu || maProg);
    const ukazMapu = maMapu && cti("praha.akt") !== A.verze;
    const ukazProg = maProg && cti("praha.nova") !== A.nova.verze;
    if (!ukazMapu && !ukazProg) {
      akt.hidden = true;
      return;
    }
    const radky = [];
    if (ukazMapu) {
      const r = el("div", "r51"), a = el("a", "o h", t().aktOdkaz);
      a.href = HLAVNI + "/";
      a.target = "_top";
      r.append(el("p", "", t().oprava(A.aktualizace.ctvercu, MB(A.aktualizace.bajtu))), a);
      radky.push(r);
    }
    if (ukazProg) {
      const r = el("div", "r51"), a = el("a", "o", t().stahnoutVerzi);
      a.href = "https://github.com/MikeJeGit/3D-Mapa-Prahy/releases/latest";
      a.target = "_blank";
      a.rel = "noopener noreferrer";
      r.append(el("p", "", t().novaVerze(A.nova.verze)), a);
      radky.push(r);
    }
    akt.replaceChildren(...radky, kriz(() => {
      if (ukazMapu) pis("praha.akt", A.verze);
      if (ukazProg) pis("praha.nova", A.nova.verze);
      akt.hidden = true;
    }));
    akt.hidden = false;
  }
  let aktCislo = 0;
  async function zkontroluj() {
    const c = ++aktCislo;
    try {
      const r = await fetch("/stav.json");
      if (!r.ok || c !== aktCislo) return false;
      const d = await r.json();
      if (c !== aktCislo) return false;
      A = d;
      kresliAkt();
      return true;
    } catch {
      return false;
    }
  }
  function texty() {
    prehled.textContent = t().prehled;
    bInfo.textContent = t().deje;
    bMoje.textContent = t().moje;
    body.forEach(popisZnacky);
    krizky.forEach((x) => x.setAttribute("aria-label", t().zavri));
    if (!info.hidden) kresliInfo();
    if (vybrana) otevriKartu(vybrana);
    kresliAkt();
  }
  async function nacti() {
    try {
      const r = await fetch("/stav-mapy.json");
      if (!r.ok) return false;
      const d = await r.json();
      taky = new Set(d.taky);
      const stejne = S && S.poradi === d.stav.poradi;
      if (stejne) {
        Object.assign(S, { hotove: d.hotove, pripravujeme: d.pripravujeme });
        return true;
      }
      S = { ...d.stav, hotove: d.hotove, pripravujeme: d.pripravujeme };
    } catch {
      return false;
    }
    zavriKartu();
    vrstva.replaceChildren();
    body = S.chyby.map((c) => {
      const b = el("button", c.stav);
      b.append(el("i"));
      const q = { c, b, je: false };
      b.onclick = () => vybrana === q ? zavriKartu() : otevriKartu(q);
      vrstva.append(b);
      return q;
    });
    texty();
    umisti();
    return true;
  }
  let minule = "";
  (function smycka() {
    const k = [...Kamera.oko, ...Kamera.cil, Kamera.fov, innerWidth, innerHeight].join();
    if (k !== minule) {
      minule = k;
      umisti();
    }
    requestAnimationFrame(smycka);
  })();
  bInfo.setAttribute("aria-expanded", "false");
  texty();
  new MutationObserver(texty).observe(document.documentElement, { attributes: true, attributeFilter: ["lang"] });
  zkontroluj();
  setTimeout(zkontroluj, 2500);
  setInterval(() => {
    if (!document.hidden) zkontroluj();
  }, 6e4);
  addEventListener("focus", zkontroluj);
  document.addEventListener("visibilitychange", () => {
    if (!document.hidden) zkontroluj();
  });
  for (let i = 0; i < 20 && !await nacti(); i++) await new Promise((r) => setTimeout(r, 1500));
  setInterval(() => {
    if (!document.hidden) nacti();
  }, 18e5);
  let cas = 0, kroku = 0, posl = 0, pk = 0, kl = "";
  const hlidac = setInterval(() => {
    const n = performance.now(), dt = n - posl, tk = window.__TAKT__ ? __TAKT__.kroku : 0, k = [...Kamera.oko].map((q) => q.toFixed(2)).join(), jede = k !== kl && !document.hidden && dt < 4e3;
    if (jede && kl) {
      cas += dt;
      kroku += tk - pk;
    }
    posl = n;
    pk = tk;
    kl = k;
    if (cas < 6e3) return;
    const fps = kroku / cas * 1e3;
    cas = kroku = 0;
    if (fps >= 8) return;
    clearInterval(hlidac);
    if (cti("praha.slaby") === "1") return;
    ukazSlaby();
  }, 500);
  function ukazSlaby() {
    const o = el("div", "okno51"), p = el("p"), a = (x, u) => {
      const q = el("a", "", x);
      q.href = u;
      q.target = "_blank";
      q.rel = "noopener noreferrer";
      return q;
    };
    o.id = "slaby51";
    o.setAttribute("role", "status");
    const cs = jaz() === "cs", zivy = a("tinyprague.cz", "https://tinyprague.cz"), shora = a("tinyprague.com", "https://tinyprague.com");
    p.append(t().slaby + " ", ...cs ? [zivy, " s živou MHD a ", shora, ", celá Praha shora. "] : [shora, ", the whole city from above, and ", zivy, " with live public transport (in Czech). "], t().radi);
    o.append(p, kriz(() => {
      pis("praha.slaby", "1");
      o.remove();
    }));
    document.body.append(o);
  }
  window.__VRSTVA__ = { nacti, zkontroluj, ukazSlaby, get body() {
    return body;
  } };
})();