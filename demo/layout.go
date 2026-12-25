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
				Auto(blazar.Autocrumbs()),
		).
		DrawerBody(
			blazar.Menu().
				Auto(blazar.Automenu().
					RootPath("/").
					Depth(2),
				),
		).
		Body(c.LayoutView())
}
