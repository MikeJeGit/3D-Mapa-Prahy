(() => {
  if (typeof B52P === "undefined" || !B52P.lin || typeof Jadro === "undefined" || typeof kresliScenu !== "function" || typeof gl === "undefined" || window.__HOTOVO__) return;
  const K = gl.getExtension("KHR_parallel_shader_compile");
  if (!K) return;
  const U = new URLSearchParams(location.search), EN = !/^(cs|sk)/i.test(navigator.language), LIMIT = +(U.get("limitprekladu") || 6e4), ODLOZ = {}, programy = [], zadej = gl.linkProgram;
  let hotovo = false, bezi = false, nacteno = false;
  gl.linkProgram = function(p) {
    if (!hotovo) programy.push(p);
    return zadej.call(gl, p);
  };
  Object.defineProperty(window, "__HOTOVO__", { configurable: true, get: () => nacteno && hotovo, set: (h) => {
    nacteno = h;
  } });
  const start = Jadro.start, kresli = kresliScenu;
  Jadro.start = () => {
    start();
    if (!hotovo) throw ODLOZ;
  };
  kresliScenu = function(...a) {
    if (hotovo) return kresli.apply(this, a);
    if (bezi) return;
    bezi = true;
    try {
      kresli.apply(this, a);
    } catch (e) {
      if (e !== ODLOZ) throw e;
    }
    cekej();
  };
  function cekej() {
    const od = performance.now(), okno = document.createElement("div");
    okno.id = "priprava";
    okno.setAttribute("role", "status");
    let ohlaseno = false;
    okno.style.cssText = "position:fixed;inset:0;z-index:40;display:grid;place-content:center;gap:8px;text-align:center;padding:24px;background:#cfe1f0;color:#14181e;font:500 20px/1.45 -apple-system,'Segoe UI',sans-serif";
    const a = document.createElement("div"), b = document.createElement("div");
    b.style.fontSize = "16px";
    okno.append(a, b);
    document.body.append(okno);
    (function krok() {
      if (gl.isContextLost()) return;
      const zbyva = programy.filter((p) => !gl.getProgramParameter(p, K.COMPLETION_STATUS_KHR)).length, ms = performance.now() - od, n = programy.length;
      if (parent !== self) parent.postMessage({ mapa: "preklad", zbyva, celkem: n, ms: Math.round(ms) }, "*");
      if (!zbyva) {
        hotovo = true;
        delete gl.linkProgram;
        window.__PRIPRAVA__ = { ms: Math.round(ms), programu: n };
        requestAnimationFrame(() => requestAnimationFrame(() => okno.remove()));
        return;
      }
      a.textContent = EN ? `Getting the graphics ready, ${n - zbyva} of ${n} done.` : `Chystám grafiku, hotovo ${n - zbyva} z ${n}.`;
      if (ms > 8e3) b.textContent = EN ? "The first time it can take a few minutes. Leave the window open." : "Poprvé to může trvat i pár minut. Nech okno otevřené.";
      if (ms > LIMIT && !ohlaseno && !U.has("usporne")) {
        ohlaseno = true;
        if (parent !== self) parent.postMessage({ mapa: "pomale" }, "*");
      }
      setTimeout(krok, ms < 2e3 ? 30 : 250);
    })();
  }
})();
(async () => {
  while (!window.__BLOK__) await new Promise((r) => setTimeout(r, 100));
  const D = ZivaDoprava.dlazdice, U = new URLSearchParams(location.search), v = Praha.volna, jmeno = `e${Math.floor(D.cx / 1e3)}_n${Math.floor(D.cy / 1e3)}`;
  const okno = document.createElement("div");
  okno.id = "znacka";
  okno.innerHTML = '<b id="zk">…</b><div><span id="za"></span><small id="zd"></small></div><a href="/" target="_top">Celá Praha</a><a id="zn" href="#">Zakreslit chybu</a>';
  const st = document.createElement("style");
  st.textContent = `#znacka{position:fixed;bottom:84px;left:50%;transform:translateX(-50%);z-index:30;display:flex;gap:14px;align-items:center;background:#14181eee;color:#fff;border:2px solid #ffd24a;border-radius:10px;padding:7px 14px;font:600 15px/1.3 -apple-system,sans-serif;font-variant-numeric:tabular-nums;white-space:nowrap}
#znacka b{font-size:27px;color:#ffd24a;letter-spacing:.5px;min-width:92px;text-align:center}#znacka small{display:block;font-weight:500;font-size:12px;color:#d6dbe2}#znacka a{color:#111;background:#ffd24a;border-radius:7px;padding:7px 10px;text-decoration:none;font-size:13px}#znacka a[hidden]{display:none}#znacka #zn{font-size:16px;padding:11px 16px}
#moduly{display:none!important}#hlaska:not(.je){visibility:hidden}#terc{position:fixed;left:50%;top:50%;width:26px;height:26px;margin:-13px;z-index:29;pointer-events:none;opacity:.8;background:linear-gradient(#ffd24a,#ffd24a) center/2px 100% no-repeat,linear-gradient(#ffd24a,#ffd24a) center/100% 2px no-repeat;mask:radial-gradient(circle,#0000 4px,#000 5px)}`;
  const t = document.createElement("div");
  t.id = "terc";
  document.head.append(st);
  document.body.append(okno, t);
  const $z = (i) => document.getElementById(i), c2 = (n) => Math.round(n * 100) / 100;
  const obnov = (s) => {
    Object.assign(v, { cil: s.cil.slice(), dal: s.dal, pitch: s.pitch, yaw: s.yaw, fov: s.fov });
    Praha.pohledHned();
  };
  if (U.get("k")) {
    const s = await (await fetch("/stav/" + U.get("k"))).json();
    if (s.hodina != null) Praha.hodina(s.hodina, true);
    obnov(s);
  } else Praha.hodina(+(U.get("c") || 13), true);
  if (U.get("x")) obnov({ cil: [+U.get("x") - D.cx, +U.get("h"), D.cy - +U.get("y")], dal: +U.get("d"), pitch: +U.get("p"), yaw: +U.get("s"), fov: v.fov });
  if (U.get("pozadi") || U.has("jeden")) obnov({ cil: [+U.get("x") - D.cx, +U.get("h"), D.cy - +U.get("y")], dal: +U.get("d"), pitch: +U.get("p"), yaw: +U.get("s"), fov: v.fov });
  const stav = () => {
    const s = Praha.stav(), jede = !!s.jede, o = [...Kamera.oko], c = [...Kamera.cil];
    return { dlazdice: `e${Math.floor((D.cx + c[0]) / 1e3)}_n${Math.floor((D.cy - c[2]) / 1e3)}`, x: c2(D.cx + c[0]), y: c2(D.cy - c[2]), h: c2(c[1]), oko: o.map(c2), cil: c.map(c2), fov: Kamera.fov, dal: jede ? c2(Math.hypot(...o.map((q, i) => q - c[i]))) : c2(v.dal), pitch: +v.pitch.toFixed(4), yaw: +v.yaw.toFixed(4), jede: jede ? String(s.jede.id ?? s.jede) : null, pohled: s.pohled, ms: Praha.cas.ms, hodina: (() => {
      const [a, b] = new Date(Praha.cas.ms).toLocaleTimeString("cs-CZ", { timeZone: "Europe/Prague", hour: "2-digit", minute: "2-digit", hour12: false }).split(":");
      return +a + b / 60;
    })(), okno: [innerWidth, innerHeight, devicePixelRatio] };
  };
  const SM = ["S", "SV", "V", "JV", "J", "JZ", "Z", "SZ"];
  let min = "", kdy = 0, ulozeno = "", vpredu = !U.has("pozadi");
  setInterval(async () => {
    if (!vpredu) return;
    const s = stav(), kl = JSON.stringify([s.jede ? 0 : s.oko, s.jede ? s.jede : s.cil, s.okno, s.jede ? Math.floor(Date.now() / 3e3) : 0]);
    const az = (Math.atan2(s.cil[0] - s.oko[0], s.oko[2] - s.cil[2]) * 180 / Math.PI + 360) % 360;
    const cas = (document.getElementById("cas") || {}).textContent || "";
    if (kl !== min) {
      min = kl;
      kdy = Date.now();
      if (!s.jede) $z("zk").textContent = "…";
    }
    $z("zd").textContent = `v${VERZE_MAPY} · ${s.dlazdice} · X ${s.x.toFixed(0)} Y ${s.y.toFixed(0)} · výška ${s.h.toFixed(0)} · dálka ${s.dal.toFixed(0)} m · směr ${SM[Math.round(az / 45) % 8]} ${az.toFixed(0)}° · sklon ${(s.pitch * 57.3).toFixed(0)}°`;
    if (kl !== ulozeno && Date.now() - kdy > 350) {
      ulozeno = kl;
      try {
        const r = await (await fetch("/stav", { method: "POST", body: JSON.stringify({ ...s, cas }) })).json();
        if (kl === min) {
          $z("zk").textContent = r.kod;
          $z("za").textContent = r.adresa;
        }
        window.__KOD__ = r.kod;
      } catch {
        $z("zk").textContent = "bez kódu";
        ulozeno = "";
      }
    }
  }, 150);
  const Vykon = window.PrahaVykon = (() => {
    const TK = window.__TAKT__, B = window.B52, UR = B && B.UROVNE.vysoka, UR0 = UR && { ...UR };
    const STUPNE = [{ mira: 1, stin: 0, stiny: 1 }, { mira: 1, stin: 2.5, stiny: 3, dohled: 2, posun: 2 }, { mira: 0.8, stin: 4, stiny: 5, odraz: 0, dohled: 2, posun: 2 }, { mira: 0.65, stin: 6, stiny: 8, odraz: 0, dohled: 1.4, posun: 3, trava: 0 }], MAX = STUPNE.length - 1;
    const st2 = { stupen: 0, ms: 0, zmen: 0, strop: 0, odhad: 0, displej: 21 };
    let volba = B ? B.volba : "auto", sporne = false, min2 = "", pohyb = -1e9, poh = false, T = [], posl = 0, dobre = 0, cekej = 0, zakaz = 0, pauza = 15e3, bezSrazky = 0, bezOd = 0, marne = 0, naZkousku = false, sel = null;
    const auto = () => volba === "auto", ted = () => STUPNE[auto() ? st2.stupen : 0], stred = (a) => [...a].sort((x, y) => x - y)[a.length >> 1];
    function pouzij() {
      if (!UR) return;
      const s = ted(), z = sporne && auto();
      Object.assign(UR, UR0, z ? { odraz: 0, dohled: 2, posun: 2 } : null);
      for (const k of ["odraz", "dohled", "posun", "trava"]) if (s[k] !== void 0) UR[k] = s[k];
      UR.stiny = z ? 3 : 1;
      if (window.B34) B34.volby.stiny = B.UROVNE[B.uroven].stiny;
      popis();
    }
    function popis() {
      if (!sel) return;
      sel.value = volba;
      sel.options[0].textContent = "Automaticky";
    }
    function nastav(k) {
      volba = k;
      st2.stupen = 0;
      T = [];
      dobre = zakaz = bezSrazky = marne = 0;
      pauza = 15e3;
      TK.strop = st2.strop = 0;
      if (B) B.nastav(auto() ? "vysoka" : k);
      if (B) B52Mira.meritko = B.UROVNE[B.uroven].meritko;
      pouzij();
    }
    function na(i, strop = 0) {
      st2.stupen = i;
      st2.zmen++;
      TK.strop = st2.strop = strop;
      T = [];
      dobre = 0;
      cekej = 12;
      pouzij();
    }
    function snimek(t2, dt) {
      const S = Praha.stav(), k = S.jede || S.prechod > 0 ? S.oko.join() : v.cil.join() + v.dal + v.pitch + v.yaw, mez = Math.max(400, Math.min(2500, dt * 2.5));
      if (k !== min2) {
        min2 = k;
        poh = t2 - pohyb < mez;
        pohyb = t2;
      } else if (t2 - pohyb > 350) poh = false;
      if (!B) return;
      const q = B.UROVNE[B.uroven], m = q.meritko * (poh ? ted().mira : 1), d = Math.min(devicePixelRatio || 1, 2);
      if (B52Mira.meritko !== m) B52Mira.meritko = m;
      const vz = Math.min(q.vzorku, canvas.clientWidth * canvas.clientHeight * d * d > 12e6 ? 2 : 4);
      if (B52Mira.vzorku !== vz) {
        B52Mira.vzorku = vz;
        if (fb) fb.w = 0;
      }
    }
    function mereni(t2) {
      requestAnimationFrame(mereni);
      const dt = t2 - posl, jel = poh;
      posl = t2;
      snimek(t2, dt);
      if (document.hidden || !vpredu) {
        T = [];
        cekej = 12;
        return;
      }
      if (!auto() || !poh || !jel) return;
      if (cekej > 0) {
        cekej--;
        return;
      }
      T.push(dt);
      if (T.length < 40 && (T.length < 8 || T.reduce((a, b) => a + b, 0) < 1200)) return;
      const m = st2.ms = stred(T);
      T = [];
      if (st2.strop) {
        if (t2 > zakaz) {
          zakaz = 0;
          naZkousku = true;
          na(MAX);
        }
        return;
      }
      st2.displej = Math.max(6, Math.min(st2.displej, m));
      const DOLU = Math.max(21, st2.displej * 1.3), NAHORU = Math.max(18.2, st2.displej * 1.1);
      if (m > DOLU) {
        dobre = 0;
        if (!st2.stupen) {
          bezSrazky = m;
          bezOd = t2;
        }
        if (naZkousku) {
          naZkousku = false;
          pauza = Math.min(24e4, pauza * 2);
          zakaz = t2 + pauza;
          if (st2.stupen < MAX) return na(st2.stupen + 1);
        }
        if (t2 < zakaz && !st2.stupen) return;
        if (st2.stupen < MAX) return na(m > 40 ? Math.min(MAX, st2.stupen + 2) : st2.stupen + 1);
        if (bezSrazky && t2 - bezOd < 3e4 && m > 0.85 * bezSrazky) {
          zakaz = t2 + Math.min(96e4, 6e4 * 2 ** marne++);
          return na(0);
        }
        if (m < 36) {
          zakaz = t2 + pauza;
          na(MAX, 31);
        }
      } else if (m < NAHORU && st2.stupen && t2 > zakaz) {
        if (!dobre) dobre = t2;
        else if (t2 - dobre > 3e3) {
          naZkousku = true;
          na(st2.stupen - 1);
        }
      } else if (m < NAHORU && !st2.stupen) {
        naZkousku = false;
        marne = 0;
        if (t2 > zakaz + 6e4) pauza = 15e3;
      }
    }
    async function zmer(malo2) {
      const px = new Uint8Array(4);
      let n = 1e9, pomale = 0;
      for (let i = 0; i < 7; i++) {
        const t2 = performance.now();
        Praha.krok(0);
        gl.bindFramebuffer(gl.FRAMEBUFFER, null);
        gl.readPixels(0, 0, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, px);
        const ms = performance.now() - t2;
        if (i > 1) n = Math.min(n, ms);
        pomale = i && ms > 400 ? pomale + 1 : 0;
        if (pomale >= (malo2 ? 1 : 2)) {
          n = Math.min(n, ms);
          break;
        }
        await new Promise((r) => setTimeout(r, 4));
      }
      let d = 1e9;
      try {
        d = +localStorage.getItem("praha.snimek") || 1e9;
      } catch {
      }
      n = Math.min(n, d);
      try {
        localStorage.setItem("praha.snimek", n.toFixed(1));
      } catch {
      }
      return st2.odhad = n;
    }
    function start() {
      const s = Moduly.bezi.find((m) => m.id === "vzhl-01");
      if (s && s.pred) {
        const puv = s.pred;
        let kde = null, od = 0, kl = "";
        s.pred = (SN) => {
          const q = ted(), O = SN.K.oko, C = SN.K.cil;
          if (q.stin && poh && kde) {
            const mez = q.stin * (1 + Math.hypot(O[0] - C[0], O[1] - C[1], O[2] - C[2]) * 0.012), k = (typeof DlazdiceStream !== "undefined" ? DlazdiceStream.nactene.size : 0) + "/" + SN.K.fov;
            if (k === kl && ++od < q.stiny && Math.hypot(O[0] - kde[0], O[1] - kde[1], O[2] - kde[2]) < mez && Math.hypot(C[0] - kde[3], C[1] - kde[4], C[2] - kde[5]) < mez) return;
            kl = k;
          }
          kde = [...O, ...C];
          od = 0;
          return puv.call(s, SN);
        };
      }
      sel = document.querySelector("#b52-kvalita select");
      if (sel) sel.onchange = () => {
        nastav(sel.value);
        try {
          localStorage.setItem("praha.kvalita", sel.value);
        } catch {
        }
      };
      nastav(volba);
      if (auto() && st2.odhad > 25) na(st2.odhad > 40 ? 2 : 1);
      requestAnimationFrame(mereni);
    }
    return { st: st2, STUPNE, start, zmer, nastav, na, get volba() {
      return volba;
    }, get jede() {
      return poh;
    }, uspora(z) {
      sporne = z;
      pouzij();
    }, prevezmi(s) {
      if (s.volba && s.volba !== volba) nastav(s.volba);
      if (auto() && s.stupen !== void 0 && s.stupen !== st2.stupen) {
        na(s.stupen);
        bezSrazky = 0;
      }
    } };
  })();
  const malo = matchMedia("(pointer: coarse)").matches || navigator.hardwareConcurrency <= 8, cislo = await Vykon.zmer(malo).catch(() => 99), slaby = malo || cislo > 18;
  const Uspora = (() => {
    const TK = window.__TAKT__, cti = (k, d) => {
      try {
        return localStorage.getItem(k) ?? d;
      } catch {
        return d;
      }
    }, pis = (k, h) => {
      try {
        localStorage.setItem(k, h);
      } catch {
      }
    };
    const Z = ZivaDoprava, puv = { videt: Z.videt, krok: Z.krok, pridej: window.B16 && B16.pridej }, Q16 = /* @__PURE__ */ new Map([["domov", [0, 0, window.B16_Q]]]);
    let zap = U.has("usporne") || (cti("praha.rezim", null) ?? (cti("praha.usporne", "") === "0" ? "0" : slaby ? "1" : "0")) !== "0", provoz = cti("praha.provoz", "0") === "1", smi = false, kl = "", spinave = 0, ostre = 0, ram2 = 0, hyb = 0, posl = 0, zacatek = performance.now(), min2 = "";
    if (zap && cti("praha.usporne", null) === null) pis("praha.usporne", "1");
    const st2 = { snimku: 0, ms: 0 };
    let vnitr = false;
    const st0 = document.createElement("style");
    const bezLidi = (q) => q && { ...q, lide: [], trasy: [], lode: { ...q.lode, trasy: [], slapadla: [] } };
    const zivot = () => {
      if (!window.B16) return;
      for (const [k, [x, z, q]] of Q16) {
        if (!q) continue;
        B16.uber(k);
        puv.pridej(k, x, z, zap ? bezLidi(q) : q);
      }
    };
    if (window.B16) {
      const ub = B16.uber;
      B16.pridej = (k, x, z, q) => {
        Q16.set(k, [x, z, q]);
        return puv.pridej(k, x, z, zap ? bezLidi(q) : q);
      };
      B16.uber = (k) => {
        if (!vnitr) Q16.delete(k);
        return ub(k);
      };
    }
    const prepisZivot = () => {
      vnitr = true;
      try {
        zivot();
      } finally {
        vnitr = false;
      }
    };
    function nastav() {
      const jezdi = !zap || provoz;
      TK.uspora = zap;
      TK.klid = false;
      Z.videt = jezdi ? puv.videt : () => [];
      Z.krok = jezdi ? puv.krok : () => {
      };
      if (!jezdi) puv.krok(false);
      if (window.B14) {
        if (!jezdi) for (const a of B14.auta) a.zije = false;
        B14.st.zapnuto = jezdi && Moduly.zapnut("provoz");
      }
      Vykon.uspora(zap);
      spust();
    }
    const zivy = () => provoz || Praha.cas.rychlost !== 1 || Praha.stav().jede || Praha.stav().prechod > 0;
    const klic = () => {
      const s = window.__STREAM_STATS__ ? __STREAM_STATS__() : null, c = Praha.cas;
      return [...v.cil.map((q) => q.toFixed(3)), v.dal.toFixed(3), v.pitch.toFixed(5), v.yaw.toFixed(5), v.fov, c.rezim, c.rezim === "ted" ? Math.floor(Date.now() / 6e5) : Math.round(c.ms / 1e3), s && s.loaded.join() + s.okoliCenter + s.missing.length, canvas.clientWidth, canvas.clientHeight, devicePixelRatio, window.RocniObdobi && RocniObdobi.nazev, window.B33Pocasi && B33Pocasi.druh].join();
    };
    function kresliSnimek(dt) {
      const t2 = performance.now();
      Praha.krok(dt);
      st2.snimku++;
      st2.ms = st2.ms * 0.9 + (performance.now() - t2) * 0.1;
    }
    function smycka(t2) {
      ram2 = requestAnimationFrame(smycka);
      if (!smi || document.hidden) return;
      const dt = Math.min(0.1, (t2 - posl) / 1e3 || 0);
      posl = t2;
      const k = klic(), poh = v.cil.join() + v.dal + v.pitch + v.yaw, ted = performance.now(), jede = poh !== min2;
      min2 = poh;
      hyb = jede ? hyb + 1 : 0;
      if (jede) TK.klid = false;
      if (k !== kl) {
        kl = k;
        spinave = Math.max(spinave, ted + 260);
        ostre = 9;
      }
      if (zivy()) {
        spinave = ted + 260;
        ostre = 9;
      }
      if (ted - zacatek < 6e3) spinave = Math.max(spinave, ted + 100);
      if (ted < spinave) {
        kresliSnimek(zivy() ? dt : 0);
        return;
      }
      if (ostre > 0) {
        if (!Vykon.jede) ostre--;
        kresliSnimek(0);
        return;
      }
      TK.klid = true;
    }
    function spust() {
      cancelAnimationFrame(ram2);
      ram2 = 0;
      kl = "";
      spinave = performance.now() + 400;
      ostre = 9;
      Praha.auto(!zap && smi);
      if (zap) ram2 = requestAnimationFrame(smycka);
    }
    for (const e of ["click", "input", "change", "keydown"]) addEventListener(e, () => {
      spinave = Math.max(spinave, performance.now() + 700);
      ostre = 9;
    }, true);
    const kv = document.createElement("div"), pv = document.createElement("label");
    kv.id = "kvalita";
    kv.setAttribute("role", "radiogroup");
    kv.setAttribute("aria-labelledby", "kvN");
    pv.id = "provoz";
    kv.innerHTML = '<span id="kvN"></span><div><label><input type="radio" name="kvalita" value="1"><span></span></label><label><input type="radio" name="kvalita" value="0"><span></span></label></div>';
    pv.innerHTML = '<input type="checkbox"><span></span>';
    const volby = [...kv.querySelectorAll("input")], pi = pv.querySelector("input");
    let mys = false;
    for (const o of [kv, pv]) o.addEventListener("pointerdown", () => {
      mys = true;
    });
    const pust = (e) => {
      if (mys) e.target.blur();
      mys = false;
    };
    const popis = () => {
      const en = document.documentElement.lang === "en", T = en ? ["Quality", "Saver", "Full quality", "Traffic", "Fewer effects, runs better", "All effects and traffic", "Cars, trams and buses"] : ["Kvalita", "Úsporně", "Plná kvalita", "Provoz", "Míň efektů, jede to líp", "Všechny efekty i provoz", "Auta, tramvaje a autobusy"];
      kv.querySelector("#kvN").textContent = T[0];
      volby.forEach((v2, i) => {
        v2.checked = v2.value === "1" === zap;
        v2.nextSibling.textContent = T[i + 1];
        v2.parentNode.title = T[i + 4];
      });
      pi.checked = provoz;
      pi.nextSibling.textContent = T[3];
      pv.title = T[6];
      pv.hidden = !zap;
    };
    for (const v2 of volby) v2.onchange = (e) => {
      if (!v2.checked) return;
      zap = v2.value === "1";
      pis("praha.usporne", v2.value);
      pis("praha.rezim", v2.value);
      popis();
      pust(e);
      requestAnimationFrame(() => setTimeout(() => {
        nastav();
        prepisZivot();
      }));
    };
    for (const v2 of volby) v2.addEventListener("click", () => {
      pis("praha.usporne", v2.value);
      pis("praha.rezim", v2.value);
      vybral(v2.value);
    });
    function vybral(k) {
      const po = U.has("usporne");
      for (const x of ["praha.spadla", "praha.spadla.videl"]) try {
        localStorage.removeItem(x);
      } catch {
      }
      const n = $z("popadu");
      if (n) n.remove();
      if (po && k === "0") setTimeout(() => parent.postMessage({ mapa: "plna" }, "*"), 60);
    }
    function nabidni() {
      const proc = U.get("usporne");
      if (!/^(pad|pomale)$/.test(proc) || cti("praha.spadla.videl", "") === "1") return;
      const en = !/^(cs|sk)/i.test(navigator.language), n = document.createElement("div"), t2 = document.createElement("span");
      n.id = "popadu";
      n.setAttribute("role", "status");
      t2.textContent = proc === "pad" ? en ? "The map crashed before, so it now runs in saver quality." : "Mapa předtím spadla, proto teď jede úsporně." : en ? "Full quality takes too long to prepare here, so the map runs in saver quality." : "Plná kvalita se tu chystá moc dlouho, mapa proto jede úsporně.";
      n.append(t2);
      const b = (x, f) => {
        const e = document.createElement("button");
        e.type = "button";
        e.textContent = x;
        e.onclick = f;
        n.append(e);
      };
      b(en ? "Back to full quality" : "Vrátit plnou kvalitu", () => {
        pis("praha.usporne", "0");
        pis("praha.rezim", "0");
        vybral("0");
      });
      b(en ? "Keep saver" : "Nechat úsporně", () => {
        pis("praha.spadla.videl", "1");
        n.remove();
      });
      document.body.append(n);
    }
    pi.onchange = (e) => {
      provoz = pi.checked;
      pis("praha.provoz", provoz ? "1" : "0");
      popis();
      pust(e);
      nastav();
    };
    st0.textContent = `#kvalita{display:flex;align-items:center;gap:8px;color:#fff;font-size:13px}#kvalita>div{display:flex;border:2px solid #fff;border-radius:8px;overflow:hidden}#kvalita label{position:relative;display:grid;place-items:center;min-height:34px;padding:0 11px;cursor:pointer}#kvalita label:hover{background:#39424d}#kvalita label:has(:checked){background:#fff;color:#14181e}#kvalita label:has(:checked) span::before{content:"✓ ";font-weight:800}#kvalita input{position:absolute;inset:0;width:100%;height:100%;margin:0;opacity:0;cursor:pointer}#kvalita label:has(:focus-visible){outline:3px solid #ffd24a;outline-offset:-4px}
#provoz{display:flex;align-items:center;gap:7px;min-height:38px;color:#fff;font-size:13px;cursor:pointer}#provoz[hidden]{display:none}#provoz input{width:20px;height:20px;margin:0;accent-color:#ffd24a}#provoz input:focus-visible{outline:3px solid #ffd24a;outline-offset:2px}
#popadu{position:fixed;left:50%;top:76px;transform:translateX(-50%);z-index:31;display:flex;flex-wrap:wrap;gap:10px 12px;align-items:center;justify-content:center;width:max-content;max-width:calc(100vw - 32px);box-sizing:border-box;background:#14181e;color:#fff;border-radius:10px;padding:12px 16px;font:500 15px/1.4 -apple-system,"Segoe UI",sans-serif}#popadu button{font:inherit;font-weight:600;min-height:40px;padding:0 14px;border-radius:8px;border:2px solid #fff;background:none;color:#fff;cursor:pointer}#popadu button:first-of-type{background:#ffd24a;border-color:#ffd24a;color:#111}#popadu button:focus-visible{outline:3px solid #ffd24a;outline-offset:2px}
@media(pointer:coarse){#kvalita label,#provoz,#popadu button{min-height:44px}}`;
    document.head.append(st0);
    new MutationObserver(popis).observe(document.documentElement, { attributes: true, attributeFilter: ["lang"] });
    okno.insertBefore(kv, $z("zn"));
    okno.insertBefore(pv, $z("zn"));
    popis();
    return { st: st2, get zap() {
      return zap;
    }, get provoz() {
      return provoz;
    }, start() {
      nastav();
      if (zap) prepisZivot();
      nabidni();
    }, kresli(z) {
      smi = z;
      spust();
    }, ostry() {
      if (B52Mira.meritko < 1 && Vykon.volba === "auto") B52Mira.meritko = 1;
      if (!zap) return;
      for (let i = 0; i < 4; i++) Praha.krok(0);
    } };
  })();
  Vykon.start();
  Uspora.start();
  Uspora.kresli(!U.has("pozadi"));
  const NA15 = Math.PI / 180 * 15 / 55e-4, NA5 = Math.PI / 180 * 5 / 55e-4, vpravo = $z("b20vpravo") || document.body;
  let kresli = null;
  for (const t2 of ["pointerdown", "pointerup"]) addEventListener(t2, (e) => {
    if (e.pointerId === 990) e.stopPropagation();
  }, true);
  const toc = (dx, dy) => {
    if (kresli || Praha.stav().jede) return;
    const x = innerWidth / 2, y = innerHeight / 2, p = (typ, a, b) => canvas.dispatchEvent(new PointerEvent(typ, { bubbles: true, cancelable: true, pointerId: 990, pointerType: "mouse", button: typ === "pointermove" ? -1 : 2, buttons: typ === "pointerup" ? 0 : 2, clientX: a, clientY: b }));
    p("pointerdown", x, y);
    p("pointermove", x + dx, y + dy);
    p("pointerup", x + dx, y + dy);
  };
  const sip = document.createElement("div");
  sip.id = "sipky";
  sip.className = "b20k";
  const IK = (d) => `<svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${d}</svg>`;
  for (const [id, popis, ik, sx, sy] of [["nahoru", "Víc shora (Cmd+šipka nahoru nebo R)", '<path d="M6 15l6-6 6 6"/>', 0, 1], ["vlevo", "Otočit doleva (Cmd+šipka vlevo nebo Q)", '<path d="M15 6l-6 6 6 6"/>', -1, 0], ["stred", "Srovnat na sever (N)", '<path d="M12 4l5 15-5-4-5 4z" fill="currentColor"/>', 0, 0], ["doprava", "Otočit doprava (Cmd+šipka vpravo nebo E)", '<path d="M9 6l6 6-6 6"/>', 1, 0], ["dolu", "Víc zboku (Cmd+šipka dolů nebo F)", '<path d="M6 9l6 6 6-6"/>', 0, -1]]) {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "s-" + id;
    b.title = popis;
    b.setAttribute("aria-label", popis);
    b.innerHTML = IK(ik);
    let cas = 0, ram2 = 0, drzel = false;
    const pust = () => {
      clearTimeout(cas);
      cancelAnimationFrame(ram2);
      cas = ram2 = 0;
    };
    if (id !== "stred") {
      b.addEventListener("pointerdown", (e) => {
        if (e.button) return;
        e.preventDefault();
        drzel = false;
        b.setPointerCapture(e.pointerId);
        pust();
        cas = setTimeout(() => {
          drzel = true;
          let t0 = performance.now();
          const krok = (t2) => {
            const dt = Math.min(0.05, Math.max(0, t2 - t0) / 1e3);
            t0 = t2;
            toc(sx * dt * 60 / 15 * NA15, sy * dt * 30 / 5 * NA5);
            ram2 = requestAnimationFrame(krok);
          };
          ram2 = requestAnimationFrame(krok);
        }, 280);
      });
      for (const u of ["pointerup", "pointercancel", "lostpointercapture"]) b.addEventListener(u, pust);
      addEventListener("blur", pust);
    }
    b.addEventListener("contextmenu", (e) => e.preventDefault());
    b.addEventListener("click", () => {
      if (drzel) {
        drzel = false;
        return;
      }
      if (id === "stred") {
        if (!kresli) dispatchEvent(new KeyboardEvent("keydown", { key: "n" }));
      } else toc(sx * NA15, sy * NA5);
    });
    sip.append(b);
  }
  const uzky = $z("b20uzky");
  uzky && uzky.parentNode === vpravo ? vpravo.insertBefore(sip, uzky) : vpravo.append(sip);
  const SM4 = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, 1], ArrowDown: [0, -1] };
  let cmd = null;
  const cmdKonec = () => {
    if (cmd) cancelAnimationFrame(cmd.ram);
    cmd = null;
  };
  function cmdSipka(key, opak) {
    const t2 = performance.now(), [sx, sy] = SM4[key];
    if (!opak || !cmd || cmd.key !== key) {
      cmdKonec();
      cmd = { key, t: t2, mez: 700, ram: 0 };
      toc(sx * NA15, sy * NA5);
      return;
    }
    cmd.mez = cmd.jede ? Math.min(400, Math.max(110, (t2 - cmd.t) * 2.5)) : 400;
    cmd.t = t2;
    if (cmd.jede) return;
    cmd.jede = true;
    let t0 = t2;
    const krok = (n) => {
      if (!cmd) return;
      if (performance.now() - cmd.t > cmd.mez) {
        cmdKonec();
        return;
      }
      const dt = Math.min(0.05, Math.max(0, n - t0) / 1e3);
      t0 = n;
      toc(sx * dt * 4 * NA15, sy * dt * 6 * NA5);
      cmd.ram = requestAnimationFrame(krok);
    };
    cmd.ram = requestAnimationFrame(krok);
  }
  addEventListener("keydown", (e) => {
    if (!e.metaKey || !SM4[e.key] || e.ctrlKey || e.altKey || e.shiftKey || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName) && e.target.type !== "range" && e.target.type !== "checkbox") return;
    e.preventDefault();
    e.stopImmediatePropagation();
    if (!kresli) cmdSipka(e.key, e.repeat);
  }, true);
  addEventListener("keyup", (e) => {
    if (e.key === "Meta" || cmd && e.key === cmd.key) cmdKonec();
  }, true);
  addEventListener("blur", cmdKonec);
  st.textContent += `#sipky{display:grid;grid-template-columns:repeat(3,44px);grid-template-rows:repeat(3,44px);overflow:hidden;touch-action:none;user-select:none;-webkit-user-select:none}#sipky button{all:unset;display:grid;place-items:center;cursor:pointer;color:#1b222c;touch-action:none;-webkit-tap-highlight-color:transparent}#sipky button:hover{background:#edf0f4}#sipky button:active{background:#d6e2f5}#sipky button:focus-visible{outline:3px solid #2f6db3;outline-offset:-3px}
#sipky .s-nahoru{grid-area:1/2}#sipky .s-vlevo{grid-area:2/1}#sipky .s-stred{grid-area:2/2;color:#a5161d}#sipky .s-doprava{grid-area:2/3}#sipky .s-dolu{grid-area:3/2}.jizda #sipky{display:none}
#kr{position:fixed;inset:0;z-index:60;background:#000;font:600 16px/1.3 -apple-system,sans-serif;color:#fff;touch-action:none;user-select:none;-webkit-user-select:none}#kr[hidden]{display:none}#kr canvas{position:absolute;inset:0;width:100%;height:100%;cursor:crosshair;touch-action:none}
#kr .l{position:absolute;left:50%;transform:translateX(-50%);display:flex;flex-wrap:wrap;justify-content:center;gap:8px;align-items:center;background:#14181ef2;border:2px solid #ff2bd6;border-radius:14px;padding:9px;max-width:calc(100vw - 20px);box-sizing:border-box;transition:opacity .12s}#kr .nahore{top:10px}#kr .dole{bottom:12px;width:min(860px,calc(100vw - 20px))}
#kr.tahne .l{opacity:.18;pointer-events:none}#kr button{font:inherit;color:#fff;background:#333b46;border:0;border-radius:10px;min-height:48px;padding:0 16px;cursor:pointer;display:flex;gap:8px;align-items:center;touch-action:manipulation}#kr button:hover{background:#465160}#kr button[aria-pressed=true]{background:#ff2bd6;color:#14000f}#kr button:disabled{opacity:.4;cursor:default}#kr button:focus-visible,#kr textarea:focus-visible{outline:3px solid #fff;outline-offset:2px}
#kr textarea{flex:1 1 260px;min-width:0;height:48px;box-sizing:border-box;resize:none;font:500 16px/1.3 -apple-system,sans-serif;padding:12px;border:0;border-radius:10px;background:#fff;color:#111;user-select:text;-webkit-user-select:text;touch-action:auto}#kr .ok{background:#ff2bd6;color:#14000f;padding:0 22px}#kr .ok:hover{background:#ff6be4}#kr .rada{flex-basis:100%;text-align:center;font-size:14px;font-weight:500;color:#e6eaf0}
#kp{position:fixed;left:50%;top:76px;transform:translateX(-50%);z-index:70;background:#14181ef5;color:#fff;border:2px solid #ff2bd6;border-radius:12px;padding:13px 20px;font:600 18px/1.35 -apple-system,sans-serif;max-width:calc(100vw - 40px);box-sizing:border-box;text-align:center;pointer-events:none}#kp[hidden]{display:none}
@media(max-width:1120px){#znacka{flex-wrap:wrap;justify-content:center;white-space:normal;max-width:calc(100vw - 20px);box-sizing:border-box}}@media(max-width:700px){#znacka{flex-wrap:wrap;justify-content:center;white-space:normal;width:calc(100vw - 20px);box-sizing:border-box}#sipky{grid-template-columns:repeat(3,40px);grid-template-rows:repeat(3,40px)}#kr button{padding:0 11px}#kr button span{display:none}#kr .dole button span{display:inline}}
#kr .m{flex-basis:100%;text-align:center;font-size:13px;font-weight:500;color:#b9c1cc}#kr .rada.je{color:#9be7a8;font-weight:700}#kr [data-a=fotka]:disabled{opacity:.75}
#kk{position:fixed;left:50%;width:max-content;transform:translateX(-50%);z-index:40;display:flex;flex-wrap:wrap;gap:8px 10px;align-items:center;justify-content:center;background:#14181ef5;color:#fff;border:2px solid #ff2bd6;border-radius:12px;padding:10px 12px 10px 18px;font:600 16px/1.35 system-ui,-apple-system,"Segoe UI",sans-serif;max-width:calc(100vw - 20px);box-sizing:border-box}#kk[hidden]{display:none}#kk p{margin:0;flex:0 1 auto}#kk button{font:inherit;font-size:15px;color:#fff;background:#333b46;border:0;border-radius:8px;min-height:44px;padding:0 14px;cursor:pointer}#kk button[hidden]{display:none}#kk button:hover{background:#465160}#kk button:focus-visible{outline:3px solid #fff;outline-offset:2px}#kk .x{width:44px;padding:0;background:none;font-size:20px}`;
  const BARVA = "#ff2bd6", kr = document.createElement("div");
  kr.id = "kr";
  kr.hidden = true;
  kr.setAttribute("role", "dialog");
  kr.setAttribute("aria-label", "Zakreslit chybu");
  const TVARY = { kolecko: ["Kolečko", "Circle", '<ellipse cx="12" cy="12" rx="9" ry="8"/>'], ctverec: ["Čtverec", "Box", '<rect x="3.5" y="4.5" width="17" height="15"/>'], cara: ["Čára", "Line", '<path d="M3 17c4-12 6 4 10-4s4-6 8-5"/>'], sipka: ["Šipka", "Arrow", '<path d="M4 20L20 4M10 4h10v10"/>'] };
  kr.innerHTML = `<canvas></canvas><div class="l nahore">${Object.entries(TVARY).map(([k, [, , d]]) => `<button type="button" data-t="${k}">${IK(d)}<span></span></button>`).join("")}<button type="button" data-a="zpet">${IK('<path d="M8 5L3 10l5 5M3 10h11a6 6 0 0 1 0 12h-3"/>')}<span></span></button><button type="button" data-a="zrusit">${IK('<path d="M5 5l14 14M19 5L5 19"/>')}<span></span></button></div><form class="l dole"><div class="rada" role="status"></div><textarea rows="1" maxlength="4000"></textarea><button type="button" data-a="fotka"></button><button class="ok"></button><small class="m"></small></form><input type="file" accept="image/*" hidden>`;
  const kp = document.createElement("div");
  kp.id = "kp";
  kp.hidden = true;
  kp.setAttribute("role", "status");
  document.body.append(kr, kp);
  const kc = kr.querySelector("canvas"), kx = kc.getContext("2d"), kt = kr.querySelector("textarea"), rada = kr.querySelector(".rada"), ok = kr.querySelector(".ok"), zpetB = kr.querySelector("[data-a=zpet]"), zrusB = kr.querySelector("[data-a=zrusit]"), fotB = kr.querySelector("[data-a=fotka]"), fotV = kr.querySelector("input[type=file]"), J = (cs, en) => document.documentElement.lang === "en" ? en : cs;
  let tvar = "kolecko", kpT = 0;
  const rekni = (t2, ms = 5e3) => {
    kp.textContent = t2;
    kp.hidden = false;
    clearTimeout(kpT);
    kpT = setTimeout(() => {
      kp.hidden = true;
    }, ms);
  };
  function hloubka() {
    const w = canvas.width, h = canvas.height, bylo = { p: gl.getParameter(gl.CURRENT_PROGRAM), v: gl.getParameter(gl.VERTEX_ARRAY_BINDING), r: gl.getParameter(gl.READ_FRAMEBUFFER_BINDING), d: gl.getParameter(gl.DRAW_FRAMEBUFFER_BINDING), a: gl.getParameter(gl.ACTIVE_TEXTURE), o: gl.getParameter(gl.VIEWPORT), z: gl.getParameter(gl.DEPTH_WRITEMASK), c: gl.getParameter(gl.COLOR_WRITEMASK) }, zap = [gl.DEPTH_TEST, gl.BLEND, gl.CULL_FACE, gl.SCISSOR_TEST, gl.STENCIL_TEST].map((k) => [k, gl.isEnabled(k)]);
    gl.activeTexture(gl.TEXTURE0);
    const t0 = gl.getParameter(gl.TEXTURE_BINDING_2D), s0 = gl.getParameter(gl.SAMPLER_BINDING);
    gl.bindSampler(0, null);
    const tex = (f2, ...n2) => {
      const t2 = gl.createTexture();
      gl.bindTexture(gl.TEXTURE_2D, t2);
      gl.texStorage2D(gl.TEXTURE_2D, 1, f2, w, h);
      for (const k of [gl.TEXTURE_MIN_FILTER, gl.TEXTURE_MAG_FILTER]) gl.texParameteri(gl.TEXTURE_2D, k, gl.NEAREST);
      const q = gl.createFramebuffer();
      gl.bindFramebuffer(gl.FRAMEBUFFER, q);
      gl.framebufferTexture2D(gl.FRAMEBUFFER, n2[0], gl.TEXTURE_2D, t2, 0);
      return [t2, q];
    };
    const [ht, hf] = tex(gl.DEPTH_COMPONENT24, gl.DEPTH_ATTACHMENT);
    gl.drawBuffers([gl.NONE]);
    gl.readBuffer(gl.NONE);
    for (const [k] of zap) gl.disable(k);
    gl.depthMask(true);
    gl.colorMask(true, true, true, true);
    gl.bindFramebuffer(gl.READ_FRAMEBUFFER, fb.a);
    gl.bindFramebuffer(gl.DRAW_FRAMEBUFFER, hf);
    gl.blitFramebuffer(0, 0, w, h, 0, 0, w, h, gl.DEPTH_BUFFER_BIT, gl.NEAREST);
    const [ct, cf] = tex(gl.RGBA8, gl.COLOR_ATTACHMENT0), pr = gl.createProgram(), sh = [];
    for (const [typ, z] of [[gl.VERTEX_SHADER, "#version 300 es\nvoid main(){gl_Position=vec4(vec2(gl_VertexID==1?3.:-1.,gl_VertexID==2?3.:-1.),0.,1.);}"], [gl.FRAGMENT_SHADER, "#version 300 es\nprecision highp float;precision highp sampler2D;precision highp int;uniform sampler2D h;out vec4 o;void main(){uint n=uint(texelFetch(h,ivec2(gl_FragCoord.xy),0).r*16777215.);o=vec4(float(n>>16&255u),float(n>>8&255u),float(n&255u),255.)/255.;}"]]) {
      const s = gl.createShader(typ);
      gl.shaderSource(s, z);
      gl.compileShader(s);
      gl.attachShader(pr, s);
      sh.push(s);
    }
    gl.linkProgram(pr);
    gl.useProgram(pr);
    gl.uniform1i(gl.getUniformLocation(pr, "h"), 0);
    const va = gl.createVertexArray();
    gl.bindVertexArray(va);
    gl.bindTexture(gl.TEXTURE_2D, ht);
    gl.bindFramebuffer(gl.FRAMEBUFFER, cf);
    gl.viewport(0, 0, w, h);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
    const D8 = new Uint8Array(w * h * 4);
    gl.pixelStorei(gl.PACK_ALIGNMENT, 4);
    gl.readPixels(0, 0, w, h, gl.RGBA, gl.UNSIGNED_BYTE, D8);
    const chyba = gl.getError();
    gl.deleteProgram(pr);
    sh.forEach((s) => gl.deleteShader(s));
    gl.deleteVertexArray(va);
    [ht, ct].forEach((t2) => gl.deleteTexture(t2));
    [hf, cf].forEach((q) => gl.deleteFramebuffer(q));
    gl.useProgram(bylo.p);
    gl.bindVertexArray(bylo.v);
    gl.bindTexture(gl.TEXTURE_2D, t0);
    gl.bindSampler(0, s0);
    gl.activeTexture(bylo.a);
    gl.bindFramebuffer(gl.READ_FRAMEBUFFER, bylo.r);
    gl.bindFramebuffer(gl.DRAW_FRAMEBUFFER, bylo.d);
    gl.viewport(...bylo.o);
    gl.depthMask(bylo.z);
    gl.colorMask(...bylo.c);
    for (const [k, z] of zap) z ? gl.enable(k) : gl.disable(k);
    if (chyba) throw new Error("hloubka: chyba WebGL " + chyba);
    const oko = [...Kamera.oko], n = Kamera.near, f = window.__B18_FAR || 5200, tg = Math.tan(Kamera.fov * Math.PI / 360), jed = (a) => {
      const l = Math.hypot(...a);
      return a.map((q) => q / l);
    }, kriz = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
    const F = jed(Kamera.cil.map((q, i) => q - oko[i])), R = jed(kriz(F, [0, 1, 0])), N = kriz(R, F), W = innerWidth, H = innerHeight;
    return (px, py) => {
      const ix = Math.min(w - 1, Math.max(0, Math.floor(px / W * w))), iy = Math.min(h - 1, Math.max(0, h - 1 - Math.floor(py / H * h))), i = (iy * w + ix) * 4, d = (D8[i] * 65536 + D8[i + 1] * 256 + D8[i + 2]) / 16777215;
      if (d >= 0.9999949) return null;
      const z = 2 * f * n / (f + n - (2 * d - 1) * (f - n)), X = ((ix + 0.5) / w * 2 - 1) * tg * w / h * z, Y = ((iy + 0.5) / h * 2 - 1) * tg * z;
      return oko.map((q, k) => q + F[k] * z + R[k] * X + N[k] * Y);
    };
  }
  const bod = (px, py, k = kresli) => {
    const r = { px: [Math.round(px), Math.round(py)] }, q = k.kde(px, py);
    if (!q) return { ...r, mimo: "obloha" };
    const x = D.cx + q[0], y = D.cy - q[2], t2 = ZivaDoprava.vyska(x, y), vJadru = Math.abs(q[0]) <= 500 && Math.abs(q[2]) <= 500;
    return { ...r, x: c2(x), y: c2(y), vyska_mapa: c2(q[1]), vyska_bpv: c2(q[1] + 175), nad_terenem: vJadru && isFinite(t2) ? c2(q[1] - t2) : null, vzdalenost: Math.round(Math.hypot(...q.map((a, i) => a - Kamera.oko[i]))) };
  };
  const ram = (b) => {
    const X = b.map((q) => q[0]), Y = b.map((q) => q[1]);
    return [Math.min(...X), Math.min(...Y), Math.max(...X), Math.max(...Y)];
  };
  function mista(z) {
    const [x0, y0, x1, y1] = ram(z.b), sx = (x0 + x1) / 2, sy = (y0 + y1) / 2, o = [];
    let s = [sx, sy];
    if (z.t === "kolecko") for (let i = 0; i < 12; i++) o.push([sx + (x1 - x0) / 2 * Math.cos(i * Math.PI / 6), sy + (y1 - y0) / 2 * Math.sin(i * Math.PI / 6)]);
    else if (z.t === "ctverec") for (const [a, b] of [[0, 0], [1, 0], [2, 0], [3, 0], [3, 1], [3, 2], [3, 3], [2, 3], [1, 3], [0, 3], [0, 2], [0, 1]]) o.push([x0 + (x1 - x0) * a / 3, y0 + (y1 - y0) * b / 3]);
    else if (z.t === "sipka") {
      s = z.b[1];
      for (let i = 0; i < 12; i++) o.push([s[0] + 14 * Math.cos(i * Math.PI / 6), s[1] + 14 * Math.sin(i * Math.PI / 6)]);
    } else {
      for (let i = 0; i < 12; i++) o.push(z.b[Math.round(i * (z.b.length - 1) / 11)]);
      const a = z.b[0], b = z.b[z.b.length - 1];
      if (Math.hypot(a[0] - b[0], a[1] - b[1]) > 0.35 * Math.hypot(x1 - x0, y1 - y0)) s = z.b[z.b.length >> 1];
    }
    const v2 = [];
    if (z.t === "kolecko" || z.t === "ctverec") {
      for (const a of [-0.5, 0, 0.5]) for (const b of [-0.5, 0, 0.5]) if (a || b) v2.push([sx + a * (x1 - x0) / 2, sy + b * (y1 - y0) / 2]);
    }
    return { stred: s, obvod: o, vnitrek: v2 };
  }
  function maluj(g, m, zn) {
    g.save();
    g.scale(m, m);
    g.lineCap = g.lineJoin = "round";
    zn.forEach((z, i) => {
      const [x0, y0, x1, y1] = ram(z.b), c = new Path2D();
      if (z.t === "kolecko") c.ellipse((x0 + x1) / 2, (y0 + y1) / 2, (x1 - x0) / 2, (y1 - y0) / 2, 0, 0, 7);
      else if (z.t === "ctverec") c.rect(x0, y0, x1 - x0, y1 - y0);
      else if (z.t === "sipka") {
        const [a, b] = z.b, u = Math.atan2(b[1] - a[1], b[0] - a[0]), l = Math.min(26, Math.max(12, Math.hypot(b[0] - a[0], b[1] - a[1]) * 0.35));
        c.moveTo(...a);
        c.lineTo(...b);
        for (const q of [-0.5, 0.5]) {
          c.moveTo(...b);
          c.lineTo(b[0] - l * Math.cos(u + q), b[1] - l * Math.sin(u + q));
        }
      } else z.b.forEach((q, k) => k ? c.lineTo(...q) : c.moveTo(...q));
      g.strokeStyle = "#14000f";
      g.lineWidth = 9;
      g.stroke(c);
      g.strokeStyle = BARVA;
      g.lineWidth = 5;
      g.stroke(c);
      const [bx, by] = z.t === "sipka" || z.t === "cara" ? z.b[0] : z.t === "kolecko" ? [(x0 + x1) / 2 - (x1 - x0) * 0.354, (y0 + y1) / 2 - (y1 - y0) * 0.354] : [x0, y0], X = Math.min(innerWidth - 16, Math.max(16, bx - 4)), Y = Math.min(innerHeight - 16, Math.max(16, by - 4));
      g.beginPath();
      g.arc(X, Y, 14, 0, 7);
      g.fillStyle = "#14000f";
      g.fill();
      g.beginPath();
      g.arc(X, Y, 11.5, 0, 7);
      g.fillStyle = BARVA;
      g.fill();
      g.fillStyle = "#14000f";
      g.font = "800 15px -apple-system,sans-serif";
      g.textAlign = "center";
      g.textBaseline = "middle";
      g.fillText(i + 1, X, Y + 0.5);
    });
    g.restore();
  }
  const prekresli = () => {
    if (!kresli) return;
    kx.setTransform(1, 0, 0, 1, 0, 0);
    kx.drawImage(kresli.cisty, 0, 0, kc.width, kc.height);
    maluj(kx, kc.width / innerWidth, kresli.tah ? [...kresli.zn, kresli.tah] : kresli.zn);
    zpetB.disabled = !kresli.zn.length;
  };
  function popiskyDo(g, m) {
    g.save();
    g.scale(m, m);
    g.textAlign = "center";
    g.textBaseline = "middle";
    g.lineJoin = "round";
    for (const e of document.querySelectorAll("#b20jm b, #zdStitky > *")) {
      const r = e.getBoundingClientRect(), s = getComputedStyle(e), t2 = e.textContent.trim();
      if (!t2 || !r.width || s.visibility === "hidden" || +s.opacity < 0.1 || r.right < 0 || r.bottom < 0 || r.left > innerWidth || r.top > innerHeight) continue;
      g.font = `${s.fontWeight} ${s.fontSize} ${s.fontFamily}`;
      const poz2 = s.backgroundColor, ma = !/^(transparent|rgba\(0, 0, 0, 0\))$/.test(poz2);
      if (ma) {
        g.fillStyle = poz2;
        g.fillRect(r.left, r.top, r.width, r.height);
      } else {
        g.strokeStyle = "#fff";
        g.lineWidth = 4;
        g.strokeText(t2, r.left + r.width / 2, r.top + r.height / 2);
      }
      g.fillStyle = ma ? s.color : "#1b222c";
      g.fillText(t2, r.left + r.width / 2, r.top + r.height / 2);
    }
    g.restore();
  }
  function otevri() {
    if (kresli) return;
    schovejKartu();
    Uspora.kresli(false);
    try {
      Uspora.ostry();
      Praha.krok(0);
      const c = document.createElement("canvas");
      c.width = canvas.width;
      c.height = canvas.height;
      c.getContext("2d").drawImage(canvas, 0, 0);
      const kde = hloubka();
      popiskyDo(c.getContext("2d"), c.width / innerWidth);
      kresli = { cisty: c, kde, zn: [], tah: null, s: stav(), pas: `${$z("zd").textContent}`, kod: window.__KOD__ || null, sirka: innerWidth, vyska: innerHeight, vrstvy: vrstvyTed(), id: Date.now().toString(36) + Math.random().toString(36).slice(2, 10), n: 0, text: "", stav: {}, cas: ($z("cas") || {}).textContent || "" };
    } catch (e) {
      kresli = null;
      Uspora.kresli(true);
      rekni(J("Snímek se nepovedl, zkus to znovu. ", "The picture failed, try again. ") + e.message, 8e3);
      return;
    }
    ukazKresleni(kresli);
  }
  function ukazKresleni(k) {
    kresli = k;
    Uspora.kresli(false);
    kc.width = k.cisty.width;
    kc.height = k.cisty.height;
    kt.value = k.text;
    kr.hidden = false;
    vyber(tvar);
    popisky();
    prekresli();
    if (!k.zaklad) k.zaklad = new Promise((ok2) => setTimeout(ok2, 30)).then(() => zaklad(k));
  }
  function zavri() {
    const k = kresli;
    if (!k) return;
    if (k.tah) {
      k.tah = null;
      prst = null;
    }
    k.text = kt.value;
    const plne = obsahuje(k);
    kresli = null;
    kr.hidden = true;
    kr.classList.remove("tahne");
    kt.value = "";
    kt.blur();
    Uspora.kresli(true);
    if (!plne) {
      vezmiZpet(k, true);
      return;
    }
    clearTimeout(k.obrT);
    ulozObrazek(k, true);
    ukazKartu(k);
  }
  const vyber = (t2) => {
    tvar = t2;
    kr.querySelectorAll("[data-t]").forEach((b) => b.setAttribute("aria-pressed", b.dataset.t === t2));
  };
  function vrstvyTed() {
    const zkus = (f) => {
      try {
        return f();
      } catch {
        return null;
      }
    };
    return { prepinace: zkus(() => Object.fromEntries([...document.querySelectorAll("#b20vrstvy label")].map((l) => [l.textContent.trim(), l.querySelector("input").checked]))), moduly: zkus(() => Moduly.bezi.map((m) => m.id)), pocasi: zkus(() => B33Pocasi.druh), rocni_obdobi: zkus(() => RocniObdobi.nazev), kvalita: zkus(() => localStorage.getItem("praha.kvalita") || "auto") };
  }
  function obrazek(zn, k) {
    const s = k.cisty, sir = Math.min(2200, s.width), v2 = Math.round(s.height * sir / s.width), m = sir / k.sirka, pas = Math.round(34 * m), c = document.createElement("canvas");
    c.width = sir;
    c.height = v2 + pas;
    const g = c.getContext("2d", { alpha: false });
    g.imageSmoothingQuality = "high";
    g.drawImage(s, 0, 0, sir, v2);
    if (zn) maluj(g, m, zn);
    g.fillStyle = "#14181e";
    g.fillRect(0, v2, sir, pas);
    g.fillStyle = "#ffd24a";
    g.font = `600 ${Math.round(14 * m)}px -apple-system,sans-serif`;
    g.textBaseline = "middle";
    g.fillText(k.pas, 10 * m, v2 + pas / 2, sir - 20 * m);
    let d;
    for (const j of [0.92, 0.85, 0.75, 0.6, 0.45]) {
      d = c.toDataURL("image/jpeg", j);
      if (d.length < 14e5 * 4 / 3) break;
    }
    return d;
  }
  const obsahuje = (k) => !!(k.zn.length || k.text.trim() || k.fotka);
  const popisZnacek = (k) => k.zn.map((q, i) => {
    if (q.popis) return { cislo: i + 1, ...q.popis };
    const m = mista(q), b = (p) => bod(...p, k), [x0, y0, x1, y1] = ram(q.b).map(Math.round);
    q.popis = { tvar: q.t, ramecek_px: [x0, y0, x1, y1], stred: b(m.stred), obvod: m.obvod.map(b), vnitrek: m.vnitrek.map(b) };
    return { cislo: i + 1, ...q.popis };
  });
  const doProgramu = async (cesta, o, drz) => {
    const b = o && JSON.stringify(o), r = await fetch(cesta, { method: "POST", body: b, keepalive: !!drz && (!b || b.length < 4e4) });
    if (!r.ok) throw Object.assign(new Error((await r.text()).trim()), { stav: r.status });
  };
  async function zaklad(k) {
    const s = k.s, h = { id: k.id, zkouska: U.has("zkouska"), cas_prohlizec: (/* @__PURE__ */ new Date()).toISOString(), text: "", kod: k.kod, pohled: { ...s, smer: Math.round((Math.atan2(s.cil[0] - s.oko[0], s.oko[2] - s.cil[2]) * 180 / Math.PI + 360) % 360), sklon: Math.round(s.pitch * 180 / Math.PI), cas_v_mape: k.cas }, krizek: bod(k.sirka / 2, k.vyska / 2, k), znacky: [], vrstvy: k.vrstvy, verze_mapy: VERZE_MAPY, okno: { sirka: k.sirka, vyska: k.vyska, dpr: devicePixelRatio, platno: [k.cisty.width, k.cisty.height] }, cisty: obrazek(null, k) };
    for (; ; ) {
      if (k.konec) return;
      try {
        await doProgramu("/kresba", h);
        return;
      } catch (e) {
        if (e.stav) {
          k.chyba = true;
          popisky();
          return;
        }
        k.neulozeno = true;
        popisky();
        await new Promise((q) => setTimeout(q, 2e3));
      }
    }
  }
  async function zmena(k, o, drz) {
    k.ceka = (k.ceka || 0) + 1;
    try {
      await k.zaklad;
      for (; ; ) {
        if (k.konec) return;
        try {
          await doProgramu("/kresba/" + k.id, o, drz);
          k.neulozeno = false;
          break;
        } catch (e) {
          if (e.stav) {
            k.chyba = true;
            break;
          }
          k.neulozeno = true;
          popisky();
          await new Promise((q) => setTimeout(q, 2e3));
          if (o.n < k.n) break;
        }
      }
    } finally {
      k.ceka--;
    }
    popisky();
    hlidejKresbu(k);
  }
  function uloz(k) {
    k.n++;
    k.stav = {};
    zmena(k, { n: k.n, text: k.text.trim(), znacky: popisZnacek(k) }, true);
    clearTimeout(k.obrT);
    k.obrT = setTimeout(() => ulozObrazek(k), 250);
    popisky();
  }
  function ulozObrazek(k, hned) {
    if (k.konec) return;
    const o = { n: Math.max(1, k.n), hned };
    if (k.obrazekN !== k.n && k.n) {
      k.obrazekN = k.n;
      o.obrazek = obrazek(k.zn, k);
    } else if (!hned) return;
    zmena(k, o);
  }
  async function vezmiZpet(k, potichu) {
    k.konec = true;
    clearTimeout(k.obrT);
    if (kresli === k) {
      kresli = null;
      kr.hidden = true;
      kr.classList.remove("tahne");
      kt.value = "";
      kt.blur();
      Uspora.kresli(true);
    }
    schovejKartu();
    if (!potichu) rekni(J("Vzato zpět.", "Taken back."));
    try {
      await k.zaklad;
      await doProgramu(`/kresba/${k.id}/zpet`, null, true);
    } catch (e) {
      if (!potichu) rekni(J("Nepovedlo se to. Zkus to v Moje hlášení.", "That did not work. Try it in My reports."));
    }
  }
  function hlidejKresbu(k) {
    clearTimeout(k.hl);
    k.hl = setTimeout(async () => {
      if (k.konec || kresli !== k && karta !== k) return;
      try {
        const s = await (await fetch("/kresba/" + k.id)).json();
        if (!k.ceka) {
          k.stav = s;
          if (s.cislo) k.cislo = s.cislo;
          popisky();
        }
        if (s.ceka || k.ceka) hlidejKresbu(k);
        if (karta === k && !k.ceka && (s.cislo && !s.ceka || s.za)) zmizni(k);
      } catch {
        hlidejKresbu(k);
      }
    }, 700);
  }
  const veta = (k) => {
    const s = k.stav;
    return k.chyba || s.odmitnuto ? J("Toto se poslat nepovedlo.", "This could not be sent.") : k.neulozeno ? J("Program neběží. Pusť ho znovu a nech toto okno otevřené.", "The program is not running. Start it again and keep this window open.") : s.cislo && !s.ceka && !k.ceka ? J(`Odesláno, díky. Číslo ${s.cislo}`, `Sent, thanks. Number ${s.cislo}`) : s.potize ? J("Uloženo. Pošle se to samo, až budeš online.", "Saved. It gets sent once you are online.") : "";
  };
  function popisky() {
    if (kresli) {
      const k = kresli, plne = obsahuje(k), v2 = plne && veta(k), n = k.zn.length, d = (b, x2, titul) => {
        const s = b.querySelector("span") || b;
        if (s.textContent !== x2) s.textContent = x2;
        b.title = titul || x2;
        b.setAttribute("aria-label", x2);
      };
      const x = v2 || (n ? J(`Značek: ${n}. `, `Marks: ${n}. `) : "") + (plne ? J("Za chvilku se to pošle.", "Sending in a moment.") : J("Zakresli, kde je chyba. Jak dokreslíš, pošle se to samo.", "Draw where the error is. Once you finish, it sends itself."));
      if (rada.textContent !== x) rada.textContent = x;
      rada.classList.toggle("je", !!v2 && !!k.stav.cislo && !k.stav.ceka);
      kr.setAttribute("aria-label", J("Zakreslit chybu", "Draw an error"));
      for (const b of kr.querySelectorAll("[data-t]")) d(b, J(...TVARY[b.dataset.t]));
      d(zpetB, J("Krok zpět", "Undo"), J("Zpět o krok (Cmd+Z)", "Undo (Cmd+Z)"));
      d(zrusB, plne ? J("Vzít zpět", "Take back") : J("Zrušit", "Cancel"));
      d(ok, J("Hotovo", "Done"), J("Hotovo (Cmd+Enter)", "Done (Cmd+Enter)"));
      d(fotB, k.fotka === "jde" ? J("Ukládám fotku", "Saving photo") : k.fotka ? J("Fotka přidaná", "Photo added") : J("Přidat fotku", "Add a photo"));
      fotB.disabled = !!k.fotka;
      kt.placeholder = J("Co je špatně? (nemusíš psát)", "What is wrong? (optional)");
      kt.setAttribute("aria-label", J("Co je špatně", "What is wrong"));
      kr.querySelector(".m").textContent = J("Pošli svoji fotku. Použijeme ji jen k opravě mapy.", "Send your own photo. We only use it to fix the map.");
    }
    if (karta) {
      kk.style.bottom = innerHeight - okno.getBoundingClientRect().top + 10 + "px";
      const x = veta(karta) || (karta.stav.za ? J("Díky, máme to uložené a pošle se to samo.", "Thanks, it is saved and sends itself.") : J("Odesílám…", "Sending…"));
      if (kk.firstChild.textContent !== x) kk.firstChild.textContent = x;
      const [, dopl, zpet, x2] = kk.children;
      dopl.textContent = J("Doplnit", "Add more");
      dopl.hidden = karta.sirka !== innerWidth || karta.vyska !== innerHeight || karta.chyba || !!karta.stav.odmitnuto;
      zpet.textContent = J("Vzít zpět", "Take back");
      x2.setAttribute("aria-label", J("Zavřít", "Close"));
    }
  }
  let karta = null;
  const kk = document.createElement("div");
  kk.id = "kk";
  kk.hidden = true;
  kk.setAttribute("role", "group");
  kk.innerHTML = '<p role="status"></p><button type="button"></button><button type="button"></button><button type="button" class="x">×</button>';
  document.body.append(kk);
  function ukazKartu(k) {
    karta = k;
    kk.hidden = false;
    popisky();
    hlidejKresbu(k);
  }
  function zmizni(k) {
    if (k.pryc) return;
    const pryc = () => {
      k.pryc = 0;
      if (karta !== k) return;
      if (kk.matches(":hover,:focus-within")) k.pryc = setTimeout(pryc, 1500);
      else if (!k.stav.potize && !k.chyba && !k.neulozeno && !k.stav.odmitnuto) schovejKartu();
    };
    k.pryc = setTimeout(pryc, 6e3);
  }
  function schovejKartu() {
    karta = null;
    kk.hidden = true;
  }
  {
    const [, dopl, zpet, x] = kk.children;
    dopl.onclick = () => {
      const k = karta;
      if (!k || kresli) return;
      schovejKartu();
      ukazKresleni(k);
    };
    zpet.onclick = () => karta && vezmiZpet(karta);
    x.onclick = schovejKartu;
    for (const u of ["pointerdown", "wheel"]) kk.addEventListener(u, (e) => e.stopPropagation());
  }
  async function pridejFotku(k, soubor) {
    k.fotka = "jde";
    k.stav = {};
    popisky();
    try {
      const o = await createImageBitmap(soubor), m = Math.min(1, 1600 / Math.max(o.width, o.height)), c = document.createElement("canvas");
      c.width = Math.round(o.width * m);
      c.height = Math.round(o.height * m);
      c.getContext("2d", { alpha: false }).drawImage(o, 0, 0, c.width, c.height);
      const f = c.toDataURL("image/jpeg", 0.85);
      await k.zaklad;
      if (k.konec) return;
      k.ceka = (k.ceka || 0) + 1;
      try {
        await doProgramu(`/hlaseni/${k.id}/fotka`, { fotka: f });
      } finally {
        k.ceka--;
      }
      k.fotka = "je";
    } catch {
      k.fotka = null;
      popisky();
      rekni(J("Tato fotka nejde přečíst. Zkus jinou.", "This photo cannot be read. Try another one."), 7e3);
      return;
    }
    popisky();
    hlidejKresbu(k);
  }
  fotB.onclick = () => {
    fotV.value = "";
    fotV.click();
  };
  fotV.onchange = () => {
    if (kresli && fotV.files[0]) pridejFotku(kresli, fotV.files[0]);
  };
  kt.addEventListener("input", () => {
    if (kresli) {
      kresli.text = kt.value;
      uloz(kresli);
    }
  });
  let hl = 0;
  function hlidej() {
    clearInterval(hl);
    hl = setInterval(async () => {
      try {
        const r = await (await fetch("/hlaseni-stav")).json();
        if (!r.ceka) {
          clearInterval(hl);
          if (r.posledni) rekni(J(`Hlášení odešlo, číslo ${r.posledni}.`, `Report sent, number ${r.posledni}.`));
        }
      } catch {
      }
    }, 15e3);
  }
  $z("zn").onclick = (e) => {
    e.preventDefault();
    otevri();
  };
  kr.querySelectorAll("[data-t]").forEach((b) => {
    b.onclick = () => vyber(b.dataset.t);
  });
  const zpetKrok = () => {
    if (kresli && kresli.zn.length) {
      kresli.zn.pop();
      uloz(kresli);
      prekresli();
    }
  };
  zpetB.onclick = zpetKrok;
  zrusB.onclick = () => kresli && vezmiZpet(kresli, !obsahuje(kresli));
  kr.querySelector("form").onsubmit = (e) => {
    e.preventDefault();
    zavri();
  };
  let prst = null;
  const poz = (e) => [Math.min(innerWidth, Math.max(0, e.clientX)), Math.min(innerHeight, Math.max(0, e.clientY))];
  kc.addEventListener("pointerdown", (e) => {
    if (prst !== null || e.button || !kresli) return;
    e.preventDefault();
    kt.blur();
    prst = e.pointerId;
    kc.setPointerCapture(prst);
    const p = poz(e);
    kresli.tah = { t: tvar, b: [p, p] };
    kr.classList.add("tahne");
  });
  kc.addEventListener("pointermove", (e) => {
    if (e.pointerId !== prst || !kresli || !kresli.tah) return;
    const t2 = kresli.tah;
    if (t2.t === "cara") {
      for (const q of e.getCoalescedEvents ? e.getCoalescedEvents() : [e]) t2.b.push(poz(q));
      t2.b.push(poz(e));
    } else t2.b = [t2.b[0], poz(e)];
    requestAnimationFrame(prekresli);
  });
  const konec = (e) => {
    if (e.pointerId !== prst) return;
    prst = null;
    kr.classList.remove("tahne");
    const t2 = kresli && kresli.tah;
    if (!t2) return;
    kresli.tah = null;
    const [x0, y0, x1, y1] = ram(t2.b);
    if (e.type === "pointerup") {
      if (Math.hypot(x1 - x0, y1 - y0) < 8) {
        const [x, y] = t2.b[0];
        t2.b = t2.t === "sipka" ? [[x + 60, y + 60], [x, y]] : [[x - 26, y - 26], [x + 26, y + 26]];
        if (t2.t === "cara") t2.t = "kolecko";
      }
      kresli.zn.push(t2);
      uloz(kresli);
    }
    prekresli();
  };
  kc.addEventListener("pointerup", konec);
  kc.addEventListener("pointercancel", konec);
  kr.addEventListener("contextmenu", (e) => {
    if (e.target !== kt) e.preventDefault();
  });
  kr.addEventListener("wheel", (e) => {
    if (e.target !== kt) e.preventDefault();
  }, { passive: false });
  for (const g of ["gesturestart", "gesturechange"]) kr.addEventListener(g, (e) => e.preventDefault());
  addEventListener("resize", () => {
    prekresli();
    popisky();
  });
  new MutationObserver(popisky).observe(document.documentElement, { attributes: true, attributeFilter: ["lang"] });
  addEventListener("keydown", (e) => {
    if (!kresli) return;
    e.stopImmediatePropagation();
    const cmd2 = e.metaKey || e.ctrlKey;
    if (e.key === "Escape") {
      e.preventDefault();
      zavri();
    } else if (cmd2 && e.key === "Enter") {
      e.preventDefault();
      zavri();
    } else if (cmd2 && e.key.toLowerCase() === "z" && !(document.activeElement === kt && kt.value)) {
      e.preventDefault();
      zpetKrok();
    }
  }, true);
  if (parent !== self) {
    let hlas2 = function() {
      if (!vpredu || !hotovo) return;
      const c = v.cil, X = D.cx + c[0], Y = D.cy - c[2], t2 = performance.now(), o = [X, Y, c[1], v.dal, v.pitch, v.yaw, v.fov].map((q) => q.toFixed(4)).join();
      if (o !== otisk) {
        otisk = o;
        zmena2 = t2;
        verze++;
      }
      if (min0 && t2 - min0[2] > 90) {
        const k = 1e3 / (t2 - min0[2]);
        vx = (X - min0[0]) * k;
        vy = (Y - min0[1]) * k;
        min0 = [X, Y, t2];
      } else if (!min0) min0 = [X, Y, t2];
      const p = prace(), klid = t2 - zmena2 > 180 || drzeno.size > 0;
      if (p && Math.hypot(vx, vy) < 3 && mys) {
        const kraj = [[1, 0], [-1, 0], [0, 1], [0, -1]].some(([a, b]) => !PL.has(`e${Math.floor((X + a * 12) / 1e3)}_n${Math.floor((Y + b * 12) / 1e3)}`));
        if (kraj && t2 - konecTu > 2e4) {
          konecTu = t2;
          rekni("Tady mapa končí.");
        }
      }
      posli("stav", { s: { v: verze, X, Y, h: c[1], dal: v.dal, pitch: v.pitch, yaw: v.yaw, fov: v.fov, vx, vy, klid, prace: p, platne: sousede(X, Y), klavesy: [...drzeno.values()], hodina: stav().hodina, cas: { rezim: Praha.cas.rezim, ms: Praha.cas.ms, rychlost: Praha.cas.rychlost }, pocasi: zkus(() => B33Pocasi.druh), rok: zkus(() => RocniObdobi.nazev), vrstvy: kryty().map((i) => i.checked), odk: zkus(() => B20.ui.ODK.map((q) => q.dej()).filter(Boolean).join("&")) || "", volba: Vykon.volba, stupen: Vykon.st.stupen, kp: kp.hidden ? "" : kp.textContent } });
    };
    var hlas = hlas2;
    const posli = (mapa, o) => parent.postMessage({ mapa, ...o }, "*"), PL = new Set(window.__STREAM_VALID_TILES || []), pozice = Moduly && window.B52, drzeno = /* @__PURE__ */ new Map(), kl = (e) => e.key === "+" ? "=" : e.key.toLowerCase();
    let mys = 0, verze = 0, otisk = "", zmena2 = 0, odeslano = 0, min0 = null, vx = 0, vy = 0, konecTu = -1e9, posOdk = null, hotovo = false;
    const sousede = (x, y) => {
      const e = Math.floor(x / 1e3), n = Math.floor(y / 1e3), o = [];
      for (let i = -1; i < 2; i++) for (let j = -1; j < 2; j++) if (PL.has(`e${e + i}_n${n + j}`)) o.push(`e${e + i}_n${n + j}`);
      return o;
    };
    const zkus = (f) => {
      try {
        return f();
      } catch {
        return void 0;
      }
    }, kryty = () => [...document.querySelectorAll("#b20vrstvy input")];
    addEventListener("pointerdown", (e) => {
      if (e.isTrusted) {
        mys++;
        hlas2();
      }
    }, true);
    addEventListener("keydown", (e) => {
      if (e.key === "Meta") posli("cmd", { drzi: true });
    }, true);
    addEventListener("keyup", (e) => {
      if (e.key === "Meta") posli("cmd", { drzi: false });
    }, true);
    for (const t2 of ["pointerup", "pointercancel"]) addEventListener(t2, (e) => {
      if (e.isTrusted) mys = Math.max(0, mys - 1);
    }, true);
    addEventListener("blur", () => {
      mys = 0;
      drzeno.clear();
    });
    addEventListener("keydown", (e) => {
      if (!e.metaKey && !e.ctrlKey && /^(Arrow|Page|[wasdqerf+=-]$)/i.test(e.key) && !drzeno.has(kl(e))) {
        drzeno.set(kl(e), e.key);
        hlas2();
      }
    }, true);
    addEventListener("keyup", (e) => {
      drzeno.delete(kl(e));
      if (e.key === "Meta") drzeno.clear();
    }, true);
    const prace = () => !!(mys || kresli || prst !== null || Praha.stav().jede || zkus(() => B20.ridi()) || document.querySelector("dialog[open],#b20panel:not([hidden]),#b20vrstvy:not([hidden]),#b33pocasi:not([hidden])") || document.body.classList.contains("b33vyber") || /^(TEXTAREA|SELECT)$/.test(document.activeElement.tagName) || document.activeElement.matches("input[type=text],input[type=search],input:not([type])"));
    async function prevezmi(s, cely) {
      obnov({ cil: [s.X - D.cx, s.h, D.cy - s.Y], dal: s.dal, pitch: s.pitch, yaw: s.yaw, fov: s.fov });
      const c = Praha.cas, skok = Math.abs(c.ms - s.cas.ms) > 1500 || c.rezim !== s.cas.rezim;
      Object.assign(c, s.cas);
      if (skok || cely) await Promise.race([Praha.doprava(c.ms), new Promise((q) => setTimeout(q, 1500))]);
      zkus(() => {
        if (s.pocasi && B33Pocasi.druh !== s.pocasi) B33Pocasi.nastav(s.pocasi, true);
      });
      zkus(() => {
        if (s.rok && RocniObdobi.nazev !== s.rok) B33Pocasi.obdobi(s.rok);
      });
      if (posOdk !== s.odk) {
        posOdk = s.odk;
        const q = new URLSearchParams(s.odk);
        for (const k of ["pocasi", "rok"]) q.delete(k);
        await Promise.all(B20.ui.ODK.map((o) => zkus(() => o.vezmi(q))));
      }
      kryty().forEach((i, k) => {
        if (s.vrstvy[k] !== void 0 && i.checked !== s.vrstvy[k]) i.click();
      });
      zkus(() => Vykon.prevezmi(s));
      Praha.krok(0);
    }
    let bezi = false, dalsi = null;
    const sleduj = async (s) => {
      if (bezi) {
        dalsi = s;
        return;
      }
      bezi = true;
      try {
        await prevezmi(s);
      } finally {
        bezi = false;
        if (dalsi) {
          const q = dalsi;
          dalsi = null;
          setTimeout(() => {
            if (!vpredu) sleduj(q);
          }, 150);
        }
      }
    };
    const usazeno = async (ms) => {
      const od = performance.now();
      await new Promise((q) => setTimeout(q, 200));
      while (performance.now() - od < ms && window.__STREAM_STATS__ && __STREAM_STATS__().loading.length) await new Promise((q) => setTimeout(q, 40));
    };
    addEventListener("message", async (e) => {
      if (e.source !== parent) return;
      const z = e.data || {};
      if (z.mapa === "sleduj" && !vpredu) sleduj(z.s);
      else if (z.mapa === "ukaz" && !vpredu) {
        dalsi = null;
        while (bezi) await new Promise((q) => setTimeout(q, 10));
        bezi = true;
        try {
          await prevezmi(z.s, true);
          await usazeno(4e3);
          Object.assign(Praha.cas, z.s.cas.rezim === "ted" ? {} : { ms: z.s.cas.ms });
          Praha.krok(0);
          Praha.krok(0);
          gl.bindFramebuffer(gl.FRAMEBUFFER, null);
          gl.readPixels(0, 0, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, new Uint8Array(4));
          requestAnimationFrame(() => requestAnimationFrame(() => posli("nakresleno", { v: z.s.v })));
        } finally {
          bezi = false;
        }
      } else if (z.mapa === "predek") {
        if (z.s && vpredu) await prevezmi(z.s, true);
        vpredu = true;
        Uspora.kresli(true);
        self.focus();
        if (z.s) {
          for (const k of z.s.klavesy) dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true }));
          if (z.s.kp) rekni(z.s.kp, 3e3);
        }
        zkus(async () => {
          const c = await (await fetch("/hlaseni-stav")).json();
          if (c.ceka) hlidej();
        });
      } else if (z.mapa === "konec") {
        self.__KONCI__ = true;
        vpredu = false;
        Uspora.kresli(false);
        setTimeout(() => zkus(() => gl.getExtension("WEBGL_lose_context").loseContext()), 230);
      } else if (z.mapa === "sipka" && vpredu && !kresli && SM4[z.key]) cmdSipka(z.key, z.opak);
      else if (z.mapa === "vzkaz") rekni(document.documentElement.lang === "en" && z.en || z.text, 7e3);
      else if (z.mapa === "vyfot") {
        Uspora.ostry();
        Praha.krok(0);
        canvas.toBlob((b) => posli("fotka", { obraz: b }), "image/jpeg", 0.9);
      }
    });
    zkus(() => {
      const cb = navigator.clipboard, p = cb && cb.writeText.bind(cb);
      if (p) cb.writeText = (t2) => p(String(t2).replace(/\/\/d\d\.localhost/, "//127.0.0.1").replace(/\?[^#]*(?=#)/, ""));
    });
    setInterval(hlas2, 100);
    if (U.has("jeden")) await usazeno(4e3);
    if (!vpredu) Uspora.kresli(false);
    hotovo = true;
    posli("hotov", { titul: document.title });
  }
})();