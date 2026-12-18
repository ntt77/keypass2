//go:build (!windows && !darwin) || (darwin && !cgo)

package tray

import (
	"github.com/energye/systray"
)

func setPlatformTooltip(shortcutHint string) {}

func configurePlatformTray(actions Actions) {
	systray.SetTitle("KeyPass2")

	// On Linux, left click toggles the palette window
	systray.SetOnClick(func(menu systray.IMenu) {
		if actions.OnToggle != nil {
			actions.OnToggle()
		}
	})
}
