// The language page: tags and filters, each with an example.
import { el, sheet, plural } from "./dom.js";
import { get } from "./api.js";
import { template } from "./text.js";

const TAGS = [
  ["A tag prints a value. Filters change it on the way; a dot does the same and is allowed in file names.", "module {{ module }}\npackage {{ project | snake }}\n{{ project.kebab }}/", "module example.com/order-desk\npackage order_desk\norder-desk/"],
  ["Conditions choose. A tag that has a line to itself leaves no empty line behind.", "{{ if storage == \"file\" and docker }}\nVOLUME /data\n{{ else if docker }}\nEXPOSE 8080\n{{ end }}", "VOLUME /data"],
  ["Loops repeat over lists and records. loop.index, loop.count, loop.first and loop.last tell the place.", "{{ for r in resources }}\n{{ loop.index }}. {{ r.name | title }}\n{{ else }}\nnone\n{{ end }}", "1. Order\n2. Menu Entry"],
  ["Parts are shared texts. On a line of its own, an include moves every line of the part as far right as itself.", "steps:\n  {{ include \"checkout\" }}", "steps:\n  - uses: actions/checkout@v4\n    with:\n      fetch-depth: 0"],
  ["What CI files write as ${{ }} is left alone. raw keeps other braces, and a comment prints nothing.", "os: ${{ matrix.os }}\n{{# only for people }}\n{{ raw }}\n{{ .Values.port }}\n{{ end }}", "os: ${{ matrix.os }}\n{{ .Values.port }}"],
];

export async function languagePage() {
  const filters = await get("api/filters");
  return {
    nodes: [
      sheet("Templates", "files that end in .mold are rendered, all others are copied", TAGS.map(([about, src, result]) => el("div", { class: "example" }, el("p", {}, about), template(src, true), el("pre", {}, result))),
        el("p", { class: "soft" }, "Operators: == != < <= > >= in and or not + - and brackets. Empty text, 0, no and empty lists do not hold.")),
      sheet("Filters", plural(filters.length, "filter"), el("div", { class: "scroll" }, el("table", {},
        el("thead", {}, el("tr", {}, ["Filter", "What it gives", "Example", "Result"].map((h) => el("th", {}, h)))),
        el("tbody", {}, filters.map((f) => el("tr", {}, el("td", {}, el("code", {}, f.name + (f.args ? "(" + Array(f.args).fill("…").join(", ") + ")" : ""))), el("td", {}, f.help), el("td", {}, el("code", {}, f.example)), el("td", {}, el("code", {}, f.result.replaceAll("\n", "⏎"))))))))),
    ],
  };
}
