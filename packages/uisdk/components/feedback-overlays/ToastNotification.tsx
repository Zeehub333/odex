import * as React from "react";
import "../../components.css";
import type { OverlayProps } from "../../props";

export interface ToastNotificationProps extends OverlayProps { open: boolean; message: string; tone?: "success" | "error" | "warning" | "info"; onClose?: () => void }
export class ToastNotification extends React.Component<ToastNotificationProps> {
  public componentDidMount(): void { this.schedule(); }
  public componentDidUpdate(previous: ToastNotificationProps): void {
    if (previous.open !== this.props.open || previous.durationMs !== this.props.durationMs) this.schedule();
  }
  private timer?: number;
  public componentWillUnmount(): void { window.clearTimeout(this.timer); }
  private schedule(): void {
    window.clearTimeout(this.timer);
    if (this.props.open && this.props.durationMs !== 0) {
      this.timer = window.setTimeout(() => this.props.onClose?.(), this.props.durationMs ?? 4000);
    }
  }
  public render(): React.ReactNode {
    const { open, message, tone = "info" } = this.props;
    if (!open) return null;
    const colors = { success: "#167d5a", error: "#b83d3d", warning: "#a66a11", info: "#17212b" };
    return <div className="uisdk-toast uisdk-rtl" role="status" style={{ background: colors[tone] }}>{message}</div>;
  }
}
