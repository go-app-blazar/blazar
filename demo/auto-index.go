package demo

import (
	"log/slog"
	"strings"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type AutoIndexPage struct {
	app.Compo

	routes []router.ActiveRoute
}

func (c *AutoIndexPage) OnNav(ctx app.Context) {
	slog.DebugContext(ctx.Context, "AutoIndexPage: OnNav")

	currentRoute := router.GetActiveRoute(ctx)
	allRoutes := router.GetAllRoutes()
	for _, route := range allRoutes {
		if strings.HasPrefix(route.Path, currentRoute.Path+"/") {
			c.routes = append(c.routes, route)
		}
	}
}

func (c *AutoIndexPage) Render() app.UI {
	return blazar.Page().
		Body(
			app.Div().
				Text("This is an auto index page."),
			app.Div().
				Body(
					app.Range(c.routes).Slice(func(i int) app.UI {
						return blazar.Item().
							Icon(c.routes[i].Meta[blazar.RouteMetaIcon]).
							Label(c.routes[i].Meta[blazar.RouteMetaTitle]).
							To(c.routes[i].Path)
					}),
				),
		)
}
