export type EntityDrawerMode = "create" | "edit" | "transfer";
export type EntityTemplateKind = "standard" | "contact" | "report" | "accrual";

export interface EntityDrawerContext {
  packageId: string;
  activeConnectionId: string;
  mode: EntityDrawerMode;
  entityKey?: string;
  registryRef?: string;
  capabilities: {
    isAdmin: boolean;
    locked: boolean;
    inactive: boolean;
  };
  templateKind: EntityTemplateKind;
}

export interface EntityFieldBinding {
  name: string;
  type: "string" | "integer" | "boolean" | "date" | "currency" | "text";
  required: boolean;
  primaryKey: boolean;
  unique: boolean;
  readonly: boolean;
  drifted: boolean;
  documentLink: boolean;
}

export interface EntityDefinitionFormBinding {
  context: EntityDrawerContext;
  fields: EntityFieldBinding[];
  dryRunRequired: boolean;
  reportXsqlAllowed: boolean;
  documentBindings: string[];
  accrualBindings: string[];
}

export interface EntityDraftState {
  key: string;
  nameAr: string;
  tableName: string;
  fields: EntityFieldBinding[];
  documentBindings: string[];
  accrualBindings: string[];
}

export function createEntityDrawerContext(
  context: Partial<EntityDrawerContext>,
): EntityDrawerContext {
  return {
    packageId: context.packageId ?? "rex",
    activeConnectionId: context.activeConnectionId ?? "",
    mode: context.mode ?? "create",
    entityKey: context.entityKey,
    registryRef: context.registryRef,
    capabilities: {
      isAdmin: context.capabilities?.isAdmin ?? false,
      locked: context.capabilities?.locked ?? false,
      inactive: context.capabilities?.inactive ?? false,
    },
    templateKind: context.templateKind ?? "standard",
  };
}
