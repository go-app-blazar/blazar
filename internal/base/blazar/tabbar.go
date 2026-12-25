package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type TabGenerator interface {
	Items(ctx app.Context) []TabItem
}

type blazarTabBar struct {
	app.Compo
	mix.MixHTML
	mix.MixObserver

	IAuto        TabGenerator
	IInlineLabel bool
	ITabs        []TabItem

	autotabs  []TabItem
	bindValue *string
}

var _ app.Mounter = (*blazarTabBar)(nil)
var _ app.Navigator = (*blazarTabBar)(nil)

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

func (c *blazarTabBar) OnMount(ctx app.Context) {
	if c.IAuto != nil {
		c.autotabs = c.IAuto.Items(ctx)
	}
	if debugTabBar {
		slog.DebugContext(ctx.Context, "TabBar: OnMount.", "IAuto", c.IAuto, "ITabs", len(c.ITabs), "autotabs", len(c.autotabs))
	}
}

func (c *blazarTabBar) OnNav(ctx app.Context) {
	if c.IAuto != nil {
		c.autotabs = c.IAuto.Items(ctx)
	}
	if debugTabBar {
		slog.DebugContext(ctx.Context, "TabBar: OnNav.", "IAuto", c.IAuto, "ITabs", len(c.ITabs), "autotabs", len(c.autotabs))
	}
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

	var tabs []TabItem
	if c.IAuto != nil {
		tabs = c.autotabs
	} else {
		tabs = c.ITabs
	}

	var body []app.UI
	for _, tab := range tabs {
		element := Tab().
			Class(func() string {
				if c.IInlineLabel {
					return "blazar-tab--inline-label"
				}
				return ""
			}()).
			Icon(tab.Icon).
			Label(tab.Label).
			To(tab.To).
			Value(tab.Value).
			Active(*c.bindValue != "" && tab.Value == *c.bindValue).
			OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
				if c.bindValue != nil {
					*c.bindValue = tab.Value
				}
				ctx.Update()
			})
		body = append(body, element)
	}

	element := app.Div().
		Class("blazar-tabbar").
		Body(
			app.Div().
				Class("blazar-tabbar__tabs").
				Body(
					body...,
				),
		)

	var finalElement app.UI = element
	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
