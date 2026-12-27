import { createUniversalSpec, validateUniversalSpec, type UISDKKind, type ValidationResult } from "../specs";
import { createDefaultLayout, type FreeLayoutContract } from "../../contracts/layout";
import {
  createDefaultSemanticSearch,
  validateSemanticSearch,
  type SemanticSearchContract,
} from "../../contracts/semantic_search";

export type DataTableColumn = { id: string; header: string; field: string; sortable?: boolean; filterable?: boolean; widthToken?: string };
export type DataTableRow = Record<string, unknown> & { id?: string };

export type SelectionMode = "none" | "single" | "multi";
export type DataDensity = "compact" | "standard" | "comfortable";

export interface DataTableSpec {
  kind: "DataTable";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  columns: DataTableColumn[];
  rows: DataTableRow[];
  rowKey: string;
  selectionMode: SelectionMode;
  sortState: { field: string; direction: "asc" | "desc" } | null;
  density: DataDensity;
  virtualized: boolean;
  semanticSearch: SemanticSearchContract;
}

export interface TreeGridSpec {
  kind: "TreeGrid";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  treeData: unknown[];
  parentKey?: string;
  primaryKey?: string;
  expandedIds: Array<string | number>;
  orphanIds?: Array<string | number>;
  cycleIds?: Array<string | number>;
  allowReparent?: boolean;
  childCountBadges?: boolean;
  localizationKeys?: {
    expandAll?: string;
    collapseAll?: string;
    orphan?: string;
    cycle?: string;
  };
  lazyLoad: boolean;
  showConnectors: boolean;
  semanticSearch: SemanticSearchContract;
}

export interface PivotGridSpec {
  kind: "PivotGrid";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  rowDimensions: string[];
  columnDimensions: string[];
  measures: string[];
  totals: "none" | "row" | "column" | "both";
  drillDownMode: "none" | "row" | "measure" | "both";
  semanticSearch: SemanticSearchContract;
}

export type SmartCommandBarSpec = {
  kind: "SmartCommandBar";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  query: string;
  searchEngineRef: string;
  mode: "semantic" | "hybrid" | "fuzzy";
  intentHints: string[];
  recentQueries: string[];
  suggestionsLimit: number;
  debounceMs: number;
  rtlNormalize: boolean;
  semanticSearch: SemanticSearchContract;
};

export interface CheckboxSpec {
  kind: "Checkbox";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  checked: boolean;
  indeterminate: boolean;
  label: string;
  description: string;
  required: boolean;
}

export interface RadioGroupSpec {
  kind: "RadioGroup";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  options: Array<{ value: string | number; label: string; disabled?: boolean }>;
  value: string | number | null;
  orientation: "horizontal" | "vertical";
  allowDeselect: boolean;
}

export interface SwitchSpec {
  kind: "Switch";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  checked: boolean;
  onLabel: string;
  offLabel: string;
  loading: boolean;
}

export interface TextAreaSpec {
  kind: "TextArea";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  value: string;
  minRows: number;
  maxRows: number;
  autoResize: boolean;
  maxLength: number | null;
  dirOverride: "rtl" | "ltr" | "auto";
}

export interface NumberInputSpec {
  kind: "NumberInput";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  value: number | null;
  min: number | null;
  max: number | null;
  step: number;
  precision: number;
  thousandSeparator: string;
  allowNegative: boolean;
}

export interface StepperWizardSpec {
  kind: "StepperWizard";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  steps: Array<{ id: string; label: string; description?: string }>;
  activeStep: number;
  linear: boolean;
  allowJump: boolean;
  validationMode: "step" | "submit" | "none";
}

export interface SplitPaneSpec {
  kind: "SplitPane";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  panes: Array<{ id: string; minSize?: number; maxSize?: number }>;
  splitRatio: number;
  collapsible: boolean;
  persistKey: string;
}

export interface AccordionSectionSpec {
  kind: "AccordionSection";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  expanded: boolean;
  collapsible: boolean;
  persistKey: string;
  title: string;
  contentSlot: string;
}

export type AttachmentUploaderSyncState = "offline" | "syncing" | "synced" | "conflict";

export interface AttachmentUploaderSpec {
  kind: "AttachmentUploader";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  acceptedTypes: string[];
  maxFileSizeMb: number;
  multiple: boolean;
  syncState: AttachmentUploaderSyncState;
  pendingCount: number;
  lastSyncAt: string | null;
}

export interface SyncStatusBannerSpec {
  kind: "SyncStatusBanner";
  universal: ReturnType<typeof createUniversalSpec>;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  syncState: AttachmentUploaderSyncState;
  pendingCount: number;
  lastSyncAt: string | null;
}

