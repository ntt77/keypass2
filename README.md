<p align="center">
  <img src="build/appicon.png" alt="KeyPass2 Logo" width="88" />
</p>

<h1 align="center">KeyPass2</h1>

<p align="center">
  A lightweight, cross-platform, keyboard-driven password autofill popup for KeePass 2.x databases — built with <strong>Wails</strong>.<br />
  <em>An open-source take on the classic, paid DobySoft KeyPass — summon it over any app instead of switching windows to copy.</em>
</p>

<p align="center">
  <img src="docs/screenshot.png" alt="KeyPass2 Screenshot" />
</p>

---

## Features

- **Works with KeePass 2.x** — Opens your vault using your Master Password and optional KeyFile, including linked field references.
- **Optional App PIN** — Lock quick access with a PIN, or leave it unset to unlock automatically on startup.
- **Portable-friendly** — Keeps your settings right next to the app so you can carry it anywhere.
- **Live 2FA codes (TOTP)** — Automatically generates one-time codes for entries configured with KeePass OTP.
- **Instant Auto-Fill** — Fills your username and password directly into the app you're using without leaving them in your clipboard.
- **Keyboard-first search** — Summon it from anywhere with a shortcut, search by name, username, website, or folder, and navigate without touching the mouse.
- **Runs in the system tray** — Stays quietly in the background with quick Lock/Unlock and settings access.
- **100% offline & private** — No cloud sync, no accounts, and no telemetry.

---

## Shortcuts

| Action                                   | Shortcut key                                                                                                      |
| :--------------------------------------- | :---------------------------------------------------------------------------------------------------------------- |
| Activation key _(default, customizable)_ | <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>Space</kbd> (macOS: <kbd>⌘</kbd> + <kbd>Shift</kbd> + <kbd>Space</kbd>) |
| Navigate Items                           | <kbd>↑</kbd> / <kbd>↓</kbd>                                                                                       |
| Auto-Fill (`Username → Tab → Password`)  | <kbd>Enter</kbd>                                                                                                  |
| Fill Username                            | <kbd>F1</kbd>                                                                                                     |
| Fill Password                            | <kbd>F2</kbd>                                                                                                     |
| Fill OTP                                 | <kbd>F3</kbd>                                                                                                     |
| Copy Username                            | <kbd>Shift</kbd> + <kbd>F1</kbd>                                                                                  |
| Copy Password                            | <kbd>Shift</kbd> + <kbd>F2</kbd>                                                                                  |
| Copy OTP                                 | <kbd>Shift</kbd> + <kbd>F3</kbd>                                                                                  |
| Dismiss / Hide                           | <kbd>Esc</kbd>                                                                                                    |

---

## Development & Build

Requires [Wails v3 CLI](https://v3.wails.io/):

```bash
# Install Wails v3 CLI (first time only)
go install github.com/wailsapp/wails/v3/cmd/wails3@latest

# Run in live development mode
wails3 dev

# Build production binary (outputs to bin/keypass2.exe on Windows)
wails3 build

# Clean build artifacts and generated bindings
wails3 task clean
```

---

## Project Structure

<dl>
  <dt><strong>main.go</strong></dt>
  <dd>Wails v3 application entry point, main palette window, KeePass Database &amp; Preferences windows, single-instance lock, and system tray setup.</dd>

  <dt><strong>app.go</strong></dt>
  <dd>Bound Wails service exposing window visibility, autofill, clipboard, file picker dialogs, and vault lock/unlock/reload APIs.</dd>

  <dt><strong>internal/vault/</strong></dt>
  <dd>KeePass <code>.kdbx</code> decoder, <code>{REF:...}</code> resolver, KeePass <code>TimeOtp-*</code> TOTP generator, and portable-first <code>settings.xml</code> storage (bcrypt-hashed <code>AppPIN</code>, AES-256-GCM obfuscated <code>DBPassword</code>).</dd>

  <dt><strong>internal/system/</strong></dt>
  <dd>Cross-platform <code>SystemTracker</code> for active window capture/restore, Paste-mode autofill, global hotkeys, and monitor positioning.</dd>

  <dt><strong>internal/tray/</strong></dt>
  <dd>System tray icon and menu actions (Open, Lock/Unlock when PIN is set, KeePass Database, Preferences, Check Accessibility on macOS, Quit).</dd>

  <dt><strong>frontend/src/</strong></dt>
  <dd>React + TypeScript + Blueprint.js UI with Palette search/list, inline PIN unlock, KeePass Database dialog, and Preferences dialog.</dd>

  <dt><strong>Taskfile.yml &amp; build/</strong></dt>
  <dd>Wails v3 build tasks, app icons, and platform packaging assets.</dd>
</dl>

---

## Permissions (macOS)

On macOS, global hotkey registration and simulating paste/Tab keystrokes into other applications require Accessibility permissions. When prompted, allow **KeyPass2** under **System Settings → Privacy & Security → Accessibility**.

---

## Author

- **Nhan Tran**

## License

This project is licensed under the [BSD 3-Clause License](LICENSE).
