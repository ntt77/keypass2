package tray

import (
	"runtime"
	"sync"

	"github.com/energye/systray"
)

// Actions defines callback handlers for tray menu interactions
type Actions struct {
	ShortcutHint  string
	PinConfigured bool
	Unlocked      bool
	OnShow        func()
	OnToggle      func()
	OnLockUnlock  func()
	OnDatabase    func()
	OnPreferences func()
	OnCheckPerms  func()
	OnQuit        func()
}

var (
	mu                sync.Mutex
	mLockUnlock       *systray.MenuItem
	lastPinConfigured bool
	lastUnlocked      bool
)

func applyLockStateLocked(pinConfigured, unlocked bool) {
	if mLockUnlock == nil {
		return
	}
	if !pinConfigured {
		mLockUnlock.Hide()
		return
	}
	if unlocked {
		mLockUnlock.SetTitle("Lock")
	} else {
		mLockUnlock.SetTitle("Unlock...")
	}
	mLockUnlock.Show()
}

// Setup initializes the system tray icon and menu items in a background goroutine
func Setup(icon []byte, actions Actions) {
	mu.Lock()
	lastPinConfigured = actions.PinConfigured
	lastUnlocked = actions.Unlocked
	mu.Unlock()

	go func() {
		systray.Run(func() {
			if len(icon) > 0 {
				systray.SetIcon(icon)
			}

			// Configure platform-specific tray behaviors (title, tooltip, click handlers)
			configurePlatformTray(actions)

			mToggle := systray.AddMenuItem("Open", "")
			mToggle.Click(func() {
				if actions.OnToggle != nil {
					actions.OnToggle()
				}
			})

			lockItem := systray.AddMenuItem("Lock", "")
			lockItem.Click(func() {
				if actions.OnLockUnlock != nil {
					actions.OnLockUnlock()
				}
			})
			mu.Lock()
			mLockUnlock = lockItem
			applyLockStateLocked(lastPinConfigured, lastUnlocked)
			mu.Unlock()

			systray.AddSeparator()

			mDatabase := systray.AddMenuItem("KeePass Database...", "")
			mDatabase.Click(func() {
				if actions.OnDatabase != nil {
					actions.OnDatabase()
				}
			})

			mPreferences := systray.AddMenuItem("Preferences...", "")
			mPreferences.Click(func() {
				if actions.OnPreferences != nil {
					actions.OnPreferences()
				}
			})

			if runtime.GOOS == "darwin" && actions.OnCheckPerms != nil {
				systray.AddSeparator()
				mCheckPerms := systray.AddMenuItem("Check Permissions", "")
				mCheckPerms.Click(func() {
					actions.OnCheckPerms()
				})
			}

			systray.AddSeparator()
			mQuit := systray.AddMenuItem("Quit", "")
			mQuit.Click(func() {
				systray.Quit()
				if actions.OnQuit != nil {
					actions.OnQuit()
				}
			})
		}, func() {})
	}()
}

// UpdateTooltip updates the system tray tooltip text dynamically
func UpdateTooltip(shortcutHint string) {
	setPlatformTooltip(shortcutHint)
}

// UpdateLockState shows/hides and updates the Lock/Unlock tray menu item based on PIN & lock state
func UpdateLockState(pinConfigured, unlocked bool) {
	mu.Lock()
	defer mu.Unlock()
	lastPinConfigured = pinConfigured
	lastUnlocked = unlocked
	applyLockStateLocked(pinConfigured, unlocked)
}
