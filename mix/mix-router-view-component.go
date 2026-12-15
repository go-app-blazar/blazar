package mix

import "github.com/go-app-blazar/router"

// MixLayoutComponent is a mixin for components that need to implement router.MixLayoutComponent.
type MixLayoutComponent struct {
	router.LayoutComponent
}
