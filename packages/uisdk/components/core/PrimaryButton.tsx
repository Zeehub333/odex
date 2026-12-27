import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface PrimaryButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement>, CoreProps {
  loading?: boolean;
  icon?: React.ReactNode;
}

export class PrimaryButton extends React.Component<PrimaryButtonProps> {
  public render(): React.ReactNode {
    const { loading, icon, disabled, children, className = "", ...rest } = this.props;
    return <button {...rest} type={rest.type ?? "button"} disabled={disabled || loading} className={`uisdk-primary-button ${className}`}>{icon}{loading ? "..." : children}</button>;
  }
}
