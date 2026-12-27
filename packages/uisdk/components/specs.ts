export type UISDKDirection = "rtl" | "ltr";
import type { FreeLayoutContract } from "../contracts/layout";
import { createDefaultLayout } from "../contracts/layout";
export type UISDKLocale = "ar" | "en";
export type SpecTone = "primary" | "success" | "warning" | "danger" | "neutral";
export type SpecSize = "small" | "medium" | "large";
export type SpecElevation = "none" | "low" | "medium" | "high";
export type SpecEmphasis = "solid" | "outline" | "ghost";
export type SpecSeverity = "info" | "success" | "warning" | "error";
export type SpecDataSource = "local" | "async";

export interface UISDKFlags {
  disabled?: boolean;
  loading?: boolean;
  hidden?: boolean;
  pinned?: boolean;
  [key: string]: boolean | undefined;
}

export interface UISDKPermission {
  action: string;
  roles?: string[];
}

export interface UISDKA11y {
  labelKey?: string;
  descriptionKey?: string;
  ariaLabel?: string;
  live?: "off" | "polite" | "assertive";
  keyboard?: boolean;
}

export interface UISDKTelemetry {
  enabled: boolean;
  eventPrefix?: string;
  metrics?: string[];
}

export interface UISDKSlot {
  name: string;
  required?: boolean;
  multiple?: boolean;
}

export interface UISDKEvent {
  name: string;
  payload?: string;
  channel?: string;
}

export interface UniversalComponentSpec {
  id: string;
  kind: string;
  version: string;
  dir: UISDKDirection;
  locale: UISDKLocale;
  flags: UISDKFlags;
  permissions: UISDKPermission[];
  a11y: UISDKA11y;
  telemetry: UISDKTelemetry;
  slots: UISDKSlot[];
  events: UISDKEvent[];
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
}

export interface ValidationResult {
  valid: boolean;
  errors: string[];
}

export interface CoreVisualMixin {
  tone: SpecTone;
  size: SpecSize;
  elevation: SpecElevation;
  emphasis: SpecEmphasis;
  iconToken: string;
  fullWidth: boolean;
  alignSelf: "start" | "center" | "end" | "stretch";
  shrink: number;
  lineClamp: number;
  elevationLevel: "none" | "low" | "medium" | "high";
}

export interface InputFieldMixin {
  name: string;
  value: unknown;
  defaultValue: unknown;
  readOnly: boolean;
  invalid: boolean;
  dirty: boolean;
  required: boolean;
  placeholderKey: string;
  validationRules: string[];
  debounceMs: number;
  labelPlacement: "top" | "inline" | "floating";
  colSpan: number;
  wrapMode: "none" | "wrap";
  dropdownPlacement: "auto" | "flip" | "portal";
}

export interface SelectableSourceMixin {
  dataSource: SpecDataSource;
  searchEnabled: boolean;
  normalizeArabic: boolean;
  removeDiacritics: boolean;
  synonymExpansion: boolean;
  multiple: boolean;
  async: boolean;
}

export interface NavigationMixin {
  routeTarget: string;
  active: boolean;
  badgeCount: number;
  sticky: boolean;
  items: string[];
  overflowMode: "wrap" | "scroll" | "menu";
  heightToken: string;
  dockEdge: "top" | "bottom";
  maxWidthConstraint: "none" | "page" | "content";
  collapseAtBreakpoint: "sm" | "md" | "lg" | "xl";
}

export interface WorkspaceGridMixin {
  appId: string;
  workspaceId: string;
  pinned: boolean;
  visitCount: number;
  columns: number;
  draggable: boolean;
  reorderChannel: string;
  rowHeight: "compact" | "regular" | "tall";
  autoFlow: "dense" | "row";
  tileAspect: number | "none";
  reorderMode: "free" | "swap" | "insert";
}

export interface WidgetMetricsMixin {
  widgetId: string;
  refreshIntervalSec: number;
  lastUpdatedAt: string | null;
  formatPattern: string;
  unitKey: string;
  exportable: boolean;
  breakpoints: Array<{ minWidth: number; columns: number }>;
  gridSpan: { colSpan: number; rowSpan: number };
  minGridSpan: { colSpan: number; rowSpan: number };
  resizableEdges: Array<"top" | "bottom" | "start" | "end" | "corner">;
  headerLayout: "title-actions" | "actions-title" | "title-only";
  aspectLock: boolean;
}

