//go:build (!windows && !darwin) || (darwin && !cgo)

package system

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type OtherTracker struct{}

// NewSystemTracker returns the platform-specific SystemTracker implementation
func NewSystemTracker() SystemTracker {
	return &OtherTracker{}
}

func (o *OtherTracker) CaptureActiveWindow() {}

func (o *OtherTracker) RestoreActiveWindow() error {
	return fmt.Errorf("active window tracking not implemented on this OS")
}

func (o *OtherTracker) SimulateAutofill(username, password string) error {
	return fmt.Errorf("autofill not implemented on this OS")
}

func (o *OtherTracker) SimulateAutofillText(value string) error {
	return fmt.Errorf("autofill not implemented on this OS")
}

func (o *OtherTracker) RegisterGlobalHotkey(onTrigger func()) error {
	return fmt.Errorf("global hotkey not implemented on this OS")
}

func (o *OtherTracker) UnregisterGlobalHotkey() {}

func (o *OtherTracker) UpdateGlobalHotkey(shortcutStr string, onTrigger func()) error {
	return fmt.Errorf("global hotkey not implemented on this OS")
}

func (o *OtherTracker) PositionWindowOnActiveScreen(win *application.WebviewWindow, width, height int) {
	win.Center()
}

func (o *OtherTracker) CheckAccessibilityPermissions(prompt bool) bool {
	return true
}

func (o *OtherTracker) ForceForeground(win *application.WebviewWindow) {
	win.Restore()
	win.Show()
}

func (o *OtherTracker) IsAppForeground(win *application.WebviewWindow) bool {
	return false
}

func (o *OtherTracker) DisableMinMaxButtons(win *application.WebviewWindow) {}

func (o *OtherTracker) GetActivationShortcut() string {
	return ""
}
