package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type TabsPage struct {
	app.Compo

	selectedTab string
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
				Observe(c.selectedTab).
				BindValue(&c.selectedTab).
				Tabs(
					blazar.TabItem{
						Label: "Tab 1",
						Value: "tab1",
					},
					blazar.TabItem{
						Label: "Tab 2",
						Value: "tab2",
					},
				),
			blazar.TabBar().
				Observe(c.selectedTab).
				BindValue(&c.selectedTab).
				Tabs(
					blazar.TabItem{
						Icon:  tabler.IconFilledCircleNumber1,
						Label: "Tab 1",
						Value: "tab1",
					},
					blazar.TabItem{
						Icon:  tabler.IconFilledCircleNumber2,
						Label: "Tab 2",
						Value: "tab2",
					},
				),
			blazar.TabBar().
				Observe(c.selectedTab).
				BindValue(&c.selectedTab).
				InlineLabel(true).
				Tabs(
					blazar.TabItem{
						Icon:  tabler.IconFilledCircleNumber1,
						Label: "Tab 1",
						Value: "tab1",
					},
					blazar.TabItem{
						Icon:  tabler.IconFilledCircleNumber2,
						Label: "Tab 2",
						Value: "tab2",
					},
				),
			app.FieldSet().
				Body(
					app.Legend().Text("Output"),
					blazar.Input[string]().
						Label("Selected tab").
						Value(c.selectedTab).
						Disabled(true),
				),
			blazar.Card().
				HeadlineText("Tab contents").
				Body(
					blazar.TabPanel().
						Value(c.selectedTab).
						Tabs(
							blazar.TabPanelItem{
								Value: "tab1",
								UI: app.FilterUIElems(
									app.H3().Text("Tab 1"),
									app.P().Text("This is the content of the first tab."),
								),
							},
							blazar.TabPanelItem{
								Value: "tab2",
								UI: app.FilterUIElems(
									app.H3().Text("Tab 2"),
									app.P().Text("This is the content of the second tab."),
								),
							},
						),
				),
		)
}
