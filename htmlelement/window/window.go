package window

import (
	"github.com/go-app-blazar/blazar/htmlelement"
	"github.com/go-app-blazar/blazar/htmlelement/mediaquery"
)

func AbortController() htmlelement.AbortController {
	return htmlelement.NewAbortController()
}

func MatchMedia(mediaQuery string) mediaquery.MediaQueryList {
	return mediaquery.NewMediaQueryList(mediaQuery)
}
