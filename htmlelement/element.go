package htmlelement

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
type Element interface {
	Node

	ClassList() DOMTokenList
	ClassName() string
	Closest(selector string) Element
	QuerySelector(selector string) Element
	QuerySelectorAll(selector string) []Element
}

type element struct {
	node
}

// The read-only classList property of the Element interface contains a live DOMTokenList collection representing the class attribute of the element.
// This can then be used to manipulate the class list.
//
// Using classList is a convenient alternative to accessing an element's list of classes as a space-delimited string via element.className.
func (e *element) ClassList() DOMTokenList {
	return MustDOMTokenList(e.rawValue.Get("classList"))
}

// The className property of the Element interface reflects the element's class content attribute.
func (e *element) ClassName() string {
	return e.rawValue.Get("className").String()
}

// The closest() method of the Element interface traverses the element and its parents (heading toward the document root) until it finds a node that matches the specified CSS selector.
func (e *element) Closest(selector string) Element {
	result := e.rawValue.Call("closest", selector)
	if result.IsNull() {
		return nil
	}
	if result.Equal(e.rawValue) {
		return e
	}
	return MustWrapAs[Element](result)
}

// The querySelector() method of the Element interface returns the first element that is a descendant of the element on which it is invoked that matches the specified group of selectors.
func (e *element) QuerySelector(selector string) Element {
	result := e.rawValue.Call("querySelector", selector)
	if result.IsNull() {
		return nil
	}
	return MustWrapAs[Element](result)
}

// The Element method querySelectorAll() returns a static (not live) NodeList representing a list of elements matching the specified group of selectors which are descendants of the element on which the method was called.
func (e *element) QuerySelectorAll(selector string) []Element {
	result := e.rawValue.Call("querySelectorAll", selector)
	if result.IsNull() {
		return nil
	}
	elements := []Element{}
	for i := range result.Get("length").Int() {
		elements = append(elements, MustWrapAs[Element](result.Call("item", i)))
	}
	return elements
}
