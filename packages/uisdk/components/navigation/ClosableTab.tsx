import * as React from "react";
import "../../components.css";
import type { NavigationProps } from "../../props";

export interface ClosableTabProps extends NavigationProps { id: string; label: string; onActivate?: (id: string) => void; onClose?: (id: string) => void }
export class ClosableTab extends React.Component<ClosableTabProps> {
  public render(): React.ReactNode {
    const { id, label, active, onActivate, onClose } = this.props;
    return <button type="button" className="uisdk-tab" aria-selected={active} onClick={() => onActivate?.(id)}><span>{label}</span><span role="button" aria-label={`إغلاق ${label}`} onClick={(event) => { event.stopPropagation(); onClose?.(id); }}>×</span></button>;
  }
}
