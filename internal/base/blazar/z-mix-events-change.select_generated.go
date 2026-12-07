package blazar

import (
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// OnChange invokes the specified handler when the element changes.
//
// This uses the `htmlevent` package to simplify the event handling.
func (c *blazarSelect) OnChange(function func(ctx app.Context, e htmlevent.Event)) *blazarSelect {
	c.MixOnChange(function)
	return c
}
