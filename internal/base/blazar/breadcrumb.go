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

	element := app.A().
		Class("blazar-breadcrumb").
		Body(
			app.If(c.IIcon != "", func() app.UI {
				return Icon().
					Class("blazar-breadcrumb__icon").
					Icon(c.IIcon)
			}),
			app.Span().
				Class("blazar-breadcrumb__name").
				Text(c.ILabel),
		)
	if c.ITo != "" {
		element = element.
			Href(c.ITo)
	} else {
		element = element.
			Aria("disabled", "true").
			TabIndex(-1)
	}

	var finalBreadcrumb app.UI = element
	finalBreadcrumb = c.MixHTML.Wrap(finalBreadcrumb)
	finalBreadcrumb = c.MixEvents.Wrap(finalBreadcrumb)

	return finalBreadcrumb
}
