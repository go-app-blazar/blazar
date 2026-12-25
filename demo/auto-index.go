package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type AutoIndexPage struct {
	app.Compo
}

func (c *AutoIndexPage) Render() app.UI {
	return blazar.Page().
		Body(
			app.Div().
				Text("This is an auto index page."),
			blazar.Menu().
				Auto(blazar.Automenu().
					AutoRoot(true).
					Depth(1),
				),
		)
}
