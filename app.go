package main

import (
	"strings"
	"sync"

	"github.com/atotto/clipboard"
	"github.com/wailsapp/wails/v3/pkg/application"

	"keypass2/internal/system"
	"keypass2/internal/tray"
	"keypass2/internal/vault"
)

// CredentialItem aliases vault.CredentialItem so bindings remain consistent
type CredentialItem = vault.CredentialItem

// VaultStatus aliases vault.VaultStatus so bindings remain consistent
type VaultStatus = vault.VaultStatus

// AppVersion is the application version (can be overridden at build time via -ldflags "-X main.AppVersion=...")
var AppVersion = "1.0.26355"

// GetAppVersion returns the current application version
func (a *App) GetAppVersion() string {
	return AppVersion
}

// App struct manages application state, window visibility, credentials, and autofill actions
type App struct {
	app               *application.App
	window            *application.WebviewWindow
	databaseWindow    *application.WebviewWindow
	preferencesWindow *application.WebviewWindow
	tracker           system.SystemTracker
	vault             *vault.Service
	isVisible         bool
	isDialogOpen      bool
	startupWarning    string
	mu                sync.Mutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		tracker:   system.NewSystemTracker(),
		vault:     vault.NewService(),
		isVisible: false,
	}
}

// startup is called when the app starts
func (a *App) startup(app *application.App, window *application.WebviewWindow) {
	a.app = app
	a.window = window

	// Remove minimize & maximize buttons
	a.tracker.DisableMinMaxButtons(a.window)

	// Auto-open saved KeePass database on startup when no App PIN is set
	if err := a.vault.TryAutoUnlock(); err != nil {
		a.mu.Lock()
		a.startupWarning = "Failed to open KeePass database. Please review KeePass Database settings."
		a.mu.Unlock()
		a.app.Logger.Error("Failed to auto-unlock database", "error", err)
	}
	a.syncTrayLockState()

	// Apply saved activation shortcut if configured, then register global hotkey
	if savedShortcut := a.vault.GetActivationShortcut(); savedShortcut != "" {
		if err := a.tracker.UpdateGlobalHotkey(savedShortcut, func() {
			a.ToggleWindow()
		}); err != nil {
			a.mu.Lock()
			a.startupWarning = "Saved activation shortcut is invalid or unavailable. Please reconfigure it in Settings."
			a.mu.Unlock()
			a.app.Logger.Error("Failed to apply saved global hotkey", "error", err)
		} else {
			tray.UpdateTooltip(a.tracker.GetActivationShortcut())
			a.app.Logger.Info("Global quickfill hotkey successfully registered", "shortcut", a.tracker.GetActivationShortcut())
			return
		}
	}

	// Register default global hotkey: Cmd+Shift+Space on macOS, Ctrl+Shift+Space on Windows
	err := a.tracker.RegisterGlobalHotkey(func() {
		a.ToggleWindow()
	})
	if err != nil {
		a.app.Logger.Error("Failed to register global hotkey", "error", err)
	} else {
		a.app.Logger.Info("Global quickfill hotkey successfully registered")
	}
}

// onWindowReady is called when the window/DOM is ready
func (a *App) onWindowReady() {
	a.tracker.DisableMinMaxButtons(a.window)
}

// shutdown cleans up resources and hotkeys
func (a *App) shutdown() {
	if a.tracker != nil {
		a.tracker.UnregisterGlobalHotkey()
	}
}

// ToggleWindow toggles visibility of the quickfill palette
func (a *App) ToggleWindow() {
	a.mu.Lock()
	defer a.mu.Unlock()

	// If the palette is ALREADY focused and foreground in front of the user, toggle to hide.
	// In all other cases (hidden, minimized on taskbar, or blurred behind another app),
	// ALWAYS show, unminimize, and bring it directly to the front!
	if a.tracker.IsAppForeground(a.window) {
		a.hideWindowLocked()
	} else {
		a.showWindowLocked()
	}
}

// ShowWindow captures target window and displays the palette
func (a *App) ShowWindow() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.showWindowLocked()
}

// HideWindow hides the palette window
func (a *App) HideWindow() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.hideWindowLocked()
}

// HideIfInactive hides the palette window only if the application has actually lost foreground focus
func (a *App) HideIfInactive() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.isDialogOpen || a.tracker.IsAppForeground(a.window) ||
		(a.databaseWindow != nil && a.tracker.IsAppForeground(a.databaseWindow)) ||
		(a.preferencesWindow != nil && a.tracker.IsAppForeground(a.preferencesWindow)) {
		return
	}
	a.hideWindowLocked()
}

