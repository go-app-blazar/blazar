package htmlevent

import (
	"github.com/go-app-blazar/blazar/htmlelement"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

const (
	EventChange      = "change"
	EventClick       = "click"
	EventDoubleClick = "dblclick"
	EventInput       = "input"
	EventKeyDown     = "keydown"
	EventKeyPress    = "keypress"
	EventKeyUp       = "keyup"
	EventMouseDown   = "mousedown"
	EventMouseUp     = "mouseup"
	EventToggle      = "toggle"
)

// JSEvent is the base event type for all JavaScript events.
type JSEvent struct {
	RawEvent app.Value `javascript:"@this"` // This is the original event object.
}

// Event returns the original event object.
func (e *JSEvent) Event() app.Event {
	return app.Event{Value: e.RawEvent}
}

// PreventDefault cancels the event if it is cancelable. The default action that
// belongs to the event will not occur.
func (e *JSEvent) PreventDefault() {
	e.RawEvent.Call("preventDefault")
}

// If several listeners are attached to the same element for the same event type,
// they are called in the order in which they were added. If
// StopImmediatePropagation() is invoked during one such call, no remaining
// listeners will be called, either on that element or any other element.
func (e *JSEvent) StopImmediatePropagation() {
	e.RawEvent.Call("stopImmediatePropagation")
}

// Event is the base event type.
// See: https://developer.mozilla.org/en-US/docs/Web/API/Event
type Event struct {
	JSEvent
	Bubbles          bool         `javascript:"bubbles"`
	Cancelable       bool         `javascript:"cancelable"`
	Composed         bool         `javascript:"composed"`
	CurrentTarget    *EventTarget `javascript:"currentTarget"`
	DefaultPrevented bool         `javascript:"defaultPrevented"`
	EventPhase       int          `javascript:"eventPhase"`
	IsTrusted        bool         `javascript:"isTrusted"`
	Target           *EventTarget `javascript:"target"`
	TimeStamp        int64        `javascript:"timeStamp"`
	Type             string       `javascript:"type"`
}

// UIEvent is the base event type for UI events.
// See: https://developer.mozilla.org/en-US/docs/Web/API/UIEvent
type UIEvent struct {
	Event
	Detail int       `javascript:"detail"`
	View   app.Value `javascript:"view"`
}

// InputEvent is the event type for input events.
// See: https://developer.mozilla.org/en-US/docs/Web/API/InputEvent
type InputEvent struct {
	UIEvent
	Data         string    `javascript:"data"`
	DataTransfer app.Value `javascript:"dataTransfer"` // TODO: Build out the DataTransfer struct.
	InputType    string    `javascript:"inputType"`
	IsComposing  bool      `javascript:"isComposing"`
}

// KeyboardEvent is the event type for keyboard events.
// See: https://developer.mozilla.org/en-US/docs/Web/API/KeyboardEvent
type KeyboardEvent struct {
	UIEvent
	Code        string `javascript:"code"`
	CtrlKey     bool   `javascript:"ctrlKey"`
	IsComposing bool   `javascript:"isComposing"`
	Key         string `javascript:"key"`
	Location    int    `javascript:"location"`
	MetaKey     bool   `javascript:"metaKey"`
	Repeat      bool   `javascript:"repeat"`
	ShiftKey    bool   `javascript:"shiftKey"`
}

// MouseEvent is the event type for mouse events.
// See: https://developer.mozilla.org/en-US/docs/Web/API/MouseEvent
type MouseEvent struct {
	UIEvent
	AltKey        bool         `javascript:"altKey"`
	Button        int          `javascript:"button"`
	Buttons       int          `javascript:"buttons"`
	ClientX       int          `javascript:"clientX"`
	ClientY       int          `javascript:"clientY"`
	CtrlKey       bool         `javascript:"ctrlKey"`
	MetaKey       bool         `javascript:"metaKey"`
	MovementX     int          `javascript:"movementX"`
	MovementY     int          `javascript:"movementY"`
	OffsetX       int          `javascript:"offsetX"`
	OffsetY       int          `javascript:"offsetY"`
	PageX         int          `javascript:"pageX"`
	PageY         int          `javascript:"pageY"`
	RelatedTarget *EventTarget `javascript:"relatedTarget"`
	ScreenX       int          `javascript:"screenX"`
	ScreenY       int          `javascript:"screenY"`
	ShiftKey      bool         `javascript:"shiftKey"`
}

const (
	PointerEventPointerOver        = "pointerover"
	PointerEventPointerEnter       = "pointerenter"
	PointerEventPointerDown        = "pointerdown"
	PointerEventPointerMove        = "pointermove"
	PointerEventPointerRawUpdate   = "pointerrawupdate"
	PointerEventPointerUp          = "pointerup"
	PointerEventPointerCancel      = "pointercancel"
	PointerEventPointerOut         = "pointerout"
	PointerEventPointerLeave       = "pointerleave"
	PointerEventGotPointerCapture  = "gotpointercapture"
	PointerEventLostPointerCapture = "lostpointercapture"
)

// PointerEvent is the event type for pointer events.
// See: https://developer.mozilla.org/en-US/docs/Web/API/PointerEvent
type PointerEvent struct {
	MouseEvent
	AltitudeAngle      float64 `javascript:"altitudeAngle"`
	AzimuthAngle       float64 `javascript:"azimuthAngle"`
	PersistentDeviceID int     `javascript:"persistentDeviceId"`
	PointerID          int     `javascript:"pointerId"`
	Width              int     `javascript:"width"`
	Height             int     `javascript:"height"`
	Pressure           float64 `javascript:"pressure"`
	TangentialPressure float64 `javascript:"tangentialPressure"`
	TiltX              int     `javascript:"tiltX"`
	TiltY              int     `javascript:"tiltY"`
	Twist              float64 `javascript:"twist"`
	PointerType        string  `javascript:"pointerType"`
	IsPrimary          bool    `javascript:"isPrimary"`
}

// Toggle is the event type for toggle events.
// See: https://developer.mozilla.org/en-US/docs/Web/API/ToggleEvent
type Toggle struct {
	Event
	OldState string   `javascript:"oldState"`
	NewState string   `javascript:"newState"`
	Source   *Element `javascript:"source"`
}

type EventTarget struct {
	target htmlelement.EventTarget
}

var _ app.Wrapper = (*EventTarget)(nil)

func (e *EventTarget) JSValue() app.Value {
	return e.target.JSValue()
}

func (e *EventTarget) Interface() htmlelement.EventTarget {
	return e.target
}

func (e *EventTarget) UnmarshalJavascript(value app.Value) error {
	if value.IsUndefined() {
		return nil
	}
	if value.IsNull() {
		return nil
	}

	v, err := htmlelement.WrapAs[htmlelement.EventTarget](value)
	if err != nil {
		return err
	}
	e.target = v
	return nil
}

type Element struct {
	target htmlelement.Element
}

var _ app.Wrapper = (*Element)(nil)

func (e *Element) JSValue() app.Value {
	return e.target.JSValue()
}

func (e *Element) Interface() htmlelement.Element {
	return e.target
}

func (e *Element) UnmarshalJavascript(value app.Value) error {
	if value.IsUndefined() {
		return nil
	}
	if value.IsNull() {
		return nil
	}

	v, err := htmlelement.WrapAs[htmlelement.Element](value)
	if err != nil {
		return err
	}
	e.target = v
	return nil
}
