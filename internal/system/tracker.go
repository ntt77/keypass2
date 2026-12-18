package system

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.design/x/hotkey"
)

// hotkeyDef represents a shortcut combination of modifiers and a single key
type hotkeyDef struct {
	mods []hotkey.Modifier
	key  hotkey.Key
}

// shortcut is a helper allowing clean single-line hotkey definition like:
// shortcut(hotkey.ModCtrl, hotkey.ModShift, hotkey.KeySpace)
func shortcut(keys ...any) hotkeyDef {
	var def hotkeyDef
	for _, k := range keys {
		switch v := k.(type) {
		case hotkey.Modifier:
			def.mods = append(def.mods, v)
		case hotkey.Key:
			def.key = v
		}
	}
	return def
}

func (h hotkeyDef) build() *hotkey.Hotkey {
	return hotkey.New(h.mods, h.key)
}

func (h hotkeyDef) format(modName func(hotkey.Modifier) string, sep string) string {
	parts := make([]string, 0, len(h.mods)+1)
	for _, m := range h.mods {
		if name := modName(m); name != "" {
			parts = append(parts, name)
		}
	}
	parts = append(parts, keyDisplayName(h.key))
	return strings.Join(parts, sep)
}

func keyDisplayName(k hotkey.Key) string {
	switch k {
	case hotkey.KeySpace:
		return "Space"
	case hotkey.KeyReturn:
		return "Enter"
	case hotkey.KeyTab:
		return "Tab"
	case hotkey.KeyEscape:
		return "Esc"
	}
	if k >= hotkey.KeyA && k <= hotkey.KeyZ {
		return string(rune('A' + (k - hotkey.KeyA)))
	}
	if k >= hotkey.Key0 && k <= hotkey.Key9 {
		return string(rune('0' + (k - hotkey.Key0)))
	}
	if k >= hotkey.KeyF1 && k <= hotkey.KeyF12 {
		return fmt.Sprintf("F%d", int(k-hotkey.KeyF1)+1)
	}
	return fmt.Sprintf("Key(%d)", k)
}

func parseKeyName(name string) (hotkey.Key, bool) {
	upper := strings.ToUpper(strings.TrimSpace(name))
	switch upper {
	case "SPACE":
		return hotkey.KeySpace, true
	case "ENTER", "RETURN":
		return hotkey.KeyReturn, true
	case "TAB":
		return hotkey.KeyTab, true
	case "ESC", "ESCAPE":
		return hotkey.KeyEscape, true
	}
	if len(upper) == 1 {
		ch := upper[0]
		if ch >= 'A' && ch <= 'Z' {
			return hotkey.KeyA + hotkey.Key(ch-'A'), true
		}
		if ch >= '0' && ch <= '9' {
			return hotkey.Key0 + hotkey.Key(ch-'0'), true
		}
	}
	if strings.HasPrefix(upper, "F") && len(upper) >= 2 {
		var n int
		if _, err := fmt.Sscanf(upper, "F%d", &n); err == nil && n >= 1 && n <= 12 {
			return hotkey.KeyF1 + hotkey.Key(n-1), true
		}
	}
	return 0, false
}

// SystemTracker defines cross-platform window state tracking, focus restoration,
// global hotkey binding, and keystroke simulation for autofill operations.
type SystemTracker interface {
	// CaptureActiveWindow records the currently active foreground window/process
	// before the quickfill palette is shown.
	CaptureActiveWindow()

	// RestoreActiveWindow yields focus back to the recorded target application.
	RestoreActiveWindow() error

	// SimulateAutofill pastes credentials into the focused input field.
	// Sequence: {USERNAME} -> [TAB] -> {PASSWORD}
	SimulateAutofill(username, password string) error

	// SimulateAutofillText pastes a single value into the focused input field.
	SimulateAutofillText(value string) error

	// RegisterGlobalHotkey sets up the system-wide shortcut listener
	RegisterGlobalHotkey(onTrigger func()) error

	// UnregisterGlobalHotkey cleans up the registered hotkey
	UnregisterGlobalHotkey()

	// UpdateGlobalHotkey parses shortcutStr (e.g. "Ctrl+Shift+Space") and hot-reloads the global hotkey
	UpdateGlobalHotkey(shortcutStr string, onTrigger func()) error

	// PositionWindowOnActiveScreen centers the window on the active monitor
	// where the cursor or target foreground application is located.
	PositionWindowOnActiveScreen(win *application.WebviewWindow, width, height int)

	// CheckAccessibilityPermissions validates whether OS accessibility/input
	// simulation privileges are granted (relevant primarily on macOS).
	CheckAccessibilityPermissions(prompt bool) bool

	// ForceForeground unminimizes and brings the palette window directly to the front,
	// bypassing OS foreground lock restrictions.
	ForceForeground(win *application.WebviewWindow)

	// IsAppForeground reports whether the palette window currently has active foreground focus.
	IsAppForeground(win *application.WebviewWindow) bool

	// DisableMinMaxButtons removes minimize and maximize buttons, and disables resize.
	DisableMinMaxButtons(win *application.WebviewWindow)

	// GetActivationShortcut returns the human-readable global activation shortcut.
	GetActivationShortcut() string
}
