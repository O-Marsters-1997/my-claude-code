package manifest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
)

func write(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "design"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "design", "manifest.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLoad(t *testing.T) {
	m, err := manifest.Load(write(t, `
[[pair]]
id = "home"
[[pair.element]]
name = "rail"
[[pair.known]]
element = "rail"
`))
	if err != nil {
		t.Fatal(err)
	}
	want := manifest.Settings{Prototype: "design/prototype", Ref: "design/prototype-ref", Widths: []int{1440, 390}}
	if diff := cmp.Diff(want, m.Parity); diff != "" {
		t.Errorf("Load settings (-want +got):\n%s", diff)
	}
}

func TestLoad_errors(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"duplicate pair", "[[pair]]\nid='a'\n[[pair]]\nid='a'\n", `pair "a"`},
		{"duplicate element", "[[pair]]\nid='a'\n[[pair.element]]\nname='x'\n[[pair.element]]\nname='x'\n", `pair "a"`},
		{"unknown step", "[[pair]]\nid='a'\n[[pair.state]]\nname='s'\n[[pair.state.app.steps]]\nkind='tap'\n", `pair "a"`},
		{"bad required", "[parity]\nrequired=['btn']\n", `parity.required: "btn"`},
		{"compound required", "[parity]\nrequired=['.a.b']\n", `parity.required: ".a.b"`},
		{"empty required", "[parity]\nrequired=['']\n", `parity.required: ""`},
		{"unknown known element", "[[pair]]\nid='a'\n[[pair.known]]\nelement='ghost'\n", `pair "a"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := manifest.Load(write(t, tt.body))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Load error = %v, want it to name %s", err, tt.want)
			}
		})
	}
	t.Run("missing file", func(t *testing.T) {
		if _, err := manifest.Load(t.TempDir()); err == nil {
			t.Error("Load of missing file succeeded")
		}
	})
}

func TestLoad_required(t *testing.T) {
	m, err := manifest.Load(write(t, "[parity]\nrequired=['.btn','.kpi-card']\n"))
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{".btn", ".kpi-card"}, m.Parity.Required); diff != "" {
		t.Errorf("Required (-want +got):\n%s", diff)
	}
}
