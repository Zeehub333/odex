import { createLogicDiagnostic, lookupDiagnosticCode, type DiagnosticItem } from "../../packages/shared/diagnostics/contracts";
import type {
  DiagnosticRouteDecision,
  DiagnosticSurfaceKind,
  DiagnosticTargetSlot,
} from "../../packages/uisdk/contracts/diagnostic_surface";
import { replaceRexUrlParams } from "./url_template";
import type { LifecycleStage } from "../../packages/shared/lifecycle/contracts";
import { createLifecycleCheckpoint } from "./lifecycle_graph";

export type DiagnosticRouteContext = {
  workspaceId?: string;
  routeKey?: string;
  anchorRef?: string;
  targetSlot?: DiagnosticTargetSlot;
  correlationId?: string;
  blocking?: boolean;
};

export type DiagnosticHistoryEntry = {
  code: string;
  correlationId: string;
  severity: "low" | "medium" | "high" | "critical";
  surfaceKind: DiagnosticSurfaceKind;
  targetSlot: DiagnosticTargetSlot;
  timestamp: number;
};

export type ApplicationDiagnosticContext = {
  appId: string;
  sharedDefinitionPath: string;
  appDefinitionPath: string;
};

export function createNetworkDiagnostic(
  code: "LGC-NET-HOST-CONFLICT" | "LGC-NET-PROBE-FAILED",
  host: string,
  status: "warning" | "error" = "warning",
): { diagnostic: DiagnosticItem; resolution_ar: string; verify_step_ar: string } {
  const resolutionAr = "راجع قاعدة الأولوية للحظر والسماح.";
  const verifyStepAr = "تحقق من تطابق المضيف في قائمتَي السماح والحظر.";
  return {
    diagnostic: createLogicDiagnostic(
      code,
      status,
      "logic",
      "core/network",
      0,
      0,
      `Network diagnostic for ${host}`,
      `تشخيص شبكة للمضيف ${host}`,
      resolutionAr,
      resolutionAr,
      verifyStepAr,
    ),
    resolution_ar: resolutionAr,
    verify_step_ar: verifyStepAr,
  };
}

export type LifecycleRouteState = {
  stage: LifecycleStage;
  correlationId: string;
  status: "pending" | "running" | "verified" | "failed" | "completed";
  diagnosticCode?: string;
};

export function createLifecycleRouteState(
  stage: LifecycleStage,
  correlationId: string,
  status: LifecycleRouteState["status"] = "pending",
  diagnosticCode?: string,
): LifecycleRouteState {
  const checkpoint = createLifecycleCheckpoint(stage, correlationId, status, diagnosticCode);
  return {
    stage: checkpoint.stage,
    correlationId: checkpoint.correlationId,
    status: checkpoint.status,
    ...(checkpoint.diagnosticCode ? { diagnosticCode: checkpoint.diagnosticCode } : {}),
  };
}

export class DiagnosticRouter {
  private queue: DiagnosticRouteDecision[] = [];
  private history: DiagnosticHistoryEntry[] = [];
  private seen = new Set<string>();

  public route(
    diagnostic: DiagnosticItem,
    context: DiagnosticRouteContext = {},
  ): DiagnosticRouteDecision {
    const catalogEntry = lookupDiagnosticCode(diagnostic.code);
    const catalogSeverity = catalogEntry?.severity;
    const severity =
      catalogSeverity ??
      (diagnostic.severity === "warning"
        ? "low"
        : diagnostic.category === "LGC"
          ? "high"
          : "medium");

    const workspaceId = context.workspaceId ?? "default";
    const routeKey = context.routeKey ?? "diagnostics";
    const correlationId =
      context.correlationId ?? `diagnostic-${diagnostic.code}-${diagnostic.line}-${diagnostic.column}`;
    const dedupeKey = `${diagnostic.code}:${correlationId}`;

    let surfaceKind: DiagnosticSurfaceKind;
    let channel: DiagnosticRouteDecision["channel"];
    let targetSlot: DiagnosticTargetSlot;

    if (diagnostic.category === "LGC" && context.blocking) {
      surfaceKind = "ErrorModal";
      channel = "blocking-modal";
      targetSlot = "blocking-stage";
    } else if (severity === "critical") {
      surfaceKind = "ErrorModal";
      channel = "blocking-modal";
      targetSlot = "blocking-stage";
    } else if (severity === "high") {
      surfaceKind = "ErrorDialog";
      channel = "decision-dialog";
      targetSlot = "overlay-portal";
    } else if (severity === "medium") {
      surfaceKind = context.anchorRef ? "MessagePopup" : "ToastAlert";
      channel = "contextual-popup";
      targetSlot = context.anchorRef ? "overlay-portal" : "toast-stack";
    } else {
      surfaceKind = context.anchorRef ? "InlineDiagnosticBanner" : "ToastAlert";
      channel = "inline-or-toast";
      targetSlot = context.anchorRef ? "surface-inline" : "toast-stack";
    }

    const xamlContract: Record<string, unknown> = {
      code: diagnostic.code,
      category: diagnostic.category,
      severity,
      messageAr: diagnostic.message_ar,
      hintOnly: diagnostic.hint_only,
      resolutionAr: diagnostic.resolution_ar,
      verifyStepAr: diagnostic.verify_step_ar,
      workspaceId,
      routeKey,
      targetSlot,
      correlationId,
      dedupeKey,
    };

    const decision: DiagnosticRouteDecision = {
      surfaceKind,
      channel,
      workspaceId,
      routeKey,
      targetSlot,
      dedupeKey,
      priority: severity,
      preemptToastStack: severity === "critical" || (diagnostic.category === "LGC" && Boolean(context.blocking)),
      blocking: severity === "critical" || (diagnostic.category === "LGC" && Boolean(context.blocking)),
      xamlComponent: surfaceKind,
      xamlContract,
      diagnostics: [],
    };

    if (!this.seen.has(dedupeKey)) {
      this.seen.add(dedupeKey);
      this.queue.push(decision);
      if (decision.preemptToastStack) {
        this.queue = [decision, ...this.queue.filter((item) => item.dedupeKey !== dedupeKey)];
      }
    }

    this.history.push({
      code: diagnostic.code,
      correlationId,
      severity,
      surfaceKind,
      targetSlot,
      timestamp: Date.now(),
    });

    return decision;
  }

  public dequeue(): DiagnosticRouteDecision | undefined {
    return this.queue.shift();
  }

  public clearDeduplication(): void {
    this.seen.clear();
  }

  public getHistory(): readonly DiagnosticHistoryEntry[] {
    return this.history;
  }

  public getQueue(): readonly DiagnosticRouteDecision[] {
    return this.queue;
  }

  public createShareableUrl(
    diagnostic: DiagnosticItem,
    rawUrl: string,
  ): string {
    const catalogEntry = lookupDiagnosticCode(diagnostic.code);
    const catalogSeverity = catalogEntry?.severity;
    const severity =
      catalogSeverity ??
      (diagnostic.severity === "warning" ? "low" : "medium");

    return replaceRexUrlParams(rawUrl, {
      diag: diagnostic.code,
      severity,
    });
  }

  public updateModalUrl(
    rawUrl: string,
    modalId: string | null,
  ): string {
    return replaceRexUrlParams(rawUrl, { modal: modalId });
  }
}
