import { createUniversalSpec, validateUniversalSpec, type NavigationMixin, type UISDKKind, type ValidationResult } from "../specs";

export type NavigationComponentKind = Extract<UISDKKind, "TopAppBar" | "BrandIdentity" | "NavActionItem" | "UserProfileDropdown" | "HelpButton" | "WorkspaceTabBar" | "ClosableTab" | "Breadcrumb">;
export type NavigationComponentSpec = ReturnType<typeof createUniversalSpec> & NavigationMixin;

export function createNavigationDefault(kind: NavigationComponentKind, overrides: Partial<NavigationComponentSpec> = {}): NavigationComponentSpec {
  return { ...createUniversalSpec(kind), routeTarget: "/", active: false, badgeCount: 0, sticky: kind === "TopAppBar", items: [], overflowMode: "scroll", heightToken: "space.xl", dockEdge: "top", maxWidthConstraint: "page", collapseAtBreakpoint: "md", ...overrides };
}

export function validateNavigationSpec(spec: Partial<NavigationComponentSpec>): ValidationResult {
  const result = validateUniversalSpec(spec);
  const errors = [...result.errors];
  if (spec.badgeCount !== undefined && spec.badgeCount < 0) errors.push("badgeCount cannot be negative");
  if (spec.overflowMode && !["wrap", "scroll", "menu"].includes(spec.overflowMode)) errors.push("overflowMode is invalid");
  return { valid: errors.length === 0, errors };
}

export const createDefaultTopAppBarSpec = (overrides: Partial<NavigationComponentSpec> = {}) => createNavigationDefault("TopAppBar", overrides);
export const createDefaultBrandIdentitySpec = (overrides: Partial<NavigationComponentSpec> = {}) => createNavigationDefault("BrandIdentity", overrides);
export const createDefaultNavActionItemSpec = (overrides: Partial<NavigationComponentSpec> = {}) => createNavigationDefault("NavActionItem", overrides);
export const createDefaultUserProfileDropdownSpec = (overrides: Partial<NavigationComponentSpec> = {}) => createNavigationDefault("UserProfileDropdown", overrides);
export const createDefaultHelpButtonSpec = (overrides: Partial<NavigationComponentSpec> = {}) => createNavigationDefault("HelpButton", overrides);
export const createDefaultWorkspaceTabBarSpec = (overrides: Partial<NavigationComponentSpec> = {}) => createNavigationDefault("WorkspaceTabBar", overrides);
export const createDefaultClosableTabSpec = (overrides: Partial<NavigationComponentSpec> = {}) => createNavigationDefault("ClosableTab", overrides);
export const createDefaultBreadcrumbSpec = (overrides: Partial<NavigationComponentSpec> = {}) => createNavigationDefault("Breadcrumb", overrides);

export const validateTopAppBarSpec = validateNavigationSpec;
export const validateBrandIdentitySpec = validateNavigationSpec;
export const validateNavActionItemSpec = validateNavigationSpec;
export const validateUserProfileDropdownSpec = validateNavigationSpec;
export const validateHelpButtonSpec = validateNavigationSpec;
export const validateWorkspaceTabBarSpec = validateNavigationSpec;
export const validateClosableTabSpec = validateNavigationSpec;
export const validateBreadcrumbSpec = validateNavigationSpec;
