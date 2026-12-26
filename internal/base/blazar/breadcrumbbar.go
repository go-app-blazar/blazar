package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type BreadcrumbGenerator interface {
	Items(ctx app.Context) []BreadcrumbItem
}

type blazarBreadcrumbBar struct {
	app.Compo
	mix.MixHTML
	mix.MixObserver

	IAuto        BreadcrumbGenerator
	IBreadcrumbs []BreadcrumbItem
	INoFinalLink bool

	autocrumbs []BreadcrumbItem
}

var _ app.Composer = (*blazarBreadcrumbBar)(nil)
var _ app.Mounter = (*blazarBreadcrumbBar)(nil)
var _ app.Navigator = (*blazarBreadcrumbBar)(nil)

func BreadcrumbBar() *blazarBreadcrumbBar {
	return &blazarBreadcrumbBar{}
}

// BreadcrumbItem is a struct that represents a tab item in the tab bar.
type BreadcrumbItem struct {
	Icon  string // This is the icon for the breadcrumb.  If empty, no icon will be displayed.
	Label string // This is the label for the breadcrumb.  If empty, no label will be displayed.
	To    string // This is the link for the breadcrumb.  If empty, no link will be available.
}

func (c *blazarBreadcrumbBar) OnMount(ctx app.Context) {
	if c.IAuto != nil {
		c.autocrumbs = c.IAuto.Items(ctx)
	}
	if debugBreadcrumbBar {
		slog.DebugContext(ctx.Context, "BreadcrumbBar: OnMount.", "IAuto", c.IAuto, "IBreadcrumbs", len(c.IBreadcrumbs), "autocrumbs", len(c.autocrumbs))
	}
}

func (c *blazarBreadcrumbBar) OnNav(ctx app.Context) {
	if c.IAuto != nil {
		c.autocrumbs = c.IAuto.Items(ctx)
	}
	if debugBreadcrumbBar {
		slog.DebugContext(ctx.Context, "BreadcrumbBar: OnNav.", "IAuto", c.IAuto, "IBreadcrumbs", len(c.IBreadcrumbs), "autocrumbs", len(c.autocrumbs))
	}
}

// Auto sets the generator to auto-generate the breadcrumbs.
//
// Set this to nil to disable auto-generation.
func (c *blazarBreadcrumbBar) Auto(generator BreadcrumbGenerator) *blazarBreadcrumbBar {
	c.IAuto = generator
	return c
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
		slog.DebugContext(context.TODO(), "BreadcrumbBar: Render.", "IAuto", c.IAuto, "IBreadcrumbs", len(c.IBreadcrumbs), "autocrumbs", len(c.autocrumbs))
	}

	var breadcrumbs []BreadcrumbItem
	if c.IAuto != nil {
		breadcrumbs = append(breadcrumbs, c.autocrumbs...)
	} else {
		breadcrumbs = append(breadcrumbs, c.IBreadcrumbs...)
	}

	var body []app.UI
	for i, breadcrumb := range breadcrumbs {
		if i > 0 {
			body = append(body,
				app.Span().
					Class("blazar-breadcrumbbar__separator").
					Text("›"),
			)
		}

		lastBreadcrumb := i == len(breadcrumbs)-1

		element := Breadcrumb().
			Icon(breadcrumb.Icon).
			Label(breadcrumb.Label)
		if !lastBreadcrumb || !c.INoFinalLink {
			element = element.To(breadcrumb.To)
		}
		body = append(body, element)
	}

	var finalElement app.UI
	finalElement = app.Div().
		Class("blazar-breadcrumbbar").
		Body(
			app.Div().
				Class("blazar-breadcrumbbar__breadcrumbs").
				Body(
					body...,
				),
		)

	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
