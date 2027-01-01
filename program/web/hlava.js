(() => {
  const rAF = self.requestAnimationFrame.bind(self), caf = self.cancelAnimationFrame.bind(self), fronta = /* @__PURE__ */ new Map();
  let c = 1e6, ceka = 0, casovac = 0, posl = 0;
  const T = self.__TAKT__ = { uspora: false, strop: 0, klid: false, kroku: 0, vzbud() {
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
    if (T.strop && t - posl < T.strop && t >= posl) {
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
  const O = new URLSearchParams(location.search).get("okno");
  if (O && location.hostname !== "127.0.0.1") new EventSource("/zive?mapa=" + O);
  parent.postMessage({ mapa: "ziju" }, "*");
  addEventListener("webglcontextlost", () => {
    if (!self.__KONCI__) parent.postMessage({ mapa: "ztrata" }, "*");
  }, true);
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
(() => {
  const U = new URLSearchParams(location.search), lehce = U.has("usporne"), slouci = U.has("slouceni") ? U.get("slouceni") !== "0" : /Windows/.test(navigator.userAgent);
  if (!lehce && !slouci) return;
  const SVETLO = [
    ["if(uNoc<=0.&&uLampy<=0.) return b15Puv(alb,n,p,druh);\n  bool voda=", "bool _noc=uNoc>0.||uLampy>0.; bool voda=_noc&&"],
    ["if(voda&&uLampy>=1.) return b15Voda(p);", "vec3 _vn=vec3(0.); if(voda&&uLampy>0.) _vn=b15Voda(p); if(voda&&uLampy>=1.) return _vn;"],
    ["vec3 a=mix(alb,jas*", "vec3 a=!_noc?alb:mix(alb,jas*"],
    ["if(voda) return mix(c,b15Voda(p),uLampy);", "if(!_noc) return c;\n  if(voda) return uLampy>0.?mix(c,_vn,uLampy):c;"]
  ];
  const MAPA = [
    ["outColor=vec4(mlha(osvetli(c,n,vP,d),vP),1.);", "vec3 _zA=c,_zN=n; float _zD=d,_zM=-1.; bool _zV=false;"],
    ["outColor=vec4(mlha(b02voda(vP,b02px(vP)),vP),1.);", "_zV=true;"],
    ["outColor=vec4(mlha(osvetli(_k,n,vP,0.),vP),1.);", "_zA=_k; _zD=0.; _zV=false;", 2],
    ["vec3 _w=b02voda(vP,b02px(vP)), _f=osvetli(vec3(.93,.955,.96),vec3(0.,1.,0.),vP,0.);\n      outColor=vec4(mlha(mix(_w,_f,clamp(_m,0.,1.)),vP),1.);", "_zV=true; _zM=clamp(_m,0.,1.); _zA=vec3(.93,.955,.96); _zN=vec3(0.,1.,0.); _zD=0.;"],
    ["if(b23E.a>0.){ outColor.rgb=", "vec3 _zL=vec3(0.),_zW=vec3(0.); if(!_zV||_zM>=0.) _zL=osvetli(_zA,_zN,vP,_zD); if(_zV) _zW=b02voda(vP,b02px(vP));\n outColor=vec4(mlha(_zM>=0.?mix(_zW,_zL,_zM):_zV?_zW:_zL,vP),1.);\n if(b23E.a>0.){ outColor.rgb="]
  ];
  const zamen = (t, d) => {
    let v = t;
    for (const [a, b, n = 1] of d) {
      const k = v.split(a);
      if (k.length !== n + 1) return t;
      v = k.join(b);
    }
    return v;
  };
  const barvy = (...d) => d.map(([m, b]) => `if(m<${m})return vec3(${b});`).join("");
  const N = {
    "vec3 b24Barva(vec2 p,float m,float g)": barvy(["10.5", ".475,.485,.505"], ["11.5", ".625,.630,.625"], ["12.5", ".585,.578,.560"], ["13.5", ".600,.545,.460"], ["14.5", ".600,.578,.535"], ["15.5", ".500,.550,.390"], ["16.5", ".600,.345,.290"], ["17.5", ".330,.520,.330"], ["18.5", ".420,.505,.545"], ["19.5", ".690,.440,.315"], ["20.5", ".90,.90,.88"], ["21.5", ".755,.690,.545"], ["22.5", ".345,.380,.250"], ["23.5", ".540,.580,.490"], ["24.5", ".705,.665,.580"], ["25.5", ".690,.615,.455"]) + "return vec3(.48235,.67059,.40784);",
    "vec3 b11Barva(vec2 p,float m,float u)": "if(m>14.5)return u<.5?vec3(.860,.880,.900):vec3(.900,.690,.130);if(m>9.5)return vec3(.403,.417,.444);" + barvy(["2.5", ".480,.490,.505"], ["3.5", ".690,.697,.700"], ["4.5", ".625,.632,.632"], ["5.5", ".640,.643,.638"], ["6.5", ".670,.635,.560"], ["7.5", ".525,.535,.550"], ["8.5", ".625,.635,.640"]) + "return vec3(.520,.455,.440);",
    "vec3 b08Dlazba(vec2 q,float w,vec3 c0)": "return c0;",
    "vec3 b07d(vec3 c,vec2 p,float f)": "return c;",
    "vec3 b44Zem(vec3 c)": "return uDruh>3.5&&uDruh<4.5&&c.g>c.r*1.08&&c.g>c.b*1.12?c*uB44Rok:c;",
    "void b31Zem(vec3 n,inout vec3 c)": "",
    "void b26Skala(inout vec3 n,inout vec3 c)": "",
    "float b17Sum(vec2 p)": "return .5;",
    "float b56n(vec2 p)": "return .5;",
    "vec3 travaBarva(vec2 p,vec3 c,float dal,float dr)": "vec3 t=c*uB13Trava;return mix(t*vec3(.80,.81,.74)+vec3(.035,.03,.02),t,smoothstep(.10,.40,travaOkraj(p)));",
    "vec3 b02voda(vec3 p,float px)": "vec3 V=normalize(uOko-p),R=reflect(-V,vec3(0.,1.,0.));R.y=abs(R.y)+.02;vec3 l=mix(vec3(.455,.640,.620),vec3(.155,.390,.540),smoothstep(.2,14.,b02hloubka(p.xz)))*mix(uStin,uSvit,.75);l=mix(l,b15Voda(p),uLampy);return mix(l,obloha(normalize(R))*mix(.94,.80,uNoc),min(.03+.97*pow(1.-clamp(V.y,0.,1.),4.2),.72));",
    "vec3 b15Voda(vec3 p)": "vec3 d=p-uOko;float r=length(d),s=max(length(d.xz),.1);vec2 v=d.xz/s;return mix(vec3(.030,.066,.122),obloha(normalize(vec3(v.x,max(-d.y,.5)/s*.6+.03,v.y))),.09+.66*pow(1.-clamp(-d.y/r,0.,1.),3.));"
  };
  const bezMezer = (s) => s.replace(/\s*([(),])\s*/g, "$1").replace(/\s+/g, " ").trim();
  const zlehci = window.__ZLEHCI__ = (t) => {
    if (slouci && t.includes("vec3 osvetli(") && !t.includes("_zA")) t = zamen(zamen(t, SVETLO), MAPA);
    if (!lehce) return t;
    for (const [h, telo] of Object.entries(N)) {
      const [, typ, jm] = /^(\w+) (\w+)/.exec(h), m = new RegExp(`\\b${typ}\\s+${jm}\\s*\\([^)]*\\)\\s*\\{`).exec(t);
      if (!m || bezMezer(m[0].slice(0, -1)) !== h) continue;
      const od = m.index + m[0].length;
      let i = od, d = 1;
      while (d && i < t.length) {
        const z = t[i++];
        if (z === "{") d++;
        else if (z === "}") d--;
      }
      if (!d) t = t.slice(0, od) + (/\bvec3\s+b15Voda\s*\(/.test(t) ? telo : telo.replace("l=mix(l,b15Voda(p),uLampy);", "")) + t.slice(i - 1);
    }
    return t;
  };
  const P = WebGL2RenderingContext.prototype, puv = P.shaderSource;
  P.shaderSource = function(s, t) {
    return puv.call(this, s, zlehci(t));
  };
})();