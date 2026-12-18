//go:build darwin && cgo

package system

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices -framework CoreGraphics

#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>

static pid_t get_frontmost_pid(void) {
    NSRunningApplication *app = [[NSWorkspace sharedWorkspace] frontmostApplication];
    if (app != nil) {
        return [app processIdentifier];
    }
    return 0;
}

static void activate_process_pid(pid_t pid) {
    if (pid <= 0) return;
    NSRunningApplication *app = [NSRunningApplication runningApplicationWithProcessIdentifier:pid];
    if (app != nil) {
        [app activateWithOptions:NSApplicationActivateIgnoringOtherApps];
    }
}

static bool check_accessibility(bool prompt) {
    NSDictionary *options = @{(__bridge id)kAXTrustedCheckOptionPrompt: @(prompt)};
    return AXIsProcessTrustedWithOptions((__bridge CFDictionaryRef)options);
}
*/
import "C"

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/atotto/clipboard"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.design/x/hotkey"
)

// macOS activation shortcut (edit keys directly in this single line)
var activationShortcut = shortcut(hotkey.ModCmd, hotkey.ModShift, hotkey.KeySpace)

// DarwinTracker implements SystemTracker for macOS
type DarwinTracker struct {
	mu               sync.Mutex
	lastFrontmostPID C.pid_t
	hk               *hotkey.Hotkey
	cancelChan       chan struct{}
	currentShortcut  hotkeyDef
}

// NewSystemTracker returns the platform-specific SystemTracker implementation
func NewSystemTracker() SystemTracker {
	return &DarwinTracker{
		currentShortcut: activationShortcut,
	}
}

// CaptureActiveWindow records the currently active frontmost application PID
func (d *DarwinTracker) CaptureActiveWindow() {
	pid := C.get_frontmost_pid()
	if pid > 0 {
		d.lastFrontmostPID = pid
	}
}

// RestoreActiveWindow yields focus back to the recorded application using NSRunningApplication
func (d *DarwinTracker) RestoreActiveWindow() error {
	if d.lastFrontmostPID <= 0 {
		return fmt.Errorf("no active frontmost process PID recorded")
	}

	C.activate_process_pid(d.lastFrontmostPID)
	return nil
}

// CheckAccessibilityPermissions calls AXIsProcessTrustedWithOptions via CGo
func (d *DarwinTracker) CheckAccessibilityPermissions(prompt bool) bool {
	return bool(C.check_accessibility(C.bool(prompt)))
}

// executeAppleScript runs an AppleScript snippet via osascript
func executeAppleScript(script string) error {
	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}

// pasteClipboard simulates Cmd+V keystroke on macOS
func pasteClipboard() error {
	script := `tell application "System Events" to keystroke "v" using {command down}`
	return executeAppleScript(script)
}

// pressTab simulates Tab key press on macOS
func pressTab() error {
	script := `tell application "System Events" to key code 48` // 48 is Tab in macOS HIToolbox
	return executeAppleScript(script)
}

// SimulateAutofill handles the autofill sequence on macOS:
// 1. Surrenders focus to target application
// 2. Waits 100ms for window focus handoff
// 3. Pastes username (safely preserving user clipboard)
// 4. Presses Tab
// 5. Pastes password
// 6. Restores original clipboard content
func (d *DarwinTracker) pasteSequence(sendTab bool, values ...string) error {
	if err := d.RestoreActiveWindow(); err != nil {
		return err
	}

	// Focus handoff grace period
	time.Sleep(100 * time.Millisecond)

	originalClipboard, _ := clipboard.ReadAll()

	for i, val := range values {
		if i > 0 && sendTab {
			_ = pressTab()
			time.Sleep(80 * time.Millisecond)
		}
		if val != "" {
			if err := clipboard.WriteAll(val); err == nil {
				time.Sleep(30 * time.Millisecond)
				_ = pasteClipboard()
				time.Sleep(50 * time.Millisecond)
			}
		}
	}

	go func(prev string) {
		time.Sleep(200 * time.Millisecond)
		_ = clipboard.WriteAll(prev)
	}(originalClipboard)

	return nil
}

func (d *DarwinTracker) SimulateAutofill(username, password string) error {
	return d.pasteSequence(true, username, password)
}

func (d *DarwinTracker) SimulateAutofillText(value string) error {
	if value == "" {
		return nil
	}
	return d.pasteSequence(false, value)
}

