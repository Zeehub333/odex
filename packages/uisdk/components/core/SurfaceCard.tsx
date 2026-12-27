import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface SurfaceCardProps extends React.HTMLAttributes<HTMLDivElement>, CoreProps {
  elevated?: boolean;
  padding?: number | string;
}

export class SurfaceCard extends React.Component<SurfaceCardProps> {
  public static defaultProps = { elevated: true, padding: 16 };
  public render(): React.ReactNode {
    const { elevated, padding, className = "", style, children, ...rest } = this.props;
    return <div {...rest} className={`uisdk-rtl uisdk-surface-card ${className}`} style={{ ...style, padding, boxShadow: elevated ? undefined : "none" }}>{children}</div>;
  }
}
