package htmlelement

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type EventTargetImplementation struct {
	rawValue app.Value
}

var _ EventTarget = (*EventTargetImplementation)(nil)

func NewEventTargetImplementation(rawValue app.Value) *EventTargetImplementation {
	return &EventTargetImplementation{rawValue: rawValue}
}

func (t *EventTargetImplementation) JSValue() app.Value {
	return t.rawValue
}

func (t *EventTargetImplementation) AddEventListener(name string, listener app.Func, options AddEventListenerOptions) {
	jsOptions := app.ValueOf(map[string]any{})
	if options.Capture {
		jsOptions.Set("capture", true)
	}
	if options.Once {
		jsOptions.Set("once", true)
	}
	if options.Passive {
		jsOptions.Set("passive", true)
	}
	if options.Signal != nil {
		jsOptions.Set("signal", options.Signal)
	}
	t.JSValue().Call("addEventListener", name, listener, jsOptions)
}

func (t *EventTargetImplementation) RemoveEventListener(name string, listener app.Func, options RemoveEventListenerOptions) {
	jsOptions := app.ValueOf(map[string]any{})
	if options.Capture {
		jsOptions.Set("capture", true)
	}
	t.JSValue().Call("removeEventListener", name, listener, jsOptions)
}
