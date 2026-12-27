import * as React from "react";
import "../../components.css";
import type { NavigationProps } from "../../props";

export interface NavActionItemProps extends React.ButtonHTMLAttributes<HTMLButtonElement>, NavigationProps { icon?: React.ReactNode; label: string }
export class NavActionItem extends React.Component<NavActionItemProps> {
  public render(): React.ReactNode {
    const { icon, label, active, className = "", ...rest } = this.props;
    return <button {...rest} type={rest.type ?? "button"} className={`uisdk-nav-item ${className}`} aria-current={active ? "page" : undefined}>{icon}<span>{label}</span></button>;
  }
}
