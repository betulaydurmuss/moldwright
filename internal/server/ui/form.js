// The questions of a mold as a form. It keeps only what was answered, so
// that defaults stay defaults, and is updated in place while one types.
import { el, show } from "./dom.js";

const label = (q) => q.title || q.name;
const title = (o) => o.title || o.value;

// control builds the input of a question. It returns the node and how to
// set it to a value: the answer, or what the mold takes without one.
function control(q, id, change) {
  switch (q.type) {
    case "bool": {
      const box = el("input", { type: "checkbox", id, onchange: () => change(box.checked) });
      return { node: el("label", { class: "options" }, box, " yes"), set: (v) => { box.checked = v === true; } };
    }
    case "choice": {
      const radios = q.options.map((o) => el("input", { type: "radio", name: id, value: o.value, onchange: () => change(o.value) }));
      return {
        node: el("div", { class: "options", role: "radiogroup", "aria-label": label(q) }, q.options.map((o, i) => el("label", {}, radios[i], title(o)))),
        set: (v) => radios.forEach((r) => { r.checked = r.value === v; }),
      };
    }
    case "choices": {
      const boxes = q.options.map((o) => el("input", { type: "checkbox", value: o.value, onchange: () => change(boxes.filter((b) => b.checked).map((b) => b.value)) }));
      return {
        node: el("div", { class: "options", role: "group", "aria-label": label(q) }, q.options.map((o, i) => el("label", {}, boxes[i], title(o)))),
        set: (v) => boxes.forEach((b) => { b.checked = (v ?? []).includes(b.value); }),
      };
    }
    case "records":
      return records(q, id, change);
    case "number": {
      const box = el("input", { type: "number", id, min: q.min === undefined ? null : String(q.min), max: q.max === undefined ? null : String(q.max), step: "any", oninput: () => change(box.value === "" ? undefined : Number(box.value)) });
      return { node: box, set: (v, given) => { box.value = given ? v : ""; box.placeholder = v ?? ""; } };
    }
    default: {
      const list = q.type === "list";
      const read = () => (list ? box.value.split(",").map((s) => s.trim()).filter(Boolean) : box.value);
      const box = el(q.multiline ? "textarea" : "input", { type: q.multiline ? null : "text", id, spellcheck: "false", oninput: () => change(box.value === "" ? undefined : read()) });
      const write = (v) => (Array.isArray(v) ? v.join(", ") : v ?? "");
      return { node: box, set: (v, given) => { box.value = given ? write(v) : ""; box.placeholder = write(v) || (list ? "separated by commas" : ""); } };
    }
  }
}

function records(q, id, change) {
  const node = el("div", { class: "records" });
  let rows = [];
  const send = () => change(rows.map((r) => ({ ...r })));
  const field = (row, f, n) => {
    if (f.type === "bool") {
      const box = el("input", { type: "checkbox", checked: row[f.name] === true, onchange: () => { row[f.name] = box.checked; send(); } });
      return el("label", {}, box, label(f));
    }
    if (f.type === "choice") {
      const box = el("select", { class: "box", "aria-label": label(f), onchange: () => { row[f.name] = box.value; send(); } }, f.options.map((o) => el("option", { value: o.value, selected: o.value === row[f.name] }, title(o))));
      return box;
    }
    const box = el("input", { type: "text", id: n ? null : id, value: String(row[f.name] ?? ""), placeholder: label(f), "aria-label": `${label(f)} of record ${n + 1}`, spellcheck: "false",
      oninput: () => { row[f.name] = f.type === "number" && box.value !== "" ? Number(box.value) : box.value; send(); } });
    return box;
  };
  const draw = () => show(node,
    rows.map((row, i) => el("div", { class: "record" }, q.fields.map((f) => field(row, f, i)),
      el("button", { type: "button", "aria-label": `Remove record ${i + 1}`, onclick: () => { rows.splice(i, 1); draw(); send(); } }, "✕"))),
    el("div", {}, el("button", { type: "button", onclick: () => { rows.push({}); draw(); node.querySelector(".record:nth-last-child(2) input")?.focus(); } }, "Add one")));
  return { node, set: (v) => { rows = (v ?? []).map((r) => ({ ...r })); draw(); } };
}

// form builds the questions. change is told the answers after every edit,
// focus the question the pointer or the keyboard is at.
export function form(description, answers, prefix, change, focus = () => {}) {
  const rows = description.questions.map((q) => {
    const id = `${prefix}-${q.name}`;
    const row = { q, given: q.name in answers, settled: false };
    row.control = control(q, id, (v) => {
      row.given = v !== undefined;
      if (row.given) answers[q.name] = v; else delete answers[q.name];
      row.back.hidden = !row.given || q.required;
      change();
    });
    row.error = el("p", { class: "error", id: id + "-error", hidden: true });
    row.back = el("button", { type: "button", class: "link", hidden: true, onclick: () => { delete answers[q.name]; row.given = false; row.settled = false; change(); } }, "use the default");
    row.side = el("span", { class: "soft" });
    row.body = el("div", {}, q.help && el("p", { class: "help" }, q.help), row.control.node, row.error);
    row.node = el("div", { class: "question", "data-question": q.name, onpointerenter: () => focus(q.name), onpointerleave: () => focus(null), onfocusin: () => focus(q.name), onfocusout: () => focus(null) },
      el("div", { class: "ask" }, el("label", { for: id }, label(q)), row.side, row.back), row.body);
    if (q.computed) row.node.hidden = true;
    return row;
  });
  return {
    node: el("form", { onsubmit: (e) => e.preventDefault() }, rows.map((r) => r.node)),
    // update takes over what the server made of the answers.
    update(project) {
      project.states.forEach((s, i) => {
        const row = rows[i], off = s.source === "skipped";
        const problem = project.problems.find((p) => p.kind === "answer" && p.message.startsWith(row.q.name + " "));
        row.node.classList.toggle("off", off);
        row.body.hidden = off;
        row.side.textContent = off ? `asked when ${row.q.when}` : row.q.required ? "needed" : "";
        row.back.hidden = off || !row.given || row.q.required || (row.q.default === undefined);
        row.error.hidden = !problem || off;
        row.error.textContent = problem ? sentence(problem.message.slice(row.q.name.length + 1)) : "";
        // What somebody is typing is left alone.
        if (!row.given) row.control.set(s.value, false);
        else if (!row.settled) row.control.set(answers[row.q.name], true);
        row.settled = true;
      });
    },
    mark(name) { rows.forEach((r) => r.node.classList.toggle("focus", r.q.name === name)); },
    go(name) {
      const row = rows.find((r) => r.q.name === name);
      row?.node.scrollIntoView({ block: "center" });
      row?.node.querySelector("input, textarea, select")?.focus({ preventScroll: true });
    },
  };
}

const sentence = (s) => "It " + s + ".";
