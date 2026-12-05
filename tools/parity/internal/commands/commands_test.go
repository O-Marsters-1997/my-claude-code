package commands_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/browser"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/commands"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/compare"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
)

type fakeMeasurer struct {
	snaps map[bool]compare.Snapshot
	calls []browser.Target
}

func (f *fakeMeasurer) Measure(_ context.Context, t browser.Target) (compare.Snapshot, error) {
	f.calls = append(f.calls, t)
	return f.snaps[t.App], nil
}

func node(display, padding string) compare.Node {
	return compare.Node{Found: true, Props: map[compare.Property]string{compare.PropDisplay: display, compare.PropPaddingTop: padding}}
}

func writeRepo(t *testing.T, manifestBody string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"design/manifest.toml":       manifestBody,
		"design/prototype/rail.css":  ".rail-item {\n  padding: 4px;\n}\n",
		"app/rail.tsx":               "<div data-component=\"RailItem\">\n",
		"design/prototype/rail.html": "",
	}
	for name, body := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func run(t *testing.T, m *fakeMeasurer, args ...string) (code int, out string) {
	t.Helper()
	var buf bytes.Buffer
	app := &cli.Command{Name: "parity", Writer: &buf, Commands: commands.Router(m), ExitErrHandler: func(_ context.Context, _ *cli.Command, err error) {
		var ec cli.ExitCoder
		if errors.As(err, &ec) {
			code = ec.ExitCode()
		}
	}}
	_ = app.Run(context.Background(), append([]string{"parity", "check"}, args...))
	return code, buf.String()
}

func TestDirection(t *testing.T) {
	root := t.TempDir()
	proto := filepath.Join(root, "design", "prototype")
	for path, body := range map[string]string{
		filepath.Join(proto, "a.html"):                 "<p>\n",
		filepath.Join(root, "design", "manifest.toml"): "[[pair]]\nid='a'\nprototype='a.html'\n",
		filepath.Join(root, ".gitignore"):              "design/prototype/\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(dir string, args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(proto, "init", "-q")
	git(proto, "add", ".")
	git(proto, "commit", "-qm", "p")
	sha := git(proto, "rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(root, "design", "prototype-ref"), []byte(sha), 0o644); err != nil {
		t.Fatal(err)
	}
	git(root, "init", "-q")
	git(root, "add", ".")
	git(root, "commit", "-qm", "a")

	var out bytes.Buffer
	app := &cli.Command{Name: "parity", Commands: commands.Router(nil), Writer: &out}
	if err := app.Run(context.Background(), []string{"parity", "direction", "--root", root}); err != nil {
		t.Fatal(err)
	}
	if want := "a\tin-sync\tapp: \tprototype: \n"; out.String() != want {
		t.Errorf("direction output = %q, want %q", out.String(), want)
	}
}

func TestTokens(t *testing.T) {
	tests := []struct {
		name, manifest string
		wantCode       int
	}{
		{"ok", "[parity]\ntokens_command=\"echo ':root{--a:1}'\"\n", 0},
		{"unset command", "[parity]\n", 2},
		{"failing command", "[parity]\ntokens_command='exit 1'\n", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, "design"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "design", "manifest.toml"), []byte(tt.manifest), 0o644); err != nil {
				t.Fatal(err)
			}
			code := 0
			app := &cli.Command{Name: "parity", Commands: commands.Router(nil), ExitErrHandler: func(_ context.Context, _ *cli.Command, err error) {
				if ec, ok := err.(cli.ExitCoder); ok {
					code = ec.ExitCode()
				}
			}}
			_ = app.Run(context.Background(), []string{"parity", "tokens", "--root", root})
			if code != tt.wantCode {
				t.Errorf("tokens exit = %d, want %d", code, tt.wantCode)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)
	manifestFor := func(appURL, extra string) string {
		return "[parity]\napp_url='" + appURL + "'\nwidths=[1440,390]\n[[pair]]\nid='rail'\nroute='/r'\nprototype='rail.html'\nfixture='echo {}'\n" +
			"[[pair.element]]\nname='item'\nprototype='.rail-item'\napp='[data-component=\"RailItem\"]'\n" + extra
	}
	matching := map[bool]compare.Snapshot{
		true:  {Nodes: map[string]compare.Node{"item": node("flex", "4px")}},
		false: {Nodes: map[string]compare.Node{"item": node("flex", "4px")}},
	}
	differing := map[bool]compare.Snapshot{
		true:  {Nodes: map[string]compare.Node{"item": node("flex", "8px")}},
		false: {Nodes: map[string]compare.Node{"item": node("flex", "4px")}},
	}
	missing := map[bool]compare.Snapshot{
		true:  {Nodes: map[string]compare.Node{"item": node("flex", "4px")}},
		false: {Nodes: map[string]compare.Node{"item": {}}},
	}
	unmapped := map[bool]compare.Snapshot{
		true:  {Nodes: matching[true].Nodes, Unmapped: []compare.Candidate{{Selector: "Extra"}}},
		false: matching[false],
	}
	line := "item [default@1440] padding-top app 8px, prototype 4px (design/prototype/rail.css:1 | app/rail.tsx:1, design/manifest.toml:12)\n"
	tests := []struct {
		name     string
		manifest string
		snaps    map[bool]compare.Snapshot
		args     []string
		wantCode int
		wantOut  string
		wantRuns int
	}{
		{"pass", manifestFor(srv.URL, ""), matching, nil, 0, "", 4},
		{"mismatch with locations", manifestFor(srv.URL, ""), differing, []string{"--width", "1440"}, 1, line, 2},
		{"missing element fails", manifestFor(srv.URL, ""), missing, []string{"--width", "390"}, 1, "missing item [default@390]\n", 2},
		{"unmapped warns only", manifestFor(srv.URL, ""), unmapped, []string{"--width", "390"}, 0, "unmapped app Extra\n", 2},
		{"state width and pair filter", manifestFor(srv.URL, "[[pair.state]]\nname='open'\nwidth=390\n"), matching, []string{"--pair", "rail"}, 0, "", 6},
		{"unknown pair", manifestFor(srv.URL, ""), matching, []string{"--pair", "nope"}, 2, "", 0},
		{"dead app", manifestFor("http://127.0.0.1:1", ""), matching, nil, 2, "", 0},
		{"bad manifest", "[[pair]]\nid='a'\n[[pair]]\nid='a'\n", matching, nil, 2, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeRepo(t, tt.manifest)
			m := &fakeMeasurer{snaps: tt.snaps}
			code, out := run(t, m, append([]string{"--root", root}, tt.args...)...)
			if code != tt.wantCode {
				t.Errorf("exit = %d, want %d", code, tt.wantCode)
			}
			if diff := cmp.Diff(tt.wantOut, strings.ReplaceAll(out, root+"/", "")); diff != "" {
				t.Errorf("output (-want +got):\n%s", diff)
			}
			if len(m.calls) != tt.wantRuns {
				t.Errorf("measure calls = %d, want %d", len(m.calls), tt.wantRuns)
			}
		})
	}
}

