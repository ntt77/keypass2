import { useEffect, RefObject } from 'react';
import { HideWindow } from '../../bindings/keypass2/app';
import { Credential } from '../types';

interface UsePaletteNavigationOptions {
  items: Credential[];
  selectedIndex: number;
  disabled?: boolean;
  onSelectIndex: (index: number | ((prev: number) => number)) => void;
  onAutoFill: (item: Credential) => void;
  onFillUsername: (item: Credential) => void;
  onFillPassword: (item: Credential) => void;
  onFillOTP: (item: Credential) => void;
  onCopyUsername: (item: Credential) => void;
  onCopyPassword: (item: Credential) => void;
  onCopyOTP: (item: Credential) => void;
  listRef: RefObject<HTMLDivElement | null>;
}

export function usePaletteNavigation({
  items,
  selectedIndex,
  disabled = false,
  onSelectIndex,
  onAutoFill,
  onFillUsername,
  onFillPassword,
  onFillOTP,
  onCopyUsername,
  onCopyPassword,
  onCopyOTP,
  listRef,
}: UsePaletteNavigationOptions) {
  // Reset selectedIndex to 0 when items list changes
  useEffect(() => {
    onSelectIndex(0);
  }, [items.length]);

  // Scroll active element into view
  useEffect(() => {
    if (listRef.current) {
      const activeEl = listRef.current.querySelector(`[data-index="${selectedIndex}"]`) as HTMLElement | null;
      if (activeEl) {
        activeEl.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
      }
    }
  }, [selectedIndex, listRef]);

  // Global keyboard navigation
  useEffect(() => {
    if (disabled) return;
    const handleKeyDown = (e: KeyboardEvent) => {
      const currentItem = items[selectedIndex];

      // Escape -> Close
      if (e.key === 'Escape') {
        e.preventDefault();
        HideWindow();
        return;
      }

      // F1 / F2 / F3 -> fill field & hide; Shift+F1 / Shift+F2 / Shift+F3 -> copy field without hiding
      if (!e.altKey && !e.ctrlKey && !e.metaKey && currentItem) {
        if (e.key === 'F1') {
          e.preventDefault();
          if (e.shiftKey) onCopyUsername(currentItem);
          else onFillUsername(currentItem);
          return;
        }
        if (e.key === 'F2') {
          e.preventDefault();
          if (e.shiftKey) onCopyPassword(currentItem);
          else onFillPassword(currentItem);
          return;
        }
        if (e.key === 'F3') {
          e.preventDefault();
          if (e.shiftKey) onCopyOTP(currentItem);
          else onFillOTP(currentItem);
          return;
        }
      }

      // Arrow Down -> next item
      if (e.key === 'ArrowDown') {
        e.preventDefault();
        onSelectIndex(prev => (typeof prev === 'number' && prev < items.length - 1 ? prev + 1 : prev));
        return;
      }

      // Arrow Up -> previous item
      if (e.key === 'ArrowUp') {
        e.preventDefault();
        onSelectIndex(prev => (typeof prev === 'number' && prev > 0 ? prev - 1 : 0));
        return;
      }

      // Enter -> Auto-fill selected item
      if (e.key === 'Enter') {
        e.preventDefault();
        if (currentItem) {
          onAutoFill(currentItem);
        }
        return;
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [
    disabled,
    items,
    selectedIndex,
    onSelectIndex,
    onAutoFill,
    onCopyUsername,
    onCopyPassword,
    onCopyOTP,
  ]);
}
