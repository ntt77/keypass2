import { useState, useEffect, type SubmitEvent } from 'react';
import { FormGroup, InputGroup, Button, Intent, Tag, Section, SectionCard } from '@blueprintjs/core';
import { Events } from '@wailsio/runtime';
import { VaultUpdated } from '../../bindings/events';
import { GetVaultStatus, SaveDatabase, CloseDatabaseDialog, SelectDatabaseFile, SelectKeyFile } from '../../bindings/keypass2/app';
import { DialogShell } from './DialogShell';

export const DatabaseDialog = () => {
  const [unlocked, setUnlocked] = useState(false);
  const [itemCount, setItemCount] = useState(0);

  const [dbPath, setDbPath] = useState('');
  const [keyFilePath, setKeyFilePath] = useState('');
  const [dbPassword, setDbPassword] = useState('');
  const [showDbPassword, setShowDbPassword] = useState(false);

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadStatus = () => {
    GetVaultStatus()
      .then((status) => {
        setUnlocked(status.unlocked);
        setItemCount(status.itemCount);
        if (status.dbPath) setDbPath(status.dbPath);
        if (status.keyFilePath) setKeyFilePath(status.keyFilePath);
        if (status.password) setDbPassword(status.password);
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

  const handleBrowseDB = async () => {
    try {
      const selected = await SelectDatabaseFile();
      if (selected) {
        setDbPath(selected);
        setError(null);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };

  const handleBrowseKeyFile = async () => {
    try {
      const selected = await SelectKeyFile();
      if (selected) {
        setKeyFilePath(selected);
        setError(null);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };

  const handleSave = async (e?: SubmitEvent<HTMLFormElement>) => {
    e?.preventDefault();
    setLoading(true);
    setError(null);
    try {
      await SaveDatabase(dbPath, dbPassword, keyFilePath);
      await CloseDatabaseDialog();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <DialogShell onSubmit={handleSave} onCancel={() => CloseDatabaseDialog()} loading={loading} error={error}>
      <Section
          title="KeePass Database"
          icon="database"
          compact
          rightElement={
            unlocked ? (
              <Tag intent={Intent.SUCCESS} icon="unlock" minimal>
                {itemCount} items
              </Tag>
            ) : undefined
          }
        >
          <SectionCard>
            <FormGroup label="Database File (.kdbx)" labelFor="db-path-input">
              <InputGroup
                id="db-path-input"
                value={dbPath}
                onChange={(e) => setDbPath(e.target.value)}
                placeholder="C:\path\to\passwords.kdbx"
                rightElement={<Button type="button" text="Browse..." variant="minimal" onClick={handleBrowseDB} />}
              />
            </FormGroup>

            <FormGroup label="Master Password" labelFor="master-password-input">
              <InputGroup
                id="master-password-input"
                type={showDbPassword ? 'text' : 'password'}
                value={dbPassword}
                onChange={(e) => setDbPassword(e.target.value)}
                placeholder="Enter KeePass master password"
                rightElement={
                  <Button
                    type="button"
                    icon={showDbPassword ? 'eye-off' : 'eye-open'}
                    variant="minimal"
                    onClick={() => setShowDbPassword((v) => !v)}
                    title={showDbPassword ? 'Hide password' : 'Show password'}
                  />
                }
              />
            </FormGroup>

            <FormGroup label="KeyFile (Optional)" labelFor="keyfile-path-input" className="dialog-form-group-last">
              <InputGroup
                id="keyfile-path-input"
                value={keyFilePath}
                onChange={(e) => setKeyFilePath(e.target.value)}
                placeholder="Optional keyfile path"
                rightElement={
                  <>
                    {keyFilePath && <Button type="button" icon="cross" variant="minimal" onClick={() => setKeyFilePath('')} title="Clear keyfile" />}
                    <Button type="button" text="Browse..." variant="minimal" onClick={handleBrowseKeyFile} />
                  </>
                }
              />
            </FormGroup>
          </SectionCard>
        </Section>
    </DialogShell>
  );
};
