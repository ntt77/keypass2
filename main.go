package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"keypass2/internal/tray"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIconBytes []byte

func init() {
	application.RegisterEvent[application.Void]("palette:opened")
	application.RegisterEvent[application.Void]("palette:closed")
	application.RegisterEvent[application.Void]("vault:updated")
}

func newDialogWindow(app *application.App, name, title, view string, width, height int) *application.WebviewWindow {
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                  name,
		Title:                 title,
		Width:                 width,
		Height:                height,
		MinWidth:              width - 40,
		MinHeight:             height - 40,
		AlwaysOnTop:           true,
		Hidden:                true,
		MaximiseButtonState:   application.ButtonHidden,
		FullscreenButtonState: application.ButtonHidden,
		BackgroundColour:      application.NewRGBA(255, 255, 255, 255),
		URL:                   "/?view=" + view,
		Windows: application.WindowsWindow{
			Theme: application.Light,
		},
		Mac: application.MacWindow{
			TitleBar:   application.MacTitleBarDefault,
			Appearance: application.NSAppearanceNameAqua,
			Backdrop:   application.MacBackdropNormal,
		},
	})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		win.Hide()
		e.Cancel()
	})
	return win
}

func main() {
	// Create an instance of the app service structure
	svc := NewApp()

	// Create Wails v3 application
	app := application.New(application.Options{
		Name:        "KeyPass2",
		Description: "KeyPass2",
		Icon:        appIconBytes,
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "keypass2",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				svc.ShowWindow()
			},
		},
		OnShutdown: func() {
			svc.shutdown()
		},
	})

	// Create main palette window
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                  "main",
		Title:                 "KeyPass2",
		Width:                 660,
		Height:                450,
		MinWidth:              500,
		MinHeight:             350,
		Frameless:             false,
		AlwaysOnTop:           true,
		Hidden:                true,
		DisableResize:         false,
		MaximiseButtonState:   application.ButtonHidden,
		FullscreenButtonState: application.ButtonHidden,
		BackgroundColour:      application.NewRGBA(255, 255, 255, 255),
		URL:                   "/",
		Windows: application.WindowsWindow{
			Theme:                             application.Light,
			DisableFramelessWindowDecorations: false,
		},
		Mac: application.MacWindow{
			TitleBar:   application.MacTitleBarDefault,
			Appearance: application.NSAppearanceNameAqua,
			Backdrop:   application.MacBackdropNormal,
		},
	})

	databaseWindow := newDialogWindow(app, "database", "KeePass Database", "database", 480, 390)
	preferencesWindow := newDialogWindow(app, "preferences", "Preferences", "preferences", 440, 410)

	svc.app = app
	svc.window = window
	svc.databaseWindow = databaseWindow
	svc.preferencesWindow = preferencesWindow

	// Replicate HideWindowOnClose: true from Wails v2
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		svc.HideWindow()
		e.Cancel()
	})

	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(e *application.WindowEvent) {
		svc.onWindowReady()
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(e *application.ApplicationEvent) {
		svc.startup(app, window)
	})

	// Initialize System Tray
	status := svc.GetVaultStatus()
	tray.Setup(trayIconBytes, tray.Actions{
		ShortcutHint:  svc.GetActivationShortcut(),
		PinConfigured: status.PinConfigured,
		Unlocked:      status.Unlocked,
		OnShow: func() {
			svc.ShowWindow()
		},
		OnToggle: func() {
			svc.ToggleWindow()
		},
		OnLockUnlock: func() {
			svc.ToggleLockUnlock()
		},
		OnDatabase: func() {
			svc.OpenDatabaseDialog()
		},
		OnPreferences: func() {
			svc.OpenPreferencesDialog()
		},
		OnCheckPerms: func() {
			svc.CheckAccessibilityPermissions(true)
		},
		OnQuit: func() {
			app.Quit()
		},
	})

	// Run the application
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
