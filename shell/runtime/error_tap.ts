import type {
  DiagnosticItem,
} from "../../packages/shared/diagnostics/contracts";
import { createDiagnostic, DIAGNOSTIC_CODES, matchDiagnosticByPattern, translateDiagnostic } from "../../packages/shared/diagnostics/contracts";

type DiagnosticHandler = (diagnostic: DiagnosticItem) => void;

let diagnosticHandler: DiagnosticHandler | null = null;

export function onDiagnostic(handler: DiagnosticHandler): () => void {
  diagnosticHandler = handler;
  return () => {
    if (diagnosticHandler === handler) {
      diagnosticHandler = null;
    }
  };
}

function publish(message: string, file: string, line: number, column: number): void {
  const matched = matchDiagnosticByPattern("UNC", message);
  const code = matched?.code ?? DIAGNOSTIC_CODES.UNC_ERROR;
  const view = translateDiagnostic(code, message, "browser", matched?.kind ?? "error");
  const diagnostic = createDiagnostic(
    view.code,
    "browser",
    file,
    line,
    column,
    message,
    view.messageAr,
    view.hintOnly,
    view.severity,
    view.resolutionAr,
    view.verifyStepAr,
  );
  diagnosticHandler?.(diagnostic);
}

export function installErrorTap(): void {
  window.addEventListener("error", (event: ErrorEvent) => {
    publish(
      event.message || "Unhandled browser error",
      event.filename || "",
      event.lineno || 0,
      event.colno || 0,
    );
  });

  window.addEventListener("unhandledrejection", (event: PromiseRejectionEvent) => {
    const reason = event.reason instanceof Error
      ? `${event.reason.name}: ${event.reason.message}`
      : typeof event.reason === "string"
        ? event.reason
        : "UnhandledPromiseRejection";
    publish(reason, "", 0, 0);
  });
}
