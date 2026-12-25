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
					Path: "/layout",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Layout",
						blazar.RouteMetaIcon:  tabler.IconOutlineLayout,
					},
					Component: func() app.Composer {
						return &AutoIndexPage{}
					},
					Children: []router.Route{
						{
							Path: "/app-bar",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "App Bar",
							},
							Component: func() app.Composer {
								return &AppBarPage{}
							},
						},
						{
							Path: "/breadcrumbs",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Breadcrumbs",
							},
							Component: func() app.Composer {
								return &BreadcrumbsPage{}
							},
						},
						{
							Path: "/layout",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Layout",
							},
							Layout: func() router.Layout {
								return &SubLayout{}
							},
							Children: []router.Route{
								{
									Path: "/",
									Meta: map[string]string{
										blazar.RouteMetaTitle: "Sub Layout",
									},
									Component: func() app.Composer {
										return &SubLayoutIndexPage{}
									},
								},
								{
									Path: "/tab1",
									Meta: map[string]string{
										blazar.RouteMetaTitle: "Tab 1",
										blazar.RouteMetaIcon:  tabler.IconFilledCircleNumber1,
									},
									Component: func() app.Composer {
										return &SubLayoutTab1Page{}
									},
								},
								{
									Path: "/tab2",
									Meta: map[string]string{
										blazar.RouteMetaTitle: "Tab 2",
										blazar.RouteMetaIcon:  tabler.IconFilledCircleNumber2,
									},
									Component: func() app.Composer {
										return &SubLayoutTab2Page{}
									},
								},
							},
						},
						{
							Path: "/tabs",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Tabs",
							},
							Component: func() app.Composer {
								return &TabsPage{}
							},
						},
					},
				},
				{
					Path: "/form",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Form",
						blazar.RouteMetaIcon:  tabler.IconOutlineForms,
					},
					Component: func() app.Composer {
						return &AutoIndexPage{}
					},
					Children: []router.Route{
						{
							Path: "/button",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Button",
							},
							Component: func() app.Composer {
								return &ButtonPage{}
							},
						},
						{
							Path: "/form",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Form",
							},
							Component: func() app.Composer {
								return &FormPage{}
							},
						},
						{
							Path: "/input",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Input",
							},
							Component: func() app.Composer {
								return &InputPage{}
							},
						},
						{
							Path: "/select",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Select",
							},
							Component: func() app.Composer {
								return &SelectPage{}
							},
						},
					},
				},
				{
					Path: "/content",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Content",
						blazar.RouteMetaIcon:  tabler.IconOutlineBlocks,
					},
					Component: func() app.Composer {
						return &AutoIndexPage{}
					},
					Children: []router.Route{
						{
							Path: "/card",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Card",
							},
							Component: func() app.Composer {
								return &CardPage{}
							},
						},
						{
							Path: "/collapse",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Collapse",
							},
							Component: func() app.Composer {
								return &CollapsePage{}
							},
						},
						{
							Path: "/copy",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Copy",
							},
							Component: func() app.Composer {
								return &CopyPage{}
							},
						},
						{
							Path: "/icon",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Icon",
							},
							Component: func() app.Composer {
								return &IconPage{}
							},
						},
						{
							Path: "/icon-pack",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Icon Pack",
							},
							Component: func() app.Composer {
								return &IconPackPage{}
							},
						},
						{
							Path: "/item",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Item",
							},
							Component: func() app.Composer {
								return &ItemPage{}
							},
						},
					},
				},
				{
					Path: "/data",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Data",
						blazar.RouteMetaIcon:  tabler.IconOutlineDatabase,
					},
					Component: func() app.Composer {
						return &AutoIndexPage{}
					},
					Children: []router.Route{
						{
							Path: "/table",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Table",
							},
							Component: func() app.Composer {
								return &TablePage{}
							},
						},
					},
				},
				{
					Path: "/status",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Status",
						blazar.RouteMetaIcon:  tabler.IconOutlineProgress,
					},
					Component: func() app.Composer {
						return &AutoIndexPage{}
					},
					Children: []router.Route{
						{
							Path: "/media",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Media",
							},
							Component: func() app.Composer {
								return &MediaPage{}
							},
						},
						{
							Path: "/progress",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Progress",
							},
							Component: func() app.Composer {
								return &ProgressPage{}
							},
						},

						{
							Path: "/snackbar",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Snackbar",
							},
							Component: func() app.Composer {
								return &SnackbarPage{}
							},
						},
						{
							Path: "/statusbar",
							Meta: map[string]string{
								blazar.RouteMetaTitle: "Statusbar",
							},
							Component: func() app.Composer {
								return &StatusBarPage{}
							},
						},
					},
				},
			},
		},
	}
}
