package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type TabsPage struct {
	app.Compo
}

var _ app.Initializer = (*TabsPage)(nil)

func (c *TabsPage) OnInit() {
	slog.DebugContext(context.TODO(), "TabsPage: OnInit")
}

func (c *TabsPage) OnNav(ctx app.Context) {
	slog.DebugContext(ctx.Context, "TabsPage: OnNav")
}

func (c *TabsPage) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			blazar.TabBar().
				Body(
					blazar.Tab().
						Label("Tab 1"),
					blazar.Tab().
						Label("Tab 2"),
				),
			blazar.Card().
				HeadlineText("Tab contents").
				Body(),
		)
}
