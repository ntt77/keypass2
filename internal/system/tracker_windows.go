//go:build windows

package system

import (
	"fmt"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/atotto/clipboard"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.design/x/hotkey"
	"golang.org/x/sys/windows"
)

// Windows activation shortcut (edit keys directly in this single line)
var activationShortcut = shortcut(hotkey.ModCtrl, hotkey.ModShift, hotkey.KeySpace)

var (
	modUser32                    = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWindow      = modUser32.NewProc("GetForegroundWindow")
	procSetForegroundWindow      = modUser32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = modUser32.NewProc("BringWindowToTop")
	procAttachThreadInput        = modUser32.NewProc("AttachThreadInput")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procSendInput                = modUser32.NewProc("SendInput")
	procKeybdEvent               = modUser32.NewProc("keybd_event")
	procMonitorFromWindow        = modUser32.NewProc("MonitorFromWindow")
	procMonitorFromPoint         = modUser32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW          = modUser32.NewProc("GetMonitorInfoW")
	procGetCursorPos             = modUser32.NewProc("GetCursorPos")
	procShowWindow               = modUser32.NewProc("ShowWindow")
	procIsIconic                 = modUser32.NewProc("IsIconic")
	procIsWindowVisible          = modUser32.NewProc("IsWindowVisible")
	procSetActiveWindow          = modUser32.NewProc("SetActiveWindow")
	procGetWindowLongW           = modUser32.NewProc("GetWindowLongW")
	procSetWindowLongW           = modUser32.NewProc("SetWindowLongW")
	procSetWindowPos             = modUser32.NewProc("SetWindowPos")
)

const (
	MONITOR_DEFAULTTONEAREST = 0x00000002

	INPUT_KEYBOARD        = 1
	KEYEVENTF_EXTENDEDKEY = 0x0001
	KEYEVENTF_KEYUP       = 0x0002
	KEYEVENTF_UNICODE     = 0x0004

	VK_TAB    = 0x09
	VK_RETURN = 0x0D
	VK_CONTROL = 0x11
	VK_V      = 0x56

	SW_HIDE       = 0
	SW_SHOWNORMAL = 1
	SW_SHOW       = 5
	SW_RESTORE    = 9

	WS_MINIMIZEBOX   = 0x00020000
	WS_MAXIMIZEBOX   = 0x00010000
	WS_THICKFRAME    = 0x00040000
	SWP_NOSIZE       = 0x0001
	SWP_NOMOVE       = 0x0002
	SWP_NOZORDER     = 0x0004
	SWP_FRAMECHANGED = 0x0020
)

// Win32 INPUT structure for 64-bit architecture
type keyboardInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type hardwareInput struct {
	uMsg    uint32
	wParamL uint16
	wParamH uint16
}

