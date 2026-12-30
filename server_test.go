package file

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

// tree is a directory with one path of each kind the verb has to tell apart.
func tree(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	at := func(name string) string { return filepath.Join(dir, name) }
	must(os.WriteFile(at("it's a file; echo"), []byte("one\ntwo\n"), 0o600))
	must(os.WriteFile(at("tool"), nil, 0o600))
	must(os.Chmod(at("tool"), 0o755|os.ModeSetuid))
	must(os.Mkdir(at("dir"), 0o750))
	must(os.Symlink("it's a file; echo", at("link")))
	must(os.Symlink("link", at("chain")))
	must(os.Symlink("gone", at("dangling")))
	must(os.Mkdir(at("closed"), 0o700))
	must(os.WriteFile(at("closed/there"), nil, 0o600))
	must(os.Chmod(at("closed"), 0))
	t.Cleanup(func() { must(os.Chmod(at("closed"), 0o700)) })
	must(os.WriteFile(at("secret"), []byte("x"), 0))
	return dir
}

func TestThePluginSeesWhatAPathIs(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root may read every path, so nothing here can be unreadable")
	}
	dir := tree(t)
	// A socket is none of the types a check can name. Its path is short, because Linux takes 107 bytes.
	short, err := os.MkdirTemp("", "f")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(short) })
	socket, err := net.Listen("unix", short+"/s")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = socket.Close() }()

	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	group, err := user.LookupGroupId(me.Gid)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("one\ntwo\n"))
	digest := hex.EncodeToString(sum[:])
	type check = map[string]any
	equals := func(v any) check { return check{"equals": v} }

	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)
	const file = "it's a file; echo"
	for _, c := range []struct {
		path string
		with check
		want string // "" passes, "error" sees nothing, and any other text is what the failed check says
	}{
		{file, check{}, ""},
		{file, check{"present": false}, "is a file with mode 0600"},
		{"absent", check{}, "does not exist"},
		{"absent", check{"present": false}, ""},
		{file + "/below", check{"present": false}, ""},
		{"dangling", check{"present": false}, "is a symlink"},

		{file, check{"filetype": "file", "mode": "0600", "owner": me.Username, "group_of": group.Name}, ""},
		{file, check{"mode": "0644"}, "mode: expected 0644"},
		{file, check{"owner": "nobody"}, "owner: expected nobody"},
		{file, check{"group_of": "nobody"}, "group_of: expected nobody"},
		{file, check{"filetype": "directory"}, "filetype: expected directory"},
		{"dir", check{"filetype": "directory", "mode": "0750"}, ""},
		{"tool", check{"mode": "0755"}, "with mode 4755"},

		{file, check{"size": equals(8), "sha256": equals(digest), "content": equals("one\ntwo")}, ""},
		{file, check{"content": check{"contains": "one\ntwo"}}, ""},
		{file, check{"size": check{"gt": 8}, "content": check{"contains": "three"}}, `content: expected to contain "three"`},
		{file, check{"size": check{"gt": 8}}, "size: "},
		{file, check{"sha256": equals("0")}, "sha256: "},
		{"tool", check{"size": equals(0), "content": equals("")}, ""},
		{"link", check{"size": equals(8), "sha256": equals(digest), "content": check{"contains": "two"}, "filetype": "symlink"}, ""},

		{"link", check{"link_target": equals(dir + "/" + file), "content": check{"contains": "two"}}, ""},
		{"chain", check{"link_target": equals(dir + "/" + file)}, ""},
		{"dangling", check{"link_target": equals(dir + "/gone")}, ""},
		{"link", check{"link_target": check{"contains": "absent"}}, "link_target: "},
		{file, check{"link_target": equals(dir + "/" + file)}, "link_target: expected a symlink"},

		{"closed/there", check{}, "error"},
		{"closed/there", check{"present": false}, "error"},
		{"secret", check{"filetype": "file"}, ""},
		{"secret", check{"content": check{"not": check{"contains": "y"}}}, "error"},
		{"secret", check{"sha256": check{"not": equals("0")}}, "error"},
		{"dangling", check{"content": check{"not": check{"contains": "y"}}}, "error"},
		{"dangling", check{"size": check{"ge": 0}}, "error"},
		{"dir", check{"content": check{"not": check{"contains": "y"}}}, "error"},
	} {
		input := check{"path": dir + "/" + c.path, "present": true}
		for k, v := range c.with {
			input[k] = v
		}
		seen, failed := plugintest.Check(t.Context(), t, plugin, "file", input, check{"run_as": "daemon"})
		switch {
		case c.want == "error":
			if !strings.HasPrefix(failed, "unavailable: "+dir+"/"+c.path) {
				t.Errorf("%s %v: observed %+v, error %q; want an error with the path", c.path, c.with, seen, failed)
			}
		case failed != "" || (seen.ExitStatus == 0) != (c.want == "") || !strings.Contains(seen.Stdout+seen.Stderr, c.want):
			t.Errorf("%s %v: observed %+v, error %q; want %q", c.path, c.with, seen, failed, c.want)
		}
		if asked := venue.Asked(); len(asked) != 1 || asked[0].Run_as != "daemon" || asked[0].Identity != "" {
			t.Errorf("the venue was asked for %+v, want one command as daemon in the check's own venue", asked)
		}
	}
	// A check that omits `present` expects the path to exist: the schema's default is true.
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "file", check{"path": dir + "/" + file}, nil); failed != "" || seen.ExitStatus != 0 || !strings.Contains(seen.Stdout+seen.Stderr, "is a file with mode 0600") {
		t.Errorf("present omitted: observed %+v, error %q", seen, failed)
	}
	seen, failed := plugintest.Check(t.Context(), t, plugin, "file", check{"path": short + "/s", "present": true, "filetype": "file"}, nil)
	if failed != "" || !strings.Contains(seen.Stderr, "is a device, socket or pipe") {
		t.Errorf("a socket: observed %+v, error %q", seen, failed)
	}
}

