import * as React from "react";
import "../../components.css";
import type { CoreProps } from "../../props";

export interface DividerProps extends React.HTMLAttributes<HTMLHRElement>, CoreProps {
  orientation?: "horizontal" | "vertical";
}

export class Divider extends React.Component<DividerProps> {
  public render(): React.ReactNode {
    const { orientation = "horizontal", className = "", style, ...rest } = this.props;
    return orientation === "horizontal"
      ? <hr {...rest} className={`uisdk-divider ${className}`} style={style} />
      : <span {...rest} aria-hidden="true" className={`uisdk-divider ${className}`} style={{ ...style, display: "inline-block", borderInlineStart: "1px solid #e4eaec", borderTop: 0, height: "1em", margin: "0 8px" }} />;
  }
}
