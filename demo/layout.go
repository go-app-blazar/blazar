package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Layout struct {
	app.Compo
	router.LayoutComponent
}

var _ router.Layout = (*Layout)(nil)

func (c *Layout) Render() app.UI {
	return blazar.MainLayout().
		HeadlineBody(
			app.A().
				Href("/").
				Text("Blazar Demo"),
		).
		DrawerBody(
			app.Div().
				Body(
					blazar.Item().
						Label("App Bar").
						To("/app-bar"),
					blazar.Item().
						Label("Button").
						To("/button"),
					blazar.Item().
						Label("Card").
						To("/card"),
					blazar.Item().
						Label("Collapse").
						To("/collapse"),
					blazar.Item().
						Label("Copy").
						To("/copy"),
					blazar.Item().
						Label("Form").
						To("/form"),
					blazar.Item().
						Label("Icon").
						To("/icon"),
					blazar.Item().
						Label("Input").
						To("/input"),
					blazar.Item().
						Label("Layout").
						To("/layout"),
					blazar.Item().
						Label("Media").
						To("/media"),
					blazar.Item().
						Label("Progress").
						To("/progress"),
					blazar.Item().
						Label("Select").
						To("/select"),
					blazar.Item().
						Label("Snackbar").
						To("/snackbar"),
					blazar.Item().
						Label("StatusBar").
						To("/statusbar"),
					blazar.Item().
						Label("Table").
						To("/table"),
				),
		).
		Body(c.LayoutView())
}
