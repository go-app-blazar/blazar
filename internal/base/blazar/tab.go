package blazar

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/mix"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Tab() *blazarTab {
	return &blazarTab{}
}

type blazarTab struct {
	app.Compo
	mix.MixEvents
	mix.MixHTML

	IActive bool
	IIcon   string
	ILabel  string
	ITo     string
	IValue  string

	routeActive bool
}

var _ app.Composer = (*blazarTab)(nil)
var _ app.Mounter = (*blazarTab)(nil)
var _ app.Navigator = (*blazarTab)(nil)

func (c *blazarTab) OnMount(ctx app.Context) {
	if c.ITo != "" {
		activeRoute := router.GetActiveRoute(ctx)
		matchingRoute := router.GetRoute(c.ITo)
		if matchingRoute != nil {
			slog.DebugContext(ctx, "Tab: OnMount.", "ITo", c.ITo, "matchingRoute", matchingRoute.Path, "activeRoute", activeRoute.Path, "match", activeRoute.Path == matchingRoute.Path)
			c.routeActive = (activeRoute.Path == matchingRoute.Path)
		}
	}
}

func (c *blazarTab) OnNav(ctx app.Context) {
	if c.ITo != "" {
		activeRoute := router.GetActiveRoute(ctx)
		matchingRoute := router.GetRoute(c.ITo)
		if matchingRoute != nil {
			slog.DebugContext(ctx, "Tab: OnNav.", "ITo", c.ITo, "matchingRoute", matchingRoute.Path, "activeRoute", activeRoute.Path, "match", activeRoute.Path == matchingRoute.Path)
			c.routeActive = (activeRoute.Path == matchingRoute.Path)
		}
	}
}

func (c *blazarTab) Active(active bool) *blazarTab {
	c.IActive = active
	return c
}

func (c *blazarTab) Icon(icon string) *blazarTab {
	c.IIcon = icon
	return c
}

func (c *blazarTab) Label(name string) *blazarTab {
	c.ILabel = name
	return c
}

func (c *blazarTab) To(to string) *blazarTab {
	c.ITo = to
	return c
}

func (c *blazarTab) Value(value string) *blazarTab {
	c.IValue = value
	return c
}

func (c *blazarTab) Render() app.UI {
	var finalTab app.UI
	finalTab = app.A().
		Class("blazar-tab").
		Class(func() string {
			if c.IActive || c.routeActive {
				return "blazar-tab--active"
			}
			return ""
		}()).
		DataSet("tab-value", c.IValue).
		Href(c.ITo).
		Body(
			app.If(c.IIcon != "", func() app.UI {
				return app.Span().
					Class("blazar-tab__icon").
					Body(
						Icon().Icon(c.IIcon),
					)
			}),
			app.Span().
				Class("blazar-tab__name").
				Text(c.ILabel),
		)

	finalTab = c.MixHTML.Wrap(finalTab)
	finalTab = c.MixEvents.Wrap(finalTab)

	return finalTab
}