func (a *App) showWindowLocked() {
	if a.window == nil || a.app == nil {
		return
	}

	// Step 1: Capture the currently active foreground window/process handle BEFORE showing Wails
	// (only if QuickFill is not already the foreground app)
	if !a.tracker.IsAppForeground(a.window) {
		a.tracker.CaptureActiveWindow()
	}

	// Step 2: Position window on the active monitor (where cursor/target app is)
	a.tracker.PositionWindowOnActiveScreen(a.window, 660, 430)

	// Step 3: Unminimise & Show window via Wails v3 window API
	a.window.Restore()
	a.window.Show()

	// Step 4: Force window to foreground (bypassing Windows foreground lock timeout)
	a.tracker.ForceForeground(a.window)
	a.tracker.DisableMinMaxButtons(a.window)

	a.isVisible = true

	// Step 5: Inform frontend to focus search input and reset selection
	a.app.Event.Emit("palette:opened")
}

func (a *App) hideWindowLocked() {
	a.isVisible = false
	if a.window != nil {
		a.window.Hide()
	}
	if a.app != nil {
		a.app.Event.Emit("palette:closed")
	}
}

// AutoFill performs the entire autofill sequence:
// 1. Immediately hides the floating palette
// 2. Surrenders focus back to previous application
// 3. Pastes {USERNAME} -> [TAB] -> {PASSWORD}
func (a *App) AutoFill(username, password string) error {
	a.HideWindow()
	return a.tracker.SimulateAutofill(username, password)
}

// AutoFillText hides the palette, restores focus to the previous app, and pastes a single value
func (a *App) AutoFillText(value string) error {
	a.HideWindow()
	return a.tracker.SimulateAutofillText(value)
}

// CopyToClipboard copies a credential field to the clipboard without hiding the palette
func (a *App) CopyToClipboard(text string) error {
	return clipboard.WriteAll(text)
}

// GetCredentials returns the list of credentials
func (a *App) GetCredentials() []CredentialItem {
	return a.vault.GetCredentials()
}

// SearchCredentials filters credentials by query
func (a *App) SearchCredentials(query string) []CredentialItem {
	return a.vault.SearchCredentials(query)
}

// CheckAccessibilityPermissions checks OS accessibility permissions (especially macOS)
func (a *App) CheckAccessibilityPermissions(prompt bool) bool {
	return a.tracker.CheckAccessibilityPermissions(prompt)
}

// GetActivationShortcut returns the platform global activation shortcut string
func (a *App) GetActivationShortcut() string {
	return a.tracker.GetActivationShortcut()
}

// GetVaultStatus returns current database configuration and lock state
func (a *App) GetVaultStatus() VaultStatus {
	status := a.vault.GetStatus()
	if status.ActivationShortcut == "" {
		status.ActivationShortcut = a.tracker.GetActivationShortcut()
	}
	a.mu.Lock()
	if status.ConfigError == "" && a.startupWarning != "" {
		status.ConfigError = a.startupWarning
	}
	a.mu.Unlock()
	return status
}

// SaveDatabase verifies the .kdbx database, opens it, and persists settings.xml
func (a *App) SaveDatabase(dbPath, password, keyFilePath string) error {
	if err := a.vault.SaveDatabase(dbPath, password, keyFilePath); err != nil {
		return err
	}
	a.mu.Lock()
	a.startupWarning = ""
	a.mu.Unlock()
	a.syncTrayLockState()
	if a.app != nil {
		a.app.Event.Emit("vault:updated")
	}
	return nil
}

// SavePreferences updates the global activation shortcut and/or App PIN in settings.xml
func (a *App) SavePreferences(currentPin, newPin, activationShortcut string) error {
	activationShortcut = strings.TrimSpace(activationShortcut)
	if activationShortcut != "" {
		if err := a.tracker.UpdateGlobalHotkey(activationShortcut, func() {
			a.ToggleWindow()
		}); err != nil {
			return err
		}
		if err := a.vault.SaveShortcut(activationShortcut); err != nil {
			return err
		}
		a.mu.Lock()
		a.startupWarning = ""
		a.mu.Unlock()
		tray.UpdateTooltip(a.tracker.GetActivationShortcut())
	}

	if newPin != "" {
		if err := a.vault.UpdatePIN(currentPin, newPin); err != nil {
			return err
		}
	}

	a.syncTrayLockState()
	if a.app != nil {
		a.app.Event.Emit("vault:updated")
	}
	return nil
}

