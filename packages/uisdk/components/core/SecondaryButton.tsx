import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface SecondaryButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement>, CoreProps {
  icon?: React.ReactNode;
}

export class SecondaryButton extends React.Component<SecondaryButtonProps> {
  public render(): React.ReactNode {
    const { icon, children, className = "", ...rest } = this.props;
    return <button {...rest} type={rest.type ?? "button"} className={`uisdk-secondary-button ${className}`}>{icon}{children}</button>;
  }
}
