import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface IconBadgeProps extends Omit<React.HTMLAttributes<HTMLDivElement>, "size">, Omit<CoreProps, "size"> {
  icon: React.ReactNode;
  color?: string;
  size?: number;
}

export class IconBadge extends React.Component<IconBadgeProps> {
  public static defaultProps = { color: "#2774ae", size: 52 };
  public render(): React.ReactNode {
    const { icon, color, size, className = "", style, ...rest } = this.props;
    return <div {...rest} className={`uisdk-icon-badge ${className}`} style={{ ...style, background: color, width: size, height: size }}>{icon}</div>;
  }
}
