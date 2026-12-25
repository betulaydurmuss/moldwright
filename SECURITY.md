# Security policy

## Reporting

Please report problems in private through
[GitHub security advisories](https://github.com/betulaydurmuss/moldwright/security/advisories/new).
You will get an answer within a week. The newest release is supported.

## Molds are untrusted

A mold can come from anybody. Casting one writes files and does nothing else.

- There are no hooks: a mold cannot run a command. The text it shows
  afterwards is only shown.
- moldwright opens no network connection of its own.
- Every path is checked after rendering. Refused are paths that are absolute or
  hold `..`, anything in `.git` (a hook there would run with the next
  commit), names Windows keeps for itself, control characters and characters
  that change the reading order, and two files whose names differ only in case.
- Files are written through a root that no link can lead out of. Links inside
  a mold are refused, so that a mold cannot copy a key from your machine.
- Limits hold for files, sizes, nesting, repetition and output, so that a small
  mold cannot fill memory or run forever.
- Files that are in the way stop a cast before anything is written, unless
  `-force` is given.

What a mold writes is code by its author. Read it before you build or run it.

## Answers

- Answers to text questions cannot hold line breaks (unless the question is
  `multiline`), control characters or characters that change the reading order.
  They are not escaped for the language of the file: use the `quote` filter or
  a `pattern` where that matters.
- The answers you gave are kept in `.moldwright.json`, which is meant to be
  committed. Do not answer with secrets; `moldwright check` warns about
  questions that ask for them.

## The panel

- It listens on 127.0.0.1:8773 by default. Any other address needs `-listen-any`
  and a token (`-token` or `MOLDWRIGHT_TOKEN`), which is compared in constant
  time.
- Without a token, requests are only answered under a loopback name, and
  requests from other sites are refused.
- It is served with a strict Content Security Policy: no inline script, no
  inline style, no outside origin. Text from molds is only ever shown as text.
- It never writes to disk. Uploads are limited in size (`-max-upload`, 0 turns
  them off) and in number, and live in memory.

## Capture

`moldwright capture` leaves out `.env` files, private keys by their usual names,
`.git` and `node_modules`. It goes by names: a secret inside another file is
copied. Look a mold over before you share it.
