package commands_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/commands"
)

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
	app := &cli.Command{Name: "parity", Commands: commands.Router(), Writer: &out}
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
			app := &cli.Command{Name: "parity", Commands: commands.Router(), ExitErrHandler: func(_ context.Context, _ *cli.Command, err error) {
				if ec, ok := err.(cli.ExitCoder); ok {
					code = ec.ExitCode()
				}
			}}
			_ = app.Run(context.Background(), []string{"parity", "tokens", "--root", root})
			if code != tt.wantCode {
				t.Errorf("tokens exit = %d, want %d", code, tt.wantCode)
			}
		})
>	}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name, manifest string
		wantCode       int
	}{
		{"ok", "[[pair]]\nid='a'\nfixture='echo {}'\n", 0},
		{"bad manifest", "[[pair]]\nid='a'\n[[pair]]\nid='a'\n", 2},
		{"failing fixture", "[[pair]]\nid='a'\nfixture='exit 1'\n", 2},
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
			app := &cli.Command{Name: "parity", Commands: commands.Router(), ExitErrHandler: func(_ context.Context, _ *cli.Command, err error) {
				if ec, ok := err.(cli.ExitCoder); ok {
					code = ec.ExitCode()
				}
			}}
			_ = app.Run(context.Background(), []string{"parity", "check", "--root", root})
			if code != tt.wantCode {
				t.Errorf("check exit = %d, want %d", code, tt.wantCode)
			}
		})
	}
}
