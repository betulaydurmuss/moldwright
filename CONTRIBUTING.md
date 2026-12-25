# Contributing

Thank you for wanting to help.

- Keep to the standard library; moldwright has no dependencies and should stay
  that way.
- Run `gofmt`, `make lint` and `make test` before sending a change.
- A new filter needs an entry in `internal/tmpl/filters.go`. Its example is its
  test and its documentation.
- A new check needs an entry in `internal/check/catalog.go` and a mold in
  `TestFindings` that raises it and nothing else.
- The built-in molds have to pass every check; `TestMoldsAreClean` makes sure,
  and `TestGoServiceBuilds` compiles what comes out.
- Molds never run commands. Changes that would let them are not taken.
- Names and addresses in code, tests and documents are made up or come from the
  documentation ranges, such as `.example` and 192.0.2.0/24.

Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
