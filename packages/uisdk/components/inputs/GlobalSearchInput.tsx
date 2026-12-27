import * as React from "react";
import "../../components.css";
import type { InputProps } from "../../props";

export type GlobalSearchInputProps = Omit<React.InputHTMLAttributes<HTMLInputElement>, "defaultValue" | "value" | "name"> & InputProps<string> & {
  shortcut?: string;
  onSearch?: (query: string) => void;
  loading?: boolean;
  "data-source"?: "local" | "async";
};

export class GlobalSearchInput extends React.Component<GlobalSearchInputProps> {
  public static defaultProps = { shortcut: "ك" };
  public render(): React.ReactNode {
    const { shortcut, onSearch, loading, className = "", ...rest } = this.props;
    return <div className={`uisdk-global-search uisdk-rtl ${className}`}>
      <input {...rest} className="uisdk-control" onChange={(event) => { rest.onChange?.(event); onSearch?.(event.target.value); }} />
      {loading ? <span className="uisdk-count-badge">...</span> : <kbd>{shortcut}</kbd>}
    </div>;
  }
}
