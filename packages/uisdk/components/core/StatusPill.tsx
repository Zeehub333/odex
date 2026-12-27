import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface StatusPillProps extends React.HTMLAttributes<HTMLSpanElement>, CoreProps {
  label: string;
  tone?: "success" | "warning" | "danger" | "neutral";
}

export class StatusPill extends React.Component<StatusPillProps> {
  public render(): React.ReactNode {
    const { label, tone = "success", className = "", ...rest } = this.props;
    const tones = { success: "#edf7f3", warning: "#fff4dc", danger: "#fdeaea", neutral: "#eef2f3" };
    return <span {...rest} className={`uisdk-status-pill ${className}`} style={{ background: tones[tone] }}>{label}</span>;
  }
}