export type DataFormsKind =
  | "DataTable" | "TreeGrid" | "PivotGrid" | "SmartCommandBar" | "SemanticSearchInput"
  | "Checkbox" | "RadioGroup" | "Switch" | "TextArea" | "NumberInput"
  | "StepperWizard" | "SplitPane" | "AccordionSection" | "AttachmentUploader" | "SyncStatusBanner";

export type DataFormsSpec =
  | DataTableSpec | TreeGridSpec | PivotGridSpec | SmartCommandBarSpec
  | CheckboxSpec | RadioGroupSpec | SwitchSpec | TextAreaSpec | NumberInputSpec
  | StepperWizardSpec | SplitPaneSpec | AccordionSectionSpec | AttachmentUploaderSpec | SyncStatusBannerSpec;

export function createDefaultDataTableSpec(overrides: Partial<DataTableSpec> = {}): DataTableSpec {
  return {
    kind: "DataTable",
    universal: createUniversalSpec("DataTable"),
    layout: createDefaultLayout({ sizing: { width: "fill", height: "auto", minWidth: "fit", maxWidth: "fill", minHeight: "fit", maxHeight: "fill", aspectRatio: "none" } }),
    layoutOverrides: {},
    columns: [],
    rows: [],
    rowKey: "id",
    selectionMode: "none",
    sortState: null,
    density: "standard",
    virtualized: false,
    semanticSearch: createDefaultSemanticSearch(),
    ...overrides,
  };
}

export function validateDataTableSpec(spec: Partial<DataTableSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (!spec.rowKey) errors.push("rowKey is required");
  if (spec.selectionMode && !["none", "single", "multi"].includes(spec.selectionMode)) errors.push("selectionMode is invalid");
  if (spec.density && !["compact", "standard", "comfortable"].includes(spec.density)) errors.push("density is invalid");
  if (spec.semanticSearch) {
    const search = validateSemanticSearch(spec.semanticSearch);
    errors.push(...search.errors);
  }
  return { valid: errors.length === 0, errors };
}

export function createDefaultTreeGridSpec(overrides: Partial<TreeGridSpec> = {}): TreeGridSpec {
  return {
    kind: "TreeGrid",
    universal: createUniversalSpec("TreeGrid"),
    layout: createDefaultLayout(),
    layoutOverrides: {},
    treeData: [],
    parentKey: undefined,
    primaryKey: "id",
    expandedIds: [],
    orphanIds: [],
    cycleIds: [],
    allowReparent: false,
    childCountBadges: true,
    localizationKeys: {
      expandAll: "Expand All",
      collapseAll: "Collapse All",
      orphan: "Orphan",
      cycle: "Cycle",
    },
    lazyLoad: false,
    showConnectors: true,
    semanticSearch: createDefaultSemanticSearch({ preserveAncestors: true }),
    ...overrides,
  };
}

export function validateTreeGridSpec(spec: Partial<TreeGridSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.semanticSearch) errors.push(...validateSemanticSearch(spec.semanticSearch).errors);
  if (spec.allowReparent && spec.treeData && spec.treeData.length > 0 && !spec.parentKey) {
    errors.push("TreeGridSpec.parentKey is required when allowReparent is enabled with treeData");
  }
  return { valid: errors.length === 0, errors };
}

export function createDefaultPivotGridSpec(overrides: Partial<PivotGridSpec> = {}): PivotGridSpec {
  return {
    kind: "PivotGrid",
    universal: createUniversalSpec("PivotGrid"),
    layout: createDefaultLayout({ sizing: { width: "fill", height: "auto", minWidth: "fit", maxWidth: "fill", minHeight: "fit", maxHeight: "fill", aspectRatio: "none" } }),
    layoutOverrides: {},
    rowDimensions: [],
    columnDimensions: [],
    measures: [],
    totals: "both",
    drillDownMode: "row",
    semanticSearch: createDefaultSemanticSearch({ matchDimensionsAndMeasures: true }),
    ...overrides,
  };
}

export function validatePivotGridSpec(spec: Partial<PivotGridSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (!spec.rowDimensions?.length && !spec.columnDimensions?.length) errors.push("at least one pivot dimension is required");
  if (!spec.measures?.length) errors.push("at least one pivot measure is required");
  if (spec.semanticSearch) errors.push(...validateSemanticSearch(spec.semanticSearch).errors);
  return { valid: errors.length === 0, errors };
}

