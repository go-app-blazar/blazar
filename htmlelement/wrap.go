package htmlelement

import (
	"errors"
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
	if value.IsNull() {
		return nil, errors.New("value is null")
	}

	if value.InstanceOf(app.Window().Get("HTMLElement")) {
		return &htmlElement{element: element{node: node{rawValue: value}}}, nil
	}
	if value.InstanceOf(app.Window().Get("Element")) {
		return &element{node: node{rawValue: value}}, nil
	}
	if value.InstanceOf(app.Window().Get("Node")) {
		return &node{rawValue: value}, nil
	}

	return nil, errors.New("value is not a valid HTMLElement, Element, or Node")
}

func WrapAs[T any](value app.Value) (T, error) {
	v, err := Wrap(value)
	if err != nil {
		return *new(T), err
	}

	i, ok := v.(T)
	if !ok {
		return *new(T), errors.New("value is not a valid " + reflect.TypeFor[T]().Name())
	}

	return i, nil
}
