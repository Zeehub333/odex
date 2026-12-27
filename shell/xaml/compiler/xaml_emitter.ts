import { normalizeAttributes } from "./attribute_normalizer";

export type XamlEmitResult = {
  xaml: string;
  attributes: Record<string, string>;
};

export function emitXaml(componentName: string, contract: Record<string, unknown>): XamlEmitResult {
  const attributes = normalizeAttributes(contract);
  const attributeText = Object.entries(attributes)
    .map(([name, value]) => `${name}="${value}"`)
    .join(" ");
  const xaml = `<${componentName}${attributeText ? ` ${attributeText}` : ""}/>`;
  return { xaml, attributes };
}
