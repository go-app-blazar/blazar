package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type blazarBreadcrumbBar struct {
	app.Compo
	mix.MixHTML
	mix.MixObserver

	IBreadcrumbs []BreadcrumbItem
}

func BreadcrumbBar() *blazarBreadcrumbBar {
	return &blazarBreadcrumbBar{}
}

// BreadcrumbItem is a struct that represents a tab item in the tab bar.
type BreadcrumbItem struct {
	Icon  string
	Label string
	To    string
}

func (c *blazarBreadcrumbBar) Breadcrumbs(breadcrumbs ...BreadcrumbItem) *blazarBreadcrumbBar {
	c.IBreadcrumbs = breadcrumbs
	return c
}

func (c *blazarBreadcrumbBar) Render() app.UI {
	if debugBreadcrumbBar {
		slog.DebugContext(context.TODO(), "BreadcrumbBar: Render")
	}

	var breadcrumbs []app.UI
	for i, breadcrumb := range c.IBreadcrumbs {
		if i > 0 {
			breadcrumbs = append(breadcrumbs,
				app.Span().
					Class("blazar-breadcrumbbar__separator").
					Text("›"),
			)
		}

		lastBreadcrumb := i == len(c.IBreadcrumbs)-1

		element := Breadcrumb().
			Icon(breadcrumb.Icon).
			Label(breadcrumb.Label).
			To(func() string {
				if !lastBreadcrumb {
					return breadcrumb.To
				}
				return ""
			}())
		breadcrumbs = append(breadcrumbs, element)
	}

	var finalElement app.UI
	finalElement = app.Div().
		Class("blazar-breadcrumbbar").
		Body(
			app.Div().
				Class("blazar-breadcrumbbar__breadcrumbs").
				Body(
					breadcrumbs...,
				),
		)

	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
