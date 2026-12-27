import { createUniversalSpec, validateUniversalSpec, type ValidationResult } from "../specs";
import { createDefaultLayout, type FreeLayoutContract } from "../../contracts/layout";
import type { CatalogCategory, CatalogSeverity } from "../../../shared/diagnostics/contracts";
import type { DiagnosticSurfaceContract } from "../../contracts/diagnostic_surface";

export interface InlineDiagnosticBannerSpec extends DiagnosticSurfaceContract {
  surfaceKind: "InlineDiagnosticBanner";
  universal: ReturnType<typeof createUniversalSpec>;
  dismissible: boolean;
  anchorRef: string;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
}

export interface ToastAlertSpec extends DiagnosticSurfaceContract {
  surfaceKind: "ToastAlert";
  universal: ReturnType<typeof createUniversalSpec>;
  durationMs: number;
  pauseOnHover: boolean;
  stackLimit: number;
  positionToken: string;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
}

export interface MessagePopupSpec extends DiagnosticSurfaceContract {
  surfaceKind: "MessagePopup";
  universal: ReturnType<typeof createUniversalSpec>;
  titleAr: string;
  placement: "top" | "bottom" | "start" | "end";
  showVerifyStep: boolean;
  autoClose: boolean;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
}

export interface ErrorDialogSpec extends DiagnosticSurfaceContract {
  surfaceKind: "ErrorDialog";
  universal: ReturnType<typeof createUniversalSpec>;
  actions: Array<"retry" | "acknowledge" | "copyCode">;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
}

export interface ErrorModalSpec extends DiagnosticSurfaceContract {
  surfaceKind: "ErrorModal";
  universal: ReturnType<typeof createUniversalSpec>;
  allowEscClose: false;
  correlationId: string;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
}

export type DiagnosticSurfaceSpecKind = "InlineDiagnosticBanner" | "ToastAlert" | "MessagePopup" | "ErrorDialog" | "ErrorModal";

export function validateDiagnosticSurface(
  spec: Partial<DiagnosticSurfaceContract>,
): ValidationResult {
  const errors: string[] = [];
  if (!spec.code) errors.push("code is required");
  if (!spec.category) errors.push("category is required");
  if (!spec.severity || !["low", "medium", "high", "critical"].includes(spec.severity)) {
    errors.push("severity is invalid");
  }
  if (!spec.messageAr) errors.push("messageAr is required");
  return { valid: errors.length === 0, errors };
}

export function createDefaultInlineDiagnosticBannerSpec(
  overrides: Partial<InlineDiagnosticBannerSpec> = {},
): InlineDiagnosticBannerSpec {
  return {
    surfaceKind: "InlineDiagnosticBanner",
    universal: createUniversalSpec("InlineDiagnosticBanner"),
    code: "",
    category: "UI",
    kind: "warning",
    severity: "low",
    messageAr: "",
    hintOnly: "",
    resolutionAr: "",
    verifyStepAr: "",
    blocking: false,
    dismissible: true,
    anchorRef: "",
    layout: createDefaultLayout({ sizing: { width: "fill", height: "auto", minWidth: "fit", maxWidth: "fill", minHeight: "fit", maxHeight: "fill", aspectRatio: "none" } }),
    layoutOverrides: {},
    ...overrides,
  };
}

export function validateInlineDiagnosticBannerSpec(spec: Partial<InlineDiagnosticBannerSpec>): ValidationResult {
  const result = validateDiagnosticSurface(spec);
  if (!spec.anchorRef) result.errors.push("anchorRef is required");
  return { valid: result.errors.length === 0, errors: result.errors };
}

export function createDefaultToastAlertSpec(
  overrides: Partial<ToastAlertSpec> = {},
): ToastAlertSpec {
  return {
    surfaceKind: "ToastAlert",
    universal: createUniversalSpec("ToastAlert"),
    code: "",
    category: "UNC",
    kind: "warning",
    severity: "low",
    messageAr: "",
    hintOnly: "",
    resolutionAr: "",
    verifyStepAr: "",
    blocking: false,
    durationMs: 5000,
    pauseOnHover: true,
    stackLimit: 3,
    positionToken: "toast.bottom-end",
    layout: createDefaultLayout({ positioning: { mode: "docked", x: 0, y: 0, zIndex: 80, anchor: "viewport" } }),
    layoutOverrides: {},
    ...overrides,
  };
}

