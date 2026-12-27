import * as React from "react";
import "../../components.css";
import type { InputProps } from "../../props";

export type InlineFilterSearchProps = Omit<React.InputHTMLAttributes<HTMLInputElement>, "defaultValue" | "value" | "name"> & InputProps<string> & {
  onSearch: (query: string) => void;
  debounceMs?: number;
  "data-source"?: "local" | "async";
};

export class InlineFilterSearch extends React.Component<InlineFilterSearchProps> {
  public static defaultProps = { debounceMs: 250 };
  public render(): React.ReactNode {
    const { onSearch, debounceMs, className = "", ...rest } = this.props;
    return <input {...rest} className={`uisdk-control ${className}`} placeholder={rest.placeholder ?? "بحث..."} onChange={(event) => onSearch(event.target.value)} />;
  }
}
