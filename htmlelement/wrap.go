package htmlelement

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func MustWrap(value app.Value) Node {
	v, err := Wrap(value)
	if err != nil {
		panic(err)
	}
	return v
}

func MustWrapAs[T any](value app.Value) T {
	v, err := WrapAs[T](value)
	if err != nil {
		panic(err)
	}
	return v
}

func Wrap(value app.Value) (Node, error) {
	if value == nil {
		return nil, fmt.Errorf("value is nil")
	}
	if value.IsUndefined() {
		return nil, fmt.Errorf("value is undefined")
	}
	if value.IsNull() {
		return nil, fmt.Errorf("value is null")
	}

	if app.Window().Get("HTMLElement").Type() == app.TypeFunction && value.InstanceOf(app.Window().Get("HTMLElement")) {
		return &htmlElement{element: element{node: node{eventTarget: eventTarget{rawValue: value}}}}, nil
	}
	if app.Window().Get("Element").Type() == app.TypeFunction && value.InstanceOf(app.Window().Get("Element")) {
		return &element{node: node{eventTarget: eventTarget{rawValue: value}}}, nil
	}
	if app.Window().Get("Node").Type() == app.TypeFunction && value.InstanceOf(app.Window().Get("Node")) {
		return &node{eventTarget: eventTarget{rawValue: value}}, nil
	}
	if app.Window().Get("EventTarget").Type() == app.TypeFunction && value.InstanceOf(app.Window().Get("EventTarget")) {
		return &eventTarget{rawValue: value}, nil
	}

	return nil, errors.New("value is not a valid HTMLElement, Element, Node, or EventTarget")
}

func WrapAs[T any](value app.Value) (T, error) {
	v, err := Wrap(value)
	if err != nil {
		return *new(T), err
	}

	i, ok := v.(T)
	if !ok {
		return *new(T), fmt.Errorf("value is not a valid %s; it is %T", reflect.TypeFor[T]().Name(), v)
	}

	return i, nil
}
