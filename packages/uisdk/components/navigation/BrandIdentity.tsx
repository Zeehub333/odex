import * as React from "react";
import "../../components.css";
import type { NavigationProps } from "../../props";

export interface BrandIdentityProps extends NavigationProps { name: string; subtitle?: string; logoSrc?: string; logoText?: string; onClick?: () => void }
export class BrandIdentity extends React.Component<BrandIdentityProps> {
  public render(): React.ReactNode {
    const { name, subtitle, logoSrc, logoText = "R", onClick } = this.props;
    return <button type="button" className="uisdk-nav-item uisdk-rtl" onClick={onClick}>
      {logoSrc ? <img src={logoSrc} alt="" width={38} height={38} /> : <span className="uisdk-avatar">{logoText}</span>}
      <span><strong>{name}</strong>{subtitle && <small style={{ display: "block", color: "#77848d" }}>{subtitle}</small>}</span>
    </button>;
  }
}
