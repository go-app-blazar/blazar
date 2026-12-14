package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlelement"
	"github.com/go-app-blazar/blazar/htmlelement/mediaquery"
	"github.com/go-app-blazar/blazar/htmlelement/window"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type MediaPage struct {
	app.Compo

	mediaQuery1      string
	mediaQueryList1  mediaquery.MediaQueryList
	abortController1 htmlelement.AbortController
	result1          bool

	mediaQuery2      string
	mediaQueryList2  mediaquery.MediaQueryList
	abortController2 htmlelement.AbortController
	result2          bool
}

func (c *MediaPage) OnMount(ctx app.Context) {
	slog.DebugContext(ctx.Context, "MediaPage: OnMount")

	c.mediaQuery1 = "screen and (max-width: 900px)"
	c.onUpdateMediaQuery1(ctx)

	c.mediaQuery2 = "(600px <= width <= 900px)"
	c.onUpdateMediaQuery2(ctx)
}

func (c *MediaPage) onUpdateMediaQuery1(ctx app.Context) {
	if c.abortController1 != nil {
		c.abortController1.Abort()
		c.abortController1 = nil
	}

	c.abortController1 = window.AbortController()
	c.mediaQueryList1 = window.MatchMedia(c.mediaQuery1)
	c.result1 = c.mediaQueryList1.Matches()
	c.mediaQueryList1.AddEventListener(
		"change",
		htmlevent.WrapEventListener(func(event htmlevent.MediaQueryListEvent) {
			if event.Matches != c.result1 {
				slog.DebugContext(ctx.Context, "MediaPage: MediaQueryList1: OnChange", "event.Matches", event.Matches)

				ctx.Dispatch(func(ctx app.Context) {
					c.result1 = event.Matches
				})
			}
		}),
		htmlelement.AddEventListenerOptions{
			Signal: c.abortController1.Signal(),
		},
	)
}

func (c *MediaPage) onUpdateMediaQuery2(ctx app.Context) {
	if c.abortController2 != nil {
		c.abortController2.Abort()
		c.abortController2 = nil
	}

	c.abortController2 = window.AbortController()
	c.mediaQueryList2 = window.MatchMedia(c.mediaQuery2)
	c.result2 = c.mediaQueryList2.Matches()
	c.mediaQueryList2.AddEventListener(
		"change",
		htmlevent.WrapEventListener(func(event htmlevent.MediaQueryListEvent) {
			if event.Matches != c.result2 {
				slog.DebugContext(ctx.Context, "MediaPage: MediaQueryList2: OnChange", "event.Matches", event.Matches)

				ctx.Dispatch(func(ctx app.Context) {
					c.result2 = event.Matches
				})
			}
		}),
		htmlelement.AddEventListenerOptions{
			Signal: c.abortController2.Signal(),
		},
	)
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
							c.onUpdateMediaQuery1(ctx)
						}),
					blazar.Input[string]().
						Label("Media Query 2").
						Bind(&c.mediaQuery2).
						OnChange(func(ctx app.Context, e htmlevent.Event) {
							slog.DebugContext(ctx.Context, "MediaPage: OnChange", "mediaQuery2", c.mediaQuery2)
							c.onUpdateMediaQuery2(ctx)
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
