// The compare page: the answers of the cast page against others, or
// against another mold.
import { el, show, plural } from "./dom.js";
import { post } from "./api.js";
import { form } from "./form.js";
import { difference } from "./text.js";

export function comparePage(app) {
  const { view } = app;
  let answers = structuredClone(app.answers), other = view.info.id, turn = 0, timer = 0, ask = null, closed = false;
  const out = el("section", { class: "sheet" }), questions = el("div");

  async function run() {
    const mine = ++turn;
    try {
      const [cast, result] = await Promise.all([post(`api/molds/${other}/cast`, answers), post("api/compare", { a: { mold: view.info.id, answers: app.answers }, b: { mold: other, answers } })]);
      if (mine !== turn) return;
      ask.update(cast);
      draw(result);
    } catch (err) {
      app.fail(err);
    }
  }

  function draw({ files, problemsA, problemsB }) {
    const changed = files.filter((f) => f.status !== "same");
    const open = new Set([...out.querySelectorAll("details[open]")].map((d) => d.dataset.path));
    const wrong = [...problemsA.map((p) => ["the first side", p]), ...problemsB.map((p) => ["the other side", p])];
    show(out,
      el("header", {}, el("h1", {}, changed.length ? `${plural(changed.length, "file")} ${changed.length === 1 ? "differs" : "differ"}` : "No difference"), el("span", { class: "soft" }, changed.length ? `${files.length - changed.length} are the same` : "Change an answer on the left to see what it does.")),
      wrong.length > 0 && el("ul", {}, wrong.map(([s, p]) => el("li", {}, `On ${s}: ${p.message}`))),
      changed.map((f, i) => el("details", { class: "file", "data-path": f.path, open: open.has(f.path) || (!open.size && i < 3) },
        el("summary", {}, el("b", {}, f.status), f.path, el("span", { class: "n" }, `+${f.added} −${f.gone}`)),
        f.binary ? el("p", { class: "soft" }, "not text") : f.lines ? difference(f.lines) : el("p", { class: "soft" }, "This file is empty."))));
  }

  function build(description) {
    ask = form(description, answers, "other", () => { clearTimeout(timer); timer = setTimeout(run, 140); });
    show(questions, ask.node);
    run();
  }

  const pick = el("select", { class: "box", "aria-label": "Mold of the other side", onchange: async () => {
    other = pick.value;
    try {
      const v = other === view.info.id ? view : await app.load(other);
      if (closed) return;
      const known = new Set(v.description.questions.map((q) => q.name));
      answers = Object.fromEntries(Object.entries(app.answers).filter(([k]) => known.has(k)));
      build(v.description);
    } catch (err) {
      app.fail(err);
    }
  } }, app.molds.map((m) => el("option", { value: m.id, selected: m.id === other }, `${m.name} ${m.version}`)));
  build(view.description);
  return {
    nodes: [el("div", { class: "bench" },
      el("section", { class: "sheet" }, el("header", {}, el("h1", {}, "The other side")), el("div", { class: "tools" }, pick), el("p", { class: "help" }, "The first side is what the Cast page has now."), questions),
      out)],
    close: () => { closed = true; clearTimeout(timer); turn++; },
  };
}
