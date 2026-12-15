package demo

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/blazarhelper"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type MediaPage struct {
	app.Compo

	mediaQuery1   string
	mediaWatcher1 blazarhelper.MediaWatcher
	result1       bool

	mediaQuery2   string
	mediaWatcher2 blazarhelper.MediaWatcher
	result2       bool
}

var _ app.Mounter = (*MediaPage)(nil)
var _ app.Dismounter = (*MediaPage)(nil)

func (c *MediaPage) OnMount(ctx app.Context) {
	slog.DebugContext(ctx.Context, "MediaPage: OnMount")

	c.mediaQuery1 = "screen and (max-width: 900px)"
	c.mediaWatcher1 = blazarhelper.NewMediaWatcher(ctx, c.mediaQuery1).
		Bind(&c.result1)

	c.mediaQuery2 = "(600px <= width <= 900px)"
	c.mediaWatcher2 = blazarhelper.NewMediaWatcher(ctx, c.mediaQuery2).
		Bind(&c.result2)
}

func (c *MediaPage) OnDismount() {
	slog.DebugContext(context.TODO(), "MediaPage: OnDismount")

	if c.mediaWatcher1 != nil {
		c.mediaWatcher1.Remove()
		c.mediaWatcher1 = nil
	}
	if c.mediaWatcher2 != nil {
		c.mediaWatcher2.Remove()
		c.mediaWatcher2 = nil
	}
}

func (c *MediaPage) onUpdateMediaQuery1() {
	slog.DebugContext(context.TODO(), "MediaPage: onUpdateMediaQuery1", "mediaQuery1", c.mediaQuery1)
	c.mediaWatcher1.MediaQuery(c.mediaQuery1)
}

func (c *MediaPage) onUpdateMediaQuery2() {
	slog.DebugContext(context.TODO(), "MediaPage: onUpdateMediaQuery2", "mediaQuery2", c.mediaQuery2)
	c.mediaWatcher2.MediaQuery(c.mediaQuery2)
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
							c.onUpdateMediaQuery1()
						}),
					blazar.Input[string]().
						Label("Media Query 2").
						Bind(&c.mediaQuery2).
						OnChange(func(ctx app.Context, e htmlevent.Event) {
							slog.DebugContext(ctx.Context, "MediaPage: OnChange", "mediaQuery2", c.mediaQuery2)
							c.onUpdateMediaQuery2()
						}),
				),
			app.FieldSet().
				Body(
					app.Legend().Text("Result"),
					app.Div().Text("Media Query 1"),
					blazar.StatusBar().Status(&c.result1).Text(fmt.Sprintf("%t", c.result1)),
					app.Div().Text("Media Query 2"),
					blazar.StatusBar().Status(&c.result2).Text(fmt.Sprintf("%t", c.result2)),
				),
		)
}