func TestThePluginRefusesWhatHasNoResult(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve exec"))
	absent := map[string]any{"path": "/charly-absent", "present": false}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "file", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("without exec: observed %+v, error %q", seen, failed)
	}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "port", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}
	absent["mode"] = "0644"
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "file", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("an absent path with a mode: observed %+v, error %q", seen, failed)
	}
}

// stat gives its reasons in the language of the venue, and the verb reads them in one.
func TestAnAbsentPathIsAbsentInEveryLanguage(t *testing.T) {
	stat, err := exec.LookPath("stat")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	translated := "#!/bin/sh\n[ \"$LC_ALL\" = C ] && exec " + stat + " \"$@\"\necho 'stat: Datei oder Verzeichnis nicht gefunden' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "stat"), []byte(translated), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	absent := map[string]any{"path": bin + "/absent", "present": false}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "file", absent, nil); failed != "" || seen.ExitStatus != 0 {
		t.Errorf("observed %+v, error %q", seen, failed)
	}
}

// a stat line the verb cannot read is an error, never a value.
func TestStatOutputThatIsNotReadIsAnError(t *testing.T) {
	for _, output := range []string{"", "81a4\nroot\nroot", "zz\nroot\nroot\n"} {
		if e, _, err := read(output); err == nil {
			t.Errorf("%q is read as %+v", output, e)
		}
	}
	bin := t.TempDir()
	malformed := "#!/bin/sh\nprintf 'zz\\nroot\\nroot\\n'\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "stat"), []byte(malformed), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	seen, failed := plugintest.Check(t.Context(), t, plugin, "file", map[string]any{"path": "/a"}, nil)
	if !strings.HasPrefix(failed, "unavailable: /a: ") || seen.ExitStatus != 0 {
		t.Errorf("malformed stat output: observed %+v, error %q; want an unavailable error", seen, failed)
	}
}