// RemovePIN clears the App PIN in settings.xml so the vault auto-unlocks on startup
func (a *App) RemovePIN(currentPin string) error {
	if err := a.vault.RemovePIN(currentPin); err != nil {
		return err
	}
	a.syncTrayLockState()
	if a.app != nil {
		a.app.Event.Emit("vault:updated")
	}
	return nil
}

// UnlockVault verifies the App PIN and opens the saved .kdbx database
func (a *App) UnlockVault(pin string) error {
	if err := a.vault.Unlock(pin); err != nil {
		return err
	}
	a.syncTrayLockState()
	if a.app != nil {
		a.app.Event.Emit("vault:updated")
	}
	return nil
}

func (a *App) syncTrayLockState() {
	status := a.vault.GetStatus()
	tray.UpdateLockState(status.PinConfigured, status.Unlocked)
}

// LockVault locks the in-memory vault when an App PIN is configured
func (a *App) LockVault() {
	status := a.vault.GetStatus()
	if !status.PinConfigured {
		return
	}
	a.vault.Lock()
	a.syncTrayLockState()
	if a.app != nil {
		a.app.Event.Emit("vault:updated")
	}
}

// ToggleLockUnlock locks the vault if unlocked, or opens the unlock prompt if locked
func (a *App) ToggleLockUnlock() {
	status := a.vault.GetStatus()
	if !status.PinConfigured {
		return
	}
	if status.Unlocked {
		a.LockVault()
		return
	}
	a.ShowWindow()
}

func (a *App) openDialogWindow(win *application.WebviewWindow) {
	if win == nil {
		return
	}
	win.Center()
	win.Restore()
	win.Show()
	win.Focus()
	a.tracker.DisableMinMaxButtons(win)
}

func (a *App) closeDialogWindow(win *application.WebviewWindow) {
	if win != nil {
		win.Hide()
	}
	if a.window != nil {
		a.window.Focus()
	}
}

// OpenDatabaseDialog shows and focuses the KeePass Database window
func (a *App) OpenDatabaseDialog() {
	a.openDialogWindow(a.databaseWindow)
}

// CloseDatabaseDialog hides the KeePass Database window
func (a *App) CloseDatabaseDialog() {
	a.closeDialogWindow(a.databaseWindow)
}

// OpenPreferencesDialog shows and focuses the Preferences window, sizing it to match 1 or 2 PIN fields
func (a *App) OpenPreferencesDialog() {
	if a.preferencesWindow != nil {
		status := a.vault.GetStatus()
		height := 410
		if status.PinConfigured && !status.Unlocked {
			height = 500
		}
		a.preferencesWindow.SetSize(440, height)
	}
	a.openDialogWindow(a.preferencesWindow)
}

// ClosePreferencesDialog hides the Preferences window
func (a *App) ClosePreferencesDialog() {
	a.closeDialogWindow(a.preferencesWindow)
}

// ReloadVault re-reads and decrypts the configured .kdbx database from disk
func (a *App) ReloadVault() error {
	return a.vault.Reload()
}

func (a *App) selectFile(title, filterName, pattern string) (string, error) {
	if a.app == nil {
		return "", nil
	}

	a.mu.Lock()
	a.isDialogOpen = true
	a.mu.Unlock()

	defer func() {
		a.mu.Lock()
		a.isDialogOpen = false
		a.mu.Unlock()
		if a.databaseWindow != nil && a.databaseWindow.IsVisible() {
			a.databaseWindow.Focus()
		} else if a.window != nil {
			a.window.Focus()
		}
	}()

	dialog := a.app.Dialog.OpenFile().
		SetTitle(title).
		CanChooseFiles(true).
		CanChooseDirectories(false)
	if a.databaseWindow != nil {
		dialog.AttachToWindow(a.databaseWindow)
	} else if a.window != nil {
		dialog.AttachToWindow(a.window)
	}
	if pattern != "" {
		dialog.AddFilter(filterName, pattern)
	}
	selected, err := dialog.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", err
	}
	return selected, nil
}

// SelectDatabaseFile opens a file picker for .kdbx database files
func (a *App) SelectDatabaseFile() (string, error) {
	return a.selectFile("Select KeePass Database", "KeePass Database (*.kdbx)", "*.kdbx")
}

// SelectKeyFile opens a file picker for an optional KeePass keyfile
func (a *App) SelectKeyFile() (string, error) {
	return a.selectFile("Select KeePass KeyFile", "All Files (*.*)", "*.*")
}
