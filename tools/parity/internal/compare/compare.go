package compare

import (
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
)

type Property string

const (
	PropTop, PropLeft, PropWidth, PropHeight                             Property = "top", "left", "width", "height"
	PropPaddingTop, PropPaddingRight, PropPaddingBottom, PropPaddingLeft Property = "padding-top", "padding-right", "padding-bottom", "padding-left"
	PropMarginTop, PropMarginRight, PropMarginBottom, PropMarginLeft     Property = "margin-top", "margin-right", "margin-bottom", "margin-left"
	PropRowGap, PropColumnGap                                            Property = "row-gap", "column-gap"
	PropFontSize, PropFontWeight, PropLineHeight, PropLetterSpacing      Property = "font-size", "font-weight", "line-height", "letter-spacing"
	PropColor, PropBackground, PropBorderColor                           Property = "color", "background-color", "border-color"
	PropBorderWidth, PropBorderRadius, PropDisplay                       Property = "border-width", "border-radius", "display"
)

const (
	LengthTolerance = 0.5 // px
	ColourTolerance = 1.0 // ΔE in OKLab, on colours the page normalised to oklch()
)

type Node struct {
	Found bool
	Tag   string // lower-case tag name; mapped elements of different tags skip box and display
	Props map[Property]string
}

type Candidate struct {
	Selector string // [data-component=…] on the app side, .<class> on the prototype side
	Text     string // trimmed textContent
}

type Snapshot struct {
	Nodes    map[string]Node // keyed by Element.Name
	Unmapped []Candidate
	Unserved []string // /api URLs the fixture had no entry for
	Text     string   // document.body.innerText: rendered text only
}

type Mismatch struct {
	Element   string
	State     string
	Width     int
	Property  Property
	App       string
	Prototype string
}

type Result struct {
	Mismatches        []Mismatch
	Missing           []string // element names not found on one side or both
	Stale             []manifest.KnownDiff
	UnmappedApp       []string
	UnmappedPrototype []string
	Unserved          []string
	TagGaps           []string // mapped elements whose tags differ, so box and display went uncompared
	TextShare         float64  // Jaccard index of the two pages' word sets; 1 when both are empty
}

const TextShareFloor = 0.5

var boxProps = []Property{PropTop, PropLeft, PropWidth, PropHeight}

func Compare(state string, width int, app, prototype Snapshot, known []manifest.KnownDiff) Result {
	res := Result{
		UnmappedApp:       selectors(app.Unmapped),
		UnmappedPrototype: selectors(prototype.Unmapped),
		Unserved:          slices.Concat(app.Unserved, prototype.Unserved),
		TextShare:         textShare(app.Text, prototype.Text),
	}
	names := map[string]bool{}
	for n := range app.Nodes {
		names[n] = true
	}
	for n := range prototype.Nodes {
		names[n] = true
	}
	used := map[int]bool{}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		a, p := app.Nodes[name], prototype.Nodes[name]
		if !a.Found || !p.Found {
			res.Missing = append(res.Missing, name)
			continue
		}
		sameTag := a.Tag == "" || p.Tag == "" || a.Tag == p.Tag
		if !sameTag {
			res.TagGaps = append(res.TagGaps, name)
		}
		skipBox := !sameTag || a.Props[PropDisplay] == "inline" || p.Props[PropDisplay] == "inline"
		props := map[Property]bool{}
		for k := range a.Props {
			props[k] = true
		}
		for k := range p.Props {
			props[k] = true
		}
		for _, prop := range slices.Sorted(maps.Keys(props)) {
			if skipBox && slices.Contains(boxProps, prop) {
				continue
			}
			if !sameTag && prop == PropDisplay {
				continue
			}
			av, pv := a.Props[prop], p.Props[prop]
			if equal(prop, av, pv) {
				continue
			}
			if i := slices.IndexFunc(known, func(k manifest.KnownDiff) bool {
				return k.Element == name && k.Property == string(prop) && (k.State == "" || k.State == state) && k.App == av && k.Prototype == pv
			}); i >= 0 {
				used[i] = true
				continue
			}
			res.Mismatches = append(res.Mismatches, Mismatch{Element: name, State: state, Width: width, Property: prop, App: av, Prototype: pv})
		}
	}
	for i, k := range known {
		if !used[i] {
			res.Stale = append(res.Stale, k)
		}
	}
	return res
}

func textShare(a, b string) float64 {
	wa, wb := words(a), words(b)
	union := len(wa)
	shared := 0
	for w := range wb {
		if wa[w] {
			shared++
		} else {
			union++
		}
	}
	if union == 0 {
		return 1
	}
	return float64(shared) / float64(union)
}

func words(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		out[w] = true
	}
	return out
}

func selectors(cs []Candidate) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Selector)
	}
	return out
}

func equal(prop Property, a, b string) bool {
	if a == b {
		return true
	}
	switch prop {
	case PropColor, PropBackground, PropBorderColor:
		la, ok1 := parseOKLCH(a)
		lb, ok2 := parseOKLCH(b)
		return ok1 && ok2 && deltaE(la, lb) < ColourTolerance
	}
	fa, ok1 := parseLength(a)
	fb, ok2 := parseLength(b)
	return ok1 && ok2 && math.Abs(fa-fb) <= LengthTolerance
}

func parseLength(s string) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(s), "px"), 64)
	return f, err == nil
}

var oklchRE = regexp.MustCompile(`^oklch\(\s*([\d.]+)(%?)\s+([\d.]+)\s+([\d.]+)(?:deg)?\s*(?:/[^)]*)?\)$`)

type lab struct{ l, a, b float64 }

func parseOKLCH(s string) (lab, bool) {
	m := oklchRE.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return lab{}, false
	}
	var v [3]float64
	for i, g := range []string{m[1], m[3], m[4]} {
		f, err := strconv.ParseFloat(g, 64)
		if err != nil {
			return lab{}, false
		}
		v[i] = f
	}
	if m[2] == "%" {
		v[0] /= 100
	}
	h := v[2] * math.Pi / 180
	return lab{v[0], v[1] * math.Cos(h), v[1] * math.Sin(h)}, true
}

func deltaE(a, b lab) float64 {
	dl, da, db := a.l-b.l, a.a-b.a, a.b-b.b
	return 100 * math.Sqrt(dl*dl+da*da+db*db)
}
