import * as React from "react";
import "../../components.css";
import type { DashboardWidgetProps } from "../../props";

export interface ChartWidgetCardProps extends React.HTMLAttributes<HTMLDivElement>, DashboardWidgetProps { title: string; subtitle?: string; chart?: React.ReactNode; toolbar?: React.ReactNode; loading?: boolean }
export class ChartWidgetCard extends React.Component<ChartWidgetCardProps> {
  public render(): React.ReactNode {
    const { title, subtitle, chart, toolbar, loading, className = "", style, ...rest } = this.props;
    return <div {...rest} className={`uisdk-chart-card uisdk-rtl ${className}`} style={{ ...style, padding: 16 }}><div className="uisdk-section-header"><div><strong>{title}</strong>{subtitle && <small style={{ display: "block", color: "#77848d" }}>{subtitle}</small>}</div>{toolbar}</div>{loading ? <div className="uisdk-skeleton" style={{ height: 180, marginTop: 12 }} /> : chart}</div>;
  }
}
