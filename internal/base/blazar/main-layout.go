package blazar

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazarhelper"
	"github.com/go-app-blazar/blazar/htmlelement"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/blazar/mix"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type blazarMainLayout struct {
	app.Compo
	mix.MixHTML

	IFullscreen      bool
	IHeadlineText    string
	IHeadlineBody    []app.UI
	ISubtitleText    string
	ISubtitleBody    []app.UI
	ITrailerBody     []app.UI
	IDrawerBody      []app.UI
	IBody            []app.UI
	IResponsiveWidth string

	mediaWatcher blazarhelper.MediaWatcher
	narrow       bool
}

var _ app.Mounter = (*blazarMainLayout)(nil)
var _ app.Dismounter = (*blazarMainLayout)(nil)

// MainLayout creates a new main layout.
func MainLayout() *blazarMainLayout {
	return &blazarMainLayout{
		IResponsiveWidth: "900px",
	}
}

func (c *blazarMainLayout) onUpdateIResponsiveWidth() {
	c.mediaWatcher.MediaQuery("screen and (max-width: " + c.IResponsiveWidth + ")")
}

// Fullscreen sets the main layout to fullscreen mode.
//
// If this is true, then the main layout is expected to take up the full height of the viewport.
// It should be directly on the body element.
func (c *blazarMainLayout) Fullscreen(fullscreen bool) *blazarMainLayout {
	c.IFullscreen = fullscreen
	return c
}

// HeadlineText sets the text for the headline of the main layout.
//
// If HeadlineBody is set, then this text will be ignored.
func (c *blazarMainLayout) HeadlineText(text string) *blazarMainLayout {
	c.IHeadlineText = text
	return c
}

// HeadlineBody sets the body for the headline of the main layout.
func (c *blazarMainLayout) HeadlineBody(body ...app.UI) *blazarMainLayout {
	c.IHeadlineBody = body
	return c
}

// ResponsiveWidth sets the responsive width for the main layout.
//
// At this width or smaller, the drawer will be hidden and available via a menu icon on the app bar.
func (c *blazarMainLayout) ResponsiveWidth(width string) *blazarMainLayout {
	c.IResponsiveWidth = width
	return c
}

// SubtitleText sets the text for the subtitle of the main layout.
func (c *blazarMainLayout) SubtitleText(text string) *blazarMainLayout {
	c.ISubtitleText = text
	return c
}

// SubtitleBody sets the body for the subtitle of the main layout.
//
// If SubtitleBody is set, then this text will be ignored.
func (c *blazarMainLayout) SubtitleBody(body ...app.UI) *blazarMainLayout {
	c.ISubtitleBody = body
	return c
}

// TrailerBody sets the body for the trailer.
// This goes after the headline (to its right).
func (c *blazarMainLayout) TrailerBody(body ...app.UI) *blazarMainLayout {
	c.ITrailerBody = body
	return c
}

// DrawerBody sets the body for the drawer.
func (c *blazarMainLayout) DrawerBody(body ...app.UI) *blazarMainLayout {
	c.IDrawerBody = body
	return c
}

// Body sets the body for the main layout.
func (c *blazarMainLayout) Body(body ...app.UI) *blazarMainLayout {
	c.IBody = body
	return c
}

func (c *blazarMainLayout) OnMount(ctx app.Context) {
	if debugMainLayout {
		slog.DebugContext(ctx.Context, "MainLayout: OnMount", "responsiveWidth", c.IResponsiveWidth)
	}

	c.mediaWatcher = blazarhelper.NewMediaWatcher(ctx, "").
		Bind(&c.narrow)
	c.onUpdateIResponsiveWidth()
}

func (c *blazarMainLayout) OnDismount() {
	if debugMainLayout {
		slog.DebugContext(context.TODO(), "MainLayout: OnDismount")
	}

	if c.mediaWatcher != nil {
		c.mediaWatcher.Remove()
		c.mediaWatcher = nil
	}
}

func (c *blazarMainLayout) toggleDrawer() {
	if debugMainLayout {
		slog.DebugContext(context.TODO(), "MainLayout: toggleDrawer")
	}

	thisElement := htmlelement.MustWrapAs[htmlelement.Element](c.JSValue())
	popoverElement := thisElement.QuerySelector("[popover][data-popover-name='main-layout-drawer']").(htmlelement.HTMLElement)
	if popoverElement == nil {
		return
	}

	if debugMainLayout {
		slog.InfoContext(context.TODO(), "MainLayout: toggleDrawer", "open", popoverElement.Matches(":popover-open"))
	}

	popoverElement.TogglePopover(htmlelement.TogglePopoverOptions{
		Source: thisElement.JSValue(),
	})
}

func (c *blazarMainLayout) Render() app.UI {
	if debugMainLayout {
		slog.DebugContext(context.TODO(), "MainLayout: Render")
	}

	iconVisible := false
	if len(c.IDrawerBody) > 0 {
		if c.narrow {
			iconVisible = true
		}
	}

	fullscreenClass := ""
	if c.IFullscreen {
		fullscreenClass = "blazar-main-layout--fullscreen"
	}

	var finalElement app.UI
	finalElement = app.Div().
		Class("blazar-main-layout").
		Class(fullscreenClass).
		Body(
			AppBar().
				Class("blazar-main-layout__header").
				NoIcon(!iconVisible).
				Icon(tabler.IconFilledMenu2).
				IconFunction(func(ctx app.Context) {
					c.toggleDrawer()
				}).
				HeadlineText(c.IHeadlineText).
				HeadlineBody(c.IHeadlineBody...).
				SubtitleText(c.ISubtitleText).
				SubtitleBody(c.ISubtitleBody...).
				TrailerBody(c.ITrailerBody...),
			app.Div().
				Class("blazar-main-layout__body").
				Body(
					app.IfSlice(len(c.IDrawerBody) > 0, func() []app.UI {
						div := app.Div().
							Class("blazar-main-layout__drawer").
							DataSet("popover-name", "main-layout-drawer").
							Body(c.IDrawerBody...)
						if c.narrow {
							div.Attr("popover", "auto")
							div.OnClick(htmlevent.WrapEventAs(func(ctx app.Context, event htmlevent.MouseEvent) {
								slog.InfoContext(ctx, "MainLayout: Drawer clicked")
								c.toggleDrawer()
							}))
						}

						elements := []app.UI{
							// The drawer itself.
							div,
							// The shield that covers the content when the drawer is open.
							// Note: This MUST be present in order to prevent go-app from destroying and recreating all of the subsequent elements.
							app.Div().
								Class("blazar-main-layout__drawer-shield"),
						}

						return elements
					}),
					app.Div().
						Class("blazar-main-layout__content").
						Body(
							app.IfSlice(len(c.IBody) > 0, func() []app.UI {
								return c.IBody
							}),
						),
				),
		)

	finalElement = c.MixHTML.Wrap(finalElement)

	return finalElement
}
