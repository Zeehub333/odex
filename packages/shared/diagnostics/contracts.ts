export type Severity = "error" | "warning";

export type DiagnosticSource =
  | "osm"
  | "go"
  | "typescript"
  | "xml"
  | "browser"
  | "logic";

export const DIAGNOSTIC_CODES = {
  OSM_ERROR: "OSM-E001",
  OSM_WARNING: "OSM-W001",
  UI_ERROR: "UI-E001",
  UI_WARNING: "UI-W001",
  UNC_ERROR: "UNC-E001",
  UNC_WARNING: "UNC-W001",
  LGC_ERROR: "LGC-E001",
  LGC_WARNING: "LGC-W001",
} as const;

export type DiagnosticCode =
  | (typeof DIAGNOSTIC_CODES)[keyof typeof DIAGNOSTIC_CODES]
  | string;

export interface DiagnosticItem {
  code: DiagnosticCode;
  severity: Severity;
  source: DiagnosticSource;
  category?: CatalogCategory | "LGC";
  file: string;
  line: number;
  column: number;
  message_raw: string;
  message_ar: string;
  hint_only: string;
  resolution_ar: string;
  verify_step_ar: string;
}

export interface RawDiagnosticInput {
  source: DiagnosticSource;
  payload: string;
  file?: string;
  line?: number;
  column?: number;
  timestamp?: string;
}

export type CatalogCategory = "OSM" | "UI" | "UNC";
export type CatalogKind = "error" | "warning";
export type CatalogSeverity = "critical" | "high" | "medium" | "low";

export interface CatalogEntry {
  code: string;
  category: CatalogCategory;
  kind: CatalogKind;
  severity: CatalogSeverity;
  match_patterns: string[];
  message_ar: string;
  hint_only: string;
  resolution_ar: string;
  verify_step_ar: string;
}

export interface DiagnosticCatalog {
  category_policy: {
    LGC: {
      dynamic_source: "rules";
      fixed_entries: false;
    };
  };
  entries: CatalogEntry[];
}

import diagnosticCatalogJson from "./catalog.json";

const diagnosticCatalog = diagnosticCatalogJson as DiagnosticCatalog;
const catalogByCode = new Map<string, CatalogEntry>();

for (const entry of diagnosticCatalog.entries) {
  if (catalogByCode.has(entry.code)) {
    throw new Error(`Duplicate diagnostic code: ${entry.code}`);
  }
  catalogByCode.set(entry.code, entry);
}

export function lookupDiagnosticCode(code: string): CatalogEntry | undefined {
  return catalogByCode.get(code);
}

export interface DiagnosticDisplayView {
  code: string;
  severity: Severity;
  catalogSeverity: CatalogSeverity | undefined;
  source: DiagnosticSource;
  messageRaw: string;
  messageAr: string;
  hintOnly: string;
  resolutionAr: string;
  verifyStepAr: string;
}

export function translateDiagnostic(
  code: string,
  raw: string,
  source: DiagnosticSource,
  kind: Severity = "error",
): DiagnosticDisplayView {
  const entry = lookupDiagnosticCode(code);
  return {
    code,
    severity: entry?.kind ?? kind,
    catalogSeverity: entry?.severity,
    source,
    messageRaw: raw,
    messageAr: entry?.message_ar ?? raw,
    hintOnly: entry?.hint_only ?? "",
    resolutionAr: entry?.resolution_ar ?? "",
    verifyStepAr: entry?.verify_step_ar ?? "",
  };
}

export function formatDiagnosticForDisplay(
  diagnostic: DiagnosticItem,
): DiagnosticDisplayView {
  return translateDiagnostic(
    diagnostic.code,
    diagnostic.message_raw,
    diagnostic.source,
    diagnostic.severity,
  );
}

export function matchDiagnosticByPattern(
  category: CatalogCategory,
  raw: string,
): CatalogEntry | undefined {
  const text = raw.toLowerCase();
  return diagnosticCatalog.entries.find((entry) =>
    entry.category === category &&
    entry.match_patterns.some((pattern) => text.includes(pattern.toLowerCase())),
  );
}

export function validateDiagnosticCatalog(): {
  valid: boolean;
  errors: string[];
  counts: Record<CatalogCategory, number>;
} {
  const errors: string[] = [];
  const counts: Record<CatalogCategory, number> = { OSM: 0, UI: 0, UNC: 0 };
  const seen = new Set<string>();

  for (const entry of diagnosticCatalog.entries) {
    counts[entry.category]++;
    if (seen.has(entry.code)) errors.push(`Duplicate code: ${entry.code}`);
    seen.add(entry.code);
    if (!entry.resolution_ar) errors.push(`Missing resolution: ${entry.code}`);
    if (!entry.verify_step_ar) errors.push(`Missing verify step: ${entry.code}`);
  }

  for (const category of ["OSM", "UI", "UNC"] as CatalogCategory[]) {
    if (counts[category] !== 25) {
      errors.push(`Expected 25 ${category} entries, got ${counts[category]}`);
    }
  }

  if (diagnosticCatalog.category_policy.LGC.dynamic_source !== "rules") {
    errors.push("LGC must use dynamic rules source");
  }
  if (diagnosticCatalog.category_policy.LGC.fixed_entries !== false) {
    errors.push("LGC must not use fixed catalog entries");
  }

  return { valid: errors.length === 0, errors, counts };
}

export function createLogicDiagnostic(
  code: string,
  severity: Severity,
  source: "logic",
  file: string,
  line: number,
  column: number,
  messageRaw: string,
  messageAr: string,
  hintOnly: string,
  resolutionAr = "",
  verifyStepAr = "",
): DiagnosticItem {
  return createDiagnostic(
    code,
    source,
    file,
    line,
    column,
    messageRaw,
    messageAr,
    hintOnly,
    severity,
    resolutionAr,
    verifyStepAr,
  );
}

export function createDiagnostic(
  code: DiagnosticCode,
  source: DiagnosticSource,
  file: string,
  line: number,
  column: number,
  messageRaw: string,
  messageAr: string,
  hintOnly: string,
  severity?: Severity,
  resolutionAr = "",
  verifyStepAr = "",
): DiagnosticItem {
  const catalogEntry = lookupDiagnosticCode(code);
  const category: CatalogCategory | "LGC" =
    code.startsWith("OSM") ? "OSM"
      : code.startsWith("UI") ? "UI"
        : code.startsWith("UNC") ? "UNC"
          : code.startsWith("LGC") ? "LGC"
            : "UNC";
  return {
    code,
    category,
    severity: catalogEntry?.kind ?? severity ?? (code.endsWith("-W001") ? "warning" : "error"),
    source,
    file: file || "",
    line: Math.max(0, line || 0),
    column: Math.max(0, column || 0),
    message_raw: messageRaw.trim(),
    message_ar: catalogEntry?.message_ar ?? messageAr.trim(),
    hint_only: catalogEntry?.hint_only ?? hintOnly.trim(),
    resolution_ar: catalogEntry?.resolution_ar ?? resolutionAr.trim(),
    verify_step_ar: catalogEntry?.verify_step_ar ?? verifyStepAr.trim(),
  };
}
