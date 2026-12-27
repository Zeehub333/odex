export type NormalizedAttributes = Record<string, string>;

export function escapeAttributeValue(value: unknown): string {
  if (value === null || value === undefined) return "";
  if (typeof value === "object") return JSON.stringify(value).replace(/&/g, "&amp;");
  return String(value)
    .replace(/&/g, "&amp;")
    .replace(/"/g, "&quot;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

export function normalizeAttributeName(name: string): string {
  return name
    .replace(/([a-z0-9])([A-Z])/g, "$1-$2")
    .replace(/_/g, "-")
    .toLowerCase();
}

export function normalizeAttributes(attributes: Record<string, unknown>): NormalizedAttributes {
  const normalized: NormalizedAttributes = {};
  for (const key of Object.keys(attributes).sort((a, b) => normalizeAttributeName(a).localeCompare(normalizeAttributeName(b)))) {
    normalized[normalizeAttributeName(key)] = escapeAttributeValue(attributes[key]);
  }
  return normalized;
}
