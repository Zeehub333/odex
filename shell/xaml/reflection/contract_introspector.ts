import { UISDK_DEFAULT_SPECS } from "../../../packages/uisdk/components/specs";

export type ComponentManifestEntry = {
  name: string;
  kind: string;
  defaultSpec: unknown;
  slots: string[];
  properties: Record<string, "string" | "number" | "boolean" | "object" | "array" | "unknown">;
};

export type ComponentManifest = Record<string, ComponentManifestEntry>;

function inferType(value: unknown): ComponentManifestEntry["properties"][string] {
  if (Array.isArray(value)) return "array";
  if (value === null) return "unknown";
  if (typeof value === "string") return "string";
  if (typeof value === "number") return "number";
  if (typeof value === "boolean") return "boolean";
  if (typeof value === "object") return "object";
  return "unknown";
}

export function introspectContracts(): ComponentManifest {
  const manifest: ComponentManifest = {};
  const kinds = Object.keys(UISDK_DEFAULT_SPECS ?? {});

  for (const kind of kinds) {
    const spec = UISDK_DEFAULT_SPECS[kind as keyof typeof UISDK_DEFAULT_SPECS] as unknown as Record<string, unknown>;
    const properties: ComponentManifestEntry["properties"] = {};
    for (const [key, value] of Object.entries(spec)) {
      properties[key] = inferType(value);
    }
    manifest[kind] = {
      name: kind,
      kind,
      defaultSpec: spec,
      slots: Array.isArray(spec.slots)
        ? spec.slots.map((slot) => typeof slot === "string" ? slot : String((slot as { name?: string }).name ?? ""))
        : [],
      properties,
    };
  }

  return manifest;
}
