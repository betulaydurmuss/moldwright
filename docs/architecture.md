# Architecture

```mermaid
flowchart LR
  folder[folder or zip] --> mold
  builtin[built-in molds] --> mold
  mold --> schema
  mold --> tmpl
  schema --> tmpl
  tmpl --> words
  mold --> cast
  cast --> project[project + .moldwright.json]
  cast --> trial --> check
  cast --> diff
  capture --> mold
  check --> store --> server --> panel
  check --> report --> terminal
```

| Package | What it does |
|---|---|
| `words` | takes names apart and writes them as kebab, snake, camel and so on |
| `tmpl` | the template language: lexer, expressions, filters, rendering, references |
| `schema` | `mold.json`: questions, rules, and turning answers into values |
| `mold` | reads folders and zips, matches rules to files |
| `cast` | builds a project in memory, writes, locks and updates it |
| `trial` | casts with every pair of answers and reads the output |
| `check` | the catalog of findings |
| `diff` | compares texts and projects |
| `capture` | makes a mold of a project |
| `builtin` | the molds that come along |
| `store`, `server` | the shelf of open molds and the panel |
| `report`, `logging` | output for people and programs |

## Rendering remembers

`tmpl.Render` does not return a string but pieces. Each knows its line in the
mold, the answers whose value it is (`From`) and the answers that decided that
it is there (`Why`): conditions, including those that did not hold on the way
to an `else`, and lists that were looped over. The panel draws its marks from
that, and a syntax error in a finished file is traced back to the line of the
template that wrote it.

## Answers

`schema.Resolve` goes through the questions in order. A question can only look
back, so there are no cycles to detect; `asked-later` reports the ones that
look ahead. Each value has a source: answered, by default, computed, empty, or
skipped because its `when` does not hold. A skipped question has the empty
value of its type, so templates never meet a missing name.

## Trials

Every question with a known set of answers is a dimension: yes and no, each
option, all, none and each single one of several, a list that is filled or
empty. A greedy search builds rows in which every two values of different
dimensions meet. Each row starts from a pair that is still missing and is
filled with the values that cover most of the others. The result is not always
the smallest set, but it is the same in every run.

Other questions keep the answer of the first sample, their default, or one that
is made up and fits their limits.

Finished files are read by the parsers of the standard library: Go, JSON and
XML in full, YAML only for tabs in the indent. Other files are not looked at.

## Updates

An update compares three checksums per file: as it was cast, as the mold has it
now, and as it is on disk. That is enough to decide everything but how to join
two changes to one file, which is left to a person. After an update the lock
holds the sums of the new version, so a conflict is reported once.

## Limits

| | |
|---|---|
| files in a mold | 2 000, 8 MiB each, 64 MiB together |
| questions | 200; 1 000 items in a list |
| one rendered file | 4 MiB, about a million steps, includes 16 deep |
| a project | 128 MiB |
| trials | 250 rows over 90 values |
| molds in the panel | 40 |
