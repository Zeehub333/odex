import * as React from "react";
import "../../components.css";
import type { DashboardWidgetProps } from "../../props";

export interface KpiCardProps extends React.HTMLAttributes<HTMLElement>, DashboardWidgetProps { accent?: string; toolbar?: React.ReactNode; loading?: boolean }
export class KpiCard extends React.Component<KpiCardProps> {
  public render(): React.ReactNode {
    const { accent = "#0e8f63", toolbar, loading, className = "", children, ...rest } = this.props;
    return <article {...rest} className={`uisdk-kpi-card uisdk-rtl ${className}`}><div className="uisdk-kpi-accent" style={{ background: accent }} /><div style={{ padding: 16 }}>{toolbar}{loading ? <div className="uisdk-skeleton" style={{ height: 44 }} /> : children}</div></article>;
  }
}
