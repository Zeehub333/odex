import { parseXamlAst, type XamlAstNode } from "./xaml_ast_parser";
import { resolveComponentContract, type ResolvedComponentContract } from "./component_resolver";
import { translateBrowserHtml, type BrowserHtmlElement } from "./browser_html_translator";
import { mergeLayoutOverrides, translateBrowserStyle, type BrowserStyleDescriptor } from "./browser_style_translator";
import { translateBindings, type HydrationDescriptor } from "./binding_translator";
import { validateComponentLayout, type FreeLayoutContract } from "../../../packages/uisdk/contracts/layout";

export type BrowserTranslationOptions = {
  includeLayoutStyles?: boolean;
  includeHydration?: boolean;
  policy?: "flexible" | "strict";
};

export type BrowserTranslationResult = {
  htmlNodes: BrowserHtmlElement[];
  styleBindings: BrowserStyleDescriptor[];
  eventBindings: HydrationDescriptor;
  appliedPropsMap: Record<string, Record<string, unknown>>;
  diagnostics: string[];
};

export function translateXamlToBrowser(
  xaml: string,
  ctx: Record<string, unknown> = {},
  opts: BrowserTranslationOptions = {},
): BrowserTranslationResult {
  const policy = opts.policy ?? "flexible";
  const ast = parseXamlAst(xaml, ctx);
  const resolved: Record<string, ResolvedComponentContract | null> = {};
  const diagnostics = ast.unresolvedBindings.map((binding) => `UI-W001: Unresolved Jinja binding ${binding}`);

  for (const node of ast.nodes) {
    if (!resolved[node.name]) resolved[node.name] = resolveComponentContract(node.name);
  }

  const html = translateBrowserHtml(ast.nodes, resolved, policy);
  diagnostics.push(...html.diagnostics);

  const styleBindings: BrowserStyleDescriptor[] = [];
  for (const node of ast.nodes) {
    const contract = resolved[node.name];
    if (!contract) continue;
    const layoutAttribute = node.attributes.find((attribute) => attribute.name === "layout");
    const layoutOverrideAttribute = node.attributes.find((attribute) => attribute.name === "layoutOverrides");
    const layoutOverrides = (
      typeof layoutOverrideAttribute?.value === "object" && layoutOverrideAttribute.value !== null
        ? layoutOverrideAttribute.value
        : typeof layoutAttribute?.value === "object" && layoutAttribute.value !== null
          ? layoutAttribute.value
          : {}
    ) as Partial<FreeLayoutContract>;
    const effectiveLayout = mergeLayoutOverrides(contract.layout, layoutOverrides);
    const layoutValidation = validateComponentLayout(effectiveLayout);
    if (!layoutValidation.valid) {
      diagnostics.push(...layoutValidation.errors.map((error) =>
        policy === "strict" ? `UI-E001: ${error}` : `UI-W001: ${error}`,
      ));
    }
    if (opts.includeLayoutStyles !== false) {
      styleBindings.push(translateBrowserStyle(effectiveLayout));
    }
  }

  let eventBindings: HydrationDescriptor = { bindings: [], events: [], telemetry: {}, slots: [] };
  if (opts.includeHydration !== false) {
    const bindingAttributes: Array<{ name: string; value: unknown; binding?: string }> = [];
    const eventDescriptors: Array<{ name: string; channel?: string }> = [];
    const slotDescriptors: Array<{ name: string; binding?: string }> = [];
    let telemetry: Record<string, unknown> = {};
    for (const node of ast.nodes) {
      bindingAttributes.push(...node.attributes);
      const contract = resolved[node.name];
      if (contract) {
        const events = contract.defaultSpec.events as Array<{ name: string; channel?: string }> | undefined;
        if (events) eventDescriptors.push(...events);
        const slots = contract.defaultSpec.slots as Array<{ name: string }> | undefined;
        if (slots) slotDescriptors.push(...slots);
        const contractTelemetry = contract.defaultSpec.telemetry;
        if (contractTelemetry && typeof contractTelemetry === "object") {
          telemetry = contractTelemetry as Record<string, unknown>;
        }
      }
    }
    eventBindings = translateBindings(bindingAttributes, eventDescriptors, telemetry, slotDescriptors);
  }

  return {
    htmlNodes: html.elements,
    styleBindings,
    eventBindings,
    appliedPropsMap: html.appliedPropsMap,
    diagnostics,
  };
}