export function createDefaultSmartCommandBarSpec(overrides: Partial<SmartCommandBarSpec> = {}): SmartCommandBarSpec {
  const semanticSearch = createDefaultSemanticSearch({ enabled: true, mode: "hybrid" });
  return {
    kind: "SmartCommandBar",
    universal: createUniversalSpec("SmartCommandBar"),
    layout: createDefaultLayout({ positioning: { mode: "sticky", x: 0, y: 0, zIndex: 10, anchor: "top-start" } }),
    layoutOverrides: {},
    query: "",
    searchEngineRef: semanticSearch.engineRef,
    mode: "hybrid",
    intentHints: [],
    recentQueries: [],
    suggestionsLimit: 8,
    debounceMs: 250,
    rtlNormalize: true,
    semanticSearch,
    ...overrides,
  };
}

export function validateSmartCommandBarSpec(spec: Partial<SmartCommandBarSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.mode && !["semantic", "hybrid", "fuzzy"].includes(spec.mode)) errors.push("mode is invalid");
  if (spec.debounceMs !== undefined && spec.debounceMs < 0) errors.push("debounceMs cannot be negative");
  if (spec.semanticSearch) errors.push(...validateSemanticSearch(spec.semanticSearch).errors);
  return { valid: errors.length === 0, errors };
}

export function createDefaultSemanticSearchInputSpec(overrides: Partial<SmartCommandBarSpec> = {}): SmartCommandBarSpec {
  return { ...createDefaultSmartCommandBarSpec(overrides), kind: "SemanticSearchInput" as "SmartCommandBar" };
}

export function validateSemanticSearchInputSpec(spec: Partial<SmartCommandBarSpec>): ValidationResult {
  return validateSmartCommandBarSpec(spec);
}

export function createDefaultCheckboxSpec(overrides: Partial<CheckboxSpec> = {}): CheckboxSpec {
  return { kind: "Checkbox", universal: createUniversalSpec("Checkbox"), layout: createDefaultLayout(), layoutOverrides: {}, checked: false, indeterminate: false, label: "", description: "", required: false, ...overrides };
}
export function validateCheckboxSpec(spec: Partial<CheckboxSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.checked && spec.indeterminate) errors.push("checked and indeterminate cannot both be true");
  return { valid: errors.length === 0, errors };
}

export function createDefaultRadioGroupSpec(overrides: Partial<RadioGroupSpec> = {}): RadioGroupSpec {
  return { kind: "RadioGroup", universal: createUniversalSpec("RadioGroup"), layout: createDefaultLayout(), layoutOverrides: {}, options: [], value: null, orientation: "vertical", allowDeselect: false, ...overrides };
}
export function validateRadioGroupSpec(spec: Partial<RadioGroupSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.orientation && !["horizontal", "vertical"].includes(spec.orientation)) errors.push("orientation is invalid");
  if (spec.value !== undefined && spec.value !== null && !spec.options?.some((option) => option.value === spec.value)) errors.push("value must match one of the options");
  return { valid: errors.length === 0, errors };
}

export function createDefaultSwitchSpec(overrides: Partial<SwitchSpec> = {}): SwitchSpec {
  return { kind: "Switch", universal: createUniversalSpec("Switch"), layout: createDefaultLayout(), layoutOverrides: {}, checked: false, onLabel: "", offLabel: "", loading: false, ...overrides };
}
export function validateSwitchSpec(spec: Partial<SwitchSpec>): ValidationResult {
  return validateUniversalSpec(spec.universal ?? {});
}

export function createDefaultTextAreaSpec(overrides: Partial<TextAreaSpec> = {}): TextAreaSpec {
  return { kind: "TextArea", universal: createUniversalSpec("TextArea"), layout: createDefaultLayout(), layoutOverrides: {}, value: "", minRows: 3, maxRows: 8, autoResize: true, maxLength: null, dirOverride: "auto", ...overrides };
}
export function validateTextAreaSpec(spec: Partial<TextAreaSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.minRows !== undefined && spec.minRows < 1) errors.push("minRows must be at least 1");
  if (spec.maxRows !== undefined && spec.minRows !== undefined && spec.maxRows < spec.minRows) errors.push("maxRows cannot be less than minRows");
  if (spec.maxLength !== undefined && spec.maxLength !== null && spec.maxLength < 0) errors.push("maxLength cannot be negative");
  if (spec.dirOverride && !["rtl", "ltr", "auto"].includes(spec.dirOverride)) errors.push("dirOverride is invalid");
  return { valid: errors.length === 0, errors };
}

