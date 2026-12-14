package blazarhelper

import "github.com/maxence-charriere/go-app/v11/pkg/app"

type MediaWatcher interface {
	MediaQuery(mediaQuery string) MediaWatcher
	Bind(bindValue *bool) MediaWatcher
	OnChange(onChange func(ctx app.Context, value bool)) MediaWatcher
}

func NewMediaWatcher(ctx app.Context, mediaQuery string) MediaWatcher {
	m := &mediaWatcherImplementation{
		ctx:       ctx,
		bindValue: new(false),
	}

	m.MediaQuery(mediaQuery)

	return m
}
