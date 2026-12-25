// Text files with line numbers: finished ones with the answers in them
// marked, templates with their tags, and differences.
import { el, hint, unhint } from "./dom.js";
import { emphasis } from "./sprue.js";

const wrap = (lines) => el("div", { class: "text", tabindex: 0, role: "region", "aria-label": "Text of the file" }, el("ol", {}, lines));

// poured lays the pieces of a finished file out in lines.
export function poured(pieces, { lit, pick }) {
  const lines = [];
  let line = null;
  const open = () => { line = { spans: [], why: new Set() }; lines.push(line); };
  open();
  for (const p of pieces ?? []) {
    let at = p.line;
    p.text.split("\n").forEach((part, i) => {
      if (i > 0) { open(); if (!p.from) at++; }
      if (!part) return;
      (p.why ?? []).forEach((w) => line.why.add(w));
      if (!p.from) { line.spans.push(part); return; }
      const about = (e) => hint(e, ["from ", emphasis(p.from)], `${p.file}, line ${at}`, p.why?.length && ["here because of ", emphasis(p.why)]);
      line.spans.push(el("mark", { class: p.from.includes(lit) ? "lit" : null, "data-from": p.from.join(" "), onpointermove: about, onpointerleave: unhint, onclick: () => pick(p.from[0]) }, part));
    });
  }
  if (lines.length > 1 && !lines.at(-1).spans.length) lines.pop();
  return wrap(lines.map((l, i) => el("li", { class: l.why.size ? "why" : null }, el("i", l.why.size ? { onpointermove: (e) => hint(e, ["here because of ", emphasis([...l.why])]), onpointerleave: unhint } : {}, i + 1), el("span", {}, l.spans))));
}

// template shows a file of the mold with its tags set apart.
export function template(text, isTemplate, here) {
  let inside = "";
  const rows = text.replace(/\n$/, "").split("\n").map((s, i) => {
    const spans = [];
    let rest = s;
    while (rest) {
      if (inside) {
        const end = rest.indexOf("}}");
        const cut = end < 0 ? rest.length : end + 2;
        spans.push(el("span", { class: inside }, rest.slice(0, cut)));
        rest = rest.slice(cut);
        if (end >= 0) inside = "";
        continue;
      }
      const m = isTemplate ? /(^|[^$])\{\{/.exec(rest) : null;
      const at = m ? m.index + m[1].length : rest.length;
      if (at) spans.push(rest.slice(0, at));
      rest = rest.slice(at);
      if (rest) inside = /^\{\{\s*#/.test(rest) ? "note" : "tag";
    }
    return el("li", { class: here === i + 1 ? "here" : null }, el("i", {}, i + 1), el("span", {}, spans));
  });
  return wrap(rows);
}

export function difference(lines) {
  const kind = { "+": "plus", "-": "minus", "~": "gap" };
  return wrap(lines.map((l) => el("li", { class: kind[l.op] ?? null }, el("i", {}, l.b || l.a || ""), el("span", {}, l.op === "~" ? "…" : `${l.op} ${l.text}`))));
}
