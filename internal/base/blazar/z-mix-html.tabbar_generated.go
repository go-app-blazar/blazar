package blazar

// Attr sets an attribute with its associated value, allowing for flexible HTML customization.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) Attr(name string, value any) *blazarTabBar {
	c.MixAttr(name, value)
	return c
}

// Class assigns one or more classnames to an element, linking it to styles defined in a stylesheet.
// This can be called multiple times to assign multiple classnames.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) Class(class ...string) *blazarTabBar {
	c.MixClass(class...)
	return c
}

// DataSet allows for storage of custom data specific to individual elements.
// This can be called multiple times to store multiple sets of data, often used for scripting purposes.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) DataSet(name string, value any) *blazarTabBar {
	c.MixDataSet(name, value)
	return c
}

// DataSets denotes datasets linked to an element and can store multiple sets of data.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) DataSets(dataSets map[string]any) *blazarTabBar {
	c.MixDataSets(dataSets)
	return c
}

// ID assigns a unique identifier to an element.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) ID(id string) *blazarTabBar {
	c.MixID(id)
	return c
}

// Style assigns inline CSS styling to an element.
// This can be called multiple times to set multiple CSS styles.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) Style(name, value string) *blazarTabBar {
	c.MixStyle(name, value)
	return c
}

// Styles allocates multiple CSS styles to an element.
// This accepts multiple styling definitions.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) Styles(styles map[string]string) *blazarTabBar {
	c.MixStyles(styles)
	return c
}

// TabIndex determines the tabbing sequence of an element within the document navigation.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) TabIndex(tabIndex int) *blazarTabBar {
	c.MixTabIndex(tabIndex)
	return c
}

// Title provides additional information about an element, typically displayed as a tooltip.
//
// This is for compatibility with go-app HTML components.
func (c *blazarTabBar) Title(title string) *blazarTabBar {
	c.MixTitle(title)
	return c
}
