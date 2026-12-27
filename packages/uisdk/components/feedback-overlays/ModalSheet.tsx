import * as React from "react";
import "../../components.css";
import type { OverlayProps } from "../../props";

export interface ModalSheetProps extends OverlayProps { open: boolean; title?: string; footer?: React.ReactNode; onClose?: () => void; closeOnOverlay?: boolean }
export class ModalSheet extends React.Component<ModalSheetProps> {
  public render(): React.ReactNode {
    const { open, title, children, footer, onClose, closeOnOverlay = true } = this.props;
    if (!open) return null;
    return <div className="uisdk-overlay uisdk-rtl" onMouseDown={(event) => { if (closeOnOverlay && event.target === event.currentTarget) onClose?.(); }}><div className="uisdk-modal" role="dialog" aria-modal="true">
      <div className="uisdk-section-header" style={{ padding: 16, borderBottom: "1px solid #e4eaec" }}><strong>{title}</strong><button type="button" className="uisdk-icon-button" aria-label="إغلاق" onClick={onClose}>×</button></div>
      <div style={{ padding: 16 }}>{children}</div>{footer && <div style={{ padding: 16, borderTop: "1px solid #e4eaec" }}>{footer}</div>}
    </div></div>;
  }
}
