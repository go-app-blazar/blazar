package blazar

import (
	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Tab() *blazarTab {
	return &blazarTab{}
}

type blazarTab struct {
	app.Compo
	mix.MixEvents
	mix.MixHTML

	IIcon  string
	ILabel string
	ITo    string
}

var _ app.Composer = (*blazarTab)(nil)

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

func (c *blazarTab) Render() app.UI {
	var finalTab app.UI
	finalTab = app.A().
		Class("blazar-item").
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

	finalTab = c.MixHTML.Wrap(finalTab)
	finalTab = c.MixEvents.Wrap(finalTab)

	return finalTab
}
