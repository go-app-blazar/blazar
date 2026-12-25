package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Layout struct {
	app.Compo
	router.LayoutComponent

	fullscreen bool
}

var _ router.Layout = (*Layout)(nil)

func (c *Layout) Render() app.UI {
	return blazar.MainLayout().
		Fullscreen(c.fullscreen).
		HeadlineBody(
			app.A().
				Href("/").
				Text("Blazar Demo"),
		).
		TrailerBody(
			app.Div().
				Style("font-size", "0.6em").
				Body(
					blazar.Button().
						Label("Fullscreen").
						Style("--color", "white").
						Outline(func() bool {
							return !c.fullscreen
						}()).
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							c.fullscreen = !c.fullscreen
						}),
				),
		).
		SubtitleBody(
			blazar.BreadcrumbBar().
				Autocrumbs(true),
		).
		DrawerBody(
			app.Div().
				Body(
					app.B().Text("Layout"),
					blazar.Item().
						Label("App Bar").
						To("/layout/app-bar"),
					blazar.Item().
						Label("Breadcrumbs").
						To("/layout/breadcrumbs"),
					blazar.Item().
						Label("Layout").
						To("/layout/layout"),
					blazar.Item().
						Label("Tabs").
						To("/layout/tabs"),

					app.B().Text("Forms"),
					blazar.Item().
						Label("Button").
						To("/form/button"),
					blazar.Item().
						Label("Form").
						To("/form/form"),
					blazar.Item().
						Label("Input").
						To("/form/input"),
					blazar.Item().
						Label("Select").
						To("/form/select"),

					app.B().Text("Content"),
					blazar.Item().
						Label("Card").
						To("/content/card"),
					blazar.Item().
						Label("Collapse").
						To("/content/collapse"),
					blazar.Item().
						Label("Copy").
						To("/content/copy"),
					blazar.Item().
						Label("Icon").
						To("/content/icon"),
					blazar.Item().
						Label("Icon Pack").
						To("/content/icon-pack"),
					blazar.Item().
						Label("Item").
						To("/content/item"),

					app.B().Text("Data"),
					blazar.Item().
						Label("Table").
						To("/data/table"),

					app.B().Text("Status"),
					blazar.Item().
						Label("Media").
						To("/status/media"),
					blazar.Item().
						Label("Progress").
						To("/status/progress"),
					blazar.Item().
						Label("Snackbar").
						To("/status/snackbar"),
					blazar.Item().
						Label("StatusBar").
						To("/status/statusbar"),
				),
		).
		Body(c.LayoutView())
}
