import { createDefaultLayout, type FreeLayoutContract } from "../../contracts/layout";
import type { UISDKDirection, ValidationResult } from "../specs";

export interface UnifiedLayoutShellSpec {
  kind: "UnifiedLayoutShell";
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  dir: UISDKDirection;
  headerHeight: number;
  sidebarWidth: number;
  sidebarCollapsed: boolean;
  sidebarCollapsible: boolean;
  statusBarHeight: number;
  mobileBreakpoint: number;
  persistKey?: string;
}

export function createDefaultUnifiedLayoutShellSpec(
  overrides: Partial<UnifiedLayoutShellSpec> = {},
): UnifiedLayoutShellSpec {
  return {
    kind: "UnifiedLayoutShell",
    layout: createDefaultLayout({
      sizing: {
        width: "fill",
        height: "viewport",
        minWidth: "fit",
        maxWidth: "fill",
        minHeight: "viewport",
        maxHeight: "viewport",
        aspectRatio: "none",
      },
    }),
    layoutOverrides: {},
    dir: "rtl",
    headerHeight: 72,
    sidebarWidth: 280,
    sidebarCollapsed: false,
    sidebarCollapsible: true,
    statusBarHeight: 32,
    mobileBreakpoint: 720,
    persistKey: undefined,
    ...overrides,
  };
}

export function validateUnifiedLayoutShellSpec(
  spec: Partial<UnifiedLayoutShellSpec>,
): ValidationResult {
  const errors: string[] = [];
  if (spec.dir && !["rtl", "ltr"].includes(spec.dir)) errors.push("dir must be rtl or ltr");
  if (spec.headerHeight !== undefined && spec.headerHeight < 0) errors.push("headerHeight must be non-negative");
  if (spec.sidebarWidth !== undefined && spec.sidebarWidth < 0) errors.push("sidebarWidth must be non-negative");
  if (spec.statusBarHeight !== undefined && spec.statusBarHeight < 0) errors.push("statusBarHeight must be non-negative");
  if (spec.mobileBreakpoint !== undefined && spec.mobileBreakpoint < 320) errors.push("mobileBreakpoint must be at least 320");
  return { valid: errors.length === 0, errors };
}
