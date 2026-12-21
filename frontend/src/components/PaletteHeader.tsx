import type { RefObject } from 'react';
import { InputGroup, Button, Tag, Icon, Classes, Menu, MenuDivider, MenuItem, PopoverNext } from '@blueprintjs/core';
import { LockVault, OpenDatabaseDialog, OpenPreferencesDialog } from '../../bindings/keypass2/app';

interface PaletteHeaderProps {
  query: string;
  onQueryChange: (value: string) => void;
  inputRef: RefObject<HTMLInputElement | null>;
  shortcutHint: string;
  onReload: () => void;
  isReloading?: boolean;
  disabled?: boolean;
  pinConfigured?: boolean;
  unlocked?: boolean;
  onFocusUnlock?: () => void;
}

export const PaletteHeader = ({
  query,
  onQueryChange,
  inputRef,
  shortcutHint,
  onReload,
  isReloading = false,
  disabled = false,
  pinConfigured = false,
  unlocked = false,
  onFocusUnlock,
}: PaletteHeaderProps) => {
  return (
    <div className="palette-search">
      <InputGroup
        size="large"
        fill
        disabled={disabled}
        inputRef={inputRef}
        leftElement={
          <span className="palette-search-icon">
            <Icon icon="search" size={16} color="#106ba3" />
          </span>
        }
        rightElement={
          query ? (
            <Button variant="minimal" size="small" icon={<Icon icon="cross" size={14} color="#5c7080" />} onClick={() => onQueryChange('')} title="Clear search" />
          ) : undefined
        }
        placeholder={disabled ? 'Unlock to search...' : 'Search credentials, usernames, or domains...'}
        value={query}
        onChange={(e) => onQueryChange(e.target.value)}
        autoFocus={!disabled}
      />

      <Tag minimal className={`palette-shortcut-tag ${Classes.TEXT_MUTED}`}>
        {shortcutHint}
      </Tag>

      <Button
        variant="minimal"
        size="small"
        disabled={disabled}
        loading={isReloading}
        icon={<Icon icon="refresh" size={15} color="#5c7080" />}
        onClick={onReload}
        title="Reload Database"
      />

      <PopoverNext
        content={
          <Menu>
            {pinConfigured && (
              <>
                <MenuItem
                  icon={unlocked ? 'lock' : 'unlock'}
                  text={unlocked ? 'Lock' : 'Unlock'}
                  onClick={() => {
                    if (unlocked) {
                      LockVault();
                    } else {
                      onFocusUnlock?.();
                    }
                  }}
                />
                <MenuDivider />
              </>
            )}
            <MenuItem icon="database" text="KeePass Database..." onClick={() => OpenDatabaseDialog()} />
            <MenuItem icon="cog" text="Preferences..." onClick={() => OpenPreferencesDialog()} />
          </Menu>
        }
        placement="bottom-end"
        arrow={false}
      >
        <Button variant="minimal" size="small" icon={<Icon icon="cog" size={15} color="#5c7080" />} title="Settings" />
      </PopoverNext>
    </div>
  );
};
