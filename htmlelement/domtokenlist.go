package htmlelement

import (
	"strings"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type DOMTokenList interface {
	Length() int
	Value() string

	Item(index int) string
	Contains(token string) bool
	Add(tokens ...string)
	Remove(token string)
	Replace(oldToken, newToken string)
	Supports(token string) bool
	Toggle(token string) bool // TODO: Support the extra "force" parameter.
	Entries() []string
}

type domTokenList struct {
	rawValue app.Value
}

func MustDOMTokenList(value app.Value) DOMTokenList {
	return &domTokenList{rawValue: value}
}

func (d *domTokenList) Length() int {
	return d.rawValue.Get("length").Int()
}

func (d *domTokenList) Value() string {
	return d.rawValue.Get("value").String()
}

func (d *domTokenList) Item(index int) string {
	return d.rawValue.Call("item", index).String()
}

func (d *domTokenList) Contains(token string) bool {
	return d.rawValue.Call("contains", token).Bool()
}

func (d *domTokenList) Add(tokens ...string) {
	var args []any
	for _, token := range tokens {
		args = append(args, token)
	}
	d.rawValue.Call("add", args...)
}

func (d *domTokenList) Remove(token string) {
	d.rawValue.Call("remove", token)
}

func (d *domTokenList) Replace(oldToken, newToken string) {
	d.rawValue.Call("replace", oldToken, newToken)
}

func (d *domTokenList) Supports(token string) bool {
	return d.rawValue.Call("supports", token).Bool()
}

func (d *domTokenList) Toggle(token string) bool {
	return d.rawValue.Call("toggle", token).Bool()
}

func (d *domTokenList) Entries() []string {
	value := d.Value()
	entries := strings.Split(value, " ")
	return entries
}
