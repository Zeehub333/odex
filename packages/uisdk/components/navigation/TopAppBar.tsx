import * as React from "react";
import "../../components.css";
import type { NavigationProps } from "../../props";

export interface TopAppBarProps extends React.HTMLAttributes<HTMLElement>, NavigationProps { brand?: React.ReactNode; actions?: React.ReactNode }
export class TopAppBar extends React.Component<TopAppBarProps> {
  public render(): React.ReactNode {
    const { brand, actions, className = "", children, ...rest } = this.props;
    return <header {...rest} className={`uisdk-top-app-bar uisdk-rtl ${className}`}><div className="uisdk-brand">{brand}</div><div>{actions ?? children}</div></header>;
  }
}
