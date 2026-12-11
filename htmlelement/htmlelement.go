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

type htmlElement struct {
	element
}

func (h *htmlElement) Dataset() DOMStringMap {
	return MustDOMStringMap(h.rawValue.Get("dataset"))
}

func (h *htmlElement) Blur() {
	h.rawValue.Call("blur")
}

func (h *htmlElement) Click() {
	h.rawValue.Call("click")
}

func (h *htmlElement) Focus() {
	h.rawValue.Call("focus")
}

func (h *htmlElement) HidePopover() {
	h.rawValue.Call("hidePopover")
}

func (h *htmlElement) ShowPopover() {
	h.rawValue.Call("showPopover")
}

type TogglePopoverOptions struct {
	Force  *bool
	Source app.Wrapper
}

func (h *htmlElement) TogglePopover(options TogglePopoverOptions) {
	jsOptions := app.ValueOf(map[string]any{})
	if options.Force != nil {
		jsOptions.Set("force", *options.Force)
	}
	if options.Source != nil {
		jsOptions.Set("source", options.Source)
	}

	h.rawValue.Call("togglePopover", jsOptions)
}
