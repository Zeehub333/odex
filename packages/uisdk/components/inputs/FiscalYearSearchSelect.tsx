import * as React from "react";
import { SearchableSelectBase, SearchableOption } from "./SearchableSelectBase";
import type { InputProps } from "../../props";

export interface FiscalYearSearchSelectProps extends InputProps<string | number> {
  value?: string | number;
  options: SearchableOption[];
  onChange?: (value: string | number) => void;
  label?: string;
  disabled?: boolean;
  "data-source"?: "local" | "async";
}

export class FiscalYearSearchSelect extends React.Component<FiscalYearSearchSelectProps> {
  public render(): React.ReactNode {
    return <SearchableSelectBase
      name="fiscalYear"
      label={this.props.label ?? "السنة المالية"}
      value={this.props.value}
      options={this.props.options}
      disabled={this.props.disabled}
      data-source={this.props["data-source"]}
      onChange={(value) => { if (!Array.isArray(value)) this.props.onChange?.(value); }}
    />;
  }
}
