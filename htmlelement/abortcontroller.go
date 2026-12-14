package htmlelement

// The AbortController interface represents a controller object that allows you to abort one or more Web requests as and when desired.
//
// You can create a new AbortController object using the AbortController() constructor.
// Communicating with an asynchronous operation is done using an AbortSignal object.
//
// See: https://developer.mozilla.org/en-US/docs/Web/API/AbortController
type AbortController interface {
	Signal() AbortSignal
	Abort()
}
