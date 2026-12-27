import * as React from "react";
import "../../components.css";
import type { AppsGridProps } from "../../props";

export type AppsGridComponentProps = Omit<React.HTMLAttributes<HTMLDivElement>, "draggable"> & AppsGridProps & { gap?: number; "data-source"?: "local" | "async" };
export class AppsGrid extends React.Component<AppsGridComponentProps> {
  public render(): React.ReactNode {
    const { columns, gap = 14, className = "", style, children, ...rest } = this.props;
    return <div {...rest} className={`uisdk-apps-grid uisdk-rtl ${className}`} style={{ ...style, gap, gridTemplateColumns: columns ? `repeat(${columns}, minmax(140px, 1fr))` : undefined }}>{children}</div>;
  }
}
