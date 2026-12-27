import * as React from "react";
import "../../components.css";
import type { AppsGridProps } from "../../props";

export type AppTileCardProps = Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, "draggable"> & AppsGridProps & { name: string; icon: React.ReactNode; color?: string; badge?: React.ReactNode; description?: string };
export class AppTileCard extends React.Component<AppTileCardProps> {
  public render(): React.ReactNode {
    const { name, icon, color = "#2774ae", badge, description, className = "", ...rest } = this.props;
    return <button {...rest} type={rest.type ?? "button"} className={`uisdk-app-tile uisdk-rtl ${className}`}><span className="uisdk-icon-badge" style={{ background: color }}>{icon}</span><strong>{name}</strong>{badge}{description && <small>{description}</small>}</button>;
  }
}
