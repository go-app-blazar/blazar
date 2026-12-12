package htmlelement

import "github.com/maxence-charriere/go-app/v11/pkg/app"

// The EventTarget interface is implemented by objects that can receive events and may have listeners for them.
// In other words, any target of events implements the methods associated with this interface.
//
// Element, and its children, as well as Document and Window, are the most common event targets, but other objects can be event targets, too.
// For example IDBRequest, AudioNode, and AudioContext are also event targets.
//
// Many event targets (including elements, documents, and windows) also support registering event handlers via onevent properties and attributes.
//
// See: https://developer.mozilla.org/en-US/docs/Web/API/EventTarget
type EventTarget interface {
	JSValue() app.Value

	AddEventListener(name string, listener app.Func, options AddEventListenerOptions)
	RemoveEventListener(name string, listener app.Func, options RemoveEventListenerOptions)
	// TODO: DispatchEvent(event app.Event)
}

var _ app.Wrapper = (*node)(nil)

type AddEventListenerOptions struct {
	Capture bool
	Once    bool
	Passive bool
	//Signal  // TODO: Support AbortSignal.
}

type RemoveEventListenerOptions struct {
	Capture bool
}

type eventTarget struct {
	rawValue app.Value
}

func (t *eventTarget) JSValue() app.Value {
	return t.rawValue
}

func (t *eventTarget) AddEventListener(name string, listener app.Func, options AddEventListenerOptions) {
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
	// TODO: Support AbortSignal.
	t.rawValue.Call("addEventListener", name, listener, options)
}

func (t *eventTarget) RemoveEventListener(name string, listener app.Func, options RemoveEventListenerOptions) {
	jsOptions := app.ValueOf(map[string]any{})
	if options.Capture {
		jsOptions.Set("capture", true)
	}
	t.rawValue.Call("removeEventListener", name, listener, jsOptions)
}
