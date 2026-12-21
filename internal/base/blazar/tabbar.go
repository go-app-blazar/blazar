package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type blazarTabBar struct {
	app.Compo
	mix.MixHTML

	IBody []app.UI
}

func TabBar() *blazarTabBar {
	return &blazarTabBar{}
}

func (c *blazarTabBar) Body(body ...app.UI) *blazarTabBar {
	c.IBody = body
	return c
}

func (c *blazarTabBar) Render() app.UI {
	if debugTabBar {
		slog.DebugContext(context.TODO(), "TabBar: Render")
	}

	var finalElement app.UI
	finalElement = app.Div().
		Class("blazar-tabbar").
		Body(
			app.Div().
				Class("blazar-tabbar__tabs").
				Body(c.IBody...),
		)

	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
