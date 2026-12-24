package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/blazar/mix"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Checkbox() *blazarCheckbox {
	return &blazarCheckbox{}
}

type blazarCheckbox struct {
	app.Compo
	mix.MixHTML

	IOnChange  func(ctx app.Context, checked bool)
	IAutoFocus bool
	IDisabled  bool
	ILabel     string
	IValue     bool
	bindValue  *bool
}

var _ app.Composer = (*blazarCheckbox)(nil)

func (c *blazarCheckbox) AutoFocus(autoFocus bool) *blazarCheckbox {
	c.IAutoFocus = autoFocus
	return c
}

func (c *blazarCheckbox) Disabled(disabled bool) *blazarCheckbox {
	c.IDisabled = disabled
	return c
}

func (c *blazarCheckbox) Label(label string) *blazarCheckbox {
	c.ILabel = label
	return c
}

func (c *blazarCheckbox) Value(value bool) *blazarCheckbox {
	if c.bindValue == nil {
		c.bindValue = new(bool)
	}
	*c.bindValue = value
	return c
}

func (c *blazarCheckbox) Bind(valuePointer *bool) *blazarCheckbox {
	c.IValue = *valuePointer
	c.bindValue = valuePointer
	return c
}

func (c *blazarCheckbox) OnChange(function func(ctx app.Context, checked bool)) *blazarCheckbox {
	c.IOnChange = function
	return c
}

func (c *blazarCheckbox) Render() app.UI {
	if debugCheckbox {
		slog.DebugContext(context.TODO(), "blazarCheckbox: Render", "label", c.ILabel, "value", c.IValue, "bindValue", c.bindValue, "disabled", c.IDisabled)
	}

	checked := c.IValue
	if c.bindValue != nil {
		checked = *c.bindValue
	}

	checkedClass := ""
	if checked {
		checkedClass = "checked"
	}

	iconName := tabler.IconOutlineSquare
	if checked {
		iconName = tabler.IconFilledSquareCheck
	}

	// TODO: How do we handle autofocus?
	// TDOO: How do we handle "name" for forms?

	icon := Icon().
		Class("blazar-checkbox__icon").
		Icon(iconName)
	if !c.IDisabled {
		icon = icon.OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
			if c.bindValue != nil {
				*c.bindValue = !*c.bindValue
				if debugCheckbox {
					slog.DebugContext(ctx.Context, "blazarCheckbox: Click", "old bindValue", *c.bindValue)
				}

				if c.IOnChange != nil {
					c.IOnChange(ctx, *c.bindValue)
				}
			}
		})
		icon = icon.OnKeyUp(func(ctx app.Context, e htmlevent.KeyboardEvent) {
			ctx.PreventUpdate()

			if e.Key == "Enter" {
				if c.bindValue != nil {
					*c.bindValue = !*c.bindValue
					if debugCheckbox {
						slog.DebugContext(ctx.Context, "blazarCheckbox: Keyup", "old bindValue", *c.bindValue)
					}

					if c.IOnChange != nil {
						c.IOnChange(ctx, *c.bindValue)
					}
				}
			}
		})
	}

	inputElement := InputWrapper().
		Class("blazar-checkbox", checkedClass).
		Label(c.ILabel).
		Body(
			icon,
		)
	if c.IDisabled {
		inputElement = inputElement.
			Attr("aria-disabled", "true").
			TabIndex(-1)
	}

	var finalElement app.UI = inputElement
	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
