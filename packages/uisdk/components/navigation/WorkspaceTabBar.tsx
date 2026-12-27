import * as React from "react";
import "../../components.css";
import type { NavigationProps } from "../../props";

export interface WorkspaceTabBarProps extends React.HTMLAttributes<HTMLDivElement>, NavigationProps { tabs?: React.ReactNode; activeId?: string }
export class WorkspaceTabBar extends React.Component<WorkspaceTabBarProps> {
  public render(): React.ReactNode {
    const { tabs, activeId, className = "", children, ...rest } = this.props;
    return <nav {...rest} className={`uisdk-tabs uisdk-rtl ${className}`} aria-label="Workspace tabs" data-active-id={activeId}>{tabs ?? children}</nav>;
  }
}