func parseDarwinShortcut(shortcutStr string) (hotkeyDef, error) {
	parts := strings.Split(shortcutStr, "+")
	var def hotkeyDef
	var hasKey bool

	for _, raw := range parts {
		token := strings.TrimSpace(raw)
		if token == "" {
			continue
		}
		switch strings.ToLower(token) {
		case "cmd", "command", "meta", "super":
			def.mods = append(def.mods, hotkey.ModCmd)
		case "shift":
			def.mods = append(def.mods, hotkey.ModShift)
		case "alt", "option":
			def.mods = append(def.mods, hotkey.ModOption)
		case "ctrl", "control":
			def.mods = append(def.mods, hotkey.ModCtrl)
		default:
			if hasKey {
				return hotkeyDef{}, fmt.Errorf("multiple keys in shortcut %q", shortcutStr)
			}
			k, ok := parseKeyName(token)
			if !ok {
				return hotkeyDef{}, fmt.Errorf("unsupported key %q", token)
			}
			def.key = k
			hasKey = true
		}
	}

	if len(def.mods) == 0 || !hasKey {
		return hotkeyDef{}, fmt.Errorf("shortcut must include at least one modifier and a key")
	}
	return def, nil
}

func (d *DarwinTracker) registerHotkeyLocked(def hotkeyDef, onTrigger func()) error {
	hk := def.build()
	if err := hk.Register(); err != nil {
		return fmt.Errorf("failed to register macOS hotkey: %w", err)
	}
	cancelChan := make(chan struct{})
	d.hk = hk
	d.cancelChan = cancelChan
	d.currentShortcut = def

	go func(ch chan struct{}, registeredHK *hotkey.Hotkey) {
		for {
			select {
			case <-ch:
				return
			case _, ok := <-registeredHK.Keydown():
				if !ok {
					return
				}
				onTrigger()
			}
		}
	}(cancelChan, hk)

	return nil
}

func (d *DarwinTracker) unregisterHotkeyLocked() {
	if d.cancelChan != nil {
		close(d.cancelChan)
		d.cancelChan = nil
	}
	if d.hk != nil {
		_ = d.hk.Unregister()
		d.hk = nil
	}
}

// RegisterGlobalHotkey registers global activation shortcut on macOS
func (d *DarwinTracker) RegisterGlobalHotkey(onTrigger func()) error {
	// Verify accessibility permission first
	if !d.CheckAccessibilityPermissions(true) {
		return fmt.Errorf("accessibility permissions not granted; please enable in System Settings -> Privacy & Security -> Accessibility")
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	d.unregisterHotkeyLocked()
	return d.registerHotkeyLocked(d.currentShortcut, onTrigger)
}

// UpdateGlobalHotkey parses shortcutStr and hot-reloads the macOS global hotkey
func (d *DarwinTracker) UpdateGlobalHotkey(shortcutStr string, onTrigger func()) error {
	def, err := parseDarwinShortcut(shortcutStr)
	if err != nil {
		return err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	prevDef := d.currentShortcut
	hadPrev := d.hk != nil
	d.unregisterHotkeyLocked()

	if err := d.registerHotkeyLocked(def, onTrigger); err != nil {
		if hadPrev {
			_ = d.registerHotkeyLocked(prevDef, onTrigger)
		}
		return err
	}
	return nil
}

// UnregisterGlobalHotkey unregisters the hotkey
func (d *DarwinTracker) UnregisterGlobalHotkey() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.unregisterHotkeyLocked()
}

// PositionWindowOnActiveScreen centers window on macOS active screen
func (d *DarwinTracker) PositionWindowOnActiveScreen(win *application.WebviewWindow, width, height int) {
	win.Center()
}

// ForceForeground unminimizes and shows the window on macOS
func (d *DarwinTracker) ForceForeground(win *application.WebviewWindow) {
	win.Restore()
	win.Show()
}

// IsAppForeground checks if the current application is frontmost on macOS
func (d *DarwinTracker) IsAppForeground(win *application.WebviewWindow) bool {
	pid := C.get_frontmost_pid()
	return int(pid) == os.Getpid()
}

// DisableMinMaxButtons is a no-op on macOS
func (d *DarwinTracker) DisableMinMaxButtons(win *application.WebviewWindow) {}

// GetActivationShortcut returns the human-readable macOS activation shortcut
func (d *DarwinTracker) GetActivationShortcut() string {
	d.mu.Lock()
	def := d.currentShortcut
	d.mu.Unlock()

	return def.format(func(m hotkey.Modifier) string {
		switch m {
		case hotkey.ModCmd:
			return "⌘"
		case hotkey.ModShift:
			return "⇧"
		case hotkey.ModOption:
			return "⌥"
		case hotkey.ModCtrl:
			return "⌃"
		default:
			return ""
		}
	}, "")
}
