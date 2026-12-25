// The cast page: answers on one side, the finished files on the other and
// the whole project as a sprue above.
import { el, show, sheet, plural } from "./dom.js";
import { post, save } from "./api.js";
import { sprue } from "./sprue.js";
import { form } from "./form.js";
import { poured } from "./text.js";

export function castPage(app) {
  const { view, answers } = app;
  const base = `api/molds/${view.info.id}`;
  let project = null, chosen = app.chosen, focus = null, known = null, fresh = new Set(), turn = 0, timer = 0;

  const kit = el("div"), side = el("span", { class: "soft" }), out = el("section", { class: "sheet" });
  const zip = el("button", { type: "button", class: "main", onclick: () => save(base + "/zip", answers).catch(app.fail) }, "Download zip");
  const samples = el("select", { class: "box", "aria-label": "Fill in a sample", onchange: () => {
    const s = view.samples.find((x) => x.name === samples.value);
    if (s) app.answer(structuredClone(s.answers));
  } }, el("option", { value: "" }, "Fill in a sample"), (view.samples ?? []).map((s) => el("option", { value: s.name }, s.name)));
  const ask = form(view.description, answers, "cast", () => { clearTimeout(timer); timer = setTimeout(run, 140); }, (name) => { focus = name; light(); });

  const uses = (name, f) => name && ((f.why ?? []).includes(name) || (f.pieces ?? []).some((p) => p.from?.includes(name) || p.why?.includes(name)));

  function drawKit() {
    const parts = [...project.files, ...project.skipped.map((s) => ({ ...s, left: true, lines: 0 }))].sort((a, b) => a.path.localeCompare(b.path));
    show(kit, sprue(parts, Math.max(300, kit.clientWidth), { selected: chosen, fresh, touched: (p) => uses(focus, p), pick: (p) => { chosen = app.chosen = p; fresh = new Set(); draw(); } }));
  }

  function light() {
    if (!project) return;
    ask.mark(null);
    for (const g of kit.querySelectorAll(".part")) {
      const f = project.files.find((x) => x.path === g.dataset.path) ?? project.skipped.find((x) => x.path === g.dataset.path);
      g.classList.toggle("touched", Boolean(f && uses(focus, f)));
    }
    for (const m of out.querySelectorAll("mark")) m.classList.toggle("lit", m.dataset.from.split(" ").includes(focus));
  }

  function drawFile() {
    const f = project.files.find((x) => x.path === chosen);
    if (!f) { show(out, el("p", { class: "soft" }, "No file to show.")); return; }
    const marked = (f.pieces ?? []).some((p) => p.from), because = (f.pieces ?? []).some((p) => p.why);
    show(out,
      el("header", {}, el("h1", {}, f.path), el("span", { class: "soft" }, plural(f.lines, "line"), " from ", el("a", { href: "#/source?file=" + encodeURIComponent(f.source) }, f.source))),
      (marked || because) && el("div", { class: "legend" }, marked && el("span", { class: "poured" }, "an answer, poured in"), because && el("span", { class: "because" }, "a line that depends on an answer")),
      f.binary ? el("p", { class: "soft" }, `${f.size} bytes that are not text`) : f.size ? poured(f.pieces, { lit: focus, pick: (name) => { ask.go(name); ask.mark(name); } }) : el("p", { class: "soft" }, "This file is empty."),
      project.next && el("div", { class: "next" }, el("h2", {}, "Afterwards"), el("pre", {}, project.next)));
  }

  function draw() {
    const wrong = project.problems.filter((p) => p.kind !== "answer");
    side.textContent = `${plural(project.files.length, "file")}, ${project.skipped.length} left out`;
    zip.disabled = project.problems.length > 0;
    zip.title = zip.disabled ? "There are still problems" : "";
    show(problems, wrong.length > 0 && el("div", {}, el("h2", {}, "This does not work yet"), el("ul", {}, wrong.map((p) => el("li", {},
      p.file?.startsWith("files/") || p.file?.startsWith("parts/") ? el("a", { href: `#/source?file=${encodeURIComponent(p.file)}&line=${p.line ?? ""}` }, p.file + (p.line ? ":" + p.line : "")) : p.file, p.file ? ": " : "", p.message)))));
    drawKit();
    drawFile();
  }

  async function run() {
    const mine = ++turn;
    try {
      const next = await post(base + "/cast", answers);
      if (mine !== turn) return;
      project = next;
    } catch (err) {
      app.fail(err);
      return;
    }
    app.keep();
    ask.update(project);
    const now = new Set(project.files.map((f) => f.path));
    fresh = new Set(known ? [...now].filter((p) => !known.has(p)) : []);
    known = now;
    if (!now.has(chosen)) chosen = project.files.find((f) => /(^|\/)main\.|index\.html|package\.json/.test(f.path))?.path ?? project.files[0]?.path;
    draw();
  }

  const problems = el("div");
  const watch = new ResizeObserver(() => project && drawKit());
  watch.observe(kit);
  run();
  return {
    nodes: [
      el("section", { class: "sheet" }, el("header", {}, el("h1", {}, view.info.title), side, zip), view.info.about && el("p", { class: "soft" }, view.info.about), problems, kit),
      el("div", { class: "bench" },
        el("section", { class: "sheet" }, el("div", { class: "tools" }, view.samples?.length > 0 && samples, el("button", { type: "button", onclick: () => app.answer({}) }, "Clear")), ask.node),
        out),
    ],
    close: () => { watch.disconnect(); clearTimeout(timer); turn++; },
  };
}
