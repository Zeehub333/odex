import type { ComponentManifestEntry } from "../reflection/contract_introspector";

export type ContractGuardResult = {
  valid: boolean;
  code: "UI-E001" | "UI-W001";
  message: string;
  unknownAttributes: string[];
};

export function guardContract(
  entry: ComponentManifestEntry,
  attributes: Record<string, unknown>,
): ContractGuardResult {
  const normalizedAllowed = new Set(Object.keys(entry.properties));
  const unknownAttributes = Object.keys(attributes).filter((name) => !normalizedAllowed.has(name));

  if (unknownAttributes.length > 0) {
    return {
      valid: false,
      code: "UI-E001",
      message: `Unknown attributes: ${unknownAttributes.join(", ")}`,
      unknownAttributes,
    };
  }

  for (const [name, value] of Object.entries(attributes)) {
    const expected = entry.properties[name];
    if (!expected || expected === "unknown") continue;
    const actual = Array.isArray(value)
      ? "array"
      : value === null
        ? "unknown"
        : typeof value;
    if (actual !== expected) {
      return {
        valid: false,
        code: "UI-E001",
        message: `Attribute ${name} has type ${actual}; expected ${expected}`,
        unknownAttributes: [],
      };
    }
  }

  return { valid: true, code: "UI-W001", message: "Contract valid", unknownAttributes: [] };
}
