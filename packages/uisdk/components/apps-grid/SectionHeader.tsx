import * as React from "react";
import "../../components.css";
import type { AppsGridProps } from "../../props";

export type SectionHeaderProps = Omit<React.HTMLAttributes<HTMLDivElement>, "draggable"> & AppsGridProps & { title: string; icon?: React.ReactNode; count?: number | string; actions?: React.ReactNode };
export class SectionHeader extends React.Component<SectionHeaderProps> {
  public render(): React.ReactNode {
    const { title, icon, count, actions, className = "", ...rest } = this.props;
    return <div {...rest} className={`uisdk-section-header uisdk-rtl ${className}`}><div className="uisdk-brand">{icon}<span>{title}</span>{count !== undefined && <span className="uisdk-count-badge">{count}</span>}</div>{actions}</div>;
  }
}
