import * as React from "react";
import "../../components.css";
import type { InputProps } from "../../props";

export type FilterToolbarProps = Omit<React.HTMLAttributes<HTMLDivElement>, "defaultValue" | "value"> & Omit<InputProps<unknown>, "defaultValue" | "value"> & {
  sticky?: boolean;
  align?: "start" | "center" | "end";
  "data-source"?: "local" | "async";
};

export class FilterToolbar extends React.Component<FilterToolbarProps> {
  public render(): React.ReactNode {
    const { sticky, align = "start", className = "", style, children, ...rest } = this.props;
    return <div {...rest} className={`uisdk-filter-toolbar uisdk-rtl ${className}`} style={{ ...style, position: sticky ? "sticky" : undefined, top: sticky ? 0 : undefined, justifyContent: align }}>{children}</div>;
  }
}
