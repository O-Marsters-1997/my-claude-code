package browser

import (
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/fixture"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
)

type Target struct {
	URL       string // app URL + route + query, or file:// prototype page + query
	Width     int
	Fixture   fixture.Fixture // nil for the prototype side
	Steps     []manifest.Step
	Selectors map[string]string // Element.Name → selector for this side
	App       bool              // true: unmapped = data-component values; false: prototype classes
}
