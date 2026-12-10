package htmlelement

import "github.com/maxence-charriere/go-app/v11/pkg/app"

// The HTMLElement interface represents any HTML element. Some elements directly implement this interface, while others implement it via an interface that inherits it.
//
// See: https://developer.mozilla.org/en-US/docs/Web/API/HTMLElement
type HTMLElement struct {
	Element
}

func MustHTMLElement(value app.Value) *HTMLElement {
	if value.IsNull() {
		panic("value is null")
	}
	if !value.InstanceOf(app.Window().Get("HTMLElement")) {
		panic("value is not an HTMLElement")
	}
	return &HTMLElement{Element: Element{Node: Node{rawValue: value}}}
}
