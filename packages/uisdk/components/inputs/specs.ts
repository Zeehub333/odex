import { createUniversalSpec, validateUniversalSpec, type InputFieldMixin, type SelectableSourceMixin, type UISDKKind, type ValidationResult } from "../specs";

export type InputComponentKind = Extract<UISDKKind, "SearchableSelectBase" | "BranchSearchSelect" | "FiscalYearSearchSelect" | "MultiSearchSelect" | "GlobalSearchInput" | "InlineFilterSearch" | "DateInput" | "DateRangeFilter" | "FilterToolbar" | "FormFieldWrapper">;
export type InputComponentSpec = ReturnType<typeof createUniversalSpec> & InputFieldMixin & Partial<SelectableSourceMixin>;

export function createInputDefault(kind: InputComponentKind, overrides: Partial<InputComponentSpec> = {}): InputComponentSpec {
  const searchable = ["SearchableSelectBase", "BranchSearchSelect", "FiscalYearSearchSelect", "MultiSearchSelect"].includes(kind);
  return {
    ...createUniversalSpec(kind),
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
    ...overrides,
  };
}

export function validateInputSpec(spec: Partial<InputComponentSpec>): ValidationResult {
  const universal = validateUniversalSpec(spec);
  const errors = [...universal.errors];
  if (spec.required && spec.readOnly) errors.push("required and readOnly cannot both be true");
  if (spec.invalid && !spec.validationRules?.length) errors.push("invalid fields should provide validationRules");
  if (spec.debounceMs !== undefined && spec.debounceMs < 0) errors.push("debounceMs cannot be negative");
  return { valid: errors.length === 0, errors };
}

export const createDefaultSearchableSelectBaseSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("SearchableSelectBase", overrides);
export const createDefaultBranchSearchSelectSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("BranchSearchSelect", overrides);
export const createDefaultFiscalYearSearchSelectSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("FiscalYearSearchSelect", overrides);
export const createDefaultMultiSearchSelectSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("MultiSearchSelect", overrides);
export const createDefaultGlobalSearchInputSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("GlobalSearchInput", overrides);
export const createDefaultInlineFilterSearchSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("InlineFilterSearch", overrides);
export const createDefaultDateInputSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("DateInput", overrides);
export const createDefaultDateRangeFilterSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("DateRangeFilter", overrides);
export const createDefaultFilterToolbarSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("FilterToolbar", overrides);
export const createDefaultFormFieldWrapperSpec = (overrides: Partial<InputComponentSpec> = {}) => createInputDefault("FormFieldWrapper", overrides);

export const validateSearchableSelectBaseSpec = validateInputSpec;
export const validateBranchSearchSelectSpec = validateInputSpec;
export const validateFiscalYearSearchSelectSpec = validateInputSpec;
export const validateMultiSearchSelectSpec = validateInputSpec;
export const validateGlobalSearchInputSpec = validateInputSpec;
export const validateInlineFilterSearchSpec = validateInputSpec;
export const validateDateInputSpec = validateInputSpec;
export const validateDateRangeFilterSpec = validateInputSpec;
export const validateFilterToolbarSpec = validateInputSpec;
export const validateFormFieldWrapperSpec = validateInputSpec;
