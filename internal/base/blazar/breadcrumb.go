package blazar

import (
	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Breadcrumb() *blazarBreadcrumb {
	return &blazarBreadcrumb{}
}

type blazarBreadcrumb struct {
	app.Compo
	mix.MixEvents
	mix.MixHTML

	IIcon  string
	ILabel string
	ITo    string
}

var _ app.Composer = (*blazarBreadcrumb)(nil)

func (c *blazarBreadcrumb) Icon(icon string) *blazarBreadcrumb {
	c.IIcon = icon
	return c
}

func (c *blazarBreadcrumb) Label(name string) *blazarBreadcrumb {
	c.ILabel = name
	return c
}

func (c *blazarBreadcrumb) To(to string) *blazarBreadcrumb {
	c.ITo = to
	return c
}

func (c *blazarBreadcrumb) Render() app.UI {
	var finalBreadcrumb app.UI
	finalBreadcrumb = app.A().
		Class("blazar-breadcrumb").
		Href(c.ITo).
		Body(
			app.If(c.IIcon != "", func() app.UI {
				return app.Span().
					Class("blazar-breadcrumb__icon").
					Body(
						Icon().Icon(c.IIcon),
					)
			}),
			app.Span().
				Class("blazar-breadcrumb__name").
				Text(c.ILabel),
		)

	finalBreadcrumb = c.MixHTML.Wrap(finalBreadcrumb)
	finalBreadcrumb = c.MixEvents.Wrap(finalBreadcrumb)

	return finalBreadcrumb
}
