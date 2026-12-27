import { renderJinja } from "../jinja/jinja_engine";

export type XamlAstAttribute = {
  name: string;
  value: unknown;
  binding?: string;
};

export type XamlAstNode = {
  kind: "component";
  name: string;
  attributes: XamlAstAttribute[];
  children: XamlAstNode[];
};

export type XamlAstDocument = {
  nodes: XamlAstNode[];
  unresolvedBindings: string[];
};

function decodeAttribute(value: string): string {
  return value
    .replace(/&quot;/g, "\"")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&amp;/g, "&");
}

export function normalizeDynamicValue(value: unknown): unknown {
  if (typeof value !== "string") return value;
  const text = value.trim();
  if (/^(true|false)$/i.test(text)) return /^true$/i.test(text);
  if (/^-?\d+(?:\.\d+)?$/.test(text)) return Number(text);
  if (/^-?\d{1,3}(?:,\d{3})+(?:\.\d+)?$/.test(text)) {
    return Number(text.replace(/,/g, ""));
  }
  if (/^(rtl|ltr)$/i.test(text)) return text.toLowerCase();
  if ((text.startsWith("{") && text.endsWith("}")) || (text.startsWith("[") && text.endsWith("]"))) {
    try { return JSON.parse(text); } catch { return text; }
  }
  return text;
}

function containsUnsafeJinja(value: string): boolean {
  return /\b(?:eval|exec|import|include|extends)\b|<script\b|javascript:/i.test(value);
}

function parseAttributes(source: string): XamlAstAttribute[] {
  const attributes: XamlAstAttribute[] = [];
  const pattern = /([A-Za-z_][A-Za-z0-9_.:-]*)\s*=\s*"([^"]*)"/g;
  let match: RegExpExecArray | null;
  while ((match = pattern.exec(source)) !== null) {
    const decoded = decodeAttribute(match[2]);
    const binding = decoded.match(/^\{\{\s*([^}]+)\s*\}\}$/)?.[1]?.trim();
    let value: unknown = normalizeDynamicValue(decoded);
    if (containsUnsafeJinja(decoded)) value = "__unsafe_binding_rejected__";
    attributes.push({ name: match[1], value, binding });
  }
  return attributes;
}

export function parseXamlAst(xaml: string, ctx: Record<string, unknown> = {}): XamlAstDocument {
  const rendered = renderJinja(xaml, ctx).output;
  const unresolvedBindings: string[] = [];
  const nodes: XamlAstNode[] = [];
  const pattern = /<([A-Z][A-Za-z0-9_]*)((?:\s+[A-Za-z_:][A-Za-z0-9_.:-]*\s*=\s*"[^"]*")*)\s*\/\s*>/g;
  let match: RegExpExecArray | null;

  while ((match = pattern.exec(rendered)) !== null) {
    const attributes = parseAttributes(match[2]);
    for (const attribute of attributes) {
      if (typeof attribute.value === "string" && /\{\{|\{%/.test(attribute.value)) {
        unresolvedBindings.push(`${match[1]}.${attribute.name}`);
      }
    }
    nodes.push({ kind: "component", name: match[1], attributes, children: [] });
  }

  return { nodes, unresolvedBindings };
}
