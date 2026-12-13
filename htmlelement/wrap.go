package htmlelement

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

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

type wrapperStruct struct {
	instanceOf string
	function   func(value app.Value) Node
}

var wrappers []wrapperStruct

func RegisterWrapper(instanceOf string, function func(value app.Value) Node) {
	wrappers = append(wrappers, wrapperStruct{instanceOf: instanceOf, function: function})
}

func init() {
	RegisterWrapper("EventTarget", func(value app.Value) Node {
		return NewEventTargetImplementation(value)
	})
	RegisterWrapper("Node", func(value app.Value) Node {
		return NewNodeImplementation(value)
	})
	RegisterWrapper("Element", func(value app.Value) Node {
		return NewElementImplementation(value)
	})
	RegisterWrapper("HTMLElement", func(value app.Value) Node {
		return NewHTMLElementImplementation(value)
	})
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

	for _, wrapperStruct := range slices.Backward(wrappers) {
		if app.Window().Get(wrapperStruct.instanceOf).Type() == app.TypeFunction && value.InstanceOf(app.Window().Get(wrapperStruct.instanceOf)) {
			return wrapperStruct.function(value), nil
		}
	}

	names := []string{}
	for _, wrapperStruct := range wrappers {
		names = append(names, wrapperStruct.instanceOf)
	}

	return nil, errors.New("value is not an instance of: " + strings.Join(names, ", "))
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
