import * as React from "react";
import "../../components.css";

export interface QuickAccessRowProps extends React.HTMLAttributes<HTMLDivElement> { label?: string }
export class QuickAccessRow extends React.Component<QuickAccessRowProps> {
  public render(): React.ReactNode {
    const { label, className = "", children, ...rest } = this.props;
    return <section {...rest} className={`uisdk-quick-access uisdk-rtl ${className}`} aria-label={label}>{children}</section>;
  }
}
