import * as React from "react";
import "../../components.css";

export interface DraggableAppWrapperProps extends React.HTMLAttributes<HTMLDivElement> { draggable?: boolean; onDragStart?: () => void; onDrop?: () => void }
export class DraggableAppWrapper extends React.Component<DraggableAppWrapperProps> {
  public render(): React.ReactNode {
    const { draggable = true, onDragStart, onDrop, className = "", children, ...rest } = this.props;
    return <div {...rest} draggable={draggable} onDragStart={onDragStart as React.DragEventHandler<HTMLDivElement>} onDrop={onDrop as React.DragEventHandler<HTMLDivElement>} className={className}>{children}</div>;
  }
}
