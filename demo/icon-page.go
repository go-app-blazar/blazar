package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type IconPage struct {
	app.Compo
}

var _ app.Initializer = (*IconPage)(nil)

func (c *IconPage) OnInit() {
	slog.DebugContext(context.TODO(), "IconPage: OnInit")
}

func (c *IconPage) OnNav(ctx app.Context) {
	slog.DebugContext(ctx.Context, "IconPage: OnNav")
}

func (c *IconPage) Render() app.UI {
	return blazar.Page().
		Body(
			app.P().
				Style("color", "red").
				Body(
					blazar.Icon().
						Icon(tabler.IconFilledAlertTriangle),
					app.Text(" Alert "),
					blazar.Icon().
						Icon(tabler.IconFilledAlertTriangle),
				),
			app.P().
				Style("color", "red").
				Style("font-weight", "bold").
				Body(
					blazar.Icon().
						Icon(tabler.IconFilledAlertTriangle),
					app.Text(" Alert "),
					blazar.Icon().
						Icon(tabler.IconFilledAlertTriangle),
				),
			app.P().
				Style("color", "red").
				Style("font-weight", "bold").
				Style("font-size", "24px").
				Body(
					blazar.Icon().
						Icon(tabler.IconFilledAlertTriangle),
					app.Text(" Alert "),
					blazar.Icon().
						Icon(tabler.IconFilledAlertTriangle),
				),
			app.P().
				Body(
					app.Text("Press "),
					blazar.Icon().
						Style("color", "blue").
						Icon(tabler.IconOutlineArrowLeft),
					app.Text(" to move left."),
					app.Text(" "),
					app.Text("Press "),
					blazar.Icon().
						Style("color", "blue").
						Icon(tabler.IconOutlineArrowRight),
					app.Text(" to move right."),
				),
			app.P().
				Body(
					blazar.Icon().
						Style("font-size", "16px").
						Icon(tabler.IconOutlineTextIncrease),
					blazar.Icon().
						Style("font-size", "24px").
						Icon(tabler.IconOutlineTextIncrease),
					blazar.Icon().
						Style("font-size", "32px").
						Icon(tabler.IconOutlineTextIncrease),
					blazar.Icon().
						Style("font-size", "64px").
						Icon(tabler.IconOutlineTextIncrease),
				),
		)
}
