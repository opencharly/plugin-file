# plugin-file — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md), and the `file` word's of this repository's
> [`DESIGN.md`](DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the verb or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/file.cue`.
- `/charly-check:check` — before a check is written or run.

## A path that was not looked at is an error

*Enforces: C3 (D-FILE-3).* **When:** you change how the verb looks at a path. **Do:** read
everything the check names with one script through core's `exec`, and use nothing there that BusyBox lacks.
Call a path absent only when `stat` says that nothing is there, and answer every other failure as an error,
because a check with `present: false` or `not` would pass on what nobody saw. **Done when:**
`TestThePluginSeesWhatAPathIs`, `TestAnAbsentPathIsAbsentInEveryLanguage` and `TestStatOutputThatIsNotReadIsAnError`
pass; the first looks at real files as a user who may not read all of them, and the last makes the verb see what
`stat` never prints. *Detail:* `/charly-internals:plugin`.

## The schema is the one source of the input

*Enforces: C4 (D-FILE-1, D-FILE-2).* **When:** you change what a check may write under `file`.
**Do:** edit `#FileCheck` in `schema/file.cue` and run `go test ./params -update`, which writes
`params/cue_types_gen.go`. `#FileCheck` describes the value under the word, never the word as a key, and
none of the check's own fields, such as `run_as`, `timeout` and `retry`: they are `spec`'s, the same for
every verb. **Done when:** `TestTheSchemaTakesAPathAndWhatItIs` has a case for the change, and
`go test ./...` passes without `-update`. *Detail:* `/charly-internals:go`, `/charly-check:check`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the verb does and how a check uses it.
- `schema/file.cue` — the input the verb takes.
