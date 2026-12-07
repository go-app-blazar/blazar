package blazar

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// On invokes the specified handler when the corresponding event is triggered.
//
// This is for compatibility with go-app HTML components.
func (c *blazarInput[T]) On(name string, eventHandler app.EventHandler, options ...app.EventOption) *blazarInput[T] {
	c.MixOn(name, eventHandler, options...)
	return c
}

// OnClick invokes the specified handler when the element is clicked.
//
// This is for compatibility with go-app HTML components.
func (c *blazarInput[T]) OnClick(function func(ctx app.Context, e app.Event)) *blazarInput[T] {
	c.MixOnClick(function)
	return c
}

// OnDoubleClick invokes the specified handler when the element is double-clicked.
//
// This is for compatibility with go-app HTML components.
func (c *blazarInput[T]) OnDoubleClick(function func(ctx app.Context, e app.Event)) *blazarInput[T] {
	c.MixOnDoubleClick(function)
	return c
}

// OnMouseUp invokes the specified handler when the mouse button is released.
//
// This is for compatibility with go-app HTML components.
func (c *blazarInput[T]) OnMouseUp(function func(ctx app.Context, e app.Event)) *blazarInput[T] {
	c.MixOnMouseUp(function)
	return c
}

// OnMouseDown invokes the specified handler when the mouse button is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarInput[T]) OnMouseDown(function func(ctx app.Context, e app.Event)) *blazarInput[T] {
	c.MixOnMouseDown(function)
	return c
}

// OnKeyDown invokes the specified handler when a key is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarInput[T]) OnKeyDown(function func(ctx app.Context, e app.Event)) *blazarInput[T] {
	c.MixOnKeyDown(function)
	return c
}

// OnKeyPress invokes the specified handler when a key is pressed.
//
// This is for compatibility with go-app HTML components.
func (c *blazarInput[T]) OnKeyPress(function func(ctx app.Context, e app.Event)) *blazarInput[T] {
	c.MixOnKeyPress(function)
	return c
}

// OnKeyUp invokes the specified handler when a key is released.
//
// This is for compatibility with go-app HTML components.
func (c *blazarInput[T]) OnKeyUp(function func(ctx app.Context, e app.Event)) *blazarInput[T] {
	c.MixOnKeyUp(function)
	return c
}
