package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/mix"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type blazarTabPanel struct {
	app.Compo
	mix.MixHTML

	IValue     string
	ITabPanels []TabPanelItem
}

func TabPanel() *blazarTabPanel {
	return &blazarTabPanel{}
}

type TabPanelItem struct {
	Value string
	UI    []app.UI
}

func (c *blazarTabPanel) Tabs(tabs ...TabPanelItem) *blazarTabPanel {
	c.ITabPanels = tabs
	return c
}

func (c *blazarTabPanel) Value(value string) *blazarTabPanel {
	c.IValue = value
	return c
}

func (c *blazarTabPanel) Render() app.UI {
	if debugTabPanel {
		slog.DebugContext(context.TODO(), "TabPanel: Render")
	}

	var body []app.UI
	for _, panel := range c.ITabPanels {
		if panel.Value == c.IValue {
			body = append(body, panel.UI...)
			break
		}
	}

	var finalElement app.UI
	finalElement = app.Div().
		Class("blazar-tabpanel").
		Body(body...)

	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
