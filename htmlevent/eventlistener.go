package htmlevent

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func WrapEventListener[T any](function func(event T)) app.Func {
	return app.FuncOf(func(this app.Value, args []app.Value) any {
		event := MustParseAs[T](app.Event{Value: args[0]})

		function(event)

		return nil
	})
}
