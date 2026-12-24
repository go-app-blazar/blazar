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
	INoFinalLink bool
}

func BreadcrumbBar() *blazarBreadcrumbBar {
	return &blazarBreadcrumbBar{}
}

// BreadcrumbItem is a struct that represents a tab item in the tab bar.
type BreadcrumbItem struct {
	Icon  string // This is the icon for the breadcrumb.  If empty, no icon will be displayed.
	Label string // This is the label for the breadcrumb.  If empty, no label will be displayed.
	To    string // This is the link for the breadcrumb.  If empty, no link will be available.
}

// Breadcrumbs sets the breadcrumbs for the bar.
func (c *blazarBreadcrumbBar) Breadcrumbs(breadcrumbs ...BreadcrumbItem) *blazarBreadcrumbBar {
	c.IBreadcrumbs = breadcrumbs
	return c
}

// NoFinalLink sets whether or not the final breadcrumb should be a link.
//
// If this is true, then the final breadcrumb will not have a link, regardless of whether or not it has a To value.
func (c *blazarBreadcrumbBar) NoFinalLink(value bool) *blazarBreadcrumbBar {
	c.INoFinalLink = value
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
			Label(breadcrumb.Label)
		if !lastBreadcrumb || !c.INoFinalLink {
			element = element.To(breadcrumb.To)
		}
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
