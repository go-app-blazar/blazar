package blazar

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// On invokes the specified handler when the corresponding event is triggered.
//
// This is for compatibility with go-app HTML components.
func (c *blazarIcon) On(name string, eventHandler app.EventHandler, options ...app.EventOption) *blazarIcon {
	c.MixOn(name, eventHandler, options...)
	return c
}

// OnClick invokes the specified handler when the element is clicked.
//
// This is for compatibility with go-app HTML components.
func (c *blazarIcon) OnClick(function func(ctx app.Context, e app.Event)) *blazarIcon {
	c.MixOnClick(function)
	return c
}

// OnDoubleClick invokes the specified handler when the element is double-clicked.
//
// This is for compatibility with go-app HTML components.
func (c *blazarIcon) OnDoubleClick(function func(ctx app.Context, e app.Event)) *blazarIcon {
	c.MixOnDoubleClick(function)
	return c
}

// OnMouseUp invokes the specified handler when the mouse button is released.
//
// This is for compatibility with go-app HTML components.
func (c *blazarIcon) OnMouseUp(function func(ctx app.Context, e app.Event)) *blazarIcon {
	c.MixOnMouseUp(function)
	return c
}

// OnMouseDown invokes the specified handler when the mouse button is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarIcon) OnMouseDown(function func(ctx app.Context, e app.Event)) *blazarIcon {
	c.MixOnMouseDown(function)
	return c
}

// OnKeyDown invokes the specified handler when a key is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarIcon) OnKeyDown(function func(ctx app.Context, e app.Event)) *blazarIcon {
	c.MixOnKeyDown(function)
	return c
}

// OnKeyPress invokes the specified handler when a key is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarIcon) OnKeyPress(function func(ctx app.Context, e app.Event)) *blazarIcon {
	c.MixOnKeyPress(function)
	return c
}

// OnKeyUp invokes the specified handler when a key is released.
//
// This is for compatibility with go-app HTML components.
func (c *blazarIcon) OnKeyUp(function func(ctx app.Context, e app.Event)) *blazarIcon {
	c.MixOnKeyUp(function)
	return c
}