export interface OverlayLifecycleMixin {
  open: boolean;
  dismissible: boolean;
  backdropMode: "overlay" | "blur" | "transparent" | "none";
  placement: "top" | "bottom" | "start" | "end" | "center";
  durationMs: number;
  severity: SpecSeverity;
  requireReason: boolean;
  viewportMargin: "none" | "space.sm" | "space.md" | "space.lg";
  maxViewportRatio: number;
  drawerWidth: "small" | "medium" | "large";
  centerOffset: { x: number | string; y: number | string };
  backdropBehavior: "dismiss" | "preserve" | "block";
}

export type UISDKSpec =
  | (UniversalComponentSpec & CoreVisualMixin)
  | (UniversalComponentSpec & {
      layout: FreeLayoutContract;
      layoutOverrides: Partial<FreeLayoutContract>;
      dir: UISDKDirection;
      headerHeight: number;
      sidebarWidth: number;
      sidebarCollapsed: boolean;
      sidebarCollapsible: boolean;
      statusBarHeight: number;
      mobileBreakpoint: number;
      persistKey: string;
    })
  | (UniversalComponentSpec & InputFieldMixin)
  | (UniversalComponentSpec & NavigationMixin)
  | (UniversalComponentSpec & WorkspaceGridMixin)
  | (UniversalComponentSpec & WidgetMetricsMixin)
  | (UniversalComponentSpec & OverlayLifecycleMixin);

export type UISDKKind =
  | "SurfaceCard" | "PrimaryButton" | "SecondaryButton" | "IconButton"
  | "UnifiedLayoutShell"
  | "IconBadge" | "CountBadge" | "StatusPill" | "Divider" | "Typography" | "ScrollContainer"
  | "SearchableSelectBase" | "BranchSearchSelect" | "FiscalYearSearchSelect" | "MultiSearchSelect"
  | "GlobalSearchInput" | "InlineFilterSearch" | "DateInput" | "DateRangeFilter" | "FilterToolbar" | "FormFieldWrapper"
  | "TopAppBar" | "BrandIdentity" | "NavActionItem" | "UserProfileDropdown" | "HelpButton"
  | "WorkspaceTabBar" | "ClosableTab" | "Breadcrumb"
  | "SectionHeader" | "MostVisitedChip" | "FavoriteScreenChip" | "AppTileCard" | "AppsGrid" | "QuickAccessRow" | "DraggableAppWrapper"
  | "DashboardHeader" | "KpiCard" | "KpiValueDisplay" | "KpiUnitLabel" | "WidgetToolbar" | "ChartWidgetCard" | "DashboardGrid" | "SystemFooter"
  | "ConfirmDialog" | "CustomizeDrawer" | "ModalSheet" | "ToastNotification" | "Tooltip" | "EmptyState" | "SkeletonLoader"
  | "DataTable" | "TreeGrid" | "PivotGrid" | "SmartCommandBar" | "SemanticSearchInput"
  | "Checkbox" | "RadioGroup" | "Switch" | "TextArea" | "NumberInput"
  | "StepperWizard" | "SplitPane" | "AccordionSection" | "AttachmentUploader" | "SyncStatusBanner"
  | "InlineDiagnosticBanner" | "ToastAlert" | "MessagePopup" | "ErrorDialog" | "ErrorModal";

export function createUniversalSpec(kind: UISDKKind, overrides: Partial<UniversalComponentSpec> = {}): UniversalComponentSpec {
  return {
    id: overrides.id ?? kind,
    kind,
    version: overrides.version ?? "1.0.0",
    dir: overrides.dir ?? "rtl",
    locale: overrides.locale ?? "ar",
    flags: overrides.flags ?? {},
    permissions: overrides.permissions ?? [],
    a11y: overrides.a11y ?? { keyboard: true },
    telemetry: overrides.telemetry ?? { enabled: true, eventPrefix: kind },
    slots: overrides.slots ?? [],
    events: overrides.events ?? [],
    layout: overrides.layout ?? createDefaultLayout(),
    layoutOverrides: overrides.layoutOverrides ?? {},
  };
}

export function validateUniversalSpec(spec: Partial<UniversalComponentSpec>): ValidationResult {
  const errors: string[] = [];
  if (!spec.id) errors.push("id is required");
  if (!spec.kind) errors.push("kind is required");
  if (!spec.version) errors.push("version is required");
  if (spec.dir && !["rtl", "ltr"].includes(spec.dir)) errors.push("dir must be rtl or ltr");
  if (spec.locale && !["ar", "en"].includes(spec.locale)) errors.push("locale must be ar or en");
  return { valid: errors.length === 0, errors };
}

