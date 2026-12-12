package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/mix"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type blazarMainLayoutComposer struct {
	app.Compo
	mix.MixHTML
	mix.MixComposer
	mix.MixRouterViewComponent

	IHeadlineText         string
	IHeadlineBodyFunction func() []app.UI
	ISubtitleText         string
	ISubtitleBodyFunction func() []app.UI
	ITrailerBodyFunction  func() []app.UI
	IDrawerBodyFunction   func() []app.UI
	IResponsiveWidth      string
}

var _ router.RouterViewInterface = (*blazarMainLayoutComposer)(nil)
var _ app.Composer = (*blazarMainLayoutComposer)(nil)

func MainLayoutComposer() *blazarMainLayoutComposer {
	return &blazarMainLayoutComposer{
		IResponsiveWidth: "900px",
	}
}

func (c *blazarMainLayoutComposer) ResponsiveWidth(width string) *blazarMainLayoutComposer {
	c.IResponsiveWidth = width
	return c
}

func (c *blazarMainLayoutComposer) HeadlineText(text string) *blazarMainLayoutComposer {
	c.IHeadlineText = text
	return c
}

func (c *blazarMainLayoutComposer) HeadlineBodyFunction(body func() []app.UI) *blazarMainLayoutComposer {
	c.IHeadlineBodyFunction = body
	return c
}

func (c *blazarMainLayoutComposer) SubtitleText(text string) *blazarMainLayoutComposer {
	c.ISubtitleText = text
	return c
}

func (c *blazarMainLayoutComposer) SubtitleBodyFunction(body func() []app.UI) *blazarMainLayoutComposer {
	c.ISubtitleBodyFunction = body
	return c
}

func (c *blazarMainLayoutComposer) TrailerBodyFunction(body func() []app.UI) *blazarMainLayoutComposer {
	c.ITrailerBodyFunction = body
	return c
}

func (c *blazarMainLayoutComposer) DrawerBodyFunction(body func() []app.UI) *blazarMainLayoutComposer {
	c.IDrawerBodyFunction = body
	return c
}

func (c *blazarMainLayoutComposer) Render() app.UI {
	if debugMainLayout {
		slog.DebugContext(context.TODO(), "MainLayoutComposer: Render")
	}

	element := MainLayout().
		ResponsiveWidth(c.IResponsiveWidth).
		HeadlineText(c.IHeadlineText).
		HeadlineBody(func() []app.UI {
			if c.IHeadlineBodyFunction != nil {
				return c.IHeadlineBodyFunction()
			}
			return nil
		}()...).
		SubtitleText(c.ISubtitleText).
		SubtitleBody(func() []app.UI {
			if c.ISubtitleBodyFunction != nil {
				return c.ISubtitleBodyFunction()
			}
			return nil
		}()...).
		TrailerBody(func() []app.UI {
			if c.ITrailerBodyFunction != nil {
				return c.ITrailerBodyFunction()
			}
			return nil
		}()...).
		DrawerBody(func() []app.UI {
			if c.IDrawerBodyFunction != nil {
				return c.IDrawerBodyFunction()
			}
			return nil
		}()...).
		Body(c.RouterView())

	var finalElement app.UI
	finalElement = element
	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
