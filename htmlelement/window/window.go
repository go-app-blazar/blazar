package window

import (
	"github.com/go-app-blazar/blazar/htmlelement/mediaquery"
)

func MatchMedia(mediaQuery string) mediaquery.MediaQueryList {
	return mediaquery.NewMediaQueryList(mediaQuery)
}
