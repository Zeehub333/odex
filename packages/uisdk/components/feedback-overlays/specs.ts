import { createUniversalSpec, validateUniversalSpec, type OverlayLifecycleMixin, type UISDKKind, type ValidationResult } from "../specs";

export type OverlayComponentKind = Extract<UISDKKind, "ConfirmDialog" | "CustomizeDrawer" | "ModalSheet" | "ToastNotification" | "Tooltip" | "EmptyState" | "SkeletonLoader">;
export type OverlayComponentSpec = ReturnType<typeof createUniversalSpec> & OverlayLifecycleMixin;

export function createOverlayDefault(kind: OverlayComponentKind, overrides: Partial<OverlayComponentSpec> = {}): OverlayComponentSpec {
  return { ...createUniversalSpec(kind), open: false, dismissible: true, backdropMode: "overlay", placement: kind === "Tooltip" ? "top" : "center", durationMs: kind === "ToastNotification" ? 4000 : 0, severity: "info", requireReason: kind === "ConfirmDialog", viewportMargin: "space.md", maxViewportRatio: 0.9, drawerWidth: "medium", centerOffset: { x: 0, y: 0 }, backdropBehavior: "dismiss", ...overrides };
}

export function validateOverlaySpec(spec: Partial<OverlayComponentSpec>): ValidationResult {
  const result = validateUniversalSpec(spec);
  const errors = [...result.errors];
  if (spec.durationMs !== undefined && spec.durationMs < 0) errors.push("durationMs cannot be negative");
  if (spec.requireReason && !spec.open) errors.push("requireReason must be evaluated while open");
  return { valid: errors.length === 0, errors };
}

export const createDefaultConfirmDialogSpec = (overrides: Partial<OverlayComponentSpec> = {}) => createOverlayDefault("ConfirmDialog", overrides);
export const createDefaultCustomizeDrawerSpec = (overrides: Partial<OverlayComponentSpec> = {}) => createOverlayDefault("CustomizeDrawer", overrides);
export const createDefaultModalSheetSpec = (overrides: Partial<OverlayComponentSpec> = {}) => createOverlayDefault("ModalSheet", overrides);
export const createDefaultToastNotificationSpec = (overrides: Partial<OverlayComponentSpec> = {}) => createOverlayDefault("ToastNotification", overrides);
export const createDefaultTooltipSpec = (overrides: Partial<OverlayComponentSpec> = {}) => createOverlayDefault("Tooltip", overrides);
export const createDefaultEmptyStateSpec = (overrides: Partial<OverlayComponentSpec> = {}) => createOverlayDefault("EmptyState", overrides);
export const createDefaultSkeletonLoaderSpec = (overrides: Partial<OverlayComponentSpec> = {}) => createOverlayDefault("SkeletonLoader", overrides);

export const validateConfirmDialogSpec = validateOverlaySpec;
export const validateCustomizeDrawerSpec = validateOverlaySpec;
export const validateModalSheetSpec = validateOverlaySpec;
export const validateToastNotificationSpec = validateOverlaySpec;
export const validateTooltipSpec = validateOverlaySpec;
export const validateEmptyStateSpec = validateOverlaySpec;
export const validateSkeletonLoaderSpec = validateOverlaySpec;
