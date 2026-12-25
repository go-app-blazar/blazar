package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type SubLayout struct {
	app.Compo
	router.LayoutComponent
}

var _ router.Layout = (*Layout)(nil)

func (c *SubLayout) Render() app.UI {
	return blazar.MainLayout().
		HeadlineText("Sublayout").
		Body(
			blazar.TabBar().
				Tabs(
					blazar.TabItem{
						Label: "Tab 1",
						Icon:  tabler.IconFilledCircleNumber1,
						To:    "/layout/layout/tab1",
					},
					blazar.TabItem{
						Label: "Tab 2",
						Icon:  tabler.IconFilledCircleNumber2,
						To:    "/layout/layout/tab2",
					},
				),
			c.LayoutView(),
		)
}
