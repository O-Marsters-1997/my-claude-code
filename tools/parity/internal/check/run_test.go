package check_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/browser"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/check"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
)

func TestRun(t *testing.T) {
	const style = `<style>*{margin:0}</style>`
	const smallBox, plainBox = "position:absolute;top:0;left:0;width:30px;height:20px", "position:absolute;top:50px;left:0;width:80px;height:40px"
	elements := []manifest.Element{
		{Name: "btn", Prototype: ".btn", App: `[data-component="Button"]`},
		{Name: "btn[small]", Prototype: ".btn.btn-sm", App: `[data-component="Button"][data-variant="small"]`, Parent: "btn"},
	}
	appPage := style +
		`<button data-component="Button" data-variant="small" style="` + smallBox + `">Go</button>` +
		`<button data-component="Button" style="` + plainBox + `">Go</button>`
	protoPage := style +
		`<button class="btn" style="` + plainBox + `">Go</button>` +
		`<button class="btn btn-sm" style="` + smallBox + `">Go</button>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, appPage)
	}))
	t.Cleanup(srv.Close)
	root := t.TempDir()
	proto := filepath.Join(root, "design", "prototype")
	if err := os.MkdirAll(proto, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proto, "home.html"), []byte(protoPage), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &browser.Chromium{}
	t.Cleanup(func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	})

	t.Run("repeated selectors in different orders pair by variant", func(t *testing.T) {
		var out strings.Builder
		code, err := check.Run(context.Background(), check.Options{
			Root: root, Pair: "home", Measurer: c, Out: &out,
			Manifest: manifest.Manifest{
				Parity: manifest.Settings{Prototype: "design/prototype", AppURL: srv.URL, Widths: []int{800}},
				Pairs:  []manifest.Pair{{ID: "home", Prototype: "home.html", Elements: elements}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if code != check.ExitPass {
			t.Errorf("Run = %d, want %d:\n%s", code, check.ExitPass, out.String())
		}
	})
}
