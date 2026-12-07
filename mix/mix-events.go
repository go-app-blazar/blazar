package mix

import (
	"log/slog"
	"reflect"
	"slices"
	"sort"

	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type MixEvents struct {
	EventMap        eventHandlerMap
	EventFirstsMaps eventHandlerMap
}

type eventHandlerEvent struct {
	name         string
	eventHandler app.EventHandler
	options      []app.EventOption
}

type eventHandlerMap map[string]eventHandlerEvent

func (m eventHandlerMap) set(name string, eventHandler app.EventHandler, options ...app.EventOption) {
	m[name] = eventHandlerEvent{
		name:         name,
		eventHandler: eventHandler,
		options:      options,
	}
}

func (c *MixEvents) MixOn(name string, eventHandler app.EventHandler, options ...app.EventOption) {
	if c.EventMap == nil {
		c.EventMap = eventHandlerMap{}
	}

	c.EventMap.set(name, eventHandler, options...)
}

func (c *MixEvents) MixOnChange(function func(ctx app.Context, e htmlevent.Event)) {
	c.MixOn(htmlevent.EventChange, htmlevent.WrapEvent(function))
}

func (c *MixEvents) MixOnClick(function func(ctx app.Context, e htmlevent.MouseEvent)) {
	c.MixOn(htmlevent.EventClick, htmlevent.WrapMouseEvent(function))
}

func (c *MixEvents) MixOnDoubleClick(function func(ctx app.Context, e htmlevent.MouseEvent)) {
	c.MixOn(htmlevent.EventDoubleClick, htmlevent.WrapMouseEvent(function))
}

func (c *MixEvents) MixOnMouseUp(function func(ctx app.Context, e htmlevent.MouseEvent)) {
	c.MixOn(htmlevent.EventMouseUp, htmlevent.WrapMouseEvent(function))
}

func (c *MixEvents) MixOnMouseDown(function func(ctx app.Context, e htmlevent.MouseEvent)) {
	c.MixOn(htmlevent.EventMouseDown, htmlevent.WrapMouseEvent(function))
}

func (c *MixEvents) MixOnKeyDown(function func(ctx app.Context, e htmlevent.KeyboardEvent)) {
	c.MixOn(htmlevent.EventKeyDown, htmlevent.WrapKeyboardEvent(function))
}

func (c *MixEvents) MixOnKeyPress(function func(ctx app.Context, e htmlevent.KeyboardEvent)) {
	c.MixOn(htmlevent.EventKeyPress, htmlevent.WrapKeyboardEvent(function))
}

func (c *MixEvents) MixOnKeyUp(function func(ctx app.Context, e htmlevent.KeyboardEvent)) {
	c.MixOn(htmlevent.EventKeyUp, htmlevent.WrapKeyboardEvent(function))
}

func WithOn(name string, eventHandler app.EventHandler) eventHandlerEvent {
	return eventHandlerEvent{
		name:         name,
		eventHandler: eventHandler,
		options:      []app.EventOption{}, // Options are not allowed for our internal events.
	}
}

func (c *MixEvents) GetHandlerForEvent(name string) (func(ctx app.Context, e app.Event), []app.EventOption) {
	function := func(ctx app.Context, e app.Event) {
		c.HandleSpecificEvent(ctx, name, e)
	}

	options := []app.EventOption{}
	if event, exists := c.EventMap[name]; exists {
		options = event.options
	}
	if event, exists := c.EventFirstsMaps[name]; exists {
		options = append(options, event.options...)
	}

	return function, options
}

func (c *MixEvents) HandleSpecificEvent(ctx app.Context, name string, e app.Event) {
	if firstEvent, exists := c.EventFirstsMaps[name]; exists {
		firstEvent.eventHandler(ctx, e)
	}

	if event, exists := c.EventMap[name]; exists {
		event.eventHandler(ctx, e)
	}
}

func (c *MixEvents) Wrap(element app.UI, firstEvents ...eventHandlerEvent) app.UI {
	c.EventFirstsMaps = map[string]eventHandlerEvent{}
	for _, event := range firstEvents {
		if _, exists := c.EventFirstsMaps[event.name]; exists {
			slog.Warn("WithOn: Event already registered", "name", event.name)
		}
		c.EventFirstsMaps[event.name] = event
	}

	eventNames := []string{}
	for name := range c.EventMap {
		eventNames = append(eventNames, name)
	}
	for name := range c.EventFirstsMaps {
		eventNames = append(eventNames, name)
	}
	sort.Strings(eventNames)
	eventNames = slices.Compact(eventNames)

	func() {
		//slog.Debug("Wrap", "element", element)

		elementValue := reflect.ValueOf(element)
		//slog.Debug("Wrap", "elementValue", elementValue)

		// TODO: Can we remove this block?
		/*for elementValue.Kind() == reflect.Pointer {
			elementValue = elementValue.Elem()
		}
		slog.Info("Wrap", "elementValue", elementValue)
		if elementValue.Kind() != reflect.Struct {
			return
		}
		*/

		methodValue := elementValue.MethodByName("On")
		if methodValue.IsZero() {
			return
		}
		//slog.Debug("Wrap", "methodValue", methodValue)
		methodType := methodValue.Type()
		if methodType.NumIn() != 3 {
			return
		}
		if methodType.In(0) != reflect.TypeFor[string]() {
			return
		}
		if methodType.In(1) != reflect.TypeFor[app.EventHandler]() {
			return
		}
		if methodType.In(2) != reflect.TypeFor[[]app.EventOption]() {
			return
		}

		eventHandledMap := map[string]bool{}
		for _, eventName := range eventNames {
			actualEventHandler, options := c.GetHandlerForEvent(eventName)
			//slog.Debug("REGISTERING EVENT", "name", event.name)

			reflectArguments := []reflect.Value{
				reflect.ValueOf(eventName),
				reflect.ValueOf(actualEventHandler), // Use our custom one.
			}
			for _, option := range options {
				reflectArguments = append(reflectArguments, reflect.ValueOf(option))
			}
			methodValue.Call(reflectArguments)

			eventHandledMap[eventName] = true
		}
	}()
	return element
}
