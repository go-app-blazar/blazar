package htmlelement

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func NewAbortController() AbortController {
	return &AbortControllerImplementation{
		rawValue: app.Window().Get("AbortController").New(),
	}
}

type AbortControllerImplementation struct {
	rawValue app.Value
}

var _ AbortController = (*AbortControllerImplementation)(nil)

func (m *AbortControllerImplementation) Signal() AbortSignal {
	return &AbortSignalImplementation{
		EventTargetImplementation: *NewEventTargetImplementation(m.rawValue.Get("signal")),
	}
}

func (m *AbortControllerImplementation) Abort() {
	m.rawValue.Call("abort")
}
