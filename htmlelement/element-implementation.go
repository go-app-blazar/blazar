package htmlelement

import "github.com/maxence-charriere/go-app/v11/pkg/app"

type ElementImplementation struct {
	NodeImplementation
}

var _ Element = (*ElementImplementation)(nil)

func NewElementImplementation(rawValue app.Value) *ElementImplementation {
	return &ElementImplementation{NodeImplementation: *NewNodeImplementation(rawValue)}
}

// The read-only classList property of the Element interface contains a live DOMTokenList collection representing the class attribute of the element.
// This can then be used to manipulate the class list.
//
// Using classList is a convenient alternative to accessing an element's list of classes as a space-delimited string via element.className.
func (e *ElementImplementation) ClassList() DOMTokenList {
	return MustDOMTokenList(e.rawValue.Get("classList"))
}

// The className property of the Element interface reflects the element's class content attribute.
func (e *ElementImplementation) ClassName() string {
	return e.rawValue.Get("className").String()
}

// The closest() method of the Element interface traverses the element and its parents (heading toward the document root) until it finds a node that matches the specified CSS selector.
func (e *ElementImplementation) Closest(selector string) Element {
	result := e.rawValue.Call("closest", selector)
	if result.IsNull() {
		return nil
	}
	if result.Equal(e.rawValue) {
		return e
	}
	return MustWrapAs[Element](result)
}

// The matches() method of the Element interface tests whether the element would be selected by the specified CSS selector.
func (e *ElementImplementation) Matches(selector string) bool {
	return e.rawValue.Call("matches", selector).Bool()
}

// The querySelector() method of the Element interface returns the first element that is a descendant of the element on which it is invoked that matches the specified group of selectors.
func (e *ElementImplementation) QuerySelector(selector string) Element {
	result := e.rawValue.Call("querySelector", selector)
	if result.IsNull() {
		return nil
	}
	return MustWrapAs[Element](result)
}

// The Element method querySelectorAll() returns a static (not live) NodeList representing a list of elements matching the specified group of selectors which are descendants of the element on which the method was called.
func (e *ElementImplementation) QuerySelectorAll(selector string) []Element {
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
