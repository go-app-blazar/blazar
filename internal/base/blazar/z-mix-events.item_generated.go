package blazar

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// On invokes the specified handler when the corresponding event is triggered.
//
// This is for compatibility with go-app HTML components.
func (c *blazarItem) On(name string, eventHandler app.EventHandler, options ...app.EventOption) *blazarItem {
	c.MixOn(name, eventHandler, options...)
	return c
}

// OnClick invokes the specified handler when the element is clicked.
//
// This is for compatibility with go-app HTML components.
func (c *blazarItem) OnClick(function func(ctx app.Context, e app.Event)) *blazarItem {
	c.MixOnClick(function)
	return c
}

// OnDoubleClick invokes the specified handler when the element is double-clicked.
//
// This is for compatibility with go-app HTML components.
func (c *blazarItem) OnDoubleClick(function func(ctx app.Context, e app.Event)) *blazarItem {
	c.MixOnDoubleClick(function)
	return c
}

// OnMouseUp invokes the specified handler when the mouse button is released.
//
// This is for compatibility with go-app HTML components.
func (c *blazarItem) OnMouseUp(function func(ctx app.Context, e app.Event)) *blazarItem {
	c.MixOnMouseUp(function)
	return c
}

// OnMouseDown invokes the specified handler when the mouse button is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarItem) OnMouseDown(function func(ctx app.Context, e app.Event)) *blazarItem {
	c.MixOnMouseDown(function)
	return c
}

// OnKeyDown invokes the specified handler when a key is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarItem) OnKeyDown(function func(ctx app.Context, e app.Event)) *blazarItem {
	c.MixOnKeyDown(function)
	return c
}

// OnKeyPress invokes the specified handler when a key is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarItem) OnKeyPress(function func(ctx app.Context, e app.Event)) *blazarItem {
	c.MixOnKeyPress(function)
	return c
}

// OnKeyUp invokes the specified handler when a key is released.
//
// This is for compatibility with go-app HTML components.
func (c *blazarItem) OnKeyUp(function func(ctx app.Context, e app.Event)) *blazarItem {
	c.MixOnKeyUp(function)
	return c
}