export function validateToastAlertSpec(spec: Partial<ToastAlertSpec>): ValidationResult {
  const result = validateDiagnosticSurface(spec);
  if (spec.durationMs !== undefined && spec.durationMs < 0) result.errors.push("durationMs cannot be negative");
  if (spec.stackLimit !== undefined && spec.stackLimit < 1) result.errors.push("stackLimit must be at least 1");
  return { valid: result.errors.length === 0, errors: result.errors };
}

export function createDefaultMessagePopupSpec(
  overrides: Partial<MessagePopupSpec> = {},
): MessagePopupSpec {
  return {
    surfaceKind: "MessagePopup",
    universal: createUniversalSpec("MessagePopup"),
    code: "",
    category: "UI",
    kind: "warning",
    severity: "medium",
    messageAr: "",
    hintOnly: "",
    resolutionAr: "",
    verifyStepAr: "",
    blocking: false,
    titleAr: "",
    placement: "bottom",
    showVerifyStep: true,
    autoClose: true,
    layout: createDefaultLayout({ positioning: { mode: "absolute", x: 0, y: 0, zIndex: 60, anchor: "top-start" } }),
    layoutOverrides: {},
    ...overrides,
  };
}

export function validateMessagePopupSpec(spec: Partial<MessagePopupSpec>): ValidationResult {
  const result = validateDiagnosticSurface(spec);
  if (spec.placement && !["top", "bottom", "start", "end"].includes(spec.placement)) result.errors.push("placement is invalid");
  return { valid: result.errors.length === 0, errors: result.errors };
}

export function createDefaultErrorDialogSpec(
  overrides: Partial<ErrorDialogSpec> = {},
): ErrorDialogSpec {
  return {
    surfaceKind: "ErrorDialog",
    universal: createUniversalSpec("ErrorDialog"),
    code: "",
    category: "UNC",
    kind: "error",
    severity: "high",
    messageAr: "",
    hintOnly: "",
    resolutionAr: "",
    verifyStepAr: "",
    blocking: false,
    actions: ["retry", "acknowledge", "copyCode"],
    layout: createDefaultLayout({ positioning: { mode: "absolute", x: 0, y: 0, zIndex: 90, anchor: "center" } }),
    layoutOverrides: {},
    ...overrides,
  };
}

export function validateErrorDialogSpec(spec: Partial<ErrorDialogSpec>): ValidationResult {
  const result = validateDiagnosticSurface(spec);
  if (spec.severity !== "high") result.errors.push("ErrorDialog requires high severity");
  if (!spec.actions?.length) result.errors.push("at least one error action is required");
  return { valid: result.errors.length === 0, errors: result.errors };
}

export function createDefaultErrorModalSpec(
  overrides: Partial<ErrorModalSpec> = {},
): ErrorModalSpec {
  return {
    surfaceKind: "ErrorModal",
    universal: createUniversalSpec("ErrorModal"),
    code: "",
    category: "OSM",
    kind: "error",
    severity: "critical",
    messageAr: "",
    hintOnly: "",
    resolutionAr: "",
    verifyStepAr: "",
    blocking: true,
    allowEscClose: false,
    correlationId: "",
    layout: createDefaultLayout({ positioning: { mode: "absolute", x: 0, y: 0, zIndex: 100, anchor: "viewport" } }),
    layoutOverrides: {},
    ...overrides,
  };
}

export function validateErrorModalSpec(spec: Partial<ErrorModalSpec>): ValidationResult {
  const result = validateDiagnosticSurface(spec);
  if (spec.severity !== "critical") result.errors.push("ErrorModal requires critical severity");
  if (!spec.blocking) result.errors.push("ErrorModal must block continuation");
  if (spec.allowEscClose !== false) result.errors.push("allowEscClose must remain false");
  if (!spec.correlationId) result.errors.push("correlationId is required");
  return { valid: result.errors.length === 0, errors: result.errors };
}
