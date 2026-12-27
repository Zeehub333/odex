import * as React from "react";
import "../../components.css";
import type { OverlayProps } from "../../props";

export interface TooltipProps extends Omit<React.HTMLAttributes<HTMLSpanElement>, "content">, OverlayProps { content: React.ReactNode; side?: "top" | "bottom" | "start" | "end"; delayMs?: number }
export class Tooltip extends React.Component<TooltipProps> {
  public render(): React.ReactNode {
    const { content, side = "top", delayMs = 300, className = "", children, ...rest } = this.props;
    return <span {...rest} className={`uisdk-tooltip ${className}`} title={typeof content === "string" ? content : undefined} data-side={side} data-delay={delayMs}>{children}</span>;
  }
}