func TestMap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)
	base := "[parity]\napp_url='" + srv.URL + "'\n[[pair]]\nid='rail'\nroute='/r'\nprototype='rail.html'\n"
	root := writeRepo(t, base)
	m := &fakeMeasurer{snaps: map[bool]compare.Snapshot{
		true:  {Unmapped: []compare.Candidate{{Selector: `[data-component="RailItem"]`, Text: "Home"}, {Selector: `[data-component="Dup"]`, Text: "x"}}},
		false: {Unmapped: []compare.Candidate{{Selector: ".rail-item", Text: "Home"}, {Selector: ".a", Text: "x"}, {Selector: ".b", Text: "x"}}},
	}}
	var out bytes.Buffer
	app := &cli.Command{Name: "parity", Writer: &out, Commands: commands.Router(m)}
	if err := app.Run(context.Background(), []string{"parity", "map", "--root", root, "--pair", "rail"}); err != nil {
		t.Fatal(err)
	}
	if len(m.calls) != 2 || m.calls[0].Width != 1440 {
		t.Fatalf("measured %d targets, want 2 with first width 1440", len(m.calls))
	}
	if err := os.WriteFile(filepath.Join(root, "design", "manifest.toml"), []byte(base+out.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	mf, err := manifest.Load(root)
	if err != nil {
		t.Fatalf("manifest.Load after pasting output %q: %v", out.String(), err)
	}
	want := []manifest.Element{{Name: "RailItem", Prototype: ".rail-item", App: `[data-component="RailItem"]`}}
	if diff := cmp.Diff(want, mf.Pairs[0].Elements); diff != "" {
		t.Errorf("elements (-want +got):\n%s", diff)
	}
}
