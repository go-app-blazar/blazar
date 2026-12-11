package htmlelement

// The HTMLElement interface represents any HTML element. Some elements directly implement this interface, while others implement it via an interface that inherits it.
//
// See: https://developer.mozilla.org/en-US/docs/Web/API/HTMLElement
type HTMLElement interface {
	Element

	Dataset() DOMStringMap
}

type htmlElement struct {
	element
}

func (h *htmlElement) Dataset() DOMStringMap {
	return MustDOMStringMap(h.rawValue.Get("dataset"))
}
