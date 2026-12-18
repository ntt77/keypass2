import { useEffect, type ReactNode, type SubmitEvent } from 'react';
import { Button, Callout, Intent } from '@blueprintjs/core';

interface DialogShellProps {
  onSubmit: (e: SubmitEvent<HTMLFormElement>) => void;
  onCancel: () => void;
  loading: boolean;
  error: string | null;
  canCloseOnEscape?: () => boolean;
  children: ReactNode;
}

export const DialogShell = ({
  onSubmit,
  onCancel,
  loading,
  error,
  canCloseOnEscape,
  children,
}: DialogShellProps) => {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && (!canCloseOnEscape || canCloseOnEscape())) {
        e.preventDefault();
        onCancel();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [onCancel, canCloseOnEscape]);

  return (
    <form onSubmit={onSubmit} className="dialog-shell">
      <div className="dialog-body">
        {error && <Callout intent={Intent.DANGER}>{error}</Callout>}
        {children}
      </div>

      <div className="palette-footer dialog-footer">
        <Button text="Cancel" variant="minimal" onClick={onCancel} />
        <Button text="Save" intent={Intent.PRIMARY} type="submit" loading={loading} />
      </div>
    </form>
  );
};
