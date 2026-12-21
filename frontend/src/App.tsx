import { useRef, useEffect, useState, useCallback } from 'react';
import { Card, Elevation } from '@blueprintjs/core';
import { Events } from '@wailsio/runtime';
import { VaultUpdated } from '../bindings/events';
import { GetActivationShortcut, GetAppVersion, GetVaultStatus, OpenDatabaseDialog, ReloadVault } from '../bindings/keypass2/app';
import { useCredentials } from './hooks/useCredentials';
import { usePaletteLifecycle } from './hooks/usePaletteLifecycle';
import { usePaletteNavigation } from './hooks/usePaletteNavigation';
import { PaletteHeader } from './components/PaletteHeader';
import { PaletteCategories } from './components/PaletteCategories';
import { CredentialList } from './components/CredentialList';
import { PaletteFooter } from './components/PaletteFooter';
import { UnlockView } from './components/UnlockView';

const App = () => {
  const inputRef = useRef<HTMLInputElement>(null);
  const pinInputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const [shortcutHint, setShortcutHint] = useState('');
  const [appVersion, setAppVersion] = useState('');
  const [isReloading, setIsReloading] = useState(false);
  const [vaultConfigured, setVaultConfigured] = useState(false);
  const [pinConfigured, setPinConfigured] = useState(false);
  const [vaultUnlocked, setVaultUnlocked] = useState(false);
  const [configError, setConfigError] = useState('');

  const {
    query,
    setQuery,
    selectedCategory,
    setSelectedCategory,
    selectedIndex,
    setSelectedIndex,
    copiedId,
    categories,
    filteredCredentials,
    loadCredentials,
    resetOnOpen,
    triggerAutoFill,
    handleFillUsername,
    handleFillPassword,
    handleFillOTP,
    handleCopyPassword,
    handleCopyUsername,
    handleCopyOTP,
  } = useCredentials();

  const refreshVault = useCallback(async () => {
    try {
      const [status, hint, ver] = await Promise.all([GetVaultStatus(), GetActivationShortcut(), GetAppVersion()]);
      setVaultConfigured(status.configured);
      setPinConfigured(status.pinConfigured);
      setVaultUnlocked(status.unlocked);
      setConfigError(status.configError || '');
      if (hint) setShortcutHint(hint);
      if (ver) setAppVersion(ver);
    } catch {
      // ignore
    }
    await loadCredentials();
  }, [loadCredentials]);

  useEffect(() => {
    refreshVault();

    const unsub = Events.On(VaultUpdated, () => {
      refreshVault();
    });
    return () => {
      unsub?.();
    };
  }, [refreshVault]);

  const isLockedConfigured = vaultConfigured && pinConfigured && !vaultUnlocked && !configError;

  usePaletteLifecycle({
    inputRef: isLockedConfigured ? pinInputRef : inputRef,
    onPaletteOpened: () => {
      resetOnOpen();
      refreshVault();
    },
  });

  usePaletteNavigation({
    items: filteredCredentials,
    selectedIndex,
    disabled: isLockedConfigured,
    onSelectIndex: setSelectedIndex,
    onAutoFill: triggerAutoFill,
    onFillUsername: handleFillUsername,
    onFillPassword: handleFillPassword,
    onFillOTP: handleFillOTP,
    onCopyUsername: handleCopyUsername,
    onCopyPassword: handleCopyPassword,
    onCopyOTP: handleCopyOTP,
    listRef,
  });

  const handleReload = async () => {
    if (isReloading) return;
    setIsReloading(true);
    try {
      await ReloadVault();
      await refreshVault();
    } catch (err) {
      console.error('Failed to reload vault:', err);
    } finally {
      setIsReloading(false);
    }
  };

  return (
    <div className="palette-root">
      <Card elevation={Elevation.FOUR} className="palette-card">
        <PaletteHeader
          query={query}
          onQueryChange={setQuery}
          inputRef={inputRef}
          shortcutHint={shortcutHint}
          onReload={handleReload}
          isReloading={isReloading}
          disabled={isLockedConfigured}
          pinConfigured={pinConfigured}
          unlocked={vaultUnlocked}
          onFocusUnlock={() => setTimeout(() => pinInputRef.current?.focus(), 50)}
        />

        {isLockedConfigured ? (
          <UnlockView
            pinInputRef={pinInputRef}
            onUnlocked={() => {
              refreshVault();
              setTimeout(() => inputRef.current?.focus(), 50);
            }}
          />
        ) : (
          <>
            <PaletteCategories categories={categories} selectedCategory={selectedCategory} onSelectCategory={setSelectedCategory} />
            <CredentialList
              items={filteredCredentials}
              selectedIndex={selectedIndex}
              copiedId={copiedId}
              listRef={listRef}
              vaultConfigured={vaultConfigured}
              configError={configError}
              onOpenSettings={() => OpenDatabaseDialog()}
              onSelectIndex={setSelectedIndex}
              onAutoFill={triggerAutoFill}
              onFillUsername={handleFillUsername}
              onFillPassword={handleFillPassword}
              onFillOTP={handleFillOTP}
              onCopyUsername={handleCopyUsername}
              onCopyPassword={handleCopyPassword}
              onCopyOTP={handleCopyOTP}
            />
          </>
        )}

        <PaletteFooter itemCount={filteredCredentials.length} version={appVersion} />
      </Card>
    </div>
  );
};

export default App;
