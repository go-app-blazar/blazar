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

	crumbs     []blazar.BreadcrumbItem
	fullscreen bool
}

var _ router.Layout = (*Layout)(nil)
var _ app.Navigator = (*Layout)(nil)

func (c *Layout) OnNav(ctx app.Context) {
	c.crumbs = blazar.Autocrumbs(ctx)
}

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
				Breadcrumbs(c.crumbs...),
		).
		DrawerBody(
			app.Div().
				Body(
					blazar.Item().
						Label("App Bar").
						To("/app-bar"),
					blazar.Item().
						Label("Breadcrumbs").
						To("/breadcrumbs"),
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
						Label("Icon Pack").
						To("/icon-pack"),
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
						Label("Tabs").
						To("/tabs"),
					blazar.Item().
						Label("Table").
						To("/table"),
				),
		).
		Body(c.LayoutView())
}
