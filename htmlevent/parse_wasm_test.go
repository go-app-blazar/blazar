package htmlevent

import (
	"testing"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	preventDefaultCalled := 0
	stopImmediatePropagationCalled := 0

	appEvent := app.Event{
		Value: app.Window().Get("Object").New(),
	}
	appEvent.Set("preventDefault", app.FuncOf(func(this app.Value, args []app.Value) any {
		preventDefaultCalled++
		return nil
	}))
	appEvent.Set("stopImmediatePropagation", app.FuncOf(func(this app.Value, args []app.Value) any {
		stopImmediatePropagationCalled++
		return nil
	}))
	appEvent.Set("altKey", true)
	appEvent.Set("clientX", 100)
	appEvent.Set("clientY", 200)
	appEvent.Set("shiftKey", true)

	var e MouseEvent
	err := Parse(appEvent, &e)
	require.NoError(t, err)

	assert.True(t, e.AltKey)
	assert.Equal(t, 100, e.ClientX)
	assert.Equal(t, 200, e.ClientY)
	assert.True(t, e.ShiftKey)

	e.PreventDefault()
	assert.Equal(t, 1, preventDefaultCalled)
	e.StopImmediatePropagation()
	assert.Equal(t, 1, stopImmediatePropagationCalled)
}
