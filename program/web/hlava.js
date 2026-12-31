(() => {
  const rAF = self.requestAnimationFrame.bind(self), caf = self.cancelAnimationFrame.bind(self), fronta = /* @__PURE__ */ new Map();
  let c = 1e6, ceka = 0, casovac = 0, posl = 0;
  const T = self.__TAKT__ = { uspora: false, klid: false, kroku: 0, vzbud() {
    if (T.klid) {
      T.klid = false;
      if (casovac) {
        clearTimeout(casovac);
        casovac = 0;
        naplanuj();
      }
    }
  } };
  const krok = (t) => {
    ceka = 0;
    if (T.uspora && t - posl < 31 && t >= posl) {
      naplanuj();
      return;
    }
    posl = t;
    T.kroku++;
    const f = [...fronta.values()];
    fronta.clear();
    for (const g of f) try {
      g(t);
    } catch (e) {
      reportError(e);
    }
  };
  function naplanuj() {
    if (ceka || casovac || !fronta.size) return;
    if (T.uspora && T.klid) casovac = setTimeout(() => {
      casovac = 0;
      if (fronta.size && !ceka) ceka = rAF(krok);
    }, 330);
    else ceka = rAF(krok);
  }
  self.requestAnimationFrame = (f) => {
    fronta.set(++c, f);
    naplanuj();
    return c;
  };
  self.cancelAnimationFrame = (i) => {
    if (!fronta.delete(i)) caf(i);
  };
  for (const e of ["pointerdown", "pointermove", "wheel", "keydown", "input", "change", "click", "message", "resize", "focus"]) addEventListener(e, () => T.vzbud(), { capture: true, passive: true });
  if (self === top) {
    new EventSource("/zive");
    return;
  }
  parent.postMessage({ mapa: "ziju" }, "*");
  let d;
  try {
    d = JSON.parse(self.name || "null");
  } catch {
  }
  if (!d || !d.uloziste) return;
  const M = new Map(Object.entries(d.uloziste)), hlas = (k, v) => parent.postMessage({ mapa: "uloz", k, v }, "*");
  const U = { getItem: (k) => M.has(String(k)) ? M.get(String(k)) : null, setItem: (k, v) => {
    M.set(String(k), String(v));
    hlas(String(k), String(v));
  }, removeItem: (k) => {
    M.delete(String(k));
    hlas(String(k), null);
  }, clear: () => {
    for (const k of [...M.keys()]) U.removeItem(k);
  }, key: (i) => [...M.keys()][i] ?? null, get length() {
    return M.size;
  } };
  Object.defineProperty(self, "localStorage", { value: U, configurable: true });
})();