package htmlelement

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type HTMLElementImplementation struct {
	ElementImplementation
}

var _ HTMLElement = (*HTMLElementImplementation)(nil)

func NewHTMLElementImplementation(rawValue app.Value) *HTMLElementImplementation {
	return &HTMLElementImplementation{ElementImplementation: *NewElementImplementation(rawValue)}
}

func (h *HTMLElementImplementation) Dataset() DOMStringMap {
	return MustDOMStringMap(h.rawValue.Get("dataset"))
}

func (h *HTMLElementImplementation) Blur() {
	h.rawValue.Call("blur")
}

func (h *HTMLElementImplementation) Click() {
	h.rawValue.Call("click")
}

func (h *HTMLElementImplementation) Focus() {
	h.rawValue.Call("focus")
}

func (h *HTMLElementImplementation) HidePopover() {
	h.rawValue.Call("hidePopover")
}

func (h *HTMLElementImplementation) ShowPopover() {
	h.rawValue.Call("showPopover")
}

func (h *HTMLElementImplementation) TogglePopover(options TogglePopoverOptions) {
	jsOptions := app.ValueOf(map[string]any{})
	if options.Force != nil {
		jsOptions.Set("force", *options.Force)
	}
	if options.Source != nil {
		jsOptions.Set("source", options.Source)
	}

	h.rawValue.Call("togglePopover", jsOptions)
}
