import * as React from "react";
import "../../components.css";
import type { DashboardWidgetProps } from "../../props";

export interface WidgetToolbarProps extends DashboardWidgetProps { onEdit?: () => void; onDelete?: () => void; onExpand?: () => void; expandable?: boolean }
export class WidgetToolbar extends React.Component<WidgetToolbarProps> {
  public render(): React.ReactNode {
    const { onEdit, onDelete, onExpand, expandable = true } = this.props;
    return <div style={{ display: "flex", justifyContent: "flex-end", gap: 4 }}>
      {onEdit && <button type="button" className="uisdk-icon-button" aria-label="تعديل" onClick={onEdit}>✎</button>}
      {expandable && onExpand && <button type="button" className="uisdk-icon-button" aria-label="توسيع" onClick={onExpand}>↗</button>}
      {onDelete && <button type="button" className="uisdk-icon-button" aria-label="حذف" onClick={onDelete}>🗑</button>}
    </div>;
  }
}
