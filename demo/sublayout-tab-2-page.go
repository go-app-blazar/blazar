package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type SubLayoutTab2Page struct {
	app.Compo
}

func (c *SubLayoutTab2Page) Render() app.UI {
	return blazar.Page().
		Body(
			app.Div().
				Text("This is the content for Tab 2."),
		)
}
