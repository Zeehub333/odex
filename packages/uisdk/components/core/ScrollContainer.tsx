import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface ScrollContainerProps extends React.HTMLAttributes<HTMLDivElement>, CoreProps {
  maxHeight?: number | string;
  axis?: "vertical" | "horizontal" | "both";
}

export class ScrollContainer extends React.Component<ScrollContainerProps> {
  public render(): React.ReactNode {
    const { maxHeight, axis = "vertical", className = "", style, children, ...rest } = this.props;
    const overflow = axis === "both" ? "auto" : axis === "horizontal" ? "auto hidden" : "hidden auto";
    return <div {...rest} className={`uisdk-scroll ${className}`} style={{ ...style, maxHeight, overflow }}>{children}</div>;
  }
}
