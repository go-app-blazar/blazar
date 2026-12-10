package htmlelement

import "github.com/maxence-charriere/go-app/v11/pkg/app"

// Element is the most general base class from which all element objects (i.e., objects that represent elements) in a Document inherit.\
// It only has methods and properties common to all kinds of elements. More specific classes inherit from Element.
//
// For example, the HTMLElement interface is the base interface for HTML elements.
// Similarly, the SVGElement interface is the basis for all SVG elements, and the MathMLElement interface is the base interface for MathML elements.
// Most functionality is specified further down the class hierarchy.
//
// Languages outside the realm of the Web platform, like XUL through the XULElement interface, also implement Element.
//
// See: https://developer.mozilla.org/en-US/docs/Web/API/Element
type Element struct {
	Node
}

func MustElement(value app.Value) *Element {
	if value.IsNull() {
		panic("value is null")
	}
	if !value.InstanceOf(app.Window().Get("Element")) {
		panic("value is not an Element")
	}
	return &Element{Node: Node{rawValue: value}}
}

// The className property of the Element interface reflects the element's class content attribute.
func (e *Element) ClassName() string {
	return e.rawValue.Get("className").String()
}

// The closest() method of the Element interface traverses the element and its parents (heading toward the document root) until it finds a node that matches the specified CSS selector.
func (e *Element) Closest(selector string) *Element {
	result := e.rawValue.Call("closest", selector)
	if result.IsNull() {
		return nil
	}
	if result.Equal(e.rawValue) {
		return e
	}
	return &Element{Node: Node{rawValue: result}}
}

// The querySelector() method of the Element interface returns the first element that is a descendant of the element on which it is invoked that matches the specified group of selectors.
func (e *Element) QuerySelector(selector string) *Element {
	result := e.rawValue.Call("querySelector", selector)
	if result.IsNull() {
		return nil
	}
	return &Element{Node: Node{rawValue: result}}
}

// The Element method querySelectorAll() returns a static (not live) NodeList representing a list of elements matching the specified group of selectors which are descendants of the element on which the method was called.
func (e *Element) QuerySelectorAll(selector string) []*Element {
	result := e.rawValue.Call("querySelectorAll", selector)
	if result.IsNull() {
		return nil
	}
	elements := []*Element{}
	for i := range result.Get("length").Int() {
		elements = append(elements, &Element{Node: Node{rawValue: result.Call("item", i)}})
	}
	return elements
}
