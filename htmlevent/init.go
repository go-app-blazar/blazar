package htmlevent

import (
	"github.com/go-app-blazar/appvalue"
	"github.com/go-app-blazar/blazar/htmlelement"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// init registers the unmarshalers for the htmlelement.EventTarget and htmlelement.Element types.
func init() {
	appvalue.RegisterUnmarshaler(UnmarshalJavascriptEventTarget)
	appvalue.RegisterUnmarshaler(UnmarshalJavascriptElement)
}

// UnmarshalJavascriptEventTarget unmarshals an app.Value into an htmlelement.EventTarget.
func UnmarshalJavascriptEventTarget(value app.Value) (htmlelement.EventTarget, error) {
	if value.IsUndefined() {
		return nil, nil
	}
	if value.IsNull() {
		return nil, nil
	}

	v, err := htmlelement.WrapAs[htmlelement.EventTarget](value)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// UnmarshalJavascriptElement unmarshals an app.Value into an htmlelement.Element.
func UnmarshalJavascriptElement(value app.Value) (htmlelement.Element, error) {
	if value.IsUndefined() {
		return nil, nil
	}
	if value.IsNull() {
		return nil, nil
	}

	v, err := htmlelement.WrapAs[htmlelement.Element](value)
	if err != nil {
		return nil, err
	}
	return v, nil
}
