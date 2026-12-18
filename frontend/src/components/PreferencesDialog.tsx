import { useState, useEffect, useRef, type SubmitEvent, type KeyboardEvent as ReactKeyboardEvent } from 'react';
import { FormGroup, InputGroup, Button, Intent, Section, SectionCard } from '@blueprintjs/core';
import { Events } from '@wailsio/runtime';
import { VaultUpdated } from '../../bindings/events';
import { GetVaultStatus, SavePreferences, RemovePIN, ClosePreferencesDialog } from '../../bindings/keypass2/app';
import { DialogShell } from './DialogShell';

const isMacOS = typeof navigator !== 'undefined' && ((navigator as any).userAgentData?.platform === 'macOS' || /Macintosh|Mac OS X/i.test(navigator.userAgent));

const DEFAULT_SHORTCUT = isMacOS ? 'Cmd+Shift+Space' : 'Ctrl+Shift+Space';

function extractMainKeyName(e: ReactKeyboardEvent<HTMLInputElement>): string | null {
  if (e.code === 'Space' || e.key === ' ') return 'Space';
  if (e.code === 'Enter') return 'Enter';
  if (e.code === 'Tab') return 'Tab';
  if (/^Key([A-Z])$/.test(e.code)) return e.code.slice(3);
  if (/^Digit([0-9])$/.test(e.code)) return e.code.slice(5);
  if (/^F([1-9]|1[0-2])$/.test(e.key)) return e.key.toUpperCase();
  return null;
}

export const PreferencesDialog = () => {
  const [pinConfigured, setPinConfigured] = useState(false);
  const [unlocked, setUnlocked] = useState(false);

  const [currentPin, setCurrentPin] = useState('');
  const [newPin, setNewPin] = useState('');
  const [showCurrentPin, setShowCurrentPin] = useState(false);
  const [showNewPin, setShowNewPin] = useState(false);

  const [activationShortcut, setActivationShortcut] = useState(DEFAULT_SHORTCUT);
  const shortcutFocusedRef = useRef(false);
  const [shortcutFocused, setShortcutFocused] = useState(false);

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadStatus = () => {
    GetVaultStatus()
      .then((status) => {
        setPinConfigured(status.pinConfigured);
        setUnlocked(status.unlocked);
        if (status.activationShortcut) setActivationShortcut(status.activationShortcut);
      })
      .catch(() => {});
  };

  useEffect(() => {
    loadStatus();
    const unsub = Events.On(VaultUpdated, loadStatus);
    return () => {
      unsub?.();
    };
  }, []);

  const handleShortcutKeyDown = (e: ReactKeyboardEvent<HTMLInputElement>) => {
    e.preventDefault();
    e.stopPropagation();

    if (e.key === 'Escape') {
      e.currentTarget.blur();
      return;
    }

    if (['Control', 'Shift', 'Alt', 'Meta'].includes(e.key)) {
      return;
    }

    const mods: string[] = [];
    if (e.ctrlKey) mods.push('Ctrl');
    if (e.metaKey) mods.push(isMacOS ? 'Cmd' : 'Win');
    if (e.altKey) mods.push('Alt');
    if (e.shiftKey) mods.push('Shift');

    const mainKey = extractMainKeyName(e);
    if (mods.length === 0 || !mainKey) {
      return;
    }

    setActivationShortcut([...mods, mainKey].join('+'));
    setError(null);
  };

  const handleSave = async (e?: SubmitEvent<HTMLFormElement>) => {
    e?.preventDefault();
    setLoading(true);
    setError(null);
    try {
      await SavePreferences(currentPin, newPin, activationShortcut);
      setCurrentPin('');
      setNewPin('');
      await ClosePreferencesDialog();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  };

  const handleRemovePIN = async () => {
    setLoading(true);
    setError(null);
    try {
      await RemovePIN(currentPin);
      setCurrentPin('');
      setNewPin('');
      await ClosePreferencesDialog();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <DialogShell
      onSubmit={handleSave}
      onCancel={() => ClosePreferencesDialog()}
      loading={loading}
      error={error}
      canCloseOnEscape={() => !shortcutFocusedRef.current}
    >
      <Section
        title="App PIN"
        icon="lock"
        compact
        rightElement={
          pinConfigured ? (
            <Button
              type="button"
              text="Remove PIN"
              intent={Intent.DANGER}
              variant="minimal"
              size="small"
              disabled={loading}
              onClick={handleRemovePIN}
            />
          ) : undefined
        }
      >
        <SectionCard>
          {pinConfigured && !unlocked && (
            <FormGroup label="Current PIN" labelFor="current-pin-input">
              <InputGroup
                id="current-pin-input"
                type={showCurrentPin ? 'text' : 'password'}
                maxLength={6}
                value={currentPin}
                onChange={(e) => setCurrentPin(e.target.value.slice(0, 6))}
                placeholder="Current 4-6 char PIN"
                rightElement={
                  <Button
                    type="button"
                    icon={showCurrentPin ? 'eye-off' : 'eye-open'}
                    variant="minimal"
                    onClick={() => setShowCurrentPin((v) => !v)}
                    title={showCurrentPin ? 'Hide PIN' : 'Show PIN'}
                  />
                }
              />
            </FormGroup>
          )}

          <FormGroup
            label="New PIN"
            labelFor="new-pin-input"
            helperText={pinConfigured ? 'Leave blank to keep your current PIN' : 'Optional (4-6 chars). Without a PIN, the vault opens automatically.'}
            className="dialog-form-group-last"
          >
            <InputGroup
              id="new-pin-input"
              type={showNewPin ? 'text' : 'password'}
              maxLength={6}
              value={newPin}
              onChange={(e) => setNewPin(e.target.value.slice(0, 6))}
              placeholder="4-6 characters"
              rightElement={
                <Button
                  type="button"
                  icon={showNewPin ? 'eye-off' : 'eye-open'}
                  variant="minimal"
                  onClick={() => setShowNewPin((v) => !v)}
                  title={showNewPin ? 'Hide PIN' : 'Show PIN'}
                />
              }
            />
          </FormGroup>
        </SectionCard>
      </Section>

      <Section title="Shortcut" icon="key-command" compact>
        <SectionCard>
          <FormGroup
            label="Activation Hotkey"
            labelFor="shortcut-recorder-input"
            helperText={shortcutFocused ? 'Press key' : 'Focus and press new shortcut'}
            className="dialog-form-group-last"
          >
            <InputGroup
              id="shortcut-recorder-input"
              readOnly
              value={activationShortcut}
              onFocus={() => {
                shortcutFocusedRef.current = true;
                setShortcutFocused(true);
              }}
              onBlur={() => {
                shortcutFocusedRef.current = false;
                setShortcutFocused(false);
              }}
              onKeyDown={handleShortcutKeyDown}
              rightElement={<Button type="button" icon="reset" variant="minimal" title={`Reset to ${DEFAULT_SHORTCUT}`} onClick={() => setActivationShortcut(DEFAULT_SHORTCUT)} />}
            />
          </FormGroup>
        </SectionCard>
      </Section>
    </DialogShell>
  );
};
