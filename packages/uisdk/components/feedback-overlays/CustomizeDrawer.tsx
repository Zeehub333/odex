import * as React from "react";
import "../../components.css";
import type { OverlayProps } from "../../props";

export interface CustomizeDrawerProps extends OverlayProps { open: boolean; title?: string; onClose?: () => void; width?: number | string }
export class CustomizeDrawer extends React.Component<CustomizeDrawerProps> {
  public render(): React.ReactNode {
    const { open, title = "تخصيص", children, onClose, width } = this.props;
    if (!open) return null;
    return <div className="uisdk-drawer uisdk-rtl" style={width ? { width } : undefined} role="dialog" aria-modal="true">
      <div className="uisdk-section-header" style={{ padding: 16, borderBottom: "1px solid #e4eaec" }}><strong>{title}</strong><button type="button" className="uisdk-icon-button" aria-label="إغلاق" onClick={onClose}>×</button></div>
      <div style={{ padding: 16 }}>{children}</div>
    </div>;
  }
}
