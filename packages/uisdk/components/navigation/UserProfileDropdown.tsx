import * as React from "react";
import "../../components.css";
import type { NavigationProps } from "../../props";

export interface UserProfileDropdownProps extends NavigationProps { name: string; identifier?: string; avatarSrc?: string; open?: boolean; profileItems?: Array<{ label: string; onClick?: () => void }>; onToggle?: (open: boolean) => void }
export class UserProfileDropdown extends React.Component<UserProfileDropdownProps> {
  public render(): React.ReactNode {
    const { name, identifier, avatarSrc, open = false, profileItems = [], items = [], onToggle } = this.props as UserProfileDropdownProps & { items?: Array<{ label: string; onClick?: () => void }> };
    return <div className="uisdk-rtl" style={{ position: "relative" }}>
      <button type="button" className="uisdk-nav-item" onClick={() => onToggle?.(!open)}>{avatarSrc ? <img src={avatarSrc} alt="" className="uisdk-avatar" /> : <span className="uisdk-avatar">{name.slice(0, 1)}</span>}<span><strong>{name}</strong>{identifier && <small style={{ display: "block" }}>{identifier}</small>}</span></button>
      {open && <div className="uisdk-menu" style={{ width: 220 }}>{(profileItems.length ? profileItems : items).map((item) => <button type="button" key={item.label} className="uisdk-option" onClick={item.onClick}>{item.label}</button>)}</div>}
    </div>;
  }
}
