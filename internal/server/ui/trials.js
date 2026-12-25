// The trials page: every pair of answers in a triangle. A pair whose cases
// all fail is the likely cause of a mistake.
import { el, svg, show, sheet, hint, unhint, plural } from "./dom.js";

const CELL = 24, ROW = 24;

function triangle(trials, select) {
  const values = trials.dimensions.flatMap((d, i) => d.values.map((v, j) => ({ d: i, v: j, question: d.question, label: v.label })));
  const cases = trials.cases.filter((c) => c.set?.length);
  const names = values.map((v) => v.question + " " + v.label);
  const left = Math.max(...names.map((n) => n.length)) * 6.7 + 14;
  const n = values.length, items = [];
  values.forEach((a, row) => {
    const y = row * ROW;
    items.push(svg("text", { x: left - 10, y: y + 16, "text-anchor": "end" }, svg("tspan", { class: "q" }, a.question), " " + a.label));
    values.slice(0, row).forEach((b, col) => {
      if (a.d === b.d) return;
      const both = cases.filter((c) => c.set[a.d] === a.v && c.set[b.d] === b.v);
      if (!both.length) return;
      const failed = both.filter((c) => !c.ok).length;
      const state = failed === 0 ? "ok" : failed === both.length ? "all" : "some";
      const text = [`${b.question} ${b.label} with ${a.question} ${a.label}`, failed ? `${failed} of ${plural(both.length, "trial")} failed` : `${plural(both.length, "trial")}, all passed`];
      const x = left + col * CELL;
      const go = () => { for (const c of node.querySelectorAll(".on")) c.classList.remove("on"); cell.classList.add("on"); select(text[0], both); };
      const cell = svg("rect", { class: "cell " + state, x, y, width: CELL, height: ROW, tabindex: 0, role: "button", "aria-label": text.join(", "), onclick: go, onkeydown: (e) => { if (e.key === "Enter") go(); }, onpointermove: (e) => hint(e, ...text), onpointerleave: unhint });
      items.push(cell);
      if (state === "all") items.push(svg("path", { class: "cross", d: `M${x + 8} ${y + 8}l8 8m0 -8l-8 8` }));
    });
  });
  const width = left + n * CELL + 10;
  const node = svg("svg", { class: "pairs", width, height: n * ROW + 4, viewBox: `0 0 ${width} ${n * ROW + 4}`, role: "group", "aria-label": "Pairs of answers" }, items);
  return node;
}

export function trialsPage(app) {
  const { trials } = app.view;
  const setting = (c) => (c.set ?? []).map((v, d) => `${trials.dimensions[d].question} ${trials.dimensions[d].values[v].label}`).join(", ");
  const list = el("div");
  const table = (title, cases) => show(list, el("h2", {}, title), el("div", { class: "scroll" }, el("table", { class: "cases" },
    el("thead", {}, el("tr", {}, ["Trial", "Result", "What happened", ""].map((h) => el("th", {}, h)))),
    el("tbody", {}, cases.map((c) => {
      const wrong = c.problems.filter((p) => p.kind !== "untidy");
      return el("tr", {}, el("td", {}, c.name), el("td", {}, c.ok ? "passed" : el("span", { class: "level bad" }, "failed")),
        el("td", {}, wrong.slice(0, 3).map((p) => el("div", {}, p.path || p.file, p.line ? `:${p.line}` : "", p.path || p.file ? ": " : "", p.message)), wrong.length > 3 && el("div", {}, `and ${wrong.length - 3} more`),
          c.ok && plural(c.files, "file"), c.set && el("div", { class: "set" }, setting(c))),
        el("td", {}, el("button", { type: "button", onclick: () => { app.answer(structuredClone(c.answers)); location.hash = "#/cast"; } }, "Open in Cast")));
    })))));
  const failed = trials.cases.filter((c) => !c.ok);
  if (failed.length) table("Trials that failed", failed); else table("All trials", trials.cases);

  const many = trials.combinations.toLocaleString("en");
  const lead = trials.dimensions.length > 1
    ? `${plural(trials.cases.length, "trial")} instead of ${many} combinations: together they hold every pair of answers.`
    : `${plural(trials.cases.length, "trial")}: this mold has too few choices for pairs.`;
  return {
    nodes: [
      el("section", { class: "sheet" },
        el("header", {}, el("h1", {}, failed.length ? `${trials.failed} of ${plural(trials.cases.length, "trial")} failed` : `All ${trials.cases.length} trials passed`), el("span", { class: "soft" }, lead, trials.cut && " Limits left some pairs out.")),
        el("div", { class: trials.dimensions.length > 1 ? "split" : null },
          trials.dimensions.length > 1 && el("div", { class: "scroll" }, triangle(trials, (title, cases) => table(title, cases)),
            el("p", { class: "key" }, el("span", {}, "passed"), el("span", { class: "some" }, "some failed"), el("span", { class: "all" }, "always failed"))),
          list)),
      el("p", { class: "soft" }, "A trial fails when a file cannot be rendered or named, or when finished Go, JSON, XML or YAML cannot be read."),
    ],
  };
}
