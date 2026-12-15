package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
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
		Body(c.LayoutView())
}
