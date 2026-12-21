import { Text, KeyComboTag, Classes } from '@blueprintjs/core';

interface PaletteFooterProps {
  itemCount: number;
  version?: string;
}

export const PaletteFooter = ({ itemCount, version }: PaletteFooterProps) => {
  return (
    <div className="palette-footer">
      <div className="palette-footer-section">
        <Text className="palette-footer-count"><strong>{itemCount}</strong> items</Text>
        {version && (
          <Text className={`${Classes.TEXT_MUTED} palette-footer-label`}>· v{version}</Text>
        )}
      </div>

      <div className="palette-footer-section">
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="enter" />
          <Text className="palette-footer-label">
            <strong>Fill</strong>
          </Text>
        </span>
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="F1" />
          <Text className="palette-footer-label">
            <strong>User</strong>
          </Text>
        </span>
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="F2" />
          <Text className="palette-footer-label">
            <strong>Pass</strong>
          </Text>
        </span>
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="F3" />
          <Text className="palette-footer-label">
            <strong>OTP</strong>
          </Text>
        </span>
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="shift" />
          <Text className="palette-footer-label">
            <strong>Copy</strong>
          </Text>
        </span>
      </div>
    </div>
  );
};
