import { createUniversalSpec, validateUniversalSpec, type UISDKKind, type ValidationResult, type WidgetMetricsMixin } from "../specs";

export type WidgetComponentKind = Extract<UISDKKind, "DashboardHeader" | "KpiCard" | "KpiValueDisplay" | "KpiUnitLabel" | "WidgetToolbar" | "ChartWidgetCard" | "DashboardGrid" | "SystemFooter">;
export type WidgetComponentSpec = ReturnType<typeof createUniversalSpec> & WidgetMetricsMixin;

export function createWidgetDefault(kind: WidgetComponentKind, overrides: Partial<WidgetComponentSpec> = {}): WidgetComponentSpec {
  return { ...createUniversalSpec(kind), widgetId: kind, refreshIntervalSec: 60, lastUpdatedAt: null, formatPattern: "#,##0.##", unitKey: "", exportable: true, breakpoints: [{ minWidth: 0, columns: 1 }, { minWidth: 720, columns: 2 }, { minWidth: 1200, columns: 4 }], gridSpan: { colSpan: 1, rowSpan: 1 }, minGridSpan: { colSpan: 1, rowSpan: 1 }, resizableEdges: ["end", "bottom", "corner"], headerLayout: "title-actions", aspectLock: false, ...overrides };
}

export function validateWidgetSpec(spec: Partial<WidgetComponentSpec>): ValidationResult {
  const result = validateUniversalSpec(spec);
  const errors = [...result.errors];
  if (spec.refreshIntervalSec !== undefined && spec.refreshIntervalSec < 0) errors.push("refreshIntervalSec cannot be negative");
  if (spec.breakpoints?.some((item) => item.minWidth < 0 || item.columns < 1)) errors.push("breakpoints contain invalid values");
  return { valid: errors.length === 0, errors };
}

export const createDefaultDashboardHeaderSpec = (overrides: Partial<WidgetComponentSpec> = {}) => createWidgetDefault("DashboardHeader", overrides);
export const createDefaultKpiCardSpec = (overrides: Partial<WidgetComponentSpec> = {}) => createWidgetDefault("KpiCard", overrides);
export const createDefaultKpiValueDisplaySpec = (overrides: Partial<WidgetComponentSpec> = {}) => createWidgetDefault("KpiValueDisplay", overrides);
export const createDefaultKpiUnitLabelSpec = (overrides: Partial<WidgetComponentSpec> = {}) => createWidgetDefault("KpiUnitLabel", overrides);
export const createDefaultWidgetToolbarSpec = (overrides: Partial<WidgetComponentSpec> = {}) => createWidgetDefault("WidgetToolbar", overrides);
export const createDefaultChartWidgetCardSpec = (overrides: Partial<WidgetComponentSpec> = {}) => createWidgetDefault("ChartWidgetCard", overrides);
export const createDefaultDashboardGridSpec = (overrides: Partial<WidgetComponentSpec> = {}) => createWidgetDefault("DashboardGrid", overrides);
export const createDefaultSystemFooterSpec = (overrides: Partial<WidgetComponentSpec> = {}) => createWidgetDefault("SystemFooter", overrides);

export const validateDashboardHeaderSpec = validateWidgetSpec;
export const validateKpiCardSpec = validateWidgetSpec;
export const validateKpiValueDisplaySpec = validateWidgetSpec;
export const validateKpiUnitLabelSpec = validateWidgetSpec;
export const validateWidgetToolbarSpec = validateWidgetSpec;
export const validateChartWidgetCardSpec = validateWidgetSpec;
export const validateDashboardGridSpec = validateWidgetSpec;
export const validateSystemFooterSpec = validateWidgetSpec;