export function getDefaultSpec(kind: UISDKKind, overrides: Partial<UniversalComponentSpec> = {}): UISDKSpec {
  const universal = createUniversalSpec(kind, overrides);
  if (kind === "UnifiedLayoutShell") {
    return {
      ...universal,
      layout: createDefaultLayout({ sizing: { width: "fill", height: "viewport", minWidth: "fit", maxWidth: "fill", minHeight: "viewport", maxHeight: "viewport", aspectRatio: "none" } }),
      layoutOverrides: {},
      dir: "rtl",
      headerHeight: 72,
      sidebarWidth: 280,
      sidebarCollapsed: false,
      sidebarCollapsible: true,
      statusBarHeight: 32,
      mobileBreakpoint: 720,
      persistKey: "",
    };
  }
  const coreKinds: UISDKKind[] = ["SurfaceCard", "PrimaryButton", "SecondaryButton", "IconButton", "IconBadge", "CountBadge", "StatusPill", "Divider", "Typography", "ScrollContainer"];
  if (coreKinds.includes(kind)) {
    return { ...universal, tone: "neutral", size: "medium", elevation: "low", emphasis: "solid", iconToken: "", fullWidth: false, alignSelf: "start", shrink: 1, lineClamp: 0, elevationLevel: "low" };
  }

  const inputKinds: UISDKKind[] = ["SearchableSelectBase", "BranchSearchSelect", "FiscalYearSearchSelect", "MultiSearchSelect", "GlobalSearchInput", "InlineFilterSearch", "DateInput", "DateRangeFilter", "FilterToolbar", "FormFieldWrapper"];
  if (inputKinds.includes(kind)) {
    const searchable = ["SearchableSelectBase", "BranchSearchSelect", "FiscalYearSearchSelect", "MultiSearchSelect"].includes(kind);
    return {
      ...universal,
      name: kind,
      value: null,
      defaultValue: null,
      readOnly: false,
      invalid: false,
      dirty: false,
      required: false,
      placeholderKey: "search.placeholder",
      validationRules: [],
      debounceMs: 250,
      labelPlacement: "top",
      colSpan: 1,
      wrapMode: "wrap",
      dropdownPlacement: "auto",
      ...(searchable ? { dataSource: "local" as const, searchEnabled: true, normalizeArabic: true, removeDiacritics: true, synonymExpansion: false, multiple: kind === "MultiSearchSelect", async: false } : {}),
    };
  }

  const navigationKinds: UISDKKind[] = ["TopAppBar", "BrandIdentity", "NavActionItem", "UserProfileDropdown", "HelpButton", "WorkspaceTabBar", "ClosableTab", "Breadcrumb"];
  if (navigationKinds.includes(kind)) {
    return { ...universal, routeTarget: "/", active: false, badgeCount: 0, sticky: kind === "TopAppBar", items: [], overflowMode: "scroll", heightToken: "space.xl", dockEdge: "top", maxWidthConstraint: "page", collapseAtBreakpoint: "md" };
  }

  const appsKinds: UISDKKind[] = ["SectionHeader", "MostVisitedChip", "FavoriteScreenChip", "AppTileCard", "AppsGrid", "QuickAccessRow", "DraggableAppWrapper"];
  if (appsKinds.includes(kind)) {
    return { ...universal, appId: "", workspaceId: "", pinned: false, visitCount: 0, columns: 5, draggable: kind === "DraggableAppWrapper", reorderChannel: "uisdk.apps.reorder", rowHeight: "regular", autoFlow: "row", tileAspect: 1, reorderMode: "insert" };
  }

  const widgetKinds: UISDKKind[] = ["DashboardHeader", "KpiCard", "KpiValueDisplay", "KpiUnitLabel", "WidgetToolbar", "ChartWidgetCard", "DashboardGrid", "SystemFooter"];
  if (widgetKinds.includes(kind)) {
    return { ...universal, widgetId: kind, refreshIntervalSec: 60, lastUpdatedAt: null, formatPattern: "#,##0.##", unitKey: "", exportable: true, breakpoints: [{ minWidth: 0, columns: 1 }, { minWidth: 720, columns: 2 }, { minWidth: 1200, columns: 4 }], gridSpan: { colSpan: 1, rowSpan: 1 }, minGridSpan: { colSpan: 1, rowSpan: 1 }, resizableEdges: ["end", "bottom", "corner"], headerLayout: "title-actions", aspectLock: false };
  }

  const dataKinds: UISDKKind[] = [
    "DataTable", "TreeGrid", "PivotGrid", "SmartCommandBar", "SemanticSearchInput",
    "Checkbox", "RadioGroup", "Switch", "TextArea", "NumberInput",
    "StepperWizard", "SplitPane", "AccordionSection", "AttachmentUploader", "SyncStatusBanner",
    "InlineDiagnosticBanner", "ToastAlert", "MessagePopup", "ErrorDialog", "ErrorModal",
  ];
  if (dataKinds.includes(kind)) {
    return {
      ...universal,
      layoutOverrides: {},
      layout: createDefaultLayout(kind === "SyncStatusBanner"
        ? { positioning: { mode: "docked", x: 0, y: 0, zIndex: 20, anchor: "viewport" } }
        : kind === "SmartCommandBar" || kind === "SemanticSearchInput"
          ? { positioning: { mode: "sticky", x: 0, y: 0, zIndex: 10, anchor: "top-start" } }
          : {}),
      open: false,
      dismissible: true,
      backdropMode: "overlay",
      placement: "center",
      durationMs: 0,
      severity: "info",
      requireReason: false,
      viewportMargin: "space.md",
      maxViewportRatio: 0.9,
      drawerWidth: "medium",
      centerOffset: { x: 0, y: 0 },
      backdropBehavior: "dismiss",
    };
  }

  const diagnosticKinds: UISDKKind[] = [
    "InlineDiagnosticBanner",
    "ToastAlert",
    "MessagePopup",
    "ErrorDialog",
    "ErrorModal",
  ];
  if (diagnosticKinds.includes(kind)) {
    return {
      ...universal,
      layoutOverrides: {},
      layout: createDefaultLayout(kind === "InlineDiagnosticBanner"
        ? { sizing: { width: "fill", height: "auto", minWidth: "fit", maxWidth: "fill", minHeight: "fit", maxHeight: "fill", aspectRatio: "none" } }
        : kind === "ToastAlert"
          ? { positioning: { mode: "docked", x: 0, y: 0, zIndex: 80, anchor: "viewport" } }
          : kind === "ErrorModal"
            ? { positioning: { mode: "absolute", x: 0, y: 0, zIndex: 100, anchor: "viewport" } }
            : { positioning: { mode: "absolute", x: 0, y: 0, zIndex: kind === "ErrorDialog" ? 90 : 60, anchor: "center" } }),
      open: false,
      dismissible: kind !== "ErrorModal",
      backdropMode: kind === "ErrorModal" ? "blur" : "overlay",
      placement: "center",
      durationMs: kind === "ToastAlert" ? 5000 : 0,
      severity: "info",
      requireReason: false,
      viewportMargin: "space.md",
      maxViewportRatio: 0.9,
      drawerWidth: "medium",
      centerOffset: { x: 0, y: 0 },
      backdropBehavior: kind === "ErrorModal" ? "block" : "dismiss",
    };
  }

  return { ...universal, open: false, dismissible: true, backdropMode: "overlay", placement: kind === "Tooltip" ? "top" : "center", durationMs: kind === "ToastNotification" ? 4000 : 0, severity: "info", requireReason: kind === "ConfirmDialog", viewportMargin: "space.md", maxViewportRatio: 0.9, drawerWidth: "medium", centerOffset: { x: 0, y: 0 }, backdropBehavior: "dismiss" };
}

