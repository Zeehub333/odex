import * as React from "react";
import "../../components.css";
import type { UISDKDirection } from "../specs";

export interface UnifiedLayoutShellProps extends React.HTMLAttributes<HTMLDivElement> {
  dir?: UISDKDirection;
  headerHeight?: number;
  sidebarWidth?: number;
  sidebarCollapsed?: boolean;
  sidebarCollapsible?: boolean;
  statusBarHeight?: number;
  mobileBreakpoint?: number;
  persistKey?: string;
  header?: React.ReactNode;
  sidebar?: React.ReactNode;
  statusBar?: React.ReactNode;
  children?: React.ReactNode;
}

export class UnifiedLayoutShell extends React.Component<UnifiedLayoutShellProps> {
  public render(): React.ReactNode {
    const {
      dir = "rtl",
      headerHeight = 72,
      sidebarWidth = 280,
      sidebarCollapsed = false,
      sidebarCollapsible = true,
      statusBarHeight = 32,
      mobileBreakpoint = 720,
      persistKey,
      header,
      sidebar,
      statusBar,
      className = "",
      children,
      style,
      ...rest
    } = this.props;
    const cssVars = {
      "--uisdk-layout-header": `${headerHeight}px`,
      "--uisdk-layout-sidebar": `${sidebarCollapsed ? 0 : sidebarWidth}px`,
      "--uisdk-layout-status": `${statusBarHeight}px`,
      "--uisdk-layout-mobile": `${mobileBreakpoint}px`,
      ...(style ?? {}),
    } as React.CSSProperties;
    return (
      <div
        {...rest}
        dir={dir}
        data-persist-key={persistKey}
        data-sidebar-collapsed={sidebarCollapsed ? "true" : "false"}
        className={`uisdk-layout-shell uisdk-rtl ${className}`}
        style={cssVars}
      >
        <header className="uisdk-layout-header">{header}</header>
        {sidebar && sidebarCollapsible !== false ? (
          <aside className="uisdk-layout-sidebar">{sidebar}</aside>
        ) : sidebar ? (
          <aside className="uisdk-layout-sidebar uisdk-layout-sidebar-static">{sidebar}</aside>
        ) : null}
        <main className="uisdk-layout-content">{children}</main>
        {statusBar ? <footer className="uisdk-layout-status">{statusBar}</footer> : null}
      </div>
    );
  }
}