type mouseInput struct {
	dx          int32
	dy          int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type winInput struct {
	inputType uint32
	_         uint32 // 64-bit alignment padding
	ki        keyboardInput
	_         [8]byte // Union size padding
}

// WindowsTracker implements SystemTracker for Microsoft Windows
type WindowsTracker struct {
	mu                 sync.Mutex
	lastForegroundHWND windows.HWND
	hk                 *hotkey.Hotkey
	cancelChan         chan struct{}
	currentShortcut    hotkeyDef
}

// NewSystemTracker returns the platform-specific SystemTracker implementation
func NewSystemTracker() SystemTracker {
	return &WindowsTracker{
		currentShortcut: activationShortcut,
	}
}

// CaptureActiveWindow records the currently focused window before showing the palette
func (w *WindowsTracker) CaptureActiveWindow() {
	ret, _, _ := procGetForegroundWindow.Call()
	if ret != 0 {
		w.lastForegroundHWND = windows.HWND(ret)
	}
}

// RestoreActiveWindow restores focus to the previously captured target window
func (w *WindowsTracker) RestoreActiveWindow() error {
	if w.lastForegroundHWND == 0 {
		return fmt.Errorf("no active window handle recorded")
	}

	curThreadID := windows.GetCurrentThreadId()
	ret, _, _ := procGetForegroundWindow.Call()
	fgHWND := windows.HWND(ret)

	var fgThreadID uint32
	procGetWindowThreadProcessId.Call(uintptr(fgHWND), uintptr(unsafe.Pointer(&fgThreadID)))

	// Bypass Windows SetForegroundWindow restriction by attaching thread inputs
	if fgThreadID != 0 && fgThreadID != curThreadID {
		procAttachThreadInput.Call(uintptr(curThreadID), uintptr(fgThreadID), 1)
		procSetForegroundWindow.Call(uintptr(w.lastForegroundHWND))
		procBringWindowToTop.Call(uintptr(w.lastForegroundHWND))
		procAttachThreadInput.Call(uintptr(curThreadID), uintptr(fgThreadID), 0)
	} else {
		procSetForegroundWindow.Call(uintptr(w.lastForegroundHWND))
		procBringWindowToTop.Call(uintptr(w.lastForegroundHWND))
	}

	return nil
}

// sendKey sends a virtual key press and release
func sendKey(vk uint16) {
	procKeybdEvent.Call(uintptr(vk), 0, 0, 0)
	time.Sleep(10 * time.Millisecond)
	procKeybdEvent.Call(uintptr(vk), 0, KEYEVENTF_KEYUP, 0)
}

// typeUnicodeString simulates keystrokes using Win32 SendInput KEYEVENTF_UNICODE
// which accurately sends any Unicode character regardless of keyboard layout
func typeUnicodeString(text string) {
	runes := []rune(text)
	for _, r := range runes {
		// Encode character as UTF-16 code units
		var utf16Chars []uint16
		if r <= 0xFFFF {
			utf16Chars = []uint16{uint16(r)}
		} else {
			r1, r2 := utf16Surrogates(r)
			utf16Chars = []uint16{r1, r2}
		}

		for _, code := range utf16Chars {
			inputs := []winInput{
				{
					inputType: INPUT_KEYBOARD,
					ki: keyboardInput{
						wVk:     0,
						wScan:   code,
						dwFlags: KEYEVENTF_UNICODE,
					},
				},
				{
					inputType: INPUT_KEYBOARD,
					ki: keyboardInput{
						wVk:     0,
						wScan:   code,
						dwFlags: KEYEVENTF_UNICODE | KEYEVENTF_KEYUP,
					},
				},
			}

			procSendInput.Call(
				uintptr(len(inputs)),
				uintptr(unsafe.Pointer(&inputs[0])),
				uintptr(unsafe.Sizeof(inputs[0])),
			)
			time.Sleep(15 * time.Millisecond)
		}
	}
}

func utf16Surrogates(r rune) (uint16, uint16) {
	r -= 0x10000
	return uint16(r>>10) + 0xD800, uint16(r&0x3FF) + 0xDC00
}

// pasteClipboard simulates Ctrl+V keystroke on Windows (avoids IME/UniKey interference)
func pasteClipboard() {
	procKeybdEvent.Call(uintptr(VK_CONTROL), 0, 0, 0)
	time.Sleep(10 * time.Millisecond)
	procKeybdEvent.Call(uintptr(VK_V), 0, 0, 0)
	time.Sleep(10 * time.Millisecond)
	procKeybdEvent.Call(uintptr(VK_V), 0, KEYEVENTF_KEYUP, 0)
	time.Sleep(10 * time.Millisecond)
	procKeybdEvent.Call(uintptr(VK_CONTROL), 0, KEYEVENTF_KEYUP, 0)
}

// SimulateAutofill simulates the autofill paste sequence on Windows:
// 1. Restore focus and wait for window focus handoff
// 2. Save original clipboard
// 3. Paste username -> Tab -> Paste password
// 4. Restore original clipboard
func (w *WindowsTracker) pasteSequence(sendTab bool, values ...string) error {
	if err := w.RestoreActiveWindow(); err != nil {
		return err
	}

	// Wait 80ms for OS to complete window focus transition
	time.Sleep(80 * time.Millisecond)

	originalClipboard, _ := clipboard.ReadAll()

	for i, val := range values {
		if i > 0 && sendTab {
			sendKey(VK_TAB)
			time.Sleep(60 * time.Millisecond)
		}
		if val != "" {
			if err := clipboard.WriteAll(val); err == nil {
				time.Sleep(30 * time.Millisecond)
				pasteClipboard()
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

func (w *WindowsTracker) SimulateAutofill(username, password string) error {
	return w.pasteSequence(true, username, password)
}

func (w *WindowsTracker) SimulateAutofillText(value string) error {
	if value == "" {
		return nil
	}
	return w.pasteSequence(false, value)
}

func parseWindowsShortcut(shortcutStr string) (hotkeyDef, error) {
	parts := strings.Split(shortcutStr, "+")
	var def hotkeyDef
	var hasKey bool

	for _, raw := range parts {
		token := strings.TrimSpace(raw)
		if token == "" {
			continue
		}
		switch strings.ToLower(token) {
		case "ctrl", "control":
			def.mods = append(def.mods, hotkey.ModCtrl)
		case "shift":
			def.mods = append(def.mods, hotkey.ModShift)
		case "alt", "option":
			def.mods = append(def.mods, hotkey.ModAlt)
		case "win", "super", "cmd", "meta":
			def.mods = append(def.mods, hotkey.ModWin)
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

func (w *WindowsTracker) registerHotkeyLocked(def hotkeyDef, onTrigger func()) error {
	hk := def.build()
	if err := hk.Register(); err != nil {
		return fmt.Errorf("failed to register Windows hotkey: %w", err)
	}
	cancelChan := make(chan struct{})
	w.hk = hk
	w.cancelChan = cancelChan
	w.currentShortcut = def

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

func (w *WindowsTracker) unregisterHotkeyLocked() {
	if w.cancelChan != nil {
		close(w.cancelChan)
		w.cancelChan = nil
	}
	if w.hk != nil {
		_ = w.hk.Unregister()
		w.hk = nil
	}
}

// RegisterGlobalHotkey sets up the global activation shortcut on Windows
func (w *WindowsTracker) RegisterGlobalHotkey(onTrigger func()) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.unregisterHotkeyLocked()
	return w.registerHotkeyLocked(w.currentShortcut, onTrigger)
}

// UpdateGlobalHotkey parses shortcutStr and hot-reloads the Windows global hotkey
func (w *WindowsTracker) UpdateGlobalHotkey(shortcutStr string, onTrigger func()) error {
	def, err := parseWindowsShortcut(shortcutStr)
	if err != nil {
		return err
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	prevDef := w.currentShortcut
	hadPrev := w.hk != nil
	w.unregisterHotkeyLocked()

	if err := w.registerHotkeyLocked(def, onTrigger); err != nil {
		if hadPrev {
			_ = w.registerHotkeyLocked(prevDef, onTrigger)
		}
		return err
	}
	return nil
}

// UnregisterGlobalHotkey cleans up the registered hotkey
func (w *WindowsTracker) UnregisterGlobalHotkey() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.unregisterHotkeyLocked()
}

// CheckAccessibilityPermissions returns true on Windows
func (w *WindowsTracker) CheckAccessibilityPermissions(prompt bool) bool {
	return true
}

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type winPoint struct {
	X int32
	Y int32
}

type winMonitorInfo struct {
	CbSize    uint32
	RcMonitor winRect
	RcWork    winRect
	DwFlags   uint32
}

// PositionWindowOnActiveScreen centers the window on whichever monitor the user is actively working on
func (w *WindowsTracker) PositionWindowOnActiveScreen(win *application.WebviewWindow, width, height int) {
	var hMon uintptr

	// 1. Try monitor from the last active foreground window
	if w.lastForegroundHWND != 0 {
		hMon, _, _ = procMonitorFromWindow.Call(uintptr(w.lastForegroundHWND), MONITOR_DEFAULTTONEAREST)
	}

	// 2. Fallback to monitor containing the mouse cursor
	if hMon == 0 {
		var pt winPoint
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		hMon, _, _ = procMonitorFromPoint.Call(uintptr(pt.X), uintptr(pt.Y), MONITOR_DEFAULTTONEAREST)
	}

	if hMon == 0 {
		win.Center()
		return
	}

	var mi winMonitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	ret, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
	if ret == 0 {
		win.Center()
		return
	}

	workWidth := int(mi.RcWork.Right - mi.RcWork.Left)
	workHeight := int(mi.RcWork.Bottom - mi.RcWork.Top)

	// Center horizontally, and place 1/3 down from the top for Spotlight/Raycast ergonomic positioning
	x := int(mi.RcWork.Left) + (workWidth-width)/2
	y := int(mi.RcWork.Top) + (workHeight-height)/3
	if y < int(mi.RcWork.Top)+20 {
		y = int(mi.RcWork.Top) + 20
	}

	win.SetPosition(x, y)
}

func (w *WindowsTracker) getAppHWND(win *application.WebviewWindow) windows.HWND {
	if win == nil {
		return 0
	}
	if ptr := win.NativeWindow(); ptr != nil {
		return windows.HWND(ptr)
	}
	return 0
}

// IsAppForeground checks whether the QuickFill window is currently active and focused
func (w *WindowsTracker) IsAppForeground(win *application.WebviewWindow) bool {
	appHWND := w.getAppHWND(win)
	if appHWND == 0 {
		return false
	}

	// Check if window is visible
	vis, _, _ := procIsWindowVisible.Call(uintptr(appHWND))
	if vis == 0 {
		return false
	}

	// Check if window is minimized (iconic)
	min, _, _ := procIsIconic.Call(uintptr(appHWND))
	if min != 0 {
		return false
	}

	// Check if our window or one of its children (WebView2) is foreground
	ret, _, _ := procGetForegroundWindow.Call()
	fgHWND := windows.HWND(ret)

	if fgHWND == appHWND {
		return true
	}

	if fgHWND != 0 {
		var fgPID uint32
		procGetWindowThreadProcessId.Call(uintptr(fgHWND), uintptr(unsafe.Pointer(&fgPID)))
		if fgPID == windows.GetCurrentProcessId() {
			return true
		}
	}

	return false
}

// ForceForeground unminimizes the window and forces it to the foreground,
// bypassing the Windows foreground lock timeout.
func (w *WindowsTracker) ForceForeground(win *application.WebviewWindow) {
	appHWND := w.getAppHWND(win)
	if appHWND == 0 {
		return
	}

	// 1. If minimized, restore it
	isMin, _, _ := procIsIconic.Call(uintptr(appHWND))
	if isMin != 0 {
		procShowWindow.Call(uintptr(appHWND), SW_RESTORE)
	} else {
		procShowWindow.Call(uintptr(appHWND), SW_SHOW)
	}

	// 2. Bypass Windows SetForegroundWindow restriction by attaching thread input
	curThreadID := windows.GetCurrentThreadId()
	ret, _, _ := procGetForegroundWindow.Call()
	fgHWND := windows.HWND(ret)

	var fgThreadID uint32
	if fgHWND != 0 {
		procGetWindowThreadProcessId.Call(uintptr(fgHWND), uintptr(unsafe.Pointer(&fgThreadID)))
	}

	if fgThreadID != 0 && fgThreadID != curThreadID {
		procAttachThreadInput.Call(uintptr(curThreadID), uintptr(fgThreadID), 1)
		procSetForegroundWindow.Call(uintptr(appHWND))
		procBringWindowToTop.Call(uintptr(appHWND))
		procSetActiveWindow.Call(uintptr(appHWND))
		procAttachThreadInput.Call(uintptr(curThreadID), uintptr(fgThreadID), 0)
	} else {
		procSetForegroundWindow.Call(uintptr(appHWND))
		procBringWindowToTop.Call(uintptr(appHWND))
		procSetActiveWindow.Call(uintptr(appHWND))
	}
}

// DisableMinMaxButtons strips the minimize and maximize buttons,
// leaving ONLY the close button [X] while keeping resize enabled.
func (w *WindowsTracker) DisableMinMaxButtons(win *application.WebviewWindow) {
	apply := func() bool {
		appHWND := w.getAppHWND(win)
		if appHWND == 0 {
			return false
		}

		index := -16 // GWL_STYLE
		ret, _, _ := procGetWindowLongW.Call(uintptr(appHWND), uintptr(index))
		if ret != 0 {
			style := int(ret)
			// Remove minimize and maximize buttons, keep WS_THICKFRAME to allow resize
			style &^= (WS_MINIMIZEBOX | WS_MAXIMIZEBOX)
			style |= WS_THICKFRAME
			procSetWindowLongW.Call(uintptr(appHWND), uintptr(index), uintptr(style))
			procSetWindowPos.Call(
				uintptr(appHWND),
				0,
				0, 0, 0, 0,
				uintptr(SWP_NOMOVE|SWP_NOSIZE|SWP_NOZORDER|SWP_FRAMECHANGED),
			)
			return true
		}
		return false
	}

	if !apply() {
		go func() {
			for i := 0; i < 20; i++ {
				time.Sleep(100 * time.Millisecond)
				if apply() {
					return
				}
			}
		}()
	}
}

// GetActivationShortcut returns the human-readable Windows activation shortcut
func (w *WindowsTracker) GetActivationShortcut() string {
	w.mu.Lock()
	def := w.currentShortcut
	w.mu.Unlock()

	return def.format(func(m hotkey.Modifier) string {
		switch m {
		case hotkey.ModCtrl:
			return "Ctrl"
		case hotkey.ModShift:
			return "Shift"
		case hotkey.ModAlt:
			return "Alt"
		case hotkey.ModWin:
			return "Win"
		default:
			return ""
		}
	}, "+")
}

