export type WorkspaceRuleResourceKind =
  | "docs"
  | "records"
  | "reports"
  | "prints";

export interface WorkspaceRuleReference {
  ruleKey: string;
  resourceKind: WorkspaceRuleResourceKind;
  resourceId: string;
  workspaceName: string;
  checksum?: string;
  drifted?: boolean;
}

export interface WorkspaceRuleConsumption {
  ruleKey: string;
  resourceKind: WorkspaceRuleResourceKind;
  source: "data.db";
  status: "synced" | "drifted";
  resolutionAr?: string;
  verifyStepAr?: string;
}

export function resolveWorkspaceRule(
  reference: WorkspaceRuleReference,
  databaseStatus: "synced" | "drifted",
): WorkspaceRuleConsumption {
  const consumption: WorkspaceRuleConsumption = {
    ruleKey: reference.ruleKey,
    resourceKind: reference.resourceKind,
    source: "data.db",
    status: databaseStatus,
  };
  if (databaseStatus === "drifted") {
    consumption.resolutionAr =
      "راجع checksum المتاح في OSM وdata.db، نفّذ dry-run ثم sync قبل تشغيل المورد الحسّاس.";
    consumption.verifyStepAr =
      "نفّذ osm rules sync <packageName> --dry-run وتأكد أن حالة القاعدة أصبحت unchanged.";
  }
  return consumption;
}
