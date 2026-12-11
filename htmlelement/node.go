package htmlelement

import "github.com/maxence-charriere/go-app/v11/pkg/app"

// The DOM Node interface is an abstract base class upon which many other DOM API objects are based, thus letting those object types be used similarly and often interchangeably.
// As an abstract class, there is no such thing as a plain Node object.
// All objects that implement Node functionality are based on one of its subclasses. Most notable are Document, Element, and DocumentFragment.
//
// In addition, every kind of DOM node is represented by an interface based on Node.
// These include Attr, CharacterData (which Text, Comment, CDATASection and ProcessingInstruction are all based on), and DocumentType.
//
// In some cases, a particular feature of the base Node interface may not apply to one of its child interfaces; in that case, the inheriting node may return null or throw an exception, depending on circumstances.
// For example, attempting to add children to a node type that cannot have children will throw an exception.
//
// See: https://developer.mozilla.org/en-US/docs/Web/API/Node
type Node interface {
	GetRawValue() app.Value
}

type node struct {
	rawValue app.Value
}

func (n *node) GetRawValue() app.Value {
	return n.rawValue
}
