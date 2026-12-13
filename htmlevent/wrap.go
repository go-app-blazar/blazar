package htmlevent

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// WrapEvent wraps a generic Event handler suitable for use with app.UI.On().
func WrapEvent(function func(ctx app.Context, e Event)) app.EventHandler {
	return func(ctx app.Context, e app.Event) {
		event := MustParseAs[Event](e)
		function(ctx, event)
	}
}

// WrapEventAs wraps a generic Event handler suitable for use with app.UI.On().
func WrapEventAs[T any](function func(ctx app.Context, e T)) app.EventHandler {
	return func(ctx app.Context, e app.Event) {
		event := MustParseAs[T](e)
		function(ctx, event)
	}
}

// WrapInputEvent returns a InputEvent handler suitable for use with app.UI.On().
//
// Deprecated: Use WrapEventAs instead.
func WrapInputEvent(function func(ctx app.Context, e InputEvent)) app.EventHandler {
	return WrapEventAs(function)
}

// WrapKeyboardEvent returns a KeyboardEvent handler suitable for use with app.UI.On().
//
// Deprecated: Use WrapEventAs instead.
func WrapKeyboardEvent(function func(ctx app.Context, e KeyboardEvent)) app.EventHandler {
	return WrapEventAs(function)
}

// WrapMouseEvent returns a MouseEvent handler suitable for use with app.UI.On().
//
// Deprecated: Use WrapEventAs instead.
func WrapMouseEvent(function func(ctx app.Context, e MouseEvent)) app.EventHandler {
	return WrapEventAs(function)
}
