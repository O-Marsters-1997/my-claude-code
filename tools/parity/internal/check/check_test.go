package check

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/browser"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
)

var btnElements = []manifest.Element{
	{Name: "btn", Prototype: ".btn", App: `[data-component="Button"]`},
	{Name: "btn[small]", Prototype: ".btn.btn-sm", App: `[data-component="Button"][data-variant="small"]`, Parent: "btn"},
}

func TestSelectors_baseExcludesVariants(t *testing.T) {
	app, proto := selectors(btnElements)
	wantApp := map[string]string{
		"btn":        `[data-component="Button"]:not([data-variant="small"])`,
		"btn[small]": `[data-component="Button"][data-variant="small"]`,
	}
	wantProto := map[string]string{"btn": ".btn:not(.btn-sm)", "btn[small]": ".btn.btn-sm"}
	if diff := cmp.Diff(wantApp, app); diff != "" {
		t.Errorf("app (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantProto, proto); diff != "" {
		t.Errorf("prototype (-want +got):\n%s", diff)
	}
}

func TestRun_repeatedSelectorsPairByVariantNotOrder(t *testing.T) {
	const style = `<style>*{margin:0}</style>`
	const smallBox, plainBox = "position:absolute;top:0;left:0;width:30px;height:20px", "position:absolute;top:50px;left:0;width:80px;height:40px"
	small := `<button data-component="Button" data-variant="small" style="` + smallBox + `">Go</button>`
	plain := `<button data-component="Button" style="` + plainBox + `">Go</button>`
	smallP := `<button class="btn btn-sm" style="` + smallBox + `">Go</button>`
	plainP := `<button class="btn" style="` + plainBox + `">Go</button>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, style+small+plain)
	}))
	t.Cleanup(srv.Close)
	root := t.TempDir()
	proto := filepath.Join(root, "design", "prototype")
	if err := os.MkdirAll(proto, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proto, "home.html"), []byte(style+plainP+smallP), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &browser.Chromium{}
	t.Cleanup(func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	})
	var out strings.Builder
	code, err := Run(context.Background(), Options{
		Root: root, Pair: "home", Measurer: c, Out: &out,
		Manifest: manifest.Manifest{
			Parity: manifest.Settings{Prototype: "design/prototype", AppURL: srv.URL, Widths: []int{800}},
			Pairs:  []manifest.Pair{{ID: "home", Prototype: "home.html", Elements: btnElements}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if code != ExitPass {
		t.Errorf("Run = %d, want %d:\n%s", code, ExitPass, out.String())
	}
}
