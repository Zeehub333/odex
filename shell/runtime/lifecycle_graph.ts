import type {
  AppEntityBinding,
  AppWorkspaceLinkContract,
  LifecycleCheckpoint,
  LifecycleStage,
  PackageLinkageManifest,
  SystemLifecycleGraph,
  WorkspaceTriggerContract,
} from "../../packages/shared/lifecycle/contracts";

export const SYSTEM_LIFECYCLE_STAGES: LifecycleStage[] = [
  "bootstrap",
  "migrate",
  "workspace-discovery",
  "app-wiring",
  "runtime-routing",
  "teardown-audit",
];

export function createLifecycleCheckpoint(
  stage: LifecycleStage,
  correlationId: string,
  status: LifecycleCheckpoint["status"] = "pending",
  diagnosticCode?: string,
): LifecycleCheckpoint {
  return {
    stage,
    status,
    correlationId,
    timestamp: new Date().toISOString(),
    ...(diagnosticCode ? { diagnosticCode } : {}),
  };
}

export function createSystemLifecycleGraph(input: {
  packageId: string;
  sqliteDbRef: string;
  linkage: PackageLinkageManifest;
  appBindings?: AppEntityBinding[];
  workspaceTriggers?: WorkspaceTriggerContract[];
  appWorkspaceLinks?: AppWorkspaceLinkContract[];
  checkpoints?: LifecycleCheckpoint[];
}): SystemLifecycleGraph {
  return {
    packageId: input.packageId,
    sqliteDbRef: input.sqliteDbRef,
    stages: SYSTEM_LIFECYCLE_STAGES,
    linkage: input.linkage,
    appBindings: input.appBindings ?? [],
    workspaceTriggers: input.workspaceTriggers ?? [],
    appWorkspaceLinks: input.appWorkspaceLinks ?? [],
    checkpoints: input.checkpoints ?? [],
  };
}
