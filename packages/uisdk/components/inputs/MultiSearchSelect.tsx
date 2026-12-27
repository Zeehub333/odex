import * as React from "react";
import { SearchableSelectBase, SearchableOption } from "./SearchableSelectBase";
import type { InputProps } from "../../props";

export interface MultiSearchSelectProps extends InputProps<Array<string | number>> {
  value?: Array<string | number>;
  options: SearchableOption[];
  onChange?: (value: Array<string | number>) => void;
  label?: string;
  disabled?: boolean;
  "data-source"?: "local" | "async";
}

export class MultiSearchSelect extends React.Component<MultiSearchSelectProps> {
  public render(): React.ReactNode {
    return <SearchableSelectBase
      multiple
      name="multiSelect"
      value={this.props.value}
      options={this.props.options}
      label={this.props.label}
      disabled={this.props.disabled}
      data-source={this.props["data-source"]}
      onChange={(value) => { if (Array.isArray(value)) this.props.onChange?.(value); }}
    />;
  }
}
