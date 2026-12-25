package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type MenuGenerator interface {
	Items(ctx app.Context) []MenuItem
}

type blazarMenu struct {
	app.Compo
	mix.MixHTML
	mix.MixObserver

	IAuto  MenuGenerator
	IMenus []MenuItem

	automenus []MenuItem
	bindValue *string
}

var _ app.Mounter = (*blazarMenu)(nil)
var _ app.Navigator = (*blazarMenu)(nil)

func Menu() *blazarMenu {
	return &blazarMenu{
		bindValue: new(""),
	}
}

// MenuItem is a struct that represents an item in the menu.
type MenuItem struct {
	Icon     string
	Label    string
	To       string
	Value    string
	Function func(ctx app.Context)
	Children []MenuItem
}

func (c *blazarMenu) OnMount(ctx app.Context) {
	if c.IAuto != nil {
		c.automenus = c.IAuto.Items(ctx)
	}
	if debugMenu {
		slog.DebugContext(ctx.Context, "Menu: OnMount.", "IAuto", c.IAuto, "IMenus", len(c.IMenus), "automenus", len(c.automenus))
	}
}

func (c *blazarMenu) OnNav(ctx app.Context) {
	if c.IAuto != nil {
		c.automenus = c.IAuto.Items(ctx)
	}
	if debugMenu {
		slog.DebugContext(ctx.Context, "Menu: OnNav.", "IAuto", c.IAuto, "IMenus", len(c.IMenus), "automenus", len(c.automenus))
	}
}

func (c *blazarMenu) Auto(auto MenuGenerator) *blazarMenu {
	c.IAuto = auto
	return c
}

func (c *blazarMenu) BindValue(value *string) *blazarMenu {
	if value == nil {
		value = new("")
	}
	c.bindValue = value
	c.MixObserve(*value)
	return c
}

func (c *blazarMenu) Menus(menus ...MenuItem) *blazarMenu {
	c.IMenus = menus
	return c
}

func (c *blazarMenu) Render() app.UI {
	if debugMenu {
		slog.DebugContext(context.TODO(), "Menu: Render")
	}

	var menus []MenuItem
	if c.IAuto != nil {
		menus = c.automenus
	} else {
		menus = c.IMenus
	}

	var generateMenuItems func(items []MenuItem) []app.UI
	generateMenuItems = func(items []MenuItem) []app.UI {
		var output []app.UI
		for _, item := range items {
			element := Item().
				Icon(item.Icon).
				Label(item.Label).
				To(item.To).
				Value(item.Value).
				Active(*c.bindValue != "" && item.Value == *c.bindValue).
				OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
					if c.bindValue != nil {
						*c.bindValue = item.Value
					}
					if item.Function != nil {
						item.Function(ctx)
					}
					ctx.Update()
				})
			output = append(output, element)

			if len(item.Children) > 0 {
				element := Menu().
					Menus(item.Children...)
				output = append(output, element)
			}
		}
		return output
	}

	body := generateMenuItems(menus)

	element := app.Div().
		Class("blazar-menu").
		Body(
			app.Div().
				Class("blazar-menu__items").
				Body(
					body...,
				),
		)

	var finalElement app.UI = element
	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
