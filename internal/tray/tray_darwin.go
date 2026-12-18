//go:build darwin && cgo

package tray

import (
	"fmt"

	"github.com/energye/systray"
)

func setPlatformTooltip(shortcutHint string) {
	tooltip := "KeyPass2"
	if shortcutHint != "" {
		tooltip = fmt.Sprintf("KeyPass2 (%s)", shortcutHint)
	}
	systray.SetTooltip(tooltip)
}

func configurePlatformTray(actions Actions) {
	setPlatformTooltip(actions.ShortcutHint)

	// Double click tray icon: show window
	systray.SetOnDClick(func(menu systray.IMenu) {
		if actions.OnShow != nil {
			actions.OnShow()
		} else if actions.OnToggle != nil {
			actions.OnToggle()
		}
	})

	// Right click: show context menu
	systray.SetOnRClick(func(menu systray.IMenu) {
		_ = menu.ShowMenu()
	})
}
