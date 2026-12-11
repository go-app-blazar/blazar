// package htmlelement provides a wrapper around the DOM elements so that they can be used easily at runtime.
//
// To use the interfaces provided by this package, call one of the Wrap functions to wrap an app.Value.
//
// For example:
//
//	e := htmlelement.MustWrapAs[htmlelement.Element](ctx.JSSrc())
//
// will wrap the value of ctx.JSSrc() as an htmlelement.Element.
// That variable can then use Closest and QuerySelector, for example, to do runtime DOM navigation.
//
// The Wrap functions will return an error if the value cannot be wrapped by this package.
package htmlelement
