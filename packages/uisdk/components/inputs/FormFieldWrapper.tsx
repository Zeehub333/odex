import * as React from "react";
import "../../components.css";
import type { InputProps } from "../../props";

export type FormFieldWrapperProps = Omit<React.HTMLAttributes<HTMLDivElement>, "defaultValue" | "value"> & Omit<InputProps<unknown>, "defaultValue" | "value"> & {
  label: string;
  error?: string;
  required?: boolean;
  hint?: string;
};

export class FormFieldWrapper extends React.Component<FormFieldWrapperProps> {
  public render(): React.ReactNode {
    const { label, error, required, hint, className = "", children, ...rest } = this.props;
    return <div {...rest} className={`uisdk-form-field uisdk-rtl ${className}`}>
      <label className="uisdk-field-label">{label}{required && " *"}</label>
      {children}
      {hint && !error && <small className="uisdk-field-error" style={{ color: "#77848d" }}>{hint}</small>}
      {error && <span className="uisdk-field-error">{error}</span>}
    </div>;
  }
}
