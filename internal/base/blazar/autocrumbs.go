package blazar

import (
	"log/slog"
	"os"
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

// Autocrumbs returns a list of breadcrumb items for the active route.
//
// This should be called in the `OnNav` method of the layout component.
// Save the results to a private variable and use them in the `Render` method.
func Autocrumbs(ctx app.Context) []BreadcrumbItem {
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
				Icon:  interpolateVariables(icon, activeRoute.Variables),
				Label: interpolateVariables(title, activeRoute.Variables),
				To:    currentPath,
			}
			crumbs = append(crumbs, crumb)
		}
	}

	return crumbs
}

func interpolateVariables(input string, variables map[string]string) string {
	return os.Expand(input, func(name string) string {
		return variables[name]
	})
}
