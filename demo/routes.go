package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Routes() []router.Route {
	return []router.Route{
		{
			Path: "/",
			Layout: func() router.Layout {
				return &Layout{}
			},
			Meta: map[string]string{
				blazar.RouteMetaAutocrumbs: "true",
			},
			Children: []router.Route{
				{
					Path: "/",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Home",
						blazar.RouteMetaIcon:  tabler.IconOutlineHome,
					},
					Component: func() app.Composer {
						return &IndexPage{}
					},
				},
				{
					Path: "/app-bar",
					Component: func() app.Composer {
						return &AppBarPage{}
					},
				},
				{
					Path: "/breadcrumbs",
					Component: func() app.Composer {
						return &BreadcrumbsPage{}
					},
				},
				{
					Path: "/button",
					Component: func() app.Composer {
						return &ButtonPage{}
					},
				},
				{
					Path: "/card",
					Component: func() app.Composer {
						return &CardPage{}
					},
				},
				{
					Path: "/collapse",
					Component: func() app.Composer {
						return &CollapsePage{}
					},
				},
				{
					Path: "/copy",
					Component: func() app.Composer {
						return &CopyPage{}
					},
				},
				{
					Path: "/form",
					Component: func() app.Composer {
						return &FormPage{}
					},
				},
				{
					Path: "/icon",
					Component: func() app.Composer {
						return &IconPage{}
					},
				},
				{
					Path: "/icon-pack",
					Component: func() app.Composer {
						return &IconPackPage{}
					},
				},
				{
					Path: "/input",
					Component: func() app.Composer {
						return &InputPage{}
					},
				},
				{
					Path: "/layout",
					Layout: func() router.Layout {
						return &SubLayout{}
					},
					Children: []router.Route{
						{
							Path: "/",
							Component: func() app.Composer {
								return &LayoutIndexPage{}
							},
						},
						{
							Path: "/tab1",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Tab 1",
								blazar.RouteMetaIcon:  tabler.IconFilledCircleNumber1,
							},
							Component: func() app.Composer {
								return &LayoutTab1Page{}
							},
						},
						{
							Path: "/tab2",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Tab 2",
								blazar.RouteMetaIcon:  tabler.IconFilledCircleNumber2,
							},
							Component: func() app.Composer {
								return &LayoutTab2Page{}
							},
						},
					},
				},
				{
					Path: "/media",
					Component: func() app.Composer {
						return &MediaPage{}
					},
				},
				{
					Path: "/progress",
					Component: func() app.Composer {
						return &ProgressPage{}
					},
				},
				{
					Path: "/select",
					Component: func() app.Composer {
						return &SelectPage{}
					},
				},
				{
					Path: "/snackbar",
					Component: func() app.Composer {
						return &SnackbarPage{}
					},
				},
				{
					Path: "/statusbar",
					Component: func() app.Composer {
						return &StatusBarPage{}
					},
				},
				{
					Path: "/tabs",
					Component: func() app.Composer {
						return &TabsPage{}
					},
				},
				{
					Path: "/table",
					Component: func() app.Composer {
						return &TablePage{}
					},
				},
			},
		},
	}
}
