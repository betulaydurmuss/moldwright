// The source page: the files of the mold and where each answer goes.
import { el, sheet, plural } from "./dom.js";
import { template } from "./text.js";

export function sourcePage(app, query) {
  const { view } = app;
  const name = query.get("file"), line = Number(query.get("line")), asked = query.get("question");
  const file = view.files.find((f) => f.path === name) ?? view.files.find((f) => f.template) ?? view.files[0];
  const where = (q) => view.files.filter((f) => f.refs.some((r) => r.name === q));
  const link = (f, q = asked) => "#/source?file=" + encodeURIComponent(f.path) + (q ? "&question=" + encodeURIComponent(q) : "");
  if (!file) return { nodes: [sheet("Source", "this mold has no files")] };

  const refs = file.refs.filter((r) => r.name === asked);
  const chips = el("div", { class: "chips" }, view.description.questions.map((q) => {
    const files = where(q.name);
    return el("button", { type: "button", "aria-pressed": String(q.name === asked), onclick: () => { location.hash = q.name === asked ? link(file, null) : link(files.includes(file) || !files.length ? file : files[0], q.name); } }, `${q.name} `, files.length);
  }));
  const text = file.binary ? el("p", { class: "soft" }, `${file.size} bytes that are not text`) : template(file.text, file.template, line || refs.find((r) => r.line)?.line);
  requestAnimationFrame(() => text.querySelector?.(".here")?.scrollIntoView({ block: "center" }));

  return {
    nodes: [
      sheet("Where each answer goes", "the number of files that use it; pick one to find them", chips),
      el("div", { class: "bench" },
        el("section", { class: "sheet" }, el("header", {}, el("h1", {}, "Mold"), el("span", { class: "soft" }, plural(view.files.length, "file"))),
          el("div", { class: "shelf" }, view.files.map((f) => el("a", { href: link(f), "aria-current": f === file ? "true" : null, class: asked && where(asked).includes(f) ? "touched" : null }, f.path,
            f.when.length > 0 && el("small", {}, "when " + f.when.join(" and ")), f.each && el("small", {}, "for each " + f.each))))),
        el("section", { class: "sheet" }, el("header", {}, el("h1", {}, file.path), el("span", { class: "soft" }, file.path.startsWith("parts/") ? "a part that other files include" : file.template ? "rendered" : "copied as it is")), text)),
    ],
  };
}