const allKinds: UISDKKind[] = [
  "SurfaceCard", "PrimaryButton", "SecondaryButton", "IconButton", "IconBadge", "CountBadge", "StatusPill", "Divider", "Typography", "ScrollContainer",
  "UnifiedLayoutShell",
  "SearchableSelectBase", "BranchSearchSelect", "FiscalYearSearchSelect", "MultiSearchSelect", "GlobalSearchInput", "InlineFilterSearch", "DateInput", "DateRangeFilter", "FilterToolbar", "FormFieldWrapper",
  "TopAppBar", "BrandIdentity", "NavActionItem", "UserProfileDropdown", "HelpButton", "WorkspaceTabBar", "ClosableTab", "Breadcrumb",
  "SectionHeader", "MostVisitedChip", "FavoriteScreenChip", "AppTileCard", "AppsGrid", "QuickAccessRow", "DraggableAppWrapper",
  "DashboardHeader", "KpiCard", "KpiValueDisplay", "KpiUnitLabel", "WidgetToolbar", "ChartWidgetCard", "DashboardGrid", "SystemFooter",
  "ConfirmDialog", "CustomizeDrawer", "ModalSheet", "ToastNotification", "Tooltip", "EmptyState", "SkeletonLoader",
  "DataTable", "TreeGrid", "PivotGrid", "SmartCommandBar", "SemanticSearchInput",
  "Checkbox", "RadioGroup", "Switch", "TextArea", "NumberInput",
  "StepperWizard", "SplitPane", "AccordionSection", "AttachmentUploader", "SyncStatusBanner",
  "InlineDiagnosticBanner", "ToastAlert", "MessagePopup", "ErrorDialog", "ErrorModal",
];

export const UISDK_DEFAULT_SPECS: Record<UISDKKind, UISDKSpec> =
  Object.fromEntries(allKinds.map((kind) => [kind, getDefaultSpec(kind)])) as Record<UISDKKind, UISDKSpec>;
