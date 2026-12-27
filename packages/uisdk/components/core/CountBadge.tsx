import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface CountBadgeProps extends React.HTMLAttributes<HTMLSpanElement>, CoreProps {
  value: number | string;
  suffix?: string;
}

export class CountBadge extends React.Component<CountBadgeProps> {
  public render(): React.ReactNode {
    const { value, suffix, className = "", ...rest } = this.props;
    return <span {...rest} className={`uisdk-count-badge ${className}`}>{value}{suffix}</span>;
  }
}
