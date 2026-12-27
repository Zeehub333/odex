import * as React from "react";
import "../../components.css";
import type { DashboardWidgetProps } from "../../props";

export interface KpiUnitLabelProps extends React.HTMLAttributes<HTMLSpanElement>, DashboardWidgetProps { label: string; trend?: number }
export class KpiUnitLabel extends React.Component<KpiUnitLabelProps> {
  public render(): React.ReactNode {
    const { label, trend, className = "", ...rest } = this.props;
    return <span {...rest} className={`uisdk-typography ${className}`} style={{ color: "#77848d" }}>{label}{trend !== undefined && <small style={{ marginInlineStart: 8 }}>{trend > 0 ? "+" : ""}{trend}%</small>}</span>;
  }
}
