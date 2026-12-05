package browser

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/playwright-community/playwright-go"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/compare"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/fixture"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
)

type Target struct {
	URL       string // app URL + route + query, or file:// prototype page + query
	Width     int
	Fixture   fixture.Fixture // nil for the prototype side
	Steps     []manifest.Step
	Selectors map[string]string // Element.Name → selector for this side
	App       bool              // true: unmapped = data-component elements; false: classed prototype elements
}

//go:embed measure.js
var measureJS string

const viewportHeight = 900

var measuredProps = []compare.Property{
	compare.PropTop, compare.PropLeft, compare.PropWidth, compare.PropHeight,
	compare.PropPaddingTop, compare.PropPaddingRight, compare.PropPaddingBottom, compare.PropPaddingLeft,
	compare.PropMarginTop, compare.PropMarginRight, compare.PropMarginBottom, compare.PropMarginLeft,
	compare.PropRowGap, compare.PropColumnGap,
	compare.PropFontSize, compare.PropFontWeight, compare.PropLineHeight, compare.PropLetterSpacing,
	compare.PropColor, compare.PropBackground, compare.PropBorderColor,
	compare.PropBorderWidth, compare.PropBorderRadius, compare.PropDisplay,
}

// Chromium measures pages in a headless Chromium it starts on first use. Call Close when done.
type Chromium struct {
	mu      sync.Mutex
	pw      *playwright.Playwright
	browser playwright.Browser
}

func (c *Chromium) launch() (playwright.Browser, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.browser != nil {
		return c.browser, nil
	}
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("start playwright (run ./setup.sh to install Chromium): %w", err)
	}
	b, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Args: []string{"--allow-file-access-from-files"},
	})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("launch chromium (run ./setup.sh to install it): %w", err), pw.Stop())
	}
	c.pw, c.browser = pw, b
	return b, nil
}

func (c *Chromium) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.browser == nil {
		return nil
	}
	err := errors.Join(c.browser.Close(), c.pw.Stop())
	c.browser, c.pw = nil, nil
	return err
}

func (c *Chromium) Measure(ctx context.Context, t Target) (compare.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return compare.Snapshot{}, err
	}
	b, err := c.launch()
	if err != nil {
		return compare.Snapshot{}, err
	}
	bc, err := b.NewContext(playwright.BrowserNewContextOptions{
		Viewport: &playwright.Size{Width: t.Width, Height: viewportHeight},
	})
	if err != nil {
		return compare.Snapshot{}, fmt.Errorf("open browser context: %w", err)
	}
	snap, err := measure(bc, t)
	return snap, errors.Join(err, bc.Close())
}

func measure(bc playwright.BrowserContext, t Target) (compare.Snapshot, error) {
	var snap compare.Snapshot
	var sv *served
	if t.App {
		var err error
		if sv, err = intercept(bc, t); err != nil {
			return snap, err
		}
	}
	page, err := bc.NewPage()
	if err != nil {
		return snap, fmt.Errorf("open page: %w", err)
	}
	if _, err := page.Goto(t.URL, playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateNetworkidle}); err != nil {
		return snap, fmt.Errorf("load %s: %w", t.URL, err)
	}
	for _, s := range t.Steps {
		if err := runStep(page, s); err != nil {
			return snap, err
		}
	}
	args, err := json.Marshal(map[string]any{"selectors": t.Selectors, "props": measuredProps, "app": t.App})
	if err != nil {
		return snap, fmt.Errorf("encode measurement args: %w", err)
	}
	raw, err := page.Evaluate(measureJS, string(args))
	if err != nil {
		return snap, fmt.Errorf("measure %s: %w", t.URL, err)
	}
	var out struct {
		Nodes map[string]struct {
			Found bool
			Props map[compare.Property]string
		}
		Unmapped []compare.Candidate
	}
	if err := json.Unmarshal([]byte(raw.(string)), &out); err != nil {
		return snap, fmt.Errorf("parse measurement of %s: %w", t.URL, err)
	}
	snap.Nodes = make(map[string]compare.Node, len(out.Nodes))
	for name, n := range out.Nodes {
		snap.Nodes[name] = compare.Node{Found: n.Found, Props: n.Props}
	}
	snap.Unmapped = out.Unmapped
	if sv != nil {
		snap.Unserved = sv.unserved()
		return snap, sv.err()
	}
	return snap, nil
}

func runStep(page playwright.Page, s manifest.Step) error {
	var err error
	switch s.Kind {
	case manifest.StepClick:
		err = page.Locator(s.Selector).First().Click()
	case manifest.StepHover:
		err = page.Locator(s.Selector).First().Hover()
	case manifest.StepLocalStorage:
		if _, err = page.Evaluate("([k, v]) => localStorage.setItem(k, v)", []any{s.Key, s.Value}); err == nil {
			_, err = page.Reload(playwright.PageReloadOptions{WaitUntil: playwright.WaitUntilStateNetworkidle})
		}
	default:
		return fmt.Errorf("unknown step kind %q", s.Kind)
	}
	if err != nil {
		return fmt.Errorf("step %s %q: %w", s.Kind, s.Selector+s.Key, err)
	}
	return nil
}

type served struct {
	mu   sync.Mutex
	miss map[string]bool
	errs []error
}

func (s *served) unserved() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(func(yield func(string) bool) {
		for u := range s.miss {
			if !yield(u) {
				return
			}
		}
	})
}

func (s *served) err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return errors.Join(s.errs...)
}

func intercept(bc playwright.BrowserContext, t Target) (*served, error) {
	s := &served{miss: map[string]bool{}}
	page, err := url.Parse(t.URL)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", t.URL, err)
	}
	err = bc.Route("**/*", func(r playwright.Route) {
		u, err := url.Parse(r.Request().URL())
		switch {
		case err != nil || u.Host != page.Host:
			err = r.Continue()
		case u.Path == "/stream":
			err = r.Abort()
		case strings.HasPrefix(u.Path, "/api/"):
			key := u.RequestURI()
			body, ok := t.Fixture[key]
			if !ok {
				s.mu.Lock()
				s.miss[key] = true
				s.mu.Unlock()
				err = r.Fulfill(playwright.RouteFulfillOptions{Status: playwright.Int(404)})
				break
			}
			err = r.Fulfill(playwright.RouteFulfillOptions{Status: playwright.Int(200), ContentType: playwright.String("application/json"), Body: []byte(body)})
		default:
			err = r.Continue()
		}
		if err != nil {
			s.mu.Lock()
			s.errs = append(s.errs, err)
			s.mu.Unlock()
		}
	})
	if err != nil {
		return nil, fmt.Errorf("intercept requests: %w", err)
	}
	return s, nil
}
