import { createDiagnostic } from "../../packages/shared/diagnostics/contracts";
import { DiagnosticRouter } from "./diagnostic_router";

export const uncRouteExample = new DiagnosticRouter().route(
  createDiagnostic(
    "UNC-E006",
    "browser",
    "src/app.ts",
    21,
    8,
    "fetch failed",
    "فشل طلب شبكة.",
    "افحص endpoint.",
  ),
  {
    workspaceId: "workspace-main",
    routeKey: "/operations",
    anchorRef: "operations-grid",
  },
);

export const osmRouteExample = new DiagnosticRouter().route(
  createDiagnostic(
    "OSM-E001",
    "osm",
    "core/osm/main.go",
    0,
    0,
    "go build failed",
    "فشل بناء Go.",
    "راجع الخطأ في core.",
  ),
  {
    workspaceId: "workspace-system",
    routeKey: "/system/build",
    correlationId: "osm-build-001",
    blocking: true,
  },
);
