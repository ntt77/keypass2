import { type MouseEvent, type RefObject, useMemo } from 'react';
import { Menu, MenuItem, EntityTitle, Tag, Intent, NonIdealState, Classes, Icon, Button, Callout, type IconName } from '@blueprintjs/core';
import { Credential } from '../types';

interface CredentialRowProps {
  item: Credential;
  index: number;
  isSelected: boolean;
  copiedId: string | null;
  onSelect: () => void;
  onAutoFill: () => void;
  onFillUsername: () => void;
  onFillPassword: () => void;
  onFillOTP: () => void;
  onCopyUsername: (e: MouseEvent) => void;
  onCopyPassword: (e: MouseEvent) => void;
  onCopyOTP: (e: MouseEvent) => void;
}

const ItemIcon = ({ icon }: { icon: string }) => (
  <span className="credential-icon-box">
    {icon.startsWith('data:') ? (
      <img src={icon} alt="" className="credential-custom-icon" />
    ) : (
      <Icon icon={(icon as IconName) || 'key'} size={16} color="#475569" />
    )}
  </span>
);

const CredentialRow = ({
  item,
  index,
  isSelected,
  copiedId,
  onSelect,
  onAutoFill,
  onFillUsername,
  onFillPassword,
  onFillOTP,
  onCopyUsername,
  onCopyPassword,
  onCopyOTP,
}: CredentialRowProps) => {
  const userCopied = copiedId === `${item.id}-user`;
  const passCopied = copiedId === `${item.id}-pass`;
  const otpCopied = copiedId === `${item.id}-otp`;

  return (
    <MenuItem
      data-index={index}
      active={isSelected}
      className="credential-entry-item"
      onClick={() => {
        onSelect();
        onAutoFill();
      }}
      onMouseEnter={onSelect}
      text={
        <EntityTitle
          title={item.title}
          subtitle={
            <span className="credential-subtitle">
              <span>{item.username}</span>
              {item.url && (
                <>
                  <span className={Classes.TEXT_MUTED}>•</span>
                  <Icon icon="link" size={11} color="#5c7080" />
                  <span>{item.url}</span>
                </>
              )}
              {item.otp && (
                <>
                  <span className={Classes.TEXT_MUTED}>•</span>
                  <Tag minimal round intent={Intent.PRIMARY} className="credential-otp-tag">
                    OTP: {item.otp}
                  </Tag>
                </>
              )}
            </span>
          }
          icon={<ItemIcon icon={item.icon || 'key'} />}
        />
      }
      labelElement={
        <span className="credential-actions" onClick={(e) => e.stopPropagation()}>
          <Button
            type="button"
            size="small"
            variant={userCopied ? 'solid' : 'outlined'}
            intent={userCopied ? Intent.SUCCESS : Intent.NONE}
            text="F1"
            onClick={(e) => {
              e.stopPropagation();
              if (e.shiftKey) onCopyUsername(e);
              else onFillUsername();
            }}
          />
          <Button
            type="button"
            size="small"
            variant={passCopied ? 'solid' : 'outlined'}
            intent={passCopied ? Intent.SUCCESS : Intent.NONE}
            text="F2"
            onClick={(e) => {
              e.stopPropagation();
              if (e.shiftKey) onCopyPassword(e);
              else onFillPassword();
            }}
          />
          <Button
            type="button"
            size="small"
            variant={otpCopied ? 'solid' : 'outlined'}
            intent={otpCopied ? Intent.SUCCESS : Intent.NONE}
            disabled={!item.otp}
            text="F3"
            onClick={(e) => {
              e.stopPropagation();
              if (e.shiftKey) onCopyOTP(e);
              else onFillOTP();
            }}
          />
          <Button
            type="button"
            size="small"
            variant="outlined"
            icon={<Icon icon="key-enter" size={12} />}
            onClick={(e) => {
              e.stopPropagation();
              onAutoFill();
            }}
          />
        </span>
      }
    />
  );
};

