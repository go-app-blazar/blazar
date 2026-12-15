package blazarhelper

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// MediaWatcher is a helper to watch a media query and notify when the result changes.
type MediaWatcher interface {
	// MediaQuery sets the media query to watch.
	// This may be called to change the media query.
	MediaQuery(mediaQuery string) MediaWatcher

	// Bind the result to a value.
	Bind(bindValue *bool) MediaWatcher

	// OnChange sets a callback that will be called when the media query result changes.
	OnChange(onChange func(ctx app.Context, value bool)) MediaWatcher

	// Remove the media watcher.
	Remove()
}

// NewMediaWatcher creates a new media watcher with an initial media query.
//
// The media query may be changed later by calling [MediaWatcher.MediaQuery].
//
// This should be called in the [app.Mounter.OnMount] method of the component that wants to watch the media query.
// To free up the watcher, call [MediaWatcher.Remove] in the [app.Dismounter.OnDismount] method of the component.
func NewMediaWatcher(ctx app.Context, mediaQuery string) MediaWatcher {
	m := &mediaWatcherImplementation{
		ctx:       ctx,
		bindValue: new(false),
	}

	m.MediaQuery(mediaQuery)
	return m
}
