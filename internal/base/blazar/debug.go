package blazar

import (
	"fmt"
	"strings"
)

const (
	DebugAll          = "all"    // Overall debugging for everything.
	DebugRouter       = "blazar" // Debugging for this package.
	DebugAppBar       = "blazar.appbar"
	DebugButton       = "blazar.button"
	DebugCard         = "blazar.card"
	DebugCheckbox     = "blazar.checkbox"
	DebugCollapse     = "blazar.collapse"
	DebugCopy         = "blazar.copy"
	DebugForm         = "blazar.form"
	DebugIcon         = "blazar.icon"
	DebugInputWrapper = "blazar.inputwrapper"
	DebugInput        = "blazar.input"
	DebugItem         = "blazar.item"
	DebugMainLayout   = "blazar.mainlayout"
	DebugMultiselect  = "blazar.multiselect"
	DebugPage         = "blazar.page"
	DebugSelect       = "blazar.select"
	DebugSnackbar     = "blazar.snackbar"
	DebugStatusBar    = "blazar.statusbar"
	DebugTabBar       = "blazar.tabbar"
	DebugTable        = "blazar.table"
)

var (
	debugAppBar       bool = false // debugAppBar toggles debug logging for AppBar.
	debugButton       bool = false // debugButton toggles debug logging for Button.
	debugCard         bool = false // debugCard toggles debug logging for Card.
	debugCheckbox     bool = false // debugCheckbox toggles debug logging for Checkbox.
	debugCollapse     bool = false // debugCollapse toggles debug logging for Collapse.
	debugCopy         bool = false // debugCopy toggles debug logging for Copy.
	debugForm         bool = false // debugForm toggles debug logging for Form.
	debugIcon         bool = false // debugIcon toggles debug logging for Icon.
	debugInputWrapper bool = false // debugInputWrapper toggles debug logging for InputWrapper.
	debugInput        bool = false // debugInput toggles debug logging for Input.
	debugItem         bool = false // debugItem toggles debug logging for Item.
	debugMainLayout   bool = false // debugMainLayout toggles debug logging for MainLayout.
	debugMultiselect  bool = false // debugMultiselect toggles debug logging for Multiselect.
	debugPage         bool = false // debugPage toggles debug logging for Page.
	debugSelect       bool = false // debugSelect toggles debug logging for Select.
	debugSnackbar     bool = false // debugSnackbar toggles debug logging for Snackbar.
	debugStatusBar    bool = false // debugStatusBar toggles debug logging for StatusBar.
	debugTabBar       bool = false // debugTabBar toggles debug logging for TabBar.
	debugTable        bool = false // debugTable toggles debug logging for Table.

)

func Debug(value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}

	parts := strings.Split(value, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Assume that we're debugging.
		debug := true

		if strings.HasPrefix(part, "-") {
			debug = false
			part = strings.TrimPrefix(part, "-")
		} else if strings.HasPrefix(part, "+") {
			debug = true
			part = strings.TrimPrefix(part, "+")
		}

		fmt.Printf("router.init: %s = %t\n", part, debug)

		switch part {
		case DebugAll, DebugRouter:
			debugAppBar = debug
			debugButton = debug
			debugCard = debug
			debugCheckbox = debug
			debugCollapse = debug
			debugCopy = debug
			debugForm = debug
			debugInput = debug
			debugInputWrapper = debug
			debugItem = debug
			debugMainLayout = debug
			debugMultiselect = debug
			debugPage = debug
			debugSelect = debug
			debugSnackbar = debug
			debugStatusBar = debug
			debugTabBar = debug
			debugTable = debug
		case DebugAppBar:
			debugAppBar = debug
		case DebugButton:
			debugButton = debug
		case DebugCard:
			debugCard = debug
		case DebugCheckbox:
			debugCheckbox = debug
		case DebugCollapse:
			debugCollapse = debug
		case DebugCopy:
			debugCopy = debug
		case DebugForm:
			debugForm = debug
		case DebugIcon:
			debugIcon = debug
		case DebugInputWrapper:
			debugInputWrapper = debug
		case DebugInput:
			debugInput = debug
		case DebugItem:
			debugItem = debug
		case DebugMainLayout:
			debugMainLayout = debug
		case DebugMultiselect:
			debugMultiselect = debug
		case DebugPage:
			debugPage = debug
		case DebugSelect:
			debugSelect = debug
		case DebugSnackbar:
			debugSnackbar = debug
		case DebugStatusBar:
			debugStatusBar = debug
		case DebugTabBar:
			debugTabBar = debug
		case DebugTable:
			debugTable = debug
		}
	}
}
