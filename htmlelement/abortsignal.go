package htmlelement

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// The AbortSignal interface represents a signal object that allows you to communicate with an asynchronous operation (such as a fetch request) and abort it if required via an AbortController object.
//
// See: https://developer.mozilla.org/en-US/docs/Web/API/AbortSignal
type AbortSignal interface {
	EventTarget

	Aborted() bool
	Reason() app.Value
	ThrowIfAborted()
}

var _ EventTarget = (AbortSignal)(nil)
