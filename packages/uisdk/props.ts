import type * as React from "react";

export type UISDKTone = "primary" | "success" | "warning" | "danger" | "neutral";
export type UISDKSize = "small" | "medium" | "large";
export type UISDKElevation = "none" | "low" | "medium" | "high";
export type UISDKEmphasis = "solid" | "outline" | "ghost";
export type UISDKPlacement = "top" | "bottom" | "start" | "end" | "center";
export type UISDKSeverity = "info" | "success" | "warning" | "error";
export type UISDKBackdropMode = "overlay" | "blur" | "transparent" | "none";
export type UISDKOverflowMode = "wrap" | "scroll" | "menu";
export type UISDKDataSource = "local" | "async";

export interface CoreProps {
  tone?: UISDKTone;
  size?: UISDKSize;
  elevation?: UISDKElevation;
  emphasis?: UISDKEmphasis;
  iconToken?: string;
  "data-testid"?: string;
  "aria-label"?: string;
}

export interface ValidationRule {
  type: "required" | "pattern" | "min" | "max" | "custom";
  value?: string | number;
  messageKey?: string;
  validatorId?: string;
}

export interface InputProps<T = unknown> {
  name?: string;
  value?: T;
  defaultValue?: T;
  readOnly?: boolean;
  invalid?: boolean;
  dirty?: boolean;
  required?: boolean;
  placeholderKey?: string;
  validationRules?: ValidationRule[];
  dataSource?: UISDKDataSource;
  debounceMs?: number;
  "data-source"?: UISDKDataSource;
}

export interface NavigationProps {
  routeTarget?: string;
  active?: boolean;
  badgeCount?: number;
  sticky?: boolean;
  items?: Array<{ id: string; label: string; routeTarget?: string; iconToken?: string }>;
  overflowMode?: UISDKOverflowMode;
}

export interface AppsGridProps {
  appId?: string;
  workspaceId?: string;
  pinned?: boolean;
  visitCount?: number;
  columns?: number;
  draggable?: boolean;
  reorderChannel?: string;
}

export interface Breakpoint {
  minWidth: number;
  columns: number;
}

export interface DashboardWidgetProps {
  widgetId?: string;
  refreshIntervalSec?: number;
  lastUpdatedAt?: string | Date;
  formatPattern?: string;
  unitKey?: string;
  exportable?: boolean;
  breakpoints?: Breakpoint[];
  "data-source"?: UISDKDataSource;
}

export interface OverlayProps {
  open?: boolean;
  dismissible?: boolean;
  backdropMode?: UISDKBackdropMode;
  placement?: UISDKPlacement;
  durationMs?: number;
  severity?: UISDKSeverity;
  requireReason?: boolean;
  onDismiss?: () => void;
  onReasonChange?: (reason: string) => void;
  reason?: string;
  children?: React.ReactNode;
}
