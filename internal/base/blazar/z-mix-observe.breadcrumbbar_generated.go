package blazar

// Observe adds values to the list of values to observe.
//
// If any of these values change, the component will be re-rendered.
func (c *blazarBreadcrumbBar) Observe(value ...any) *blazarBreadcrumbBar {
	c.MixObserve(value...)
	return c
}
