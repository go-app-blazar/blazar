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

// WrapInputEvent returns a InputEvent handler suitable for use with app.UI.On().
func WrapInputEvent(function func(ctx app.Context, e InputEvent)) app.EventHandler {
	return func(ctx app.Context, e app.Event) {
		inputEvent := MustParseAs[InputEvent](e)
		function(ctx, inputEvent)
	}
}

// WrapKeyboardEvent returns a KeyboardEvent handler suitable for use with app.UI.On().
func WrapKeyboardEvent(function func(ctx app.Context, e KeyboardEvent)) app.EventHandler {
	return func(ctx app.Context, e app.Event) {
		keyboardEvent := MustParseAs[KeyboardEvent](e)
		function(ctx, keyboardEvent)
	}
}

// WrapMouseEvent returns a MouseEvent handler suitable for use with app.UI.On().
func WrapMouseEvent(function func(ctx app.Context, e MouseEvent)) app.EventHandler {
	return func(ctx app.Context, e app.Event) {
		mouseEvent := MustParseAs[MouseEvent](e)
		function(ctx, mouseEvent)
	}
}
