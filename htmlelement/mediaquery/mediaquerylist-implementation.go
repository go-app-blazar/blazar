package mediaquery

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/htmlelement"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

var debugMediaQueryList = false

// MediaQueryListImplementation is a wrapper around the matchMedia API.
// This is used to watch for changes in a given media query.
type MediaQueryListImplementation struct {
	htmlelement.EventTargetImplementation
}

var _ MediaQueryList = (*MediaQueryListImplementation)(nil)
var _ app.Wrapper = (*MediaQueryListImplementation)(nil)

// New creates a new mediaQueryList instance.
//
// The ctx given is the context of the component that is using this mediaQueryList.
func NewMediaQueryList(mediaQuery string) MediaQueryList {
	if debugMediaQueryList {
		slog.DebugContext(context.TODO(), "NewMediaQueryList: New", "mediaQuery", mediaQuery)
	}

	m := &MediaQueryListImplementation{
		EventTargetImplementation: *htmlelement.NewEventTargetImplementation(app.Window().Call("matchMedia", mediaQuery)),
	}
	return m
}

func (m *MediaQueryListImplementation) Matches() bool {
	return m.JSValue().Get("matches").Bool()
}

func (m *MediaQueryListImplementation) Media() string {
	return m.JSValue().Get("media").String()
}
