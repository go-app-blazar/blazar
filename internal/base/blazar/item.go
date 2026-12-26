package blazar

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/mix"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Item() *blazarItem {
	return &blazarItem{}
}

type blazarItem struct {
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

var _ app.Composer = (*blazarItem)(nil)
var _ app.Mounter = (*blazarItem)(nil)
var _ app.Navigator = (*blazarItem)(nil)

func (c *blazarItem) OnMount(ctx app.Context) {
	if c.ITo != "" {
		activeRoute := router.GetActiveRoute(ctx)
		matchingRoute := router.GetRoute(c.ITo)
		if matchingRoute != nil {
			slog.DebugContext(ctx, "Item: OnMount.", "ITo", c.ITo, "matchingRoute", matchingRoute.Path, "activeRoute", activeRoute.Path)
			c.routeActive = (activeRoute.Path == matchingRoute.Path)
		}
	}
}

func (c *blazarItem) OnNav(ctx app.Context) {
	if c.ITo != "" {
		activeRoute := router.GetActiveRoute(ctx)
		matchingRoute := router.GetRoute(c.ITo)
		if matchingRoute != nil {
			slog.DebugContext(ctx, "Item: OnNav.", "ITo", c.ITo, "matchingRoute", matchingRoute.Path, "activeRoute", activeRoute.Path)
			c.routeActive = (activeRoute.Path == matchingRoute.Path)
		}
	}
}

func (c *blazarItem) Active(active bool) *blazarItem {
	c.IActive = active
	return c
}

func (c *blazarItem) Icon(icon string) *blazarItem {
	c.IIcon = icon
	return c
}

func (c *blazarItem) Label(name string) *blazarItem {
	c.ILabel = name
	return c
}

func (c *blazarItem) To(to string) *blazarItem {
	c.ITo = to
	return c
}

func (c *blazarItem) Value(value string) *blazarItem {
	c.IValue = value
	return c
}

func (c *blazarItem) Render() app.UI {
	element := app.A().
		Class("blazar-item").
		Class(func() string {
			if c.IActive || c.routeActive {
				return "blazar-item--active"
			}
			return ""
		}()).
		Href(c.ITo).
		Body(
			app.If(c.IIcon != "", func() app.UI {
				return app.Span().
					Class("blazar-item__icon").
					Body(
						Icon().Icon(c.IIcon),
					)
			}),
			app.Span().
				Class("blazar-item__name").
				Text(c.ILabel),
		)
	if c.IValue != "" {
		element = element.DataSet("value", c.IValue)
	}

	var finalItem app.UI = element
	finalItem = c.MixHTML.Wrap(finalItem)
	finalItem = c.MixEvents.Wrap(finalItem)

	return finalItem
}
