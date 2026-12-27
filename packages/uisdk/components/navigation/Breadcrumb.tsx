import * as React from "react";
import "../../components.css";

export interface BreadcrumbItem { label: string; href?: string; onClick?: () => void }
export interface BreadcrumbProps { items: BreadcrumbItem[]; separator?: React.ReactNode }
export class Breadcrumb extends React.Component<BreadcrumbProps> {
  public render(): React.ReactNode {
    const { items, separator = "/" } = this.props;
    return <nav className="uisdk-breadcrumb uisdk-rtl" aria-label="Breadcrumb">{items.map((item, index) => <React.Fragment key={`${item.label}-${index}`}>
      {item.href ? <a href={item.href}>{item.label}</a> : <button type="button" className="uisdk-nav-item" onClick={item.onClick}>{item.label}</button>}
      {index < items.length - 1 && <span>{separator}</span>}
    </React.Fragment>)}</nav>;
  }
}
