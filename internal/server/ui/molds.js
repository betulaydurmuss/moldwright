// The molds page: what is on the shelf, and a place to put another.
import { el, sheet, plural } from "./dom.js";
import { save, upload } from "./api.js";

export function moldsPage(app) {
  const take = async (file) => {
    if (!file) return;
    try {
      const info = await upload(file);
      app.open(info.id, "#/findings");
    } catch (err) {
      app.fail(err);
    }
  };
  const input = el("input", { type: "file", accept: ".zip,application/zip", hidden: true, onchange: () => take(input.files[0]) });
  const drop = el("div", { class: "drop", ondragover: (e) => { e.preventDefault(); drop.classList.add("over"); }, ondragleave: () => drop.classList.remove("over"), ondrop: (e) => { e.preventDefault(); drop.classList.remove("over"); take(e.dataTransfer.files[0]); } },
    el("p", {}, "Drop the zip file of a mold here, or ", el("button", { type: "button", class: "link", onclick: () => input.click() }, "choose one"), "."), input);
  const state = (m) => (m.error ? el("span", { class: "level bad" }, "cannot be read") : m.bad ? el("span", { class: "level bad" }, `${m.bad} bad`) : m.warn ? el("span", { class: "level warn" }, `${m.warn} to look at`) : "clean");
  return {
    nodes: [
      sheet("Molds", "folders are read again when they change", el("div", { class: "scroll" }, el("table", {},
        el("thead", {}, el("tr", {}, ["Mold", "Version", "Asks", "Holds", "Trials", "State", "From", ""].map((h) => el("th", {}, h)))),
        el("tbody", {}, app.molds.map((m) => el("tr", {}, el("td", {}, el("button", { type: "button", class: "link", onclick: () => app.open(m.id, "#/cast") }, m.name), el("div", { class: "soft" }, m.about), m.error && el("div", {}, m.error)),
          el("td", {}, m.version), el("td", {}, plural(m.questions, "question")), el("td", {}, plural(m.files, "file")), el("td", {}, m.failed ? `${m.failed} of ${m.trials} failed` : `${m.trials} passed`), el("td", {}, state(m)), el("td", {}, m.origin, m.revision > 1 && `, read ${m.revision} times`),
          el("td", {}, el("button", { type: "button", onclick: () => save(`api/molds/${m.id}/pack`).catch(app.fail) }, "Zip")))))))),
      app.meta.uploads && sheet("Add a mold", "it is kept in memory until moldwright stops", drop),
    ],
  };
}
