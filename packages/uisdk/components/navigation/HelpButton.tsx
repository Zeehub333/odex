import * as React from "react";
import "../../components.css";

export interface HelpButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> { label?: string }
export class HelpButton extends React.Component<HelpButtonProps> {
  public render(): React.ReactNode {
    const { label = "مساعدة", className = "", ...rest } = this.props;
    return <button {...rest} type={rest.type ?? "button"} aria-label={label} title={label} className={`uisdk-icon-button ${className}`}>?</button>;
  }
}
