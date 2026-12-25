// Starts the panel: loads molds, keeps the answers of each and shows the
// page the address names.
import { el, show } from "./dom.js";
import { get, listen } from "./api.js";
import { castPage } from "./cast.js";
import { sourcePage } from "./source.js";
import { trialsPage } from "./trials.js";
import { comparePage } from "./compare.js";
import { findingsPage } from "./findings.js";
import { moldsPage } from "./molds.js";
import { languagePage } from "./language.js";
import { aboutPage } from "./about.js";

const PAGES = [
  ["cast", "Cast", castPage],
  ["source", "Source", sourcePage],
  ["trials", "Trials", trialsPage],
  ["compare", "Compare", comparePage],
  ["findings", "Findings", findingsPage],
  ["molds", "Molds", moldsPage],
  ["language", "Language", languagePage],
  ["about", "About", aboutPage],
];

const page = document.getElementById("page"), nav = document.getElementById("nav"), pick = document.getElementById("mold"), notice = document.getElementById("notice");
let current = null, turn = 0;

const app = {
  meta: null, molds: [], view: null, answers: {}, chosen: null,
  load: (id) => get("api/molds/" + encodeURIComponent(id)),
  fail(err) { notice.textContent = err.message; notice.hidden = false; },
  keep() { sessionStorage.setItem("answers:" + app.view.info.name, JSON.stringify(app.answers)); },
  answer(answers) { app.answers = answers; app.keep(); if (location.hash.startsWith("#/cast") || !location.hash) route(); },
  async open(id, hash) { await choose(id); if (location.hash === hash) route(); else location.hash = hash; },
};

async function choose(id) {
  app.view = await app.load(id);
  app.chosen = null;
  sessionStorage.setItem("mold", app.view.info.name);
  const kept = sessionStorage.getItem("answers:" + app.view.info.name);
  app.answers = kept ? JSON.parse(kept) : structuredClone(app.view.samples?.[0]?.answers ?? {});
  chooser();
}

function chooser() {
  show(pick, app.molds.map((m) => el("option", { value: m.id }, `${m.name} ${m.version}`)));
  pick.value = app.view?.info.id;
}

async function route() {
  const mine = ++turn;
  const [name, query] = location.hash.replace(/^#\//, "").split("?");
  const entry = PAGES.find((p) => p[0] === name) ?? PAGES[0];
  const bad = app.view?.info.bad ?? 0;
  show(nav, PAGES.map(([id, title], i) => el("a", { href: "#/" + id, "aria-current": id === entry[0] ? "page" : null }, el("i", {}, i + 1), title, id === "findings" && bad > 0 && el("b", { "aria-label": `${bad} bad` }, bad))));
  document.title = `${entry[1]} - moldwright`;
  notice.hidden = true;
  try {
    const next = await entry[2](app, new URLSearchParams(query));
    if (mine !== turn) { next.close?.(); return; }
    current?.close?.();
    current = next;
    show(page, next.nodes);
  } catch (err) {
    app.fail(err);
  }
}

// changed takes over a new list of molds. The page is only drawn again if
// the mold it shows was read again or the page lists them.
async function changed(molds) {
  const before = app.molds.find((m) => m.id === app.view?.info.id);
  app.molds = molds;
  const now = molds.find((m) => m.id === app.view?.info.id);
  chooser();
  if (now && before && now.revision !== before.revision) {
    app.view = await app.load(now.id);
    route();
  } else if (location.hash.startsWith("#/molds")) {
    route();
  }
  if (now?.error) app.fail(new Error(`${now.origin} cannot be read, so this is the last state that could: ${now.error}`));
}

async function start() {
  try {
    app.meta = await get("api/meta");
    app.molds = app.meta.molds;
    const last = sessionStorage.getItem("mold");
    const first = app.molds.find((m) => m.name === last) ?? app.molds[0];
    if (first) await choose(first.id);
  } catch (err) {
    app.fail(err);
    return;
  }
  pick.addEventListener("change", () => choose(pick.value).then(route).catch(app.fail));
  addEventListener("hashchange", () => { scrollTo(0, 0); route(); });
  await route();
  let lost = false;
  listen(changed, (ok) => {
    if (!ok) { lost = true; app.fail(new Error("The connection to moldwright is gone; trying again.")); }
    else if (lost) { lost = false; notice.hidden = true; }
  });
}

start();
