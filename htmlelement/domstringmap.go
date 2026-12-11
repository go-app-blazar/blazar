package htmlelement

import (
	"slices"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type DOMStringMap interface {
	Get(key string) string
	Set(key string, value string)
	Delete(key string)
	Has(key string) bool
	Keys() []string
}

type domStringMap struct {
	rawValue app.Value
}

func MustDOMStringMap(value app.Value) DOMStringMap {
	return &domStringMap{rawValue: value}
}

func (d *domStringMap) Get(key string) string {
	return d.rawValue.Get(key).String()
}

func (d *domStringMap) Set(key string, value string) {
	d.rawValue.Set(key, value)
}

func (d *domStringMap) Delete(key string) {
	d.rawValue.Delete(key)
}

func (d *domStringMap) Has(key string) bool {
	return slices.Contains(d.Keys(), key)
}

func (d *domStringMap) Keys() []string {
	keyList := app.Window().Get("Object").Call("keys", d.rawValue)
	if keyList.IsNull() {
		return nil
	}
	keys := []string{}
	for i := range keyList.Get("length").Int() {
		keys = append(keys, keyList.Call("item", i).String())
	}
	return keys
}
