import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface IconButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement>, CoreProps {
  label: string;
  badgeColor?: string;
}

export class IconButton extends React.Component<IconButtonProps> {
  public render(): React.ReactNode {
    const { label, badgeColor, className = "", style, children, ...rest } = this.props;
    return <button {...rest} type={rest.type ?? "button"} aria-label={label} title={label} className={`uisdk-icon-button ${className}`} style={{ ...style, color: badgeColor ?? style?.color }}>{children}</button>;
  }
}
