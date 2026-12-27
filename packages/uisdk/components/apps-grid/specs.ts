import { createUniversalSpec, validateUniversalSpec, type UISDKKind, type ValidationResult, type WorkspaceGridMixin } from "../specs";

export type AppsGridComponentKind = Extract<UISDKKind, "SectionHeader" | "MostVisitedChip" | "FavoriteScreenChip" | "AppTileCard" | "AppsGrid" | "QuickAccessRow" | "DraggableAppWrapper">;
export type AppsGridComponentSpec = ReturnType<typeof createUniversalSpec> & WorkspaceGridMixin;

export function createAppsGridDefault(kind: AppsGridComponentKind, overrides: Partial<AppsGridComponentSpec> = {}): AppsGridComponentSpec {
  return { ...createUniversalSpec(kind), appId: "", workspaceId: "", pinned: false, visitCount: 0, columns: 5, draggable: kind === "DraggableAppWrapper", reorderChannel: "uisdk.apps.reorder", rowHeight: "regular", autoFlow: "row", tileAspect: 1, reorderMode: "insert", ...overrides };
}

export function validateAppsGridSpec(spec: Partial<AppsGridComponentSpec>): ValidationResult {
  const result = validateUniversalSpec(spec);
  const errors = [...result.errors];
  if (spec.visitCount !== undefined && spec.visitCount < 0) errors.push("visitCount cannot be negative");
  if (spec.columns !== undefined && spec.columns < 1) errors.push("columns must be at least 1");
  if (spec.draggable && !spec.reorderChannel) errors.push("draggable components require reorderChannel");
  return { valid: errors.length === 0, errors };
}

export const createDefaultSectionHeaderSpec = (overrides: Partial<AppsGridComponentSpec> = {}) => createAppsGridDefault("SectionHeader", overrides);
export const createDefaultMostVisitedChipSpec = (overrides: Partial<AppsGridComponentSpec> = {}) => createAppsGridDefault("MostVisitedChip", overrides);
export const createDefaultFavoriteScreenChipSpec = (overrides: Partial<AppsGridComponentSpec> = {}) => createAppsGridDefault("FavoriteScreenChip", overrides);
export const createDefaultAppTileCardSpec = (overrides: Partial<AppsGridComponentSpec> = {}) => createAppsGridDefault("AppTileCard", overrides);
export const createDefaultAppsGridSpec = (overrides: Partial<AppsGridComponentSpec> = {}) => createAppsGridDefault("AppsGrid", overrides);
export const createDefaultQuickAccessRowSpec = (overrides: Partial<AppsGridComponentSpec> = {}) => createAppsGridDefault("QuickAccessRow", overrides);
export const createDefaultDraggableAppWrapperSpec = (overrides: Partial<AppsGridComponentSpec> = {}) => createAppsGridDefault("DraggableAppWrapper", overrides);

export const validateSectionHeaderSpec = validateAppsGridSpec;
export const validateMostVisitedChipSpec = validateAppsGridSpec;
export const validateFavoriteScreenChipSpec = validateAppsGridSpec;
export const validateAppTileCardSpec = validateAppsGridSpec;
export const validateAppsGridSpecByKind = validateAppsGridSpec;
export const validateQuickAccessRowSpec = validateAppsGridSpec;
export const validateDraggableAppWrapperSpec = validateAppsGridSpec;
