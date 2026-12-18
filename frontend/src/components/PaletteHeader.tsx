import type { RefObject } from 'react';
import { InputGroup, Button, Tag, Icon } from '@blueprintjs/core';

interface PaletteHeaderProps {
  query: string;
  onQueryChange: (value: string) => void;
  inputRef: RefObject<HTMLInputElement | null>;
  shortcutHint: string;
  onReload: () => void;
  isReloading?: boolean;
  disabled?: boolean;
}

export const PaletteHeader = ({
  query,
  onQueryChange,
  inputRef,
  shortcutHint,
  onReload,
  isReloading = false,
  disabled = false,
}: PaletteHeaderProps) => {
  return (
    <div className='palette-search'>
      <div className='palette-search-input-wrap'>
        <InputGroup
          size='large'
          fill
          disabled={disabled}
          inputRef={inputRef}
          leftElement={
            <span className='palette-search-icon'>
              <Icon icon='search' size={16} color='#106ba3' />
            </span>
          }
          rightElement={
            query ? (
              <Button
                variant='minimal'
                size='small'
                icon={<Icon icon='cross' size={14} color='#5c7080' />}
                onClick={() => onQueryChange('')}
                title='Clear search'
              />
            ) : undefined
          }
          placeholder={disabled ? 'Unlock with PIN to search...' : 'Search credentials, usernames, or domains...'}
          value={query}
          onChange={e => onQueryChange(e.target.value)}
          autoFocus={!disabled}
        />
      </div>

      <Tag minimal className='palette-shortcut-tag'>
        {shortcutHint}
      </Tag>

      <Button
        variant='minimal'
        size='small'
        disabled={disabled}
        loading={isReloading}
        icon={<Icon icon='refresh' size={15} color='#5c7080' />}
        onClick={onReload}
        title='Reload Database'
      />
    </div>
  );
};
