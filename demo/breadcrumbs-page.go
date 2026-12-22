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
		)
}
