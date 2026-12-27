import type { XamlAstNode } from "./xaml_ast_parser";
import type { ResolvedComponentContract } from "./component_resolver";
import { guardContract } from "../guards/contract_guard";

export type BrowserHtmlElement = {
  tag: "section";
  kind: string;
  attributes: Record<string, string>;
  children: BrowserHtmlElement[];
  text?: string;
  appliedProps: Record<string, unknown>;
  styleBindings: Record<string, string>;
};

export type BrowserHtmlResult = {
  elements: BrowserHtmlElement[];
  diagnostics: string[];
  appliedPropsMap: Record<string, Record<string, unknown>>;
};

export function escapeText(value: unknown): string {
  const text = typeof value === "object" ? JSON.stringify(value) : String(value ?? "");
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

export function translateBrowserHtml(
  ast: XamlAstNode[],
  resolved: Record<string, ResolvedComponentContract | null>,
  policy: "flexible" | "strict" = "flexible",
): BrowserHtmlResult {
  const elements: BrowserHtmlElement[] = [];
  const diagnostics: string[] = [];
  const appliedPropsMap: Record<string, Record<string, unknown>> = {};

  for (const node of ast) {
    const contract = resolved[node.name];
    if (!contract) {
      diagnostics.push(`UI-E001: Component ${node.name} is not present in UISDK manifest`);
      continue;
    }

    const attributes: Record<string, unknown> = {};
    for (const attribute of node.attributes) attributes[attribute.name] = attribute.value;
    const guard = guardContract(contract.entry, attributes);
    if (!guard.valid) {
      diagnostics.push(`${policy === "strict" ? "UI-E001" : "UI-W001"}: ${policy === "strict" ? guard.message : `Flexible property warning: ${guard.message}`}`);
    }

    const escapedAttributes: Record<string, string> = {
      "data-ui-kind": contract.name,
      "data-ui-version": String(contract.defaultSpec.version ?? "1.0.0"),
    };
    for (const [name, value] of Object.entries(attributes)) {
      const propName = name.replace(/^ext\.|^dynamicProps\./, "");
      escapedAttributes[`data-prop-${propName.replace(/([a-z0-9])([A-Z])/g, "$1-$2").toLowerCase()}`] = escapeText(value);
      escapedAttributes[`data-ui-${propName.replace(/([a-z0-9])([A-Z])/g, "$1-$2").toLowerCase()}`] = escapeText(value);
    }

    const appliedProps: Record<string, unknown> = {
      ...contract.defaultSpec,
      ...attributes,
      ...(typeof attributes.ext === "object" && attributes.ext !== null ? attributes.ext as Record<string, unknown> : {}),
      ...(typeof attributes.dynamicProps === "object" && attributes.dynamicProps !== null ? attributes.dynamicProps as Record<string, unknown> : {}),
    };
    appliedPropsMap[contract.name] = appliedProps;
    const styleBindings: Record<string, string> = {};
    for (const [name, value] of Object.entries(appliedProps)) {
      if (name.toLowerCase().includes("layout") || name === "width" || name === "height" || name === "dir") {
        styleBindings[`--uisdk-${name.replace(/([a-z0-9])([A-Z])/g, "$1-$2").toLowerCase()}`] = escapeText(value);
      }
    }

    elements.push({
      tag: "section",
      kind: contract.name,
      attributes: escapedAttributes,
      children: [],
      text: attributes.text === undefined ? undefined : escapeText(attributes.text),
      appliedProps,
      styleBindings,
    });
  }

  return { elements, diagnostics, appliedPropsMap };
}
