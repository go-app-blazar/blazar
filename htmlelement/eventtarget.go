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

var _ app.Wrapper = (EventTarget)(nil)

type AddEventListenerOptions struct {
	Capture bool
	Once    bool
	Passive bool
	//Signal  // TODO: Support AbortSignal.
}

type RemoveEventListenerOptions struct {
	Capture bool
}
