package demo

import (
	"log/slog"
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type ItemPage struct {
	app.Compo
}

func (c *ItemPage) OnNav(ctx app.Context) {
	slog.DebugContext(ctx.Context, "ItemPage: OnNav")
}

func (c *ItemPage) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.Div().
				Text("These are some simple items."),
			app.Div().
				Body(
					blazar.Item().
						Label("Item 1"),
					blazar.Item().
						Label("Item 2"),
					blazar.Item().
						Label("Item 3"),
				),
			app.Div().
				Text("These items have actions and click events."),
			app.Div().
				Body(
					blazar.Item().
						Icon(tabler.IconOutlineCircleNumber1).
						Label("Item 1").
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Duration(1*time.Second).Text("Item 1 clicked"))
						}),
					blazar.Item().
						Icon(tabler.IconOutlineCircleNumber2).
						Label("Item 2").
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Duration(1*time.Second).Text("Item 2 clicked"))
						}),
					blazar.Item().
						Icon(tabler.IconOutlineCircleNumber3).
						Label("Item 3").
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Duration(1*time.Second).Text("Item 3 clicked"))
						}),
				),
			app.Div().
				Text("These items have links."),
			app.Div().
				Body(
					blazar.Item().
						Icon(tabler.IconOutlineCircleNumber1).
						Label("Home").
						To("/"),
					blazar.Item().
						Icon(tabler.IconOutlineCircleNumber2).
						Label("Layout").
						To("/layout"),
					blazar.Item().
						Icon(tabler.IconOutlineCircleNumber3).
						Label("Item").
						To("/content/item"),
				),
		)
}
