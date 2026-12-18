import { useEffect, RefObject } from 'react';
import { Events } from '@wailsio/runtime';
import { PaletteOpened } from '../../bindings/events';

interface UsePaletteLifecycleOptions {
  inputRef: RefObject<HTMLInputElement | null>;
  onPaletteOpened: () => void;
}

export function usePaletteLifecycle({ inputRef, onPaletteOpened }: UsePaletteLifecycleOptions) {
  useEffect(() => {
    const handleFocus = () => {
      setTimeout(() => {
        if (inputRef.current) {
          inputRef.current.focus();
        }
      }, 50);
    };

    window.addEventListener('focus', handleFocus);

    const unsubscribe = Events.On(PaletteOpened, () => {
      onPaletteOpened();
      setTimeout(() => {
        if (inputRef.current) {
          inputRef.current.focus();
          inputRef.current.select();
        }
        handleFocus();
      }, 100);
    });

    return () => {
      window.removeEventListener('focus', handleFocus);
      if (unsubscribe) unsubscribe();
    };
  }, [inputRef, onPaletteOpened]);
}
