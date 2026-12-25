// The about page: what runs here and how to use it without the panel.
import { el, sheet } from "./dom.js";

const COMMANDS = [
  ["moldwright cast go-service -ask -o desk", "answer on the terminal and write the project"],
  ["moldwright new my-mold", "start a mold of your own"],
  ["moldwright serve my-mold", "work on it with this panel open"],
  ["moldwright check my-mold && moldwright test my-mold", "look for mistakes, in CI too"],
  ["moldwright capture ./desk -set project=\"Order Desk\" -o desk-mold", "make a mold of a project that exists"],
  ["moldwright status ./desk", "see which files were edited since"],
  ["moldwright update my-mold ./desk", "bring a project up to a newer mold"],
];

export function aboutPage(app) {
  const { meta } = app;
  return {
    nodes: [
      sheet("About", null,
        el("dl", { class: "facts" }, [["Version", meta.version], ["Running since", new Date(meta.started).toLocaleString("en-GB")], ["Molds open", app.molds.length], ["Uploads", meta.uploads ? "allowed, kept in memory" : "turned off"], ["Writes to disk", "never from the panel; it hands out zip files"], ["Commands in molds", "none: a mold cannot run anything"]].map(([k, v]) => [el("dt", {}, k), el("dd", {}, v)]))),
      sheet("On the command line", null, el("div", { class: "scroll" }, el("table", {}, el("tbody", {}, COMMANDS.map(([c, about]) => el("tr", {}, el("td", {}, el("code", {}, c)), el("td", { class: "soft" }, about))))))),
      sheet("A mold", "is a folder like this",
        el("dl", { class: "facts" }, [["mold.json", "the questions with their types and limits, and rules for files"], ["files/", "the project; names may hold tags, and .mold marks templates"], ["parts/", "texts that templates include"], ["samples/", "answers of real projects, used by the trials"]].map(([k, v]) => [el("dt", {}, el("code", {}, k)), el("dd", {}, v)]))),
    ],
  };
}
