import { useState, type RefObject, type SubmitEvent } from 'react';
import { Button, Callout, Icon, InputGroup, Intent } from '@blueprintjs/core';
import { HideWindow, UnlockVault } from '../../bindings/keypass2/app';

interface UnlockViewProps {
  pinInputRef?: RefObject<HTMLInputElement | null>;
  onUnlocked: () => void;
}

export const UnlockView = ({ pinInputRef, onUnlocked }: UnlockViewProps) => {
  const [pin, setPin] = useState('');
  const [showPin, setShowPin] = useState(false);
  const [unlocking, setUnlocking] = useState(false);
  const [unlockError, setUnlockError] = useState<string | null>(null);

  const handleUnlock = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault();
    setUnlocking(true);
    setUnlockError(null);
    try {
      await UnlockVault(pin);
      setPin('');
      onUnlocked();
    } catch (err) {
      setUnlockError(err instanceof Error ? err.message : String(err));
    } finally {
      setUnlocking(false);
    }
  };

  return (
    <div className="palette-list unlock-view">
      <form onSubmit={handleUnlock} className="unlock-form">
        <div className="unlock-header">
          <Icon icon="lock" size={16} color="#106ba3" />
          <span className="unlock-title">Enter PIN to Unlock</span>
        </div>

        {unlockError && (
          <Callout intent={Intent.DANGER} className="unlock-error">
            {unlockError}
          </Callout>
        )}

        <InputGroup
          inputRef={pinInputRef}
          type={showPin ? 'text' : 'password'}
          maxLength={6}
          value={pin}
          onChange={(e) => setPin(e.target.value.slice(0, 6))}
          onKeyDown={(e) => {
            if (e.key === 'Escape') {
              e.preventDefault();
              HideWindow();
            }
          }}
          placeholder="Enter PIN..."
          autoFocus
          rightElement={
            <>
              <Button icon={showPin ? 'eye-off' : 'eye-open'} variant="minimal" onClick={() => setShowPin((v) => !v)} title={showPin ? 'Hide PIN' : 'Show PIN'} />
              <Button intent={Intent.PRIMARY} icon="unlock" type="submit" loading={unlocking} title="Unlock (Enter)" />
            </>
          }
        />
      </form>
    </div>
  );
};

