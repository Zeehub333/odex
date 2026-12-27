import * as React from "react";
import "../../components.css";
import type { DashboardWidgetProps } from "../../props";

export interface DashboardGridProps extends React.HTMLAttributes<HTMLDivElement>, DashboardWidgetProps { columns?: number; gap?: number }
export class DashboardGrid extends React.Component<DashboardGridProps> {
  public render(): React.ReactNode {
    const { columns, gap = 14, className = "", style, children, ...rest } = this.props;
    return <div {...rest} className={`uisdk-dashboard-grid uisdk-rtl ${className}`} style={{ ...style, gap, gridTemplateColumns: columns ? `repeat(${columns}, minmax(220px, 1fr))` : undefined }}>{children}</div>;
  }
}
