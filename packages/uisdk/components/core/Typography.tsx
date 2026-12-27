import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface TypographyProps extends React.HTMLAttributes<HTMLElement>, CoreProps {
  variant?: "title" | "subtitle" | "body" | "caption" | "number";
  as?: "h1" | "h2" | "h3" | "p" | "span" | "div";
}

export class Typography extends React.Component<TypographyProps> {
  public render(): React.ReactNode {
    const { variant = "body", as = "span", className = "", style, children, ...rest } = this.props;
    const sizes = { title: 24, subtitle: 16, body: 14, caption: 12, number: 34 };
    const Tag = as;
    return <Tag {...rest} className={`uisdk-typography ${className}`} style={{ ...style, fontSize: sizes[variant], fontWeight: variant === "title" || variant === "number" ? 800 : undefined }}>{children}</Tag>;
  }
}
