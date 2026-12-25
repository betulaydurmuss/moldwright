// Draws a project as a sprue, the frame that holds the parts of a model
// kit: folders are stretches of the runner, files hang from it, and what
// these answers leave out is an empty outline.
import { svg, hint, unhint, plural } from "./dom.js";

const LETTER = 7.25, PAD = 11, GAP = 12, LEFT = 24, LABEL = 19, GATE = 10;

const folder = (p) => (p.includes("/") ? p.slice(0, p.lastIndexOf("/")) : "");
const base = (p) => p.slice(p.lastIndexOf("/") + 1);

// layout puts parts into rows no wider than the frame.
function layout(parts, width) {
  const groups = new Map();
  for (const p of parts) {
    const dir = folder(p.path);
    if (!groups.has(dir)) groups.set(dir, []);
    groups.get(dir).push({ ...p, name: base(p.path), w: base(p.path).length * LETTER + 2 * PAD, h: 24 + Math.min(30, Math.sqrt(p.lines ?? 0) * 3.4) });
  }
  const rows = [];
  let row = null, x = 0;
  const open = () => { row = { parts: [], labels: [], h: 0 }; rows.push(row); x = LEFT; };
  const room = width - LEFT;
  for (const [dir, list] of [...groups].sort((a, b) => a[0].localeCompare(b[0]))) {
    const label = dir ? dir + "/" : "project";
    const all = Math.max(list.reduce((n, p) => n + p.w + GAP, 0), label.length * LETTER + GAP);
    if (!row || (x > LEFT && x + all > room)) open();
    const start = x;
    row.labels.push({ x, text: label });
    for (const p of list) {
      if (x > LEFT && x + p.w > room) open();
      row.parts.push({ ...p, x });
      row.h = Math.max(row.h, p.h);
      x += p.w + GAP;
    }
    x = Math.max(x, row.labels.at(-1)?.x === start ? start + label.length * LETTER + GAP : x) + 14;
  }
  return rows;
}

export function sprue(parts, width, { selected, touched, fresh, pick }) {
  const rows = layout(parts, width);
  let y = 14;
  const runners = [], items = [];
  for (const r of rows) {
    const rail = y + LABEL;
    runners.push(svg("path", { class: "runner", d: `M7 ${rail}H${width - 7}` }));
    for (const l of r.labels) items.push(svg("text", { class: "dir", x: l.x, y: rail - 8 }, l.text));
    for (const p of r.parts) {
      const cls = ["part", p.left && "left", p.path === selected && "on", touched(p) && "touched", fresh.has(p.path) && "fresh"].filter(Boolean).join(" ");
      const text = p.left ? `${p.path}, left out` : `${p.path}, ${plural(p.lines, "line")}`;
      const about = p.left
        ? [p.path, `left out; written when ${p.reason}`]
        : [p.path, plural(p.lines, "line") + (p.executable ? ", executable" : ""), p.why?.length && ["there because of ", emphasis(p.why)]].filter(Boolean);
      const go = p.left ? {} : { tabindex: 0, role: "button", "aria-pressed": p.path === selected, onclick: () => pick(p.path), onkeydown: (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); pick(p.path); } } };
      items.push(
        svg("path", { class: p.left ? "gate left" : "gate", d: `M${p.x + p.w / 2} ${rail}v${GATE + 1}` }),
        svg("g", { class: cls, "aria-label": text, "data-path": p.path, onpointermove: (e) => hint(e, ...about), onpointerleave: unhint, ...go },
          svg("rect", { x: p.x, y: rail + GATE, width: p.w, height: p.h, rx: 2 }),
          svg("text", { x: p.x + PAD, y: rail + GATE + p.h / 2 + 4 }, p.name)));
    }
    y = rail + GATE + r.h + 14;
  }
  const height = y + 2;
  return svg("svg", { class: "sprue", viewBox: `0 0 ${width} ${height}`, height, role: "group", "aria-label": "Files of the project" },
    svg("rect", { class: "runner", x: 4, y: 4, width: width - 8, height: height - 8, rx: 9 }), runners, items);
}

export const emphasis = (names) => names.map((n, i) => {
  const em = document.createElement("em");
  em.textContent = n;
  return [i > 0 && ", ", em];
});
