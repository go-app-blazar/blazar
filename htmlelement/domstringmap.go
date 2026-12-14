package htmlelement

type DOMStringMap interface {
	Get(key string) string
	Set(key string, value string)
	Delete(key string)
	Has(key string) bool
	Keys() []string
}
