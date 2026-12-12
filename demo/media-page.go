package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/blazar/matchmedia"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type MediaPage struct {
	app.Compo

	mediaQuery1 string
	result1     bool

	matchMedia *matchmedia.MatchMedia
}

func (c *MediaPage) OnMount(ctx app.Context) {
	slog.DebugContext(ctx.Context, "MediaPage: OnMount")

	c.mediaQuery1 = "screen and (max-width: 900px)"

	c.matchMedia = matchmedia.New(ctx, c.mediaQuery1)
	c.matchMedia.SetOnChange(func(ctx app.Context, value bool) {
		slog.DebugContext(ctx.Context, "MediaPage: MatchMedia: OnChange", "value", value)

		ctx.Dispatch(func(ctx app.Context) {
			c.result1 = value
		})
	})
}

func (c *MediaPage) OnNav(ctx app.Context) {
	slog.DebugContext(ctx.Context, "MediaPage: OnNav")
}

func (c *MediaPage) OnUpdate(ctx app.Context) {
	slog.DebugContext(ctx.Context, "MediaPage: OnUpdate", "mediaQuery1", c.mediaQuery1, "result1", c.result1)
}

func (c *MediaPage) Render() app.UI {
	slog.DebugContext(context.TODO(), "MediaPage: Render", "mediaQuery1", c.mediaQuery1, "result1", c.result1)

	return blazar.Page().
		Body(
			app.FieldSet().
				Body(
					app.Legend().Text("Media Query 1"),
					blazar.Input[string]().
						Label("string").
						Bind(&c.mediaQuery1).
						OnChange(func(ctx app.Context, e htmlevent.Event) {
							slog.DebugContext(ctx.Context, "MediaPage: OnChange", "mediaQuery1", c.mediaQuery1)
							c.matchMedia.SetQuery(c.mediaQuery1)
						}),
				),
			app.FieldSet().
				Body(
					app.Legend().Text("Result"),
					app.Div().Text("Media Query 1"),
					app.Pre().Text(c.result1),
				),
		)
}
