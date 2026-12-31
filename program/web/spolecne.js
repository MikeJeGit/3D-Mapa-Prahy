new EventSource("/zive");
const $ = (i) => document.getElementById(i), MB = (b) => b >= 1e9 ? (b / 1e9).toFixed(1).replace(".", ",") + " GB" : Math.max(1, Math.round(b / 1e6)) + " MB";
const EN = !/^(cs|sk)/i.test(navigator.language), J2 = (cs, en) => EN ? en : cs;
if (EN) {
  document.documentElement.lang = "en";
  document.querySelectorAll("[data-en]").forEach((e) => {
    e.textContent = e.dataset.en;
  });
  if (document.body.dataset.titul) document.title = document.body.dataset.titul;
}
const vycet = (l) => l.length > 12 ? l.slice(0, 10).join(", ") + J2(` a dalších ${l.length - 10} částí Prahy.`, ` and ${l.length - 10} more parts of Prague.`) : l.join(", ") + ".";
const posli = async (c, d, m = "POST") => {
  const r = await fetch(c, { method: m, body: d && JSON.stringify(d) });
  if (!r.ok) throw Error((await r.text()).trim());
  return r.status === 204 ? null : r.json();
};