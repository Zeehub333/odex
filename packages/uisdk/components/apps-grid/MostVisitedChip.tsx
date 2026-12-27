import * as React from "react";
import "../../components.css";

export interface MostVisitedChipProps extends React.ButtonHTMLAttributes<HTMLButtonElement> { name: string; icon?: React.ReactNode; visits: number }
export class MostVisitedChip extends React.Component<MostVisitedChipProps> {
  public render(): React.ReactNode {
    const { name, icon, visits, className = "", ...rest } = this.props;
    return <button {...rest} type={rest.type ?? "button"} className={`uisdk-chip uisdk-rtl ${className}`}>{icon}<span>{name}</span><span className="uisdk-count-badge">{visits}x</span></button>;
  }
}