interface CredentialListProps {
  items: Credential[];
  selectedIndex: number;
  copiedId: string | null;
  listRef: RefObject<HTMLDivElement | null>;
  vaultConfigured: boolean;
  configError?: string;
  onOpenSettings: () => void;
  onSelectIndex: (index: number) => void;
  onAutoFill: (item: Credential) => void;
  onFillUsername: (item: Credential) => void;
  onFillPassword: (item: Credential) => void;
  onFillOTP: (item: Credential) => void;
  onCopyUsername: (item: Credential, e?: MouseEvent) => void;
  onCopyPassword: (item: Credential, e?: MouseEvent) => void;
  onCopyOTP: (item: Credential, e?: MouseEvent) => void;
}

export const CredentialList = ({
  items,
  selectedIndex,
  copiedId,
  listRef,
  vaultConfigured,
  configError,
  onOpenSettings,
  onSelectIndex,
  onAutoFill,
  onFillUsername,
  onFillPassword,
  onFillOTP,
  onCopyUsername,
  onCopyPassword,
  onCopyOTP,
}: CredentialListProps) => {
  const grouped = useMemo(() => {
    const groups: { path: string; icon: string; entries: { item: Credential; flatIndex: number }[] }[] = [];
    const byPath = new Map<string, { path: string; icon: string; entries: { item: Credential; flatIndex: number }[] }>();
    items.forEach((item, flatIndex) => {
      const path = item.groupPath || item.category || 'Uncategorized';
      let group = byPath.get(path);
      if (!group) {
        group = { path, icon: item.groupIcon || 'folder-open', entries: [] };
        byPath.set(path, group);
        groups.push(group);
      }
      group.entries.push({ item, flatIndex });
    });
    return groups;
  }, [items]);

  return (
    <div ref={listRef} className="palette-list">
      {configError && items.length > 0 && (
        <Callout intent={Intent.WARNING} className="credential-config-callout">
          <div className="credential-config-callout-row">
            <span>{configError}</span>
            <Button size="small" intent={Intent.WARNING} text="KeePass Database" className="credential-config-btn" onClick={onOpenSettings} />
          </div>
        </Callout>
      )}
      {items.length > 0 ? (
        <Menu>
          {grouped.map((group) => (
            <div key={group.path} className="credential-group">
              <div className="credential-group-header">
                <ItemIcon icon={group.icon} />
                <span>{group.path}</span>
              </div>
              <div className="credential-group-items">
                {group.entries.map(({ item, flatIndex }) => (
                  <CredentialRow
                    key={item.id}
                    item={item}
                    index={flatIndex}
                    isSelected={flatIndex === selectedIndex}
                    copiedId={copiedId}
                    onSelect={() => onSelectIndex(flatIndex)}
                    onAutoFill={() => onAutoFill(item)}
                    onFillUsername={() => onFillUsername(item)}
                    onFillPassword={() => onFillPassword(item)}
                    onFillOTP={() => onFillOTP(item)}
                    onCopyUsername={(e) => onCopyUsername(item, e)}
                    onCopyPassword={(e) => onCopyPassword(item, e)}
                    onCopyOTP={(e) => onCopyOTP(item, e)}
                  />
                ))}
              </div>
            </div>
          ))}
        </Menu>
      ) : configError ? (
        <NonIdealState
          icon="warning-sign"
          title="KeePass database unavailable"
          description={configError}
          action={<Button intent={Intent.WARNING} icon="database" text="Open KeePass Database" onClick={onOpenSettings} />}
        />
      ) : !vaultConfigured ? (
        <NonIdealState
          icon="database"
          title="No KeePass database configured"
          description="Open KeePass Database settings to select your .kdbx file."
          action={<Button intent={Intent.PRIMARY} icon="cog" text="Open KeePass Database" onClick={onOpenSettings} />}
        />
      ) : (
        <NonIdealState icon="lock" title="No credentials found" description="Try searching for another service, username, or URL" />
      )}
    </div>
  );
};
