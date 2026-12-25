<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="moldwright" width="470">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/betulaydurmuss/moldwright/actions/workflows/ci.yml"><img src="https://github.com/betulaydurmuss/moldwright/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="https://github.com/betulaydurmuss/moldwright/actions/workflows/codeql.yml"><img src="https://github.com/betulaydurmuss/moldwright/actions/workflows/codeql.yml/badge.svg" alt="codeql"></a>
  <img src="https://img.shields.io/badge/go-1.25-1c1c1a" alt="Go 1.25">
  <img src="https://img.shields.io/badge/license-MIT-1c1c1a" alt="MIT license">
</p>

moldwright makes projects from molds. A mold is a folder of templates with a
schema of the questions it asks. moldwright checks the answers, writes the
files, and can bring a project up to a newer mold later without touching what
you edited.

What sets it apart is that it tests the mold itself. A template with six
options has hundreds of outcomes, and the broken one is found by whoever picks
it first. moldwright casts a mold with every pair of answers and reads the
finished Go, JSON, XML and YAML the way a compiler would.

![The cast page: files hang from a frame like the parts of a model kit, answers on the left, the finished file on the right](docs/screenshots/cast.png)

## Try it

```sh
go install github.com/betulaydurmuss/moldwright/cmd/moldwright@latest
moldwright serve -demo
```

or take a binary from the [releases](https://github.com/betulaydurmuss/moldwright/releases).
The panel opens on <http://127.0.0.1:8773> with two molds to use and a draft
full of mistakes.

```sh
moldwright cast go-service -set project="Order Desk" -o order-desk
moldwright cast go-service -ask -o order-desk      # answer on the terminal
```

## A mold

```
my-mold/
  mold.json                      the questions, and rules for files
  files/                         the project
    README.md.mold               a template; .mold is dropped
    logo.png                     copied byte for byte
    cmd/{{project.kebab}}/main.go.mold
  parts/license.mold             text that templates include
  samples/order-desk.json        answers of a real project
```

```json
{
  "name": "my-mold",
  "version": "1.0.0",
  "questions": [
    {"name": "project", "type": "text", "title": "Project", "required": true},
    {"name": "storage", "type": "choice", "options": ["memory", "file"], "default": "memory"},
    {"name": "data", "type": "text", "default": "{{ project | kebab }}.json", "when": "storage == \"file\""},
    {"name": "services", "type": "records", "fields": [{"name": "name", "type": "text", "required": true}]}
  ],
  "files": [
    {"match": "internal/store/file*.go", "when": "storage == \"file\""},
    {"match": "service.go", "each": "s in services", "as": "internal/{{ s.name.snake }}.go"},
    {"match": "scripts/*.sh", "executable": true}
  ]
}
```

Questions are `text`, `number`, `bool`, `choice`, `choices`, `list` or
`records`. They can have a `pattern` with a `hint`, `min` and `max`, a `when`,
a default that is itself a template, or be `computed` and never asked.

`moldwright new my-mold` starts one, and `moldwright serve my-mold` shows it
live: the panel follows every save.

### Templates

```
module {{ module }}
{{ if storage == "file" and "limits" in extras }}
const maxBody = 1 << 20
{{ end }}
{{ for s in services }}
	{{ s.name | snake }}.Register(mux)
{{ end }}
  {{ include "license" }}
```

- A tag that has a line to itself leaves no empty line behind, so templates
  can be indented like code. An include indents every line of the part.
- `${{ ... }}` is left alone, so CI files need no escaping.
- There are 24 filters, from `kebab` and `constant` to `plural` and `slug`;
  see `moldwright filters`.

## Testing a mold

```sh
moldwright check my-mold     # mistakes in names, rules, options and output
moldwright test my-mold      # every pair of answers
```

Both exit with 1 when something is wrong, so they fit into CI.

![The trials page of a mold with mistakes: a triangle of answer pairs, the ones that always fail marked with a cross](docs/screenshots/trials.png)

`go-service` has 240 combinations of answers. Every pair of them fits into 15
castings; with the defaults and samples that makes 18 trials. A mistake that
takes three particular answers at once can still slip through: add a sample for
combinations you care about.

`check` knows 20 kinds of findings, among them names no question has,
comparisons with an option that does not exist, files that are never written,
two files with one name, questions that ask for a secret, and output that
cannot be read.

![The findings page: each finding with its place, the trial that shows it, the reason and the remedy](docs/screenshots/findings.png)

## Keeping projects up to date

Casting leaves a `.moldwright.json` with the answers and a checksum of each
file. With it,

```sh
moldwright status order-desk             # which files were edited since
moldwright update go-service order-desk  # cast again with a newer mold
```

| In the project | In the mold | What happens |
|---|---|---|
| untouched | changed | replaced |
| edited | unchanged | kept |
| edited | changed | kept; the new version goes beside it as `.mold-new` |
| deleted | any | stays deleted |
| untouched | gone | removed |

`-dry-run` shows the plan first. moldwright does not merge the two versions of a
file for you.

## From a project to a mold

```sh
moldwright capture ./order-desk -set project="Order Desk" -o desk-mold
```

replaces the name in every spelling it has, `order-desk`, `orderDesk`,
`ORDER_DESK` and so on, in texts and file names. It then casts the new mold and
refuses to finish unless the same project comes out byte for byte. Keys and
`.env` files are left out.

## Comparing

`moldwright compare go-service -to docker=yes` shows what one answer changes, and
`-with ./newer-mold` what a new version of the mold does.

![The compare page: the answers of the other side on the left, changed files on the right](docs/screenshots/compare.png)

<details>
<summary>More pages of the panel</summary>

![Where each answer goes in the source of the mold](docs/screenshots/source.png)
![The molds on the shelf](docs/screenshots/molds.png)
![Tags and filters with examples](docs/screenshots/language.png)

</details>

## Commands

| Command | |
|---|---|
| `cast`, `status`, `update` | make a project, look after it |
| `list`, `show`, `compare` | look at molds |
| `check`, `test`, `checks` | find mistakes in them |
| `new`, `capture`, `pack` | make them |
| `filters` | the filters of the template language |
| `serve`, `demo` | the panel, and the built-in molds as folders |

Reports come as `-format table`, `json` or `markdown`.

## Safe by design

A mold may come from somebody else, so casting one is limited to writing files:

- There are no hooks. A mold cannot run a command, and nothing is fetched.
- Paths that leave the project, reach into `.git` or use names Windows keeps
  for itself are refused, and writes cannot follow a link out of the folder.
- Files in the way are never overwritten without `-force`.
- The panel listens on loopback, writes nothing to disk and hands out zips.

The code that comes out is still the author's: read it before you run it.
[SECURITY.md](SECURITY.md) has the details, [docs/architecture.md](docs/architecture.md)
how it fits together.

## License

[MIT](LICENSE), Betülay Durmuş
