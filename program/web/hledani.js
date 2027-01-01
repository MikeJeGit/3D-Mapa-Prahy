(async () => {
  while (!window.__VRSTVA__ || typeof B20 === "undefined" || !B20) await new Promise((r) => setTimeout(r, 100));
  const D = ZivaDoprava.dlazdice, S = DlazdiceStream, U = B20.ui, $ = (i) => document.getElementById(i), panel = $("b20panel"), pole = $("b20hledej"), sez = $("b20sez"), nad = $("b20nad"), cedule = $("b20cedule"), HLAVNI = "http://127.0.0.1:" + location.port;
  const en = () => document.documentElement.lang === "en", J = (cs, e) => en() ? e : cs, MB = (b) => Math.max(1, Math.round(b / 1e6)) + " MB";
  const el = (z, tr, x) => {
    const e = document.createElement(z);
    if (tr) e.className = tr;
    if (x != null) e.textContent = x;
    return e;
  };
  const styl = el("style");
  styl.textContent = `#b20sez .c.d{background:#fff;color:var(--b20c);box-shadow:inset 0 0 0 2px var(--b20c)}#b20sez .t em{font-style:normal;font-weight:600;color:var(--b20i)}
#b20dum{padding:4px 14px 14px;font-size:15px;line-height:1.45;overflow:auto}#b20dum[hidden]{display:none}#b20dum p{margin:0 0 10px}#b20dum div{display:flex;gap:8px;flex-wrap:wrap}#b20dum button{min-height:44px;padding:0 16px;border:1.5px solid #9aa4b1;border-radius:7px}#b20dum .hl{background:var(--b20c);border-color:var(--b20c);color:#fff}#b20dum button:disabled{opacity:.5;cursor:default}
#b20cil{all:unset;position:fixed;left:0;top:0;z-index:4;background:var(--b20c);color:#fff;font:600 17px/1 var(--b20f);padding:7px 11px 8px;border-radius:5px;box-shadow:inset 0 0 0 2px var(--b20c),inset 0 0 0 3.5px #fff,0 2px 8px rgba(16,24,36,.5);white-space:nowrap;cursor:pointer;will-change:transform}#b20cil::after{content:"";position:absolute;left:50%;top:100%;width:3px;height:22px;margin-left:-1.5px;background:var(--b20c);box-shadow:0 0 0 1px #fff}#b20cil[hidden]{display:none}#b20cil:focus-visible{outline:3px solid #f2b705;outline-offset:2px}.jizda #b20cil,.ciste #b20cil{display:none}`;
  document.head.append(styl);
  const cil = el("button");
  cil.id = "b20cil";
  cil.type = "button";
  cil.hidden = true;
  document.body.append(cil);
  let dum = null;
  const pamet = (v) => {
    try {
      v ? localStorage.setItem("praha.dum", JSON.stringify(v)) : localStorage.removeItem("praha.dum");
    } catch {
    }
  };
  function oznac(v) {
    dum = v && { ...v, y3: null, kdy: 0 };
    pamet(v && { X: v.X, Y: v.Y, jm: v.jm, t: Date.now() });
    cil.hidden = true;
    if (v) {
      cil.textContent = v.jm;
      cil.setAttribute("aria-label", `${v.jm}, ${J("skrýt cedulku", "hide the sign")}`);
    }
  }
  cil.onclick = () => oznac(null);
  U.priEsc.push(() => oznac(null));
  const jed = (a) => {
    const l = Math.hypot(...a);
    return a.map((q) => q / l);
  }, kr = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]], sk = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  (function kresli() {
    requestAnimationFrame(kresli);
    if (!dum) return;
    const x = dum.X - D.cx, z = D.cy - dum.Y, ted = performance.now();
    if (dum.y3 === null || ted - dum.kdy > 1e3) {
      dum.kdy = ted;
      dum.y3 = Math.max(S.zem(x, z), S.strecha(x, z), S.strecha(x + 3, z), S.strecha(x - 3, z), S.strecha(x, z + 3), S.strecha(x, z - 3)) + 2;
    }
    const o = [...Kamera.oko], F = jed(Kamera.cil.map((q, i) => q - o[i])), R = jed(kr(F, [0, 1, 0])), N = kr(R, F), tg = Math.tan(Kamera.fov * Math.PI / 360), d = [x - o[0], dum.y3 - o[1], z - o[2]], h2 = sk(d, F), X = innerWidth / 2 + sk(d, R) / (h2 * tg) * innerHeight / 2, Y = innerHeight / 2 - sk(d, N) / (h2 * tg) * innerHeight / 2;
    const je = h2 > 1 && h2 < 2600 && X > 0 && X < innerWidth && Y > 40 && Y < innerHeight;
    if (cil.hidden === je) cil.hidden = !je;
    if (je) cil.style.transform = `translate(${X.toFixed(1)}px,${Y.toFixed(1)}px) translate(-50%,calc(-100% - 22px))`;
  })();
  const ctverec = (X, Y) => `e${Math.floor(X / 1e3)}_n${Math.floor(Y / 1e3)}`;
  function let_(v) {
    B20.zavriPanel();
    oznac(v.dum ? v : null);
    const j = ctverec(v.X, v.Y), st = window.__STREAM_STATS__ ? __STREAM_STATS__() : null;
    if (v.znovu || st && st.missing && [...st.missing].includes(j)) {
      open(`${HLAVNI}/stranky/${j}.html#dum=${v.X},${v.Y},${v.dum ? 1 : 0},${encodeURIComponent(v.jm)}`, "_top");
      return;
    }
    B20.let(v.m || { X: v.X, Y: v.Y, h: 3, dal: v.dal, pitch: 0.62, yaw: Praha.volna.yaw, jm: v.jm, vlastni: v.vlastni });
  }
  const box = el("div");
  box.id = "b20dum";
  box.hidden = true;
  box.setAttribute("role", "status");
  panel.append(box);
  const ukazBox = (...d) => {
    box.replaceChildren(...d.filter(Boolean));
    box.hidden = false;
    sez.hidden = nad.hidden = true;
  }, zavriBox = () => {
    box.hidden = true;
    sez.hidden = false;
  };
  const tlac = (x, f, tr) => {
    const b = el("button", tr, x);
    b.type = "button";
    b.onclick = f;
    return b;
  }, rada = (...b) => {
    const r = el("div");
    r.append(...b);
    return r;
  }, zpet = () => tlac(J("Zpět na výsledky", "Back to results"), () => {
    zavriBox();
    hledej();
    pole.focus();
  });
  let vyberCislo = 0;
  async function vyber(v) {
    if (!v) return;
    const cislo2 = ++vyberCislo, m = v.m || v, j = ctverec(m.X, m.Y);
    let c = null;
    try {
      const [a, s] = await Promise.all(["/ctverec/" + j, "/stav.json"].map(async (u) => (await fetch(u)).json()));
      c = { ...a, mam: s.stazeno.includes(j) };
    } catch {
    }
    if (cislo2 !== vyberCislo || panel.hidden) return;
    if (!c || c.mam || j === ctverec(D.cx, D.cy)) {
      let_({ ...v, X: m.X, Y: m.Y });
      for (const f of v.puvodni ? U.priVyberu : []) f(v.puvodni);
      return;
    }
    if (!c.je) {
      ukazBox(el("p", "", v.jm), el("p", "", c.pripravuje ? J("Na této části ještě děláme.", "We are still working on this part.") : J("Sem už mapa nesahá.", "The map does not reach this far.")), rada(zpet()));
      box.querySelector("button").focus();
      return;
    }
    const p2 = el("p", "", J(`Tuto část ještě nemáš. Má ${MB(c.bajtu)}.`, `You do not have this part yet. It is ${MB(c.bajtu)}.`));
    const b = tlac(J(`Stáhnout ${MB(c.bajtu)}`, `Download ${MB(c.bajtu)}`), async () => {
      b.disabled = true;
      try {
        const r = await fetch("/stahni", { method: "POST", body: JSON.stringify({ ctverec: j }) });
        if (!r.ok) throw Error((await r.text()).trim());
        for (; ; ) {
          const s = await (await fetch("/stav.json")).json();
          p2.textContent = J(`Stahuju ${MB(s.prace.mam)} z ${MB(s.prace.bajtu)}.`, `Downloading ${MB(s.prace.mam)} of ${MB(s.prace.bajtu)}.`);
          if (!s.prace.bezi) {
            if (!s.stazeno.includes(j)) throw Error(s.prace.chyba || J("Nepovedlo se to.", "That did not work."));
            break;
          }
          await new Promise((q) => setTimeout(q, 500));
        }
        if (cislo2 === vyberCislo && !panel.hidden && !box.hidden) let_({ ...v, X: m.X, Y: m.Y, znovu: true });
      } catch (e) {
        p2.textContent = e.message[0].toUpperCase() + e.message.slice(1);
        b.disabled = false;
      }
    }, "hl");
    ukazBox(el("p", "", v.jm), p2, rada(b, zpet()));
    b.focus();
  }
  let V = [], vybrany = -1, cislo = 0, hotovo = Promise.resolve();
  const zMapy = (e) => ({ jm: e.jm, pod: e.pod, zn: e.zn, tr: e.tr, X: e.X, Y: e.Y, dal: e.dal, vlastni: e.vlastni, m: e.m, puvodni: e }), STAV = { stahnout: () => J("není stažené", "not downloaded"), pripravuje: () => J("zatím není v mapě", "not in the map yet"), neni: () => J("není v mapě", "not in the map") };
  const zAdres = (a) => ({ jm: a.radek, pod: a.kde, zn: "č.", tr: "d", X: a.x, Y: a.y, dal: 130, vlastni: 25, dum: true, stav: STAV[a.stav] });
  async function najdi(q) {
    if (!q) return { V: B20.MISTA.map((m) => ({ jm: m.jm, pod: m.cast, zn: String(m.i), tr: "", X: m.X, Y: m.Y, m, puvodni: { jm: m.jm, m } })) };
    const [z, a] = await Promise.all([B20.najdi(q), fetch("/adresy?q=" + encodeURIComponent(q)).then((r) => {
      if (!r.ok) throw Error(r.status);
      return r.json();
    }).catch(() => ({ nebezi: true, adresy: [] }))]);
    if (a.stav && !U.ZDROJE.length) U.ZDROJE.push("");
    if (a.stav) U.ZDROJE[0] = J("Domy hledá náš našeptávač adres, data ČÚZK RÚIAN, stav k ", "Houses are found by our own address search, data ČÚZK RÚIAN as of ") + a.stav.split("-").reverse().map(Number).join(". ") + " (CC BY 4.0).";
    return { V: [...z.slice(0, a.adresy.length ? 6 : 40).map(zMapy), ...a.adresy.map(zAdres)], bez: !a.mam, nebezi: a.nebezi };
  }
  function hledej() {
    const c = ++cislo, q = pole.value.trim();
    vyberCislo++;
    return hotovo = najdi(q).then((n) => {
      if (c !== cislo) return;
      V = n.V;
      vybrany = -1;
      zavriBox();
      nad.textContent = q ? "" : U.t("Kam se podívat");
      nad.hidden = !!q;
      pole.removeAttribute("aria-activedescendant");
      sez.replaceChildren(...V.map((v, i) => {
        const l = el("li"), t = el("span", "t"), pod = el("span", "", U.t(v.pod)), zn = el("span", "c " + v.tr, v.zn);
        zn.setAttribute("aria-hidden", "true");
        if (v.stav) pod.append(" · ", el("em", "", v.stav()));
        t.append(el("b", "", U.t(v.jm)), pod);
        l.append(zn, t);
        l.id = "b20v" + i;
        l.setAttribute("role", "option");
        l.setAttribute("aria-selected", "false");
        l.onclick = () => vyber(v);
        return l;
      }), ...V.length ? [] : [el("li", "nic", n.nebezi ? J("Mezi ulicemi a místy nic takového není.", "No street or place matches.") : J("Nic jsme nenašli. Zkus jen začátek názvu.", "Nothing found. Try just the beginning of the name."))], ...q && n.bez ? [el("li", "nic", n.nebezi ? J("Program neodpovídá, domy teď najít nejdou. Zkus ho pustit znovu.", "The program is not responding, so houses cannot be found right now. Try starting it again.") : J("Domy se ještě stahují, zatím najdeš jen ulice a místa.", "Houses are still downloading, for now you can find streets and places."))] : []);
      for (const l of sez.querySelectorAll(".nic")) l.setAttribute("role", "presentation");
      sez.scrollTop = 0;
    });
  }
  const posun = (n) => {
    if (!V.length) return;
    vybrany = (n + V.length) % V.length;
    [...sez.querySelectorAll("[role=option]")].forEach((l, i) => l.setAttribute("aria-selected", i === vybrany));
    sez.children[vybrany].scrollIntoView({ block: "nearest" });
    pole.setAttribute("aria-activedescendant", "b20v" + vybrany);
  };
  panel.addEventListener("input", (e) => {
    e.stopPropagation();
    hledej();
  }, true);
  panel.addEventListener("keydown", (e) => {
    if (e.target !== pole) {
      if (e.key !== "Escape") e.stopPropagation();
      return;
    }
    const n = { ArrowDown: vybrany + 1, ArrowUp: vybrany < 0 ? -1 : vybrany - 1 }[e.key];
    if (n === void 0) return;
    e.preventDefault();
    e.stopPropagation();
    if (box.hidden) posun(n);
  }, true);
  panel.addEventListener("submit", async (e) => {
    e.preventDefault();
    e.stopPropagation();
    await hotovo;
    if (box.hidden) vyber(V[Math.max(0, vybrany)]);
  }, true);
  new MutationObserver(() => {
    if (panel.hidden) vyberCislo++;
    else hledej();
  }).observe(panel, { attributes: true, attributeFilter: ["hidden"] });
  const texty = () => {
    pole.placeholder = J("Adresa, zastávka nebo stavba", "Address, stop or building");
    pole.setAttribute("aria-label", J("Hledat adresu, zastávku nebo stavbu", "Search for an address, stop or building"));
    cedule.title = J("Hledat adresu nebo místo (/)", "Search for an address or place (/)");
    if (!panel.hidden) hledej();
  };
  U.priJazyku.push(texty);
  texty();
  const h = /^#dum=(-?\d{6}),(-?\d{7}),([01]),(.+)$/.exec(location.hash);
  let p = null, jm = "";
  try {
    jm = h ? decodeURIComponent(h[4]).slice(0, 120) : "";
  } catch {
  }
  try {
    p = JSON.parse(localStorage.getItem("praha.dum"));
  } catch {
  }
  if (h) {
    const v = { X: +h[1], Y: +h[2], dal: h[3] === "1" ? 130 : 220, vlastni: 25, jm, dum: h[3] === "1" && !!jm };
    if (ctverec(v.X, v.Y) === ctverec(D.cx, D.cy)) let_(v);
  } else if (p && Date.now() - p.t < 6e4 && ctverec(p.X, p.Y) === ctverec(D.cx, D.cy) && typeof p.jm === "string") oznac(p);
  window.__HLEDANI__ = { hledej, get V() {
    return V;
  }, get dum() {
    return dum;
  } };
})();