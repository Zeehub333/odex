export type LifecycleStage =
  | "bootstrap"
  | "migrate"
  | "workspace-discovery"
  | "app-wiring"
  | "runtime-routing"
  | "teardown-audit";

export type LifecycleStatus =
  | "pending"
  | "running"
  | "verified"
  | "failed"
  | "completed";

export interface LifecycleCheckpoint {
  stage: LifecycleStage;
  status: LifecycleStatus;
  correlationId: string;
  timestamp: string;
  diagnosticCode?: string;
}

export interface PackageLinkageManifest {
  packageId: string;
  entityKeys: string[];
  sqliteDbRef: string;
  workspaceRegistry: {
    sourceFolder: string;
    triggerRegistry: string[];
  };
  appManifests: string[];
  entityBindings: Record<string, string[]>;
  externalAdapters: Array<{
    appId: string;
    adapterId: string;
    contractRef: string;
  }>;
}

export interface WorkspaceTriggerContract {
  triggerId: string;
  workspaceFolder: string;
  resourceKind: "reports" | "docs" | "records";
  action: "open" | "invoke" | "print" | "navigate";
  targetAppId?: string;
  targetPage?: string;
  targetModal?: string;
  contextParams: string[];
}

export interface AppEntityBinding {
  appId: string;
  xamlRef: string;
  entityKeys: string[];
  localDbRef: string;
  externalAdapterIds: string[];
  queryBindings: Record<string, string>;
}

export interface AppWorkspaceLinkContract {
  linkId: string;
  appId: string;
  workspaceFolder: string;
  direction: "app-to-workspace" | "workspace-to-app";
  triggerId: string;
  contextParams: string[];
}

export interface SystemLifecycleGraph {
  packageId: string;
  sqliteDbRef: string;
  stages: LifecycleStage[];
  linkage: PackageLinkageManifest;
  appBindings: AppEntityBinding[];
  workspaceTriggers: WorkspaceTriggerContract[];
  appWorkspaceLinks: AppWorkspaceLinkContract[];
  checkpoints: LifecycleCheckpoint[];
}
