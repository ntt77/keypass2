import { useState, useMemo, useCallback } from 'react';
import { GetCredentials, AutoFill, AutoFillText, CopyToClipboard } from '../../bindings/keypass2/app';
import { Credential } from '../types';

export function useCredentials() {
  const [credentials, setCredentials] = useState<Credential[]>([]);
  const [query, setQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('All');
  const [selectedIndex, setSelectedIndex] = useState(0);
  const [copiedId, setCopiedId] = useState<string | null>(null);
  const [isFilling, setIsFilling] = useState(false);

  const loadCredentials = useCallback(async () => {
    try {
      const items = await GetCredentials();
      setCredentials(items ?? []);
    } catch (err) {
      console.error('Failed to load credentials:', err);
    }
  }, []);

  const resetOnOpen = useCallback(() => {
    loadCredentials();
    setQuery('');
    setSelectedIndex(0);
    setIsFilling(false);
  }, [loadCredentials]);

  const categories = useMemo(() => {
    const set = new Set<string>();
    set.add('All');
    credentials.forEach(c => {
      if (c.category) set.add(c.category);
    });
    return Array.from(set);
  }, [credentials]);

  const filteredCredentials = useMemo(() => {
    const tokens = query.trim().toLowerCase().split(/\s+/).filter(Boolean);
    return credentials.filter(item => {
      const matchesCategory = selectedCategory === 'All' || item.category === selectedCategory;
      if (!matchesCategory) return false;
      if (tokens.length === 0) return true;

      const haystack = `${item.title} ${item.username} ${item.url} ${item.groupPath || item.category}`.toLowerCase();
      return tokens.every(tok => haystack.includes(tok));
    });
  }, [credentials, query, selectedCategory]);

  const triggerAutoFill = useCallback(
    async (item: Credential) => {
      if (isFilling) return;
      setIsFilling(true);
      try {
        await AutoFill(item.username, item.password);
      } catch (err) {
        console.error('Autofill error:', err);
      } finally {
        setIsFilling(false);
      }
    },
    [isFilling]
  );

  const triggerAutoFillText = useCallback(
    async (value: string) => {
      if (isFilling || !value) return;
      setIsFilling(true);
      try {
        await AutoFillText(value);
      } catch (err) {
        console.error('Autofill error:', err);
      } finally {
        setIsFilling(false);
      }
    },
    [isFilling]
  );

  const handleFillUsername = useCallback(
    (item: Credential) => triggerAutoFillText(item.username),
    [triggerAutoFillText]
  );

  const handleFillPassword = useCallback(
    (item: Credential) => triggerAutoFillText(item.password),
    [triggerAutoFillText]
  );

  const handleFillOTP = useCallback(
    (item: Credential) => {
      if (!item.otp) return Promise.resolve();
      return triggerAutoFillText(item.otp);
    },
    [triggerAutoFillText]
  );

  const handleCopyPassword = useCallback(async (item: Credential, e?: React.MouseEvent) => {
    e?.stopPropagation();
    try {
      await CopyToClipboard(item.password);
      setCopiedId(`${item.id}-pass`);
      setTimeout(() => setCopiedId(null), 1500);
    } catch (err) {
      console.error('Copy error:', err);
    }
  }, []);

  const handleCopyUsername = useCallback(async (item: Credential, e?: React.MouseEvent) => {
    e?.stopPropagation();
    try {
      await CopyToClipboard(item.username);
      setCopiedId(`${item.id}-user`);
      setTimeout(() => setCopiedId(null), 1500);
    } catch (err) {
      console.error('Copy error:', err);
    }
  }, []);

  const handleCopyOTP = useCallback(async (item: Credential, e?: React.MouseEvent) => {
    e?.stopPropagation();
    if (!item.otp) return;
    try {
      await CopyToClipboard(item.otp);
      setCopiedId(`${item.id}-otp`);
      setTimeout(() => setCopiedId(null), 1500);
    } catch (err) {
      console.error('Copy OTP error:', err);
    }
  }, []);

  return {
    credentials,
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
  };
}
