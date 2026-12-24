# plugin-file

The `file` check verb: whether a path exists where the check runs, and what it is.

## What it provides

- `verb:file` — takes a `path`, and `present`, which is `true` unless the check writes `false`. The check
  passes when the path exists and everything else it names holds, or, with `present: false` alone, when the
  path does not exist.

| Field | What it is compared with |
|---|---|
| `filetype` | `file`, `directory` or `symlink` |
| `mode` | the permissions, such as `"0644"` |
| `owner`, `group_of` | the names of the owning user and group |
| `size`, `sha256`, `content` | the bytes, the digest and the text of the file |
| `link_target` | the path a symlink leads to in the end |

`filetype`, `mode`, `owner` and `group_of` describe the path itself. `size`, `sha256` and `content` follow a symlink to the file
it leads to. These three and `link_target` take a comparison, such as `contains`, `equals`, `matches` or `gt`.

The verb needs a shell and the core utilities where the check runs, and BusyBox has them. When it cannot look
at the path, for example in a directory the user may not read, the check ends with an error; it never counts as
"does not exist".

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the path:

```yaml
- check: the configuration is there and nobody else reads it
  file: {path: /etc/app/app.conf, mode: "0600", owner: app, content: {contains: "port = 8080"}}

- check: the time zone is set
  file: {path: /etc/localtime, filetype: symlink, link_target: {contains: zoneinfo}}

- check: the installer left nothing behind
  file: {path: /tmp/setup, present: false}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-file/plugin-file/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
