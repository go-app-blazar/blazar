package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type SubLayoutIndexPage struct {
	app.Compo
}

func (c *SubLayoutIndexPage) Render() app.UI {
	return blazar.Page().
		Body(
			app.Div().
				Text("This is the index page for the Layout demo."),
		)
}
