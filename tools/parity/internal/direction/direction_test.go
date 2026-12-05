package direction_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/direction"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

type repos struct{ root, proto string }

func setup(t *testing.T) repos {
	t.Helper()
	root := t.TempDir()
	proto := filepath.Join(root, "proto")
	write(t, filepath.Join(proto, "card.html"), "<p>\n")
	write(t, filepath.Join(proto, "style.css"), ".card {\n}\n")
	git(t, proto, "init", "-q")
	git(t, proto, "add", ".")
	git(t, proto, "commit", "-qm", "p")
	sha := git(t, proto, "rev-parse", "HEAD")

	write(t, filepath.Join(root, "src", "card.tsx"), "<div data-component=\"card\">\n")
	write(t, filepath.Join(root, "ref"), sha+"\n")
	write(t, filepath.Join(root, ".gitignore"), "proto/\n")
	git(t, root, "init", "-q")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "a")
	return repos{root, proto}
}

func testManifest() manifest.Manifest {
	return manifest.Manifest{
		Parity: manifest.Settings{Prototype: "proto", Ref: "ref"},
		Pairs: []manifest.Pair{{
			ID: "card", Prototype: "card.html?x=1",
			Elements: []manifest.Element{{Name: "c", App: "card", Prototype: "card"}},
		}},
	}
}

func TestPairs(t *testing.T) {
	tests := []struct {
		name          string
		touchApp      bool
		touchProto    string
		want          direction.Status
		wantApp       []string
		wantPrototype []string
	}{
		{"in sync", false, "", direction.StatusInSync, nil, nil},
		{"app behind", false, "style.css", direction.StatusAppBehind, nil, []string{"style.css"}},
		{"prototype behind", true, "", direction.StatusPrototypeBehind, []string{"src/card.tsx"}, nil},
		{"both", true, "card.html", direction.StatusBoth, []string{"src/card.tsx"}, []string{"card.html"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setup(t)
			if tt.touchApp {
				write(t, filepath.Join(r.root, "src", "card.tsx"), "<div data-component=\"card\">\nmore\n")
			}
			if tt.touchProto != "" {
				write(t, filepath.Join(r.proto, tt.touchProto), "changed\n.card {\n")
				git(t, r.proto, "add", ".")
				git(t, r.proto, "commit", "-qm", "later")
			}
			got, err := direction.Pairs(context.Background(), r.root, testManifest())
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Pair != "card" || got[0].Status != tt.want ||
				!slices.Equal(got[0].AppFiles, tt.wantApp) || !slices.Equal(got[0].PrototypeFiles, tt.wantPrototype) {
				t.Errorf("Pairs = %+v, want status %s app %v prototype %v", got, tt.want, tt.wantApp, tt.wantPrototype)
			}
		})
	}
}

func TestPairsUncommittedPrototype(t *testing.T) {
	r := setup(t)
	write(t, filepath.Join(r.proto, "style.css"), ".card {\n  x: y;\n}\n")
	got, err := direction.Pairs(context.Background(), r.root, testManifest())
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Status != direction.StatusAppBehind {
		t.Errorf("status = %s, want app-behind", got[0].Status)
	}
}

func TestPairsBadRef(t *testing.T) {
	tests := []struct {
		name string
		body string // empty removes the file
	}{
		{"missing", ""},
		{"malformed", "not a sha"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setup(t)
			refPath := filepath.Join(r.root, "ref")
			if tt.body == "" {
				if err := os.Remove(refPath); err != nil {
					t.Fatal(err)
				}
			} else {
				write(t, refPath, tt.body)
			}
			_, err := direction.Pairs(context.Background(), r.root, testManifest())
			if err == nil || !strings.Contains(err.Error(), refPath) {
				t.Errorf("Pairs() error = %v, want error naming %s", err, refPath)
			}
		})
	}
}
