package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type BreadcrumbsPage struct {
	app.Compo
}

var _ app.Initializer = (*BreadcrumbsPage)(nil)

func (c *BreadcrumbsPage) OnInit() {
	slog.DebugContext(context.TODO(), "BreadcrumbsPage: OnInit")
}

func (c *BreadcrumbsPage) OnNav(ctx app.Context) {
	slog.DebugContext(ctx.Context, "BreadcrumbsPage: OnNav")
}

func (c *BreadcrumbsPage) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.P().
				Body(
					app.Text("No links are present in these breadcrumbs."),
				),
			blazar.BreadcrumbBar().
				Breadcrumbs(
					blazar.BreadcrumbItem{
						Label: "Breadcrumb 1",
					},
					blazar.BreadcrumbItem{
						Label: "Breadcrumb 2",
					},
				),
			blazar.BreadcrumbBar().
				Breadcrumbs(
					blazar.BreadcrumbItem{
						Icon:  tabler.IconFilledCircleNumber1,
						Label: "Breadcrumb 1",
					},
					blazar.BreadcrumbItem{
						Icon:  tabler.IconFilledCircleNumber2,
						Label: "Breadcrumb 2",
					},
				),
			blazar.AppBar().
				HeadlineBody(
					blazar.BreadcrumbBar().
						Breadcrumbs(
							blazar.BreadcrumbItem{
								Icon:  tabler.IconFilledCircleNumber1,
								Label: "Breadcrumb 1",
							},
							blazar.BreadcrumbItem{
								Icon:  tabler.IconFilledCircleNumber2,
								Label: "Breadcrumb 2",
							},
						),
				),
			app.P().
				Body(
					app.Text("These breadcrumbs have links."),
				),
			blazar.AppBar().
				HeadlineBody(
					blazar.BreadcrumbBar().
						Breadcrumbs(
							blazar.BreadcrumbItem{
								Icon:  tabler.IconOutlineHome,
								Label: "Blazar Demo",
								To:    "/",
							},
							blazar.BreadcrumbItem{
								Icon:  tabler.IconOutlineMenu2,
								Label: "App Bar",
								To:    "/app-bar",
							},
						),
				),
			app.P().
				Body(
					app.Text("These breadcrumbs have links (but NoFinalLink is true)."),
				),
			blazar.AppBar().
				HeadlineBody(
					blazar.BreadcrumbBar().
						NoFinalLink(true).
						Breadcrumbs(
							blazar.BreadcrumbItem{
								Icon:  tabler.IconOutlineHome,
								Label: "Blazar Demo",
								To:    "/",
							},
							blazar.BreadcrumbItem{
								Icon:  tabler.IconOutlineMenu2,
								Label: "App Bar",
								To:    "/app-bar",
							},
						),
				),
		)
}
