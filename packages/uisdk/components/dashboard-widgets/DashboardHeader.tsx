import * as React from "react";
import "../../components.css";
import type { DashboardWidgetProps } from "../../props";

export interface DashboardHeaderProps extends React.HTMLAttributes<HTMLDivElement>, DashboardWidgetProps { title: string; subtitle?: string; actions?: React.ReactNode }
export class DashboardHeader extends React.Component<DashboardHeaderProps> {
  public render(): React.ReactNode {
    const { title, subtitle, actions, className = "", ...rest } = this.props;
    return <div {...rest} className={`uisdk-dashboard-header uisdk-rtl ${className}`}><div><h1 style={{ margin: 0 }}>{title}</h1>{subtitle && <p style={{ color: "#77848d" }}>{subtitle}</p>}</div>{actions}</div>;
  }
}
