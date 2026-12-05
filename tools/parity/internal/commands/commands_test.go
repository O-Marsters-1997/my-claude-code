package commands_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/commands"
)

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
	}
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
