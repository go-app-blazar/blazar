package htmlelement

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
