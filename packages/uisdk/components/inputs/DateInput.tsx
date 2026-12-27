import * as React from "react";
import "../../components.css";
import type { InputProps } from "../../props";

export type DateInputProps = Omit<React.InputHTMLAttributes<HTMLInputElement>, "defaultValue" | "value" | "name"> & InputProps<string> & {
  label?: string;
  error?: string;
  minDate?: string;
  maxDate?: string;
  format?: "mm/dd/yyyy" | "yyyy-mm-dd";
};

export class DateInput extends React.Component<DateInputProps> {
  public render(): React.ReactNode {
    const { label, error, minDate, maxDate, format = "mm/dd/yyyy", className = "", ...rest } = this.props;
    return <div className={`uisdk-date-input uisdk-rtl ${className}`}>
      {label && <label className="uisdk-field-label">{label}</label>}
      <input {...rest} type="date" min={minDate} max={maxDate} className="uisdk-control" aria-invalid={!!error} />
      {error && <span className="uisdk-field-error">{error}</span>}
    </div>;
  }
}
