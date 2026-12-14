package htmlelement

import "github.com/maxence-charriere/go-app/v11/pkg/app"

// The HTMLElement interface represents any HTML element. Some elements directly implement this interface, while others implement it via an interface that inherits it.
//
// See: https://developer.mozilla.org/en-US/docs/Web/API/HTMLElement
type HTMLElement interface {
	Element

	Dataset() DOMStringMap

	Blur()
	Click()
	Focus() // TODO: Support options.
	HidePopover()
	ShowPopover() // TODO: Support options.
	TogglePopover(TogglePopoverOptions)
}

var _ Element = (HTMLElement)(nil)

type TogglePopoverOptions struct {
	Force  *bool
	Source app.Wrapper
}
