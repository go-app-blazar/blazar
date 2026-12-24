package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type blazarTabBar struct {
	app.Compo
	mix.MixHTML
	mix.MixObserver

	IInlineLabel bool
	ITabs        []TabItem

	bindValue *string
}

func TabBar() *blazarTabBar {
	return &blazarTabBar{
		bindValue: new(""),
	}
}

// TabItem is a struct that represents a tab item in the tab bar.
type TabItem struct {
	Icon  string
	Label string
	To    string
	Value string
}

func (c *blazarTabBar) BindValue(value *string) *blazarTabBar {
	if value == nil {
		value = new("")
	}
	c.bindValue = value
	c.MixObserve(*value)
	return c
}

func (c *blazarTabBar) InlineLabel(inlineLabel bool) *blazarTabBar {
	c.IInlineLabel = inlineLabel
	return c
}

func (c *blazarTabBar) Tabs(tabs ...TabItem) *blazarTabBar {
	c.ITabs = tabs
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
				Body(
					app.Range(c.ITabs).Slice(func(i int) app.UI {
						return Tab().
							Class(func() string {
								if c.IInlineLabel {
									return "blazar-tab--inline-label"
								}
								return ""
							}()).
							Icon(c.ITabs[i].Icon).
							Label(c.ITabs[i].Label).
							To(c.ITabs[i].To).
							Value(c.ITabs[i].Value).
							Active(*c.bindValue != "" && c.ITabs[i].Value == *c.bindValue).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								if c.bindValue != nil {
									*c.bindValue = c.ITabs[i].Value
								}
								ctx.Update()
							})
					}),
				),
		)

	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
