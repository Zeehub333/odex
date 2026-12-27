import { createUniversalSpec, validateUniversalSpec, type CoreVisualMixin, type UISDKKind, type ValidationResult } from "../specs";

export type CoreComponentKind = Extract<UISDKKind, "SurfaceCard" | "PrimaryButton" | "SecondaryButton" | "IconButton" | "IconBadge" | "CountBadge" | "StatusPill" | "Divider" | "Typography" | "ScrollContainer">;
export type CoreComponentSpec = ReturnType<typeof createUniversalSpec> & CoreVisualMixin;

export function createCoreDefault(kind: CoreComponentKind, overrides: Partial<CoreComponentSpec> = {}): CoreComponentSpec {
  return { ...createUniversalSpec(kind), tone: "neutral", size: "medium", elevation: "low", emphasis: "solid", iconToken: "", fullWidth: false, alignSelf: "start", shrink: 1, lineClamp: 0, elevationLevel: "low", ...overrides };
}

export function validateCoreSpec(spec: Partial<CoreComponentSpec>): ValidationResult {
  const universal = validateUniversalSpec(spec);
  const errors = [...universal.errors];
  if (spec.elevation && !["none", "low", "medium", "high"].includes(spec.elevation)) errors.push("elevation is invalid");
  if (spec.emphasis && !["solid", "outline", "ghost"].includes(spec.emphasis)) errors.push("emphasis is invalid");
  return { valid: errors.length === 0, errors };
}

export const createDefaultSurfaceCardSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("SurfaceCard", overrides);
export const createDefaultPrimaryButtonSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("PrimaryButton", overrides);
export const createDefaultSecondaryButtonSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("SecondaryButton", overrides);
export const createDefaultIconButtonSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("IconButton", overrides);
export const createDefaultIconBadgeSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("IconBadge", overrides);
export const createDefaultCountBadgeSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("CountBadge", overrides);
export const createDefaultStatusPillSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("StatusPill", overrides);
export const createDefaultDividerSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("Divider", overrides);
export const createDefaultTypographySpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("Typography", overrides);
export const createDefaultScrollContainerSpec = (overrides: Partial<CoreComponentSpec> = {}) => createCoreDefault("ScrollContainer", overrides);

export const validateSurfaceCardSpec = validateCoreSpec;
export const validatePrimaryButtonSpec = validateCoreSpec;
export const validateSecondaryButtonSpec = validateCoreSpec;
export const validateIconButtonSpec = validateCoreSpec;
export const validateIconBadgeSpec = validateCoreSpec;
export const validateCountBadgeSpec = validateCoreSpec;
export const validateStatusPillSpec = validateCoreSpec;
export const validateDividerSpec = validateCoreSpec;
export const validateTypographySpec = validateCoreSpec;
export const validateScrollContainerSpec = validateCoreSpec;
