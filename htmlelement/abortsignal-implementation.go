package htmlelement

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type AbortSignalImplementation struct {
	EventTargetImplementation
}

var _ AbortSignal = (*AbortSignalImplementation)(nil)
var _ app.Wrapper = (*AbortSignalImplementation)(nil)

func (m *AbortSignalImplementation) Aborted() bool {
	return m.JSValue().Get("aborted").Bool()
}

func (m *AbortSignalImplementation) Reason() app.Value {
	return m.JSValue().Get("reason")
}

func (m *AbortSignalImplementation) ThrowIfAborted() {
	m.JSValue().Call("throwIfAborted")
}
