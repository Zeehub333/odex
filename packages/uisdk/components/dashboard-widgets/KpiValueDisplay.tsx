import * as React from "react";
import "../../components.css";
import type { DashboardWidgetProps } from "../../props";

export interface KpiValueDisplayProps extends DashboardWidgetProps { value: number | string; locale?: string; direction?: "ltr" | "rtl"; prefix?: string; suffix?: string }
export class KpiValueDisplay extends React.Component<KpiValueDisplayProps> {
  public render(): React.ReactNode {
    const { value, locale = "ar-EG", direction = "ltr", prefix = "", suffix = "" } = this.props;
    const formatted = typeof value === "number" ? value.toLocaleString(locale) : value;
    return <strong className="uisdk-kpi-value" style={{ direction }}>{prefix}{formatted}{suffix}</strong>;
  }
}
