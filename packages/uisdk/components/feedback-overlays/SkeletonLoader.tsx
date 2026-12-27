import * as React from "react";
import "../../components.css";
import type { OverlayProps } from "../../props";

export interface SkeletonLoaderProps extends OverlayProps { width?: number | string; height?: number | string; radius?: number; type?: "card" | "text" | "circle" | "chart"; animated?: boolean; className?: string }
export class SkeletonLoader extends React.Component<SkeletonLoaderProps> {
  public render(): React.ReactNode {
    const { width = "100%", height = 16, radius = 8, type = "text", animated = true, className = "" } = this.props;
    const style: React.CSSProperties = { width: type === "circle" ? height : width, height, borderRadius: type === "circle" ? "50%" : radius };
    return <div aria-hidden="true" className={`uisdk-skeleton ${animated ? "" : "uisdk-skeleton-static"} ${className}`} style={style} />;
  }
}
