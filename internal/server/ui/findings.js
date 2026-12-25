// The findings page: what is wrong with the mold, why it matters and what
// to do.
import { el, sheet, plural } from "./dom.js";
import { get, save } from "./api.js";

export async function findingsPage(app) {
  const { view } = app;
  const checks = await get("api/checks");
  const n = (level) => view.findings.filter((f) => f.level === level).length;
  const place = (f) => {
    const text = f.file + (f.line ? ":" + f.line : "");
    const known = view.files.some((x) => x.path === f.file);
    return known ? el("a", { href: `#/source?file=${encodeURIComponent(f.file)}&line=${f.line ?? ""}` }, text) : text;
  };
  const seen = (f) => {
    const c = view.trials.cases.find((x) => x.name === f.case);
    return c && [" in ", el("button", { type: "button", class: "link", onclick: () => { app.answer(structuredClone(c.answers)); location.hash = "#/cast"; } }, c.name), f.cases > 1 && ` and ${plural(f.cases - 1, "other trial")}`];
  };
  const report = (format, text) => el("button", { type: "button", onclick: () => save(`api/molds/${view.info.id}/report?format=${format}`).catch(app.fail) }, text);
  return {
    nodes: [
      el("section", { class: "sheet" },
        el("header", {}, el("h1", {}, view.findings.length ? plural(view.findings.length, "finding") : "Nothing to improve"),
          el("span", { class: "soft" }, view.findings.length ? `${n("bad")} bad, ${n("warn")} to look at, ${n("info")} remarks` : `${plural(checks.length, "check")} and ${plural(view.trials.cases.length, "trial")} found no mistake.`),
          report("markdown", "Markdown"), report("json", "JSON")),
        view.findings.map((f) => el("article", { class: "finding" }, el("span", { class: "level " + f.level }, f.level), el("h3", {}, f.title), el("p", {}, f.message), el("p", { class: "where" }, place(f), f.case && seen(f)), el("p", { class: "soft" }, f.why + " " + f.fix)))),
      sheet("What is looked for", plural(checks.length, "check"), el("div", { class: "scroll" }, el("table", {},
        el("thead", {}, el("tr", {}, ["Level", "Check", "Remedy"].map((h) => el("th", {}, h)))),
        el("tbody", {}, checks.map((c) => el("tr", {}, el("td", {}, el("span", { class: "level " + c.level }, c.level)), el("td", {}, c.title), el("td", { class: "soft" }, c.fix))))))),
    ],
  };
}
