import * as React from "react";
import { SearchableSelectBase, SearchableOption } from "./SearchableSelectBase";
import type { InputProps } from "../../props";

export type BranchSearchSelectProps = Omit<InputProps<string | number>, "data-source" | "dataSource"> & {
  value?: string | number;
  options: SearchableOption[];
  onChange?: (value: string | number) => void;
  dataSource?: "local" | "async";
  asyncLoader?: () => Promise<SearchableOption[]>;
  label?: string;
  disabled?: boolean;
  "data-source"?: "local" | "async";
};

export class BranchSearchSelect extends React.Component<BranchSearchSelectProps> {
  public render(): React.ReactNode {
    return <SearchableSelectBase
      name="branch"
      label={this.props.label ?? "الفرع"}
      value={this.props.value}
      options={this.props.options}
      dataSource={this.props.dataSource}
      disabled={this.props.disabled}
      data-source={this.props["data-source"]}
      onChange={(value) => { if (!Array.isArray(value)) this.props.onChange?.(value); }}
    />;
  }
}
