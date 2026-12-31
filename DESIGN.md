# DESIGN.md — plugin-file: the verb `file`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the `file` check verb, which this repository serves. Its rules have ids of their own, `D-FILE-<n>`.

**D-FILE-1 The `file` check verb observes whether a path exists where the check runs, and what it is.** Its
`path` is an absolute path and `present` is `true` unless the check writes `false`: the check passes when the
path exists and everything else it names holds, or, with `present: false` alone, when the path does not
exist.

**D-FILE-2 `filetype` (`file`, `directory` or `symlink`), `mode` (`0644`), `owner` and `group_of` compare
the path itself**, with the names of the owning user and group as the system writes them. `size`, `sha256`
and `content` compare the bytes, the digest and the text of the file a symlink leads to, and `link_target`
the path it leads to in the end; each of them takes a comparison. With `present: false` these fields are
refused, for a path that must not exist has nothing to compare.

**D-FILE-3 The verb needs a shell and the core utilities where the check runs, and BusyBox has them.** When
it cannot look at the path, for example in a directory the user may not read, the check ends with an error;
that never counts as does not exist.

## Shapes

`schema/file.cue` holds `#FileCheck`: `path`, `#PresenceFields`, and the fields that `present: true` allows.
