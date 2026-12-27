import * as React from "react";
import "../../components.css";
import type { OverlayProps } from "../../props";

export interface ConfirmDialogProps extends OverlayProps { open: boolean; title: string; message?: string; confirmLabel?: string; cancelLabel?: string; destructive?: boolean; onConfirm?: () => void; onCancel?: () => void; }
export class ConfirmDialog extends React.Component<ConfirmDialogProps> {
  public render(): React.ReactNode {
    const { open, title, message, confirmLabel = "تأكيد", cancelLabel = "إلغاء", destructive, onConfirm, onCancel } = this.props;
    if (!open) return null;
    return <div className="uisdk-overlay uisdk-rtl" role="presentation"><div role="dialog" aria-modal="true" aria-labelledby="confirm-title" className="uisdk-modal" style={{ padding: 20 }}>
      <h3 id="confirm-title">{title}</h3>{message && <p>{message}</p>}<div style={{ display: "flex", justifyContent: "flex-end", gap: 8 }}>
      <button type="button" className="uisdk-secondary-button" onClick={onCancel}>{cancelLabel}</button>
      <button type="button" className="uisdk-primary-button" style={destructive ? { background: "#c03b3b" } : undefined} onClick={onConfirm}>{confirmLabel}</button></div>
    </div></div>;
  }
}
