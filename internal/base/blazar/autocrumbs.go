package blazar

import (
	"log/slog"
	"path"
	"slices"
	"strings"

	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

const (
	RouteMetaAutocrumbs = "autocrumbs"
	RouteMetaIcon       = "icon"
	RouteMetaTitle      = "title"
)

// AutocrumbsGenerator is a breadcrumb item generator for the active route.
type AutocrumbsGenerator struct {
	// TODO: Add any options here.
}

// Autocrumbs returns a breadcrumb item generator for the active route.
func Autocrumbs() *AutocrumbsGenerator {
	return &AutocrumbsGenerator{}
}

func (g *AutocrumbsGenerator) Items(ctx app.Context) []BreadcrumbItem {
	activeRoute := router.GetActiveRoute(ctx)
	if debugAutocrumbs {
		slog.DebugContext(ctx.Context, "Autocrumbs: Called.", "activeRoute", activeRoute)
	}

	var allPaths []string
	currentPath := activeRoute.Path
	for currentPath != "" {
		currentPath = strings.TrimRight(currentPath, "/")
		if currentPath == "" {
			currentPath = "/"
		}
		allPaths = append(allPaths, currentPath)

		// If this was the root path, then we are done.
		if currentPath == "/" {
			break
		}

		index := strings.LastIndex(currentPath, "/")
		// If there is no slash, then this is is as far as we're going.
		if index == -1 {
			break
		}
		currentPath = currentPath[:index]
		if currentPath == "" {
			currentPath = "/"
		}
	}
	slices.Reverse(allPaths)
	if debugAutocrumbs {
		slog.DebugContext(ctx.Context, "Autocrumbs: All paths.", "allPaths", allPaths)
	}

	var crumbs []BreadcrumbItem

	for pathCount, currentPath := range allPaths {
		if debugAutocrumbs {
			slog.DebugContext(ctx.Context, "Autocrumbs: Working on path.", "pathCount", pathCount, "currentPath", currentPath)
		}
		route := router.GetRoute(ctx, currentPath)
		if route != nil {
			if debugAutocrumbs {
				slog.DebugContext(ctx.Context, "Autocrumbs: Current path has a route.", "pathCount", pathCount, "currentPath", currentPath, "route", route)
			}
			if route.Meta[RouteMetaAutocrumbs] != "true" {
				continue
			}

			icon := route.Meta[RouteMetaIcon]
			title := route.Meta[RouteMetaTitle]
			if title == "" {
				title = path.Base(route.Path)
			}

			crumb := BreadcrumbItem{
				Icon:  activeRoute.InterpolateVariables(icon),
				Label: activeRoute.InterpolateVariables(title),
				To:    currentPath,
			}
			crumbs = append(crumbs, crumb)
		}
	}

	return crumbs
}
