package htmlelement

import "github.com/maxence-charriere/go-app/v11/pkg/app"

type NodeImplementation struct {
	EventTargetImplementation
}

var _ Node = (*NodeImplementation)(nil)

func NewNodeImplementation(rawValue app.Value) *NodeImplementation {
	return &NodeImplementation{EventTargetImplementation: *NewEventTargetImplementation(rawValue)}
}
