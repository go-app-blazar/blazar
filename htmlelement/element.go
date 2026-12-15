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
	Matches(selector string) bool
	QuerySelector(selector string) Element
	QuerySelectorAll(selector string) []Element
}

var _ Node = (Element)(nil)
