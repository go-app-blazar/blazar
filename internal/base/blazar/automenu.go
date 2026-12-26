package blazar

import (
	"cmp"
	"fmt"
	"log/slog"
	"path"
	"slices"
	"strings"

	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// AutomenuGenerator is a breadcrumb item generator for the main menu.
type AutomenuGenerator struct {
	IAutoRoot       bool
	IBeginningItems []MenuItem
	IDepth          int
	IEndingItems    []MenuItem
	IFlat           bool
	IIncludeRoot    bool
	IRootPath       string
}

// Autocrumbs returns a breadcrumb item generator for the main menu.
func Automenu() *AutomenuGenerator {
	return &AutomenuGenerator{}
}

// AutoRoot sets whether to automatically determine the root path based on the active route.
//
// If true, this will override whatever value is set for RootPath.
func (g *AutomenuGenerator) AutoRoot(autoRoot bool) *AutomenuGenerator {
	g.IAutoRoot = autoRoot
	return g
}

// BeginningItems sets the items to add to the beginning of the menu.
func (g *AutomenuGenerator) BeginningItems(items ...MenuItem) *AutomenuGenerator {
	g.IBeginningItems = items
	return g
}

// Depth sets the maximum depth of the menu.
//
// Set this to 0 to not limit by depth.
func (g *AutomenuGenerator) Depth(depth int) *AutomenuGenerator {
	g.IDepth = depth
	return g
}

// EndingItems sets the items to add to the end of the menu.
func (g *AutomenuGenerator) EndingItems(items ...MenuItem) *AutomenuGenerator {
	g.IEndingItems = items
	return g
}

// Flat sets whether to flatten the menu.
func (g *AutomenuGenerator) Flat(flat bool) *AutomenuGenerator {
	g.IFlat = flat
	return g
}

// IncludeRoot sets whether to include the root path in the menu.
func (g *AutomenuGenerator) IncludeRoot(includeRoot bool) *AutomenuGenerator {
	g.IIncludeRoot = includeRoot
	return g
}

// RootPath sets the root path of the menu.
//
// If AutoRoot is true, then this value will be ignored.
func (g *AutomenuGenerator) RootPath(rootPath string) *AutomenuGenerator {
	g.IRootPath = rootPath
	return g
}

func (g *AutomenuGenerator) Items(ctx app.Context) []MenuItem {
	if debugAutomenu {
		slog.DebugContext(ctx.Context, "AutomenuGenerator: Items.", "generator", fmt.Sprintf("%+v", *g))
	}

	var rootPath string
	if g.IAutoRoot {
		activeRoute := router.GetActiveRoute(ctx)
		rootPath = activeRoute.Path
	} else {
		rootPath = g.IRootPath
	}
	if rootPath == "/" {
		rootPath = ""
	}
	routes := router.GetRouteChildren(rootPath)
	if debugAutomenu {
		slog.DebugContext(ctx.Context, "AutomenuGenerator: Items: Route children.", "rootPath", rootPath, "routes", len(routes))
	}

	var matchingRoutes []router.ActiveRoute
	if g.IIncludeRoot {
		rootRoute := router.GetRoute(rootPath)
		if rootRoute == nil {
			if debugAutomenu {
				slog.DebugContext(ctx.Context, "AutomenuGenerator: Items: Root route not found.", "rootPath", rootPath)
			}
		} else {
			if debugAutomenu {
				slog.DebugContext(ctx.Context, "AutomenuGenerator: Items: Root route found.", "rootRoute", rootRoute.Path)
			}
			matchingRoutes = append(matchingRoutes, *rootRoute)
		}
	}
	for _, route := range routes {
		if route.Path == rootPath+"/" {
			continue
		}
		if strings.HasPrefix(route.Path, rootPath+"/") {
			if g.IDepth > 0 && strings.Count(route.Path, "/")-strings.Count(rootPath, "/") > g.IDepth {
				continue
			}

			matchingRoutes = append(matchingRoutes, route)
		}
	}
	if debugAutomenu {
		for _, matchingRoute := range matchingRoutes {
			slog.DebugContext(ctx.Context, "AutomenuGenerator: Items.", "matchingRoute", matchingRoute.Path)
		}
	}

	var items []MenuItem
	if g.IFlat {
		for _, route := range matchingRoutes {
			icon := route.Meta[RouteMetaIcon]
			title := route.Meta[RouteMetaTitle]
			if title == "" {
				title = path.Base(route.Path)
			}

			items = append(items, MenuItem{
				Icon:  route.InterpolateVariables(icon),
				Label: route.InterpolateVariables(title),
				To:    route.Path,
			})
		}
	} else {
		pathToRouteMap := make(map[string]router.ActiveRoute)
		for _, route := range matchingRoutes {
			pathToRouteMap[route.Path] = route
		}
		for _, route := range matchingRoutes {
			parentPath := strings.TrimSuffix(route.Path, "/"+path.Base(route.Path))
			if parentPath == "" {
				parentPath = "/"
			}
		}

		var routePaths []string
		for routePath := range pathToRouteMap {
			routePaths = append(routePaths, routePath)
		}
		slices.SortFunc(routePaths, func(a, b string) int {
			diff := cmp.Compare(strings.Count(a, "/"), strings.Count(b, "/"))
			if diff != 0 {
				return diff
			}
			return cmp.Compare(len(a), len(b))
		})
		slices.Reverse(routePaths)

		pathToItemMap := make(map[string]*MenuItem)
		for _, routePath := range routePaths {
			if debugAutomenu {
				slog.DebugContext(ctx.Context, "AutomenuGenerator: Items: first pass.", "routePath", routePath)
			}

			route := pathToRouteMap[routePath]

			icon := route.Meta[RouteMetaIcon]
			title := route.Meta[RouteMetaTitle]
			if title == "" {
				title = path.Base(routePath)
			}

			pathToItemMap[routePath] = &MenuItem{
				Icon:  route.InterpolateVariables(icon),
				Label: route.InterpolateVariables(title),
				To:    route.Path,
			}
		}

		for _, routePath := range routePaths {
			if debugAutomenu {
				slog.DebugContext(ctx.Context, "AutomenuGenerator: Items: second pass.", "routePath", routePath)
			}

			if routePath != "/" {
				var parentItem *MenuItem
				parentPath := path.Dir(routePath)
				for {
					if debugAutomenu {
						slog.DebugContext(ctx.Context, "AutomenuGenerator: Items: Looking for parent.", "parentPath", parentPath)
					}
					parentItem = pathToItemMap[parentPath]
					if parentItem != nil {
						break
					}
					newParentPath := path.Dir(parentPath)
					if newParentPath == parentPath || newParentPath == "" || newParentPath == "." {
						break
					}
					parentPath = newParentPath
				}
				if parentItem != nil {
					if debugAutomenu {
						slog.DebugContext(ctx.Context, "AutomenuGenerator: Items: parentItem found.", "parentItem", parentItem.To)
					}
					parentItem.Children = append(parentItem.Children, *pathToItemMap[routePath])
					slices.SortFunc(parentItem.Children, func(a, b MenuItem) int {
						diff := cmp.Compare(a.Label, b.Label)
						if diff != 0 {
							return diff
						}
						return cmp.Compare(a.To, b.To)
					})
					delete(pathToItemMap, routePath)
				}
			}
		}

		for _, item := range pathToItemMap {
			if debugAutomenu {
				slog.DebugContext(ctx.Context, "AutomenuGenerator: Items: final item.", "item", item.To)
			}
			items = append(items, *item)
		}
		slices.SortFunc(items, func(a, b MenuItem) int {
			diff := cmp.Compare(a.Label, b.Label)
			if diff != 0 {
				return diff
			}
			return cmp.Compare(a.To, b.To)
		})
	}

	var finalItems []MenuItem
	finalItems = append(finalItems, g.IBeginningItems...)
	finalItems = append(finalItems, items...)
	finalItems = append(finalItems, g.IEndingItems...)

	return finalItems
}
