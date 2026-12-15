package blazarhelper

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/htmlelement"
	"github.com/go-app-blazar/blazar/htmlelement/mediaquery"
	"github.com/go-app-blazar/blazar/htmlelement/window"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type mediaWatcherImplementation struct {
	ctx             app.Context
	mediaQueryList  mediaquery.MediaQueryList
	abortController htmlelement.AbortController
	bindValue       *bool
	onChange        func(ctx app.Context, value bool)
}

var _ MediaWatcher = (*mediaWatcherImplementation)(nil)

func (c *mediaWatcherImplementation) MediaQuery(mediaQuery string) MediaWatcher {
	if c.abortController != nil {
		c.abortController.Abort()
		c.abortController = nil
	}

	if c.bindValue == nil {
		c.bindValue = new(false)
	}

	if mediaQuery == "" {
		return c
	}

	c.abortController = window.AbortController()
	c.mediaQueryList = window.MatchMedia(mediaQuery)
	c.setValue(c.mediaQueryList.Matches())

	c.mediaQueryList.AddEventListener(
		htmlevent.EventChange,
		htmlevent.WrapEventListener(func(event htmlevent.MediaQueryListEvent) {
			slog.DebugContext(c.ctx.Context, "mediaWatcherImplementation: MediaQueryList: OnChange", "event.Matches", event.Matches, "event.Media", event.Media)

			c.setValue(event.Matches)
		}),
		htmlelement.AddEventListenerOptions{
			Signal: c.abortController.Signal(),
		},
	)

	return c
}

func (c *mediaWatcherImplementation) setValue(value bool) {
	if value != *c.bindValue {
		*c.bindValue = value
		c.ctx.Update()

		if c.onChange != nil {
			c.onChange(c.ctx, value)
		}
	}
}

func (c *mediaWatcherImplementation) Bind(bindValue *bool) MediaWatcher {
	if bindValue == nil {
		return c
	}

	c.bindValue = bindValue
	if c.mediaQueryList != nil {
		c.setValue(c.mediaQueryList.Matches())
	}

	return c
}

func (c *mediaWatcherImplementation) OnChange(onChange func(ctx app.Context, value bool)) MediaWatcher {
	c.onChange = onChange
	return c
}

func (c *mediaWatcherImplementation) Remove() {
	if c.abortController != nil {
		c.abortController.Abort()
		c.abortController = nil
	}

	c.mediaQueryList = nil
	c.bindValue = nil
	c.onChange = nil
}
