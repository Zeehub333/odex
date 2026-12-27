import type { CatalogKind, CatalogSeverity, CatalogCategory } from "../../shared/diagnostics/contracts";
import type { FreeLayoutContract } from "./layout";

export type DiagnosticSurfaceKind =
  | "InlineDiagnosticBanner"
  | "ToastAlert"
  | "MessagePopup"
  | "ErrorDialog"
  | "ErrorModal";

export interface DiagnosticSurfaceContract {
  code: string;
  category: CatalogCategory | "LGC";
  kind: CatalogKind;
  severity: CatalogSeverity;
  messageAr: string;
  hintOnly: string;
  resolutionAr: string;
  verifyStepAr: string;
  blocking: boolean;
  layout: FreeLayoutContract;
  layoutOverrides: Partial<FreeLayoutContract>;
  correlationId?: string;
}

export interface SeverityRoutingPolicy {
  low: { primary: "ToastAlert"; fallback: "InlineDiagnosticBanner" };
  medium: { contextual: "MessagePopup"; transient: "ToastAlert" };
  high: { primary: "ErrorDialog" };
  critical: { primary: "ErrorModal"; escalateBlockingLgc: true };
}

export type DiagnosticTargetSlot =
  | "surface-inline"
  | "toast-stack"
  | "overlay-portal"
  | "blocking-stage";

export interface DiagnosticRouteDecision {
  surfaceKind: DiagnosticSurfaceKind;
  channel: "inline-or-toast" | "contextual-popup" | "decision-dialog" | "blocking-modal";
  workspaceId: string;
  routeKey: string;
  targetSlot: DiagnosticTargetSlot;
  dedupeKey: string;
  priority: "low" | "medium" | "high" | "critical";
  preemptToastStack: boolean;
  blocking: boolean;
  xamlComponent: DiagnosticSurfaceKind;
  xamlContract: Record<string, unknown>;
  diagnostics: string[];
}

export const severityRoutingPolicy: SeverityRoutingPolicy = {
  low: { primary: "ToastAlert", fallback: "InlineDiagnosticBanner" },
  medium: { contextual: "MessagePopup", transient: "ToastAlert" },
  high: { primary: "ErrorDialog" },
  critical: { primary: "ErrorModal", escalateBlockingLgc: true },
};

export function routeDiagnosticSurface(
  diagnostic: Pick<DiagnosticSurfaceContract, "severity" | "blocking" | "category">,
  hasElementContext = false,
): DiagnosticSurfaceKind {
  if (diagnostic.category === "LGC" && diagnostic.blocking) {
    return "ErrorModal";
  }
  if (diagnostic.severity === "critical") return "ErrorModal";
  if (diagnostic.severity === "high") return "ErrorDialog";
  if (diagnostic.severity === "medium") {
    return hasElementContext ? "MessagePopup" : "ToastAlert";
  }
  return hasElementContext ? "InlineDiagnosticBanner" : "ToastAlert";
}
