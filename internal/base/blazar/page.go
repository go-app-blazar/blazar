package blazar

import (
	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Page() *blazarPage {
	return &blazarPage{}
}

type blazarPage struct {
	app.Compo
	mix.MixHTML

	IBody []app.UI
}

var _ app.Composer = (*blazarPage)(nil)

func (c *blazarPage) Body(body ...app.UI) *blazarPage {
	c.IBody = body
	return c
}

func (c *blazarPage) Render() app.UI {
	element := app.Div().
		Class("blazar-page").
		Body(c.IBody...)

	var finalElement app.UI
	finalElement = c.MixHTML.Wrap(element)

	return finalElement
}