export function createDefaultNumberInputSpec(overrides: Partial<NumberInputSpec> = {}): NumberInputSpec {
  return { kind: "NumberInput", universal: createUniversalSpec("NumberInput"), layout: createDefaultLayout(), layoutOverrides: {}, value: null, min: null, max: null, step: 1, precision: 0, thousandSeparator: ",", allowNegative: true, ...overrides };
}
export function validateNumberInputSpec(spec: Partial<NumberInputSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.min !== null && spec.max !== null && spec.min !== undefined && spec.max !== undefined && spec.max < spec.min) errors.push("max cannot be less than min");
  if (spec.step !== undefined && spec.step <= 0) errors.push("step must be positive");
  if (spec.precision !== undefined && spec.precision < 0) errors.push("precision cannot be negative");
  return { valid: errors.length === 0, errors };
}

export function createDefaultStepperWizardSpec(overrides: Partial<StepperWizardSpec> = {}): StepperWizardSpec {
  return { kind: "StepperWizard", universal: createUniversalSpec("StepperWizard"), layout: createDefaultLayout(), layoutOverrides: {}, steps: [], activeStep: 0, linear: true, allowJump: false, validationMode: "step", ...overrides };
}
export function validateStepperWizardSpec(spec: Partial<StepperWizardSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.activeStep !== undefined && spec.steps && (spec.activeStep < 0 || spec.activeStep >= spec.steps.length)) errors.push("activeStep is outside the steps range");
  if (spec.allowJump && spec.linear) errors.push("allowJump conflicts with linear mode");
  if (spec.validationMode && !["step", "submit", "none"].includes(spec.validationMode)) errors.push("validationMode is invalid");
  return { valid: errors.length === 0, errors };
}

export function createDefaultSplitPaneSpec(overrides: Partial<SplitPaneSpec> = {}): SplitPaneSpec {
  return { kind: "SplitPane", universal: createUniversalSpec("SplitPane"), layout: createDefaultLayout({ responsive: { breakpoints: {}, snapToGrid: true, lockAspect: false, resizable: true, draggable: false } }), layoutOverrides: {}, panes: [], splitRatio: 0.5, collapsible: true, persistKey: "", ...overrides };
}
export function validateSplitPaneSpec(spec: Partial<SplitPaneSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.splitRatio !== undefined && (spec.splitRatio <= 0 || spec.splitRatio >= 1)) errors.push("splitRatio must be between 0 and 1");
  return { valid: errors.length === 0, errors };
}

export function createDefaultAccordionSectionSpec(overrides: Partial<AccordionSectionSpec> = {}): AccordionSectionSpec {
  return { kind: "AccordionSection", universal: createUniversalSpec("AccordionSection"), layout: createDefaultLayout(), layoutOverrides: {}, expanded: false, collapsible: true, persistKey: "", title: "", contentSlot: "content", ...overrides };
}
export function validateAccordionSectionSpec(spec: Partial<AccordionSectionSpec>): ValidationResult {
  return validateUniversalSpec(spec.universal ?? {});
}

export function createDefaultAttachmentUploaderSpec(overrides: Partial<AttachmentUploaderSpec> = {}): AttachmentUploaderSpec {
  return { kind: "AttachmentUploader", universal: createUniversalSpec("AttachmentUploader"), layout: createDefaultLayout(), layoutOverrides: {}, acceptedTypes: [], maxFileSizeMb: 10, multiple: false, syncState: "synced", pendingCount: 0, lastSyncAt: null, ...overrides };
}
export function validateAttachmentUploaderSpec(spec: Partial<AttachmentUploaderSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.maxFileSizeMb !== undefined && spec.maxFileSizeMb <= 0) errors.push("maxFileSizeMb must be positive");
  if (spec.syncState && !["offline", "syncing", "synced", "conflict"].includes(spec.syncState)) errors.push("syncState is invalid");
  if (spec.pendingCount !== undefined && spec.pendingCount < 0) errors.push("pendingCount cannot be negative");
  return { valid: errors.length === 0, errors };
}

export function createDefaultSyncStatusBannerSpec(overrides: Partial<SyncStatusBannerSpec> = {}): SyncStatusBannerSpec {
  return { kind: "SyncStatusBanner", universal: createUniversalSpec("SyncStatusBanner"), layout: createDefaultLayout({ positioning: { mode: "docked", x: 0, y: 0, zIndex: 20, anchor: "viewport" } }), layoutOverrides: {}, syncState: "synced", pendingCount: 0, lastSyncAt: null, ...overrides };
}
export function validateSyncStatusBannerSpec(spec: Partial<SyncStatusBannerSpec>): ValidationResult {
  const errors = validateUniversalSpec(spec.universal ?? {}).errors;
  if (spec.syncState && !["offline", "syncing", "synced", "conflict"].includes(spec.syncState)) errors.push("syncState is invalid");
  if (spec.pendingCount !== undefined && spec.pendingCount < 0) errors.push("pendingCount cannot be negative");
  return { valid: errors.length === 0, errors };
}
