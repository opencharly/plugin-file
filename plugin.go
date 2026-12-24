// Package file is the `file` check verb: it observes whether a path exists where the check runs, and what it
// is (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package file

import (
	"context"
	"embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/opencharly/plugin-file/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	"github.com/opencharly/spec/matchers"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/shellquote"
	"github.com/opencharly/spec/spec"
)

//go:embed cue.mod schema
var module embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewVerbServer("github.com/opencharly/plugin-file", module, "schema", "file", observe)
}

// attribute is one value a check may compare, and the shell command that prints it.
type attribute struct {
	name, print string
	want        spec.Matcher
}

// attributes are the compared values the check names. The content is the last, because it may have any
// number of lines and every other value has one.
func attributes(in params.FileCheck) []attribute {
	var named []attribute
	for _, a := range []attribute{
		{"size", `stat -L -c %s "$path"`, in.Size},
		{"sha256", `sum=$(sha256sum < "$path") && echo "${sum%% *}"`, in.Sha256},
		{"link_target", `readlink -f "$path"`, in.Link_target},
		{"content", `cat "$path"`, in.Content},
	} {
		if a.want.Op != "" {
			named = append(named, a)
		}
	}
	return named
}

func observe(ctx context.Context, check *sdk.VerbCheck, in params.FileCheck) (spec.CheckOutput, error) {
	if !in.Present && in != (params.FileCheck{Path: in.Path}) {
		return spec.CheckOutput{}, callerror.Errorf("invalid", "a path that must not exist has nothing to compare: write present: false alone")
	}
	named := attributes(in)
	script := "export LC_ALL=C; path=" + shellquote.ShellQuote(string(in.Path)) + `; stat -c '%f
%U
%G' "$path"`
	for _, a := range named {
		script += " && " + a.print
	}
	stdout, stderr, exit, err := check.Run(ctx, script)
	if err != nil {
		return spec.CheckOutput{}, err
	}
	if exit != 0 && (stdout != "" || !absent(stderr)) {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: %s", in.Path, strings.TrimSpace(stderr))
	}
	if exit != 0 {
		seen := fmt.Sprintf("%s does not exist", in.Path)
		if in.Present {
			return kit.Failf("%s", seen), nil
		}
		return kit.Observe(seen), nil
	}
	is, values, err := read(stdout)
	if err != nil {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: %s", in.Path, err)
	}
	seen := fmt.Sprintf("%s is a %s with mode %s, owner %s and group %s", in.Path, is.filetype, is.mode, is.owner, is.group)
	if !in.Present {
		return kit.Failf("%s", seen), nil
	}
	if unmet := append(is.unmet(in), compare(named, values)...); len(unmet) > 0 {
		return kit.Failf("%s: %s", seen, strings.Join(unmet, "; ")), nil
	}
	return kit.Observe(seen), nil
}

// absent reports whether stat found nothing at the path. Every other reason, such as a directory that may
// not be read, says nothing about the path.
func absent(stderr string) bool {
	return strings.Contains(stderr, "No such file or directory") || strings.Contains(stderr, "Not a directory")
}

// entry is what stat says about the path itself.
type entry struct{ filetype, mode, owner, group string }

// filetypes are the words of the schema by the type bits of a mode, inode(7).
var filetypes = map[uint64]string{0o100000: "file", 0o040000: "directory", 0o120000: "symlink"}

// read reads the mode in hexadecimal, the owner and the group, each on a line of its own because a name may have
// a space, and returns the lines after them.
func read(output string) (entry, string, error) {
	lines := strings.SplitN(output, "\n", 4)
	if len(lines) != 4 {
		return entry{}, "", fmt.Errorf("stat printed %q", output)
	}
	bits, err := strconv.ParseUint(lines[0], 16, 32)
	if err != nil {
		return entry{}, "", fmt.Errorf("stat printed %q: %w", output, err)
	}
	e := entry{owner: lines[1], group: lines[2]}
	e.mode = fmt.Sprintf("%04o", bits&0o7777)
	e.filetype = filetypes[bits&0o170000]
	if e.filetype == "" {
		e.filetype = "device, socket or pipe"
	}
	return e, lines[3], nil
}

// unmet says which expectations about the path itself do not hold.
func (e entry) unmet(in params.FileCheck) []string {
	var unmet []string
	for _, a := range []struct{ name, seen, want string }{
		{"filetype", e.filetype, string(in.Filetype)},
		{"mode", e.mode, string(in.Mode)},
		{"owner", e.owner, string(in.Owner)},
		{"group_of", e.group, string(in.Group_of)},
	} {
		if a.want != "" && a.want != a.seen {
			unmet = append(unmet, fmt.Sprintf("%s: expected %s", a.name, a.want))
		}
	}
	if in.Link_target.Op != "" && e.filetype != "symlink" {
		unmet = append(unmet, "link_target: expected a symlink")
	}
	return unmet
}

// compare says which of the printed values do not match.
func compare(named []attribute, values string) []string {
	var unmet []string
	for _, a := range named {
		value := values
		if a.name != "content" {
			value, values, _ = strings.Cut(values, "\n")
		}
		if err := matchers.Match(value, a.want); err != nil {
			unmet = append(unmet, fmt.Sprintf("%s: %s", a.name, err))
		}
	}
	return unmet
}
