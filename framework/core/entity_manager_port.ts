import type {
  EntityDefinitionIssue,
  EntityDefinitionSpec,
  DocumentDefinitionSpec,
} from "../../packages/shared/contracts/entity_definition";
import { validateEntityDefinition } from "../../packages/shared/contracts/entity_definition";
import type { EntityManagerCorePort } from "./entity_manager";

export interface OSMCommandResult {
  exit_code: number;
  stdout: string;
  stderr: string;
}

export type OSMCommandExecutor = (
  args: readonly string[],
  stdin?: string,
) => Promise<OSMCommandResult>;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function parseJSON(output: string, operation: string): unknown {
  try {
    return JSON.parse(output) as unknown;
  } catch (error) {
    throw new Error(`OSM ${operation} returned invalid JSON.`, { cause: error });
  }
}

function isEntityDefinitionIssue(value: unknown): value is EntityDefinitionIssue {
  if (!isRecord(value)) return false;
  return typeof value.code === "string" &&
    (value.severity === "error" || value.severity === "warning") &&
    typeof value.message_raw === "string" &&
    typeof value.message_ar === "string" &&
    typeof value.resolution_ar === "string" &&
    typeof value.verify_step_ar === "string";
}

function readEntityIssues(value: unknown): EntityDefinitionIssue[] | undefined {
  if (!isRecord(value) || !Array.isArray(value.issues) || !value.issues.every(isEntityDefinitionIssue)) {
    return undefined;
  }
  return value.issues;
}

function parseEntityDefinition(value: unknown, operation: string): EntityDefinitionSpec {
  if (validateEntityDefinition(value, { actor_role: "admin" }).length > 0) {
    throw new Error(`OSM ${operation} returned an invalid entity definition.`);
  }
  return value as EntityDefinitionSpec;
}

function reportFailure(result: OSMCommandResult, operation: string): never {
  if (!result.stdout.trim()) {
    throw new Error(result.stderr.trim() || `OSM ${operation} failed.`);
  }
  let parsed: unknown;
  try {
    parsed = parseJSON(result.stdout, operation);
  } catch {
    throw new Error(result.stderr.trim() || result.stdout.trim() || `OSM ${operation} failed.`);
  }
  const issues = readEntityIssues(parsed);
  if (issues) {
    throw Object.assign(new Error(`OSM ${operation} rejected the entity definition.`), { issues });
  }
  throw new Error(result.stderr.trim() || result.stdout.trim() || `OSM ${operation} failed.`);
}

export class OSMEntityManagerPort implements EntityManagerCorePort {
  public constructor(private readonly execute: OSMCommandExecutor) {}

  public async upsertDocumentDefinition(definition: DocumentDefinitionSpec): Promise<void> {
    const result = await this.execute(["document", "upsert", "--definition", "-"], JSON.stringify(definition));
    if (result.exit_code !== 0) reportFailure(result, "document upsert");
  }

  public async upsertEntityDefinition(
    definition: EntityDefinitionSpec,
    iconSvg?: string,
  ): Promise<{ definition?: EntityDefinitionSpec; issues?: EntityDefinitionIssue[] }> {
    const result = await this.execute(
      ["entity", "upsert", "--definition", "-"],
      JSON.stringify({ definition, icon_svg: iconSvg }),
    );
    if (result.exit_code !== 0) {
      const parsed = parseJSON(result.stdout, "entity upsert");
      const issues = readEntityIssues(parsed);
      if (issues) return { issues };
      reportFailure(result, "entity upsert");
    }
    return { definition: parseEntityDefinition(parseJSON(result.stdout, "entity upsert"), "entity upsert") };
  }

  public async transferEntityApp(entityKey: string, appKey: string): Promise<void> {
    const result = await this.execute(["entity", "transfer", entityKey, appKey]);
    if (result.exit_code !== 0) reportFailure(result, "entity transfer");
  }

  public async readEntityDefinition(entityKey: string): Promise<EntityDefinitionSpec> {
    const result = await this.execute(["entity", "read", entityKey]);
    if (result.exit_code !== 0) reportFailure(result, "entity read");
    return parseEntityDefinition(parseJSON(result.stdout, "entity read"), "entity read");
  }

  public async exportEntityBindingMap(entityKey: string, actualColumns: readonly string[]): Promise<unknown> {
    const result = await this.execute([
      "entity", "bindings", entityKey, "--columns", actualColumns.join(","),
    ]);
    if (result.exit_code !== 0) reportFailure(result, "entity bindings");
    return parseJSON(result.stdout, "entity bindings");
  }
}
