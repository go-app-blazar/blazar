package blazar

// Attr sets an attribute with its associated value, allowing for flexible HTML customization.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) Attr(name string, value any) *blazarCheckbox {
	c.MixAttr(name, value)
	return c
}

// Class assigns one or more classnames to an element, linking it to styles defined in a stylesheet.
// This can be called multiple times to assign multiple classnames.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) Class(class ...string) *blazarCheckbox {
	c.MixClass(class...)
	return c
}

// DataSet allows for storage of custom data specific to individual elements.
// This can be called multiple times to store multiple sets of data, often used for scripting purposes.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) DataSet(name string, value any) *blazarCheckbox {
	c.MixDataSet(name, value)
	return c
}

// DataSets denotes datasets linked to an element and can store multiple sets of data.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) DataSets(dataSets map[string]any) *blazarCheckbox {
	c.MixDataSets(dataSets)
	return c
}

// ID assigns a unique identifier to an element.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) ID(id string) *blazarCheckbox {
	c.MixID(id)
	return c
}

// Style assigns inline CSS styling to an element.
// This can be called multiple times to set multiple CSS styles.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) Style(name, value string) *blazarCheckbox {
	c.MixStyle(name, value)
	return c
}

// Styles allocates multiple CSS styles to an element.
// This accepts multiple styling definitions.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) Styles(styles map[string]string) *blazarCheckbox {
	c.MixStyles(styles)
	return c
}

// TabIndex determines the tabbing sequence of an element within the document navigation.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) TabIndex(tabIndex int) *blazarCheckbox {
	c.MixTabIndex(tabIndex)
	return c
}

// Title provides additional information about an element, typically displayed as a tooltip.
//
// This is for compatibility with go-app HTML components.
func (c *blazarCheckbox) Title(title string) *blazarCheckbox {
	c.MixTitle(title)
	return c
}
