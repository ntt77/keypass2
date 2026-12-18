import { Text, KeyComboTag, Classes } from '@blueprintjs/core';

interface PaletteFooterProps {
  itemCount: number;
}

export const PaletteFooter = ({ itemCount }: PaletteFooterProps) => {
  return (
    <div className="palette-footer">
      <div className="palette-footer-section">
        <Text className={`${Classes.TEXT_MUTED} palette-footer-count`}>{itemCount} items</Text>
      </div>

      <div className="palette-footer-section">
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="enter" />
          <Text className="palette-footer-label palette-footer-label-bold">Fill</Text>
        </span>
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="F1" />
          <Text className={`${Classes.TEXT_MUTED} palette-footer-label`}>User</Text>
        </span>
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="F2" />
          <Text className={`${Classes.TEXT_MUTED} palette-footer-label`}>Pass</Text>
        </span>
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="F3" />
          <Text className={`${Classes.TEXT_MUTED} palette-footer-label`}>OTP</Text>
        </span>
        <span className="palette-footer-shortcut">
          <KeyComboTag combo="shift" />
          <Text className={`${Classes.TEXT_MUTED} palette-footer-label`}>Copy</Text>
        </span>
      </div>
    </div>
  );
};
