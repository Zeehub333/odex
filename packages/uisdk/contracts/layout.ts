export type LayoutPositionMode = "flow" | "grid" | "absolute" | "sticky" | "docked";
export type LayoutAnchor = "top-start" | "center" | "viewport";
export type LayoutDimension = number | "auto" | "fill" | "fit" | string;
export type LayoutScrollAxis = "none" | "x" | "y" | "both";
export type LayoutPinToEdge = "none" | "top" | "bottom" | "start" | "end";
export type LayoutBreakpointName = "sm" | "md" | "lg" | "xl";

export interface LayoutBreakpoints {
  sm?: LayoutBreakpointOverride;
  md?: LayoutBreakpointOverride;
  lg?: LayoutBreakpointOverride;
  xl?: LayoutBreakpointOverride;
}

export interface LayoutBreakpointOverride {
  positioning?: Partial<FreeLayoutPositioning>;
  sizing?: Partial<FreeLayoutSizing>;
  spacing?: Partial<FreeLayoutSpacing>;
  hidden?: boolean;
}

export interface FreeLayoutPositioning {
  mode: LayoutPositionMode;
  x: number | string;
  y: number | string;
  zIndex: number;
  anchor: LayoutAnchor;
}

export interface FreeLayoutSizing {
  width: LayoutDimension;
  height: LayoutDimension;
  minWidth: LayoutDimension;
  maxWidth: LayoutDimension;
  minHeight: LayoutDimension;
  maxHeight: LayoutDimension;
  aspectRatio: number | "none";
}

export interface FreeLayoutSpacing {
  marginToken: string;
  paddingToken: string;
  gapToken: string;
  radiusToken: string;
}

export interface FreeLayoutResponsive {
  breakpoints: LayoutBreakpoints;
  snapToGrid: boolean;
  lockAspect: boolean;
  resizable: boolean;
  draggable: boolean;
}

export interface FreeLayoutOverflow {
  clip: boolean;
  scrollAxis: LayoutScrollAxis;
  pinToEdge: LayoutPinToEdge;
}

export interface FreeLayoutContract {
  positioning: FreeLayoutPositioning;
  sizing: FreeLayoutSizing;
  spacing: FreeLayoutSpacing;
  responsive: FreeLayoutResponsive;
  overflow: FreeLayoutOverflow;
}

export interface PageLayoutSpec {
  pageId: string;
  direction: "rtl" | "ltr";
  canvas: FreeLayoutContract;
  regions: Record<string, FreeLayoutContract>;
}

export interface LayoutValidationResult {
  valid: boolean;
  errors: string[];
}

export function createDefaultLayout(overrides: Partial<FreeLayoutContract> = {}): FreeLayoutContract {
  return {
    positioning: {
      mode: overrides.positioning?.mode ?? "flow",
      x: overrides.positioning?.x ?? 0,
      y: overrides.positioning?.y ?? 0,
      zIndex: overrides.positioning?.zIndex ?? 0,
      anchor: overrides.positioning?.anchor ?? "top-start",
    },
    sizing: {
      width: overrides.sizing?.width ?? "fill",
      height: overrides.sizing?.height ?? "auto",
      minWidth: overrides.sizing?.minWidth ?? "fit",
      maxWidth: overrides.sizing?.maxWidth ?? "fill",
      minHeight: overrides.sizing?.minHeight ?? "fit",
      maxHeight: overrides.sizing?.maxHeight ?? "fill",
      aspectRatio: overrides.sizing?.aspectRatio ?? "none",
    },
    spacing: {
      marginToken: overrides.spacing?.marginToken ?? "space.none",
      paddingToken: overrides.spacing?.paddingToken ?? "space.sm",
      gapToken: overrides.spacing?.gapToken ?? "space.sm",
      radiusToken: overrides.spacing?.radiusToken ?? "radius.md",
    },
    responsive: {
      breakpoints: overrides.responsive?.breakpoints ?? {},
      snapToGrid: overrides.responsive?.snapToGrid ?? true,
      lockAspect: overrides.responsive?.lockAspect ?? false,
      resizable: overrides.responsive?.resizable ?? true,
      draggable: overrides.responsive?.draggable ?? false,
    },
    overflow: {
      clip: overrides.overflow?.clip ?? false,
      scrollAxis: overrides.overflow?.scrollAxis ?? "none",
      pinToEdge: overrides.overflow?.pinToEdge ?? "none",
    },
  };
}

export function validateComponentLayout(layout: FreeLayoutContract): LayoutValidationResult {
  const errors: string[] = [];
  if (!layout.positioning) errors.push("positioning is required");
  if (!layout.sizing) errors.push("sizing is required");
  if (!layout.spacing) errors.push("spacing is required");
  if (!layout.responsive) errors.push("responsive is required");
  if (!layout.overflow) errors.push("overflow is required");
  if (layout.positioning?.zIndex < 0) errors.push("floating zIndex cannot be negative");
  if (layout.positioning?.mode === "absolute" && layout.positioning.zIndex < 1) {
    errors.push("absolute positioning should use a positive zIndex");
  }
  if (layout.responsive?.lockAspect && layout.sizing?.aspectRatio === "none") {
    errors.push("lockAspect requires an aspectRatio");
  }
  if (layout.responsive?.lockAspect && layout.responsive.resizable === false) {
    errors.push("lockAspect conflicts with resizable false");
  }
  if (layout.responsive?.draggable && layout.positioning.mode === "flow") {
    errors.push("draggable components cannot use flow positioning");
  }
  if (layout.overflow?.clip && layout.overflow.scrollAxis !== "none") {
    errors.push("clip cannot be combined with a scrollAxis");
  }
  if (layout.responsive?.breakpoints) {
    for (const [name, breakpoint] of Object.entries(layout.responsive.breakpoints)) {
      if (breakpoint.hidden && breakpoint.positioning?.mode === "absolute" && breakpoint.positioning.zIndex !== undefined && breakpoint.positioning.zIndex < 0) {
        errors.push(`${name} breakpoint has invalid negative zIndex`);
      }
    }
  }
  return { valid: errors.length === 0, errors };
}
