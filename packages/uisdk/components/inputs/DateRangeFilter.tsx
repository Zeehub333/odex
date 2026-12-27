import * as React from "react";
import "../../components.css";
import type { InputProps } from "../../props";

export interface DateRangeFilterProps extends InputProps<{ from: string; to: string }> {
  from?: string;
  to?: string;
  onChange?: (range: { from: string; to: string }) => void;
  labelFrom?: string;
  labelTo?: string;
  disabled?: boolean;
  "data-source"?: "local" | "async";
}

export class DateRangeFilter extends React.Component<DateRangeFilterProps> {
  public render(): React.ReactNode {
    const { from = "", to = "", onChange, labelFrom = "الفترة من", labelTo = "إلى", disabled } = this.props;
    return <div className="uisdk-filter-toolbar uisdk-rtl">
      <label><span className="uisdk-field-label">{labelFrom}</span><input className="uisdk-control" type="date" value={from} disabled={disabled} onChange={(event) => onChange?.({ from: event.target.value, to })} /></label>
      <label><span className="uisdk-field-label">{labelTo}</span><input className="uisdk-control" type="date" value={to} disabled={disabled} onChange={(event) => onChange?.({ from, to: event.target.value })} /></label>
    </div>;
  }
}
