import * as React from "react";
import "../../components.css";

export interface FavoriteScreenChipProps { name: string; icon?: React.ReactNode; removable?: boolean; onRemove?: () => void; onOpen?: () => void }
export class FavoriteScreenChip extends React.Component<FavoriteScreenChipProps> {
  public render(): React.ReactNode {
    const { name, icon, removable = true, onRemove, onOpen } = this.props;
    return <span className="uisdk-chip uisdk-rtl" style={{ border: "1px solid #d7b96f" }}><button type="button" className="uisdk-nav-item" onClick={onOpen}>{icon}{name}</button>{removable && <button type="button" className="uisdk-icon-button" aria-label={`إزالة ${name}`} onClick={onRemove}>×</button>}</span>;
  }
}
