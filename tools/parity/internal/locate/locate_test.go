package locate_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/locate"
)

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func lines(locs []locate.Location, root string) []string {
	var out []string
	for _, l := range locs {
		rel, _ := filepath.Rel(root, l.File)
		out = append(out, rel+":"+itoa(l.Line))
	}
	return out
}

func itoa(n int) string { return string(rune('0' + n)) }

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]int{}
	for _, s := range a {
		m[s]++
	}
	for _, s := range b {
		m[s]--
	}
	for _, v := range m {
		if v != 0 {
			return false
		}
	}
	return true
}

func TestApp(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"a.tsx":              "x\n<div data-component=\"card\">\n",
		"b/c.tsx":            "<i data-component=\"card\"/>\n<i data-component=\"card-big\"/>\n<b data-component=\"card\"/>\n",
		"node_modules/n.tsx": "<i data-component=\"card\"/>\n",
		"dist/d.js":          "data-component=\"card\"\n",
		".git/g":             "data-component=\"card\"\n",
		"only.tsx":           "data-component=\"solo\"\n",
	})
	tests := []struct {
		name, component string
		want            []string
	}{
		{"zero", "missing", nil},
		{"one", "solo", []string{"only.tsx:1"}},
		{"several", "card", []string{"a.tsx:2", "b/c.tsx:1", "b/c.tsx:3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := locate.App(root, tt.component)
			if err != nil {
				t.Fatal(err)
			}
			if g := lines(got, root); !equal(g, tt.want) {
				t.Errorf("App(%q) = %v, want %v", tt.component, g, tt.want)
			}
		})
	}
}

func TestPrototype(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"s.css":   ".card {\n  color: red;\n}\n.card-big {\n}\n.wrap .card:hover,\n.other {\n}\n.card.on {\n}\n",
		"t/u.css": ".solo {\n}\n",
		"t/v.txt": ".solo {\n",
	})
	tests := []struct {
		name, class string
		want        []string
	}{
		{"zero", "missing", nil},
		{"one", "solo", []string{"t/u.css:1"}},
		{"several", "card", []string{"s.css:1", "s.css:6", "s.css:9"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := locate.Prototype(dir, tt.class)
			if err != nil {
				t.Fatal(err)
			}
			if g := lines(got, dir); !equal(g, tt.want) {
				t.Errorf("Prototype(%q) = %v, want %v", tt.class, g, tt.want)
			}
		})
	}
}
