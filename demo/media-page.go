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

	mediaQuery2 string
	result2     bool

	matchMedia1 *matchmedia.MatchMedia
	matchMedia2 *matchmedia.MatchMedia
}

func (c *MediaPage) OnMount(ctx app.Context) {
	slog.DebugContext(ctx.Context, "MediaPage: OnMount")

	c.mediaQuery1 = "screen and (max-width: 900px)"
	c.mediaQuery2 = "(600px <= width <= 900px)"

	c.matchMedia1 = matchmedia.New(ctx, c.mediaQuery1)
	c.matchMedia1.SetOnChange(func(ctx app.Context, value bool) {
		slog.DebugContext(ctx.Context, "MediaPage: MatchMedia1: OnChange", "value", value)

		ctx.Dispatch(func(ctx app.Context) {
			c.result1 = value
		})
	})

	c.matchMedia2 = matchmedia.New(ctx, c.mediaQuery2)
	c.matchMedia2.SetOnChange(func(ctx app.Context, value bool) {
		slog.DebugContext(ctx.Context, "MediaPage: MatchMedia2: OnChange", "value", value)

		ctx.Dispatch(func(ctx app.Context) {
			c.result2 = value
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
	slog.DebugContext(context.TODO(), "MediaPage: Render", "mediaQuery2", c.mediaQuery2, "result2", c.result2)

	return blazar.Page().
		Body(
			app.FieldSet().
				Body(
					app.Legend().Text("Media Queries"),
					blazar.Input[string]().
						Label("Media Query 1").
						Bind(&c.mediaQuery1).
						OnChange(func(ctx app.Context, e htmlevent.Event) {
							slog.DebugContext(ctx.Context, "MediaPage: OnChange", "mediaQuery1", c.mediaQuery1)
							c.matchMedia1.SetQuery(c.mediaQuery1)
						}),
					blazar.Input[string]().
						Label("Media Query 2").
						Bind(&c.mediaQuery2).
						OnChange(func(ctx app.Context, e htmlevent.Event) {
							slog.DebugContext(ctx.Context, "MediaPage: OnChange", "mediaQuery2", c.mediaQuery2)
							c.matchMedia2.SetQuery(c.mediaQuery2)
						}),
				),
			app.FieldSet().
				Body(
					app.Legend().Text("Result"),
					app.Div().Text("Media Query 1"),
					app.Pre().Text(c.result1),
					app.Div().Text("Media Query 2"),
					app.Pre().Text(c.result2),
				),
		)
}
