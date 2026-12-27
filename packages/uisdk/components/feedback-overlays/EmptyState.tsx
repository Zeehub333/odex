import * as React from "react";
import "../../components.css";
import type { OverlayProps } from "../../props";

export interface EmptyStateProps extends React.HTMLAttributes<HTMLDivElement>, OverlayProps { icon?: React.ReactNode; title: string; description?: string; action?: React.ReactNode }
export class EmptyState extends React.Component<EmptyStateProps> {
  public render(): React.ReactNode {
    const { icon, title, description, action, className = "", ...rest } = this.props;
    return <div {...rest} className={`uisdk-empty-state uisdk-rtl ${className}`}><div>{icon}<h3>{title}</h3>{description && <p>{description}</p>}{action}</div></div>;
  }
}
