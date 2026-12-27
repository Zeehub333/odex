import * as React from "react";
import "../../components.css";
import type { DashboardWidgetProps } from "../../props";

export interface SystemFooterProps extends React.HTMLAttributes<HTMLElement>, DashboardWidgetProps { copyright?: string; developer?: string; version?: string }
export class SystemFooter extends React.Component<SystemFooterProps> {
  public render(): React.ReactNode {
    const { copyright, developer, version, className = "", ...rest } = this.props;
    return <footer {...rest} className={`uisdk-footer uisdk-rtl ${className}`}><span>{copyright}</span><span>{developer}</span>{version && <span className="uisdk-status-pill">V{version}</span>}</footer>;
  }
}
