import { resolveBindings, type BindingContext } from "./binding_resolver";

export type JinjaRenderResult = {
  output: string;
  warnings: string[];
};

function renderIf(template: string, context: BindingContext): string {
  return template.replace(/\{%\s*if\s+([^%]+?)\s*%\}([\s\S]*?)\{%\s*endif\s*%\}/g, (_, expression: string, body: string) => {
    const value = resolveBindingExpression(context, expression.trim());
    return value ? body : "";
  });
}

function renderFor(template: string, context: BindingContext): string {
  return template.replace(/\{%\s*for\s+(\w+)\s+in\s+([^%]+?)\s*%\}([\s\S]*?)\{%\s*endfor\s*%\}/g, (_, variable: string, expression: string, body: string) => {
    const value = resolveBindingExpression(context, expression.trim());
    if (!Array.isArray(value)) return "";
    return value.map((item) => resolveBindings(body, { ...context, [variable]: item })).join("");
  });
}

function resolveBindingExpression(context: BindingContext, expression: string): unknown {
  const segments = expression.split(".");
  return segments.reduce<unknown>((value, segment) => {
    if (value !== null && typeof value === "object") return (value as Record<string, unknown>)[segment];
    return context[segment];
  }, context);
}

export function renderJinja(template: string, context: BindingContext): JinjaRenderResult {
  let output = template;
  const macros = new Map<string, { parameters: string[]; body: string }>();
  output = output.replace(/\{%\s*macro\s+(\w+)\s*\(([^)]*)\)\s*%\}([\s\S]*?)\{%\s*endmacro\s*%\}/g, (_, name: string, parameters: string, body: string) => {
    macros.set(name, { parameters: parameters.split(",").map((item) => item.trim()).filter(Boolean), body });
    return "";
  });
  output = output.replace(/\{\{\s*(\w+)\s*\(([^)]*)\)\s*\}\}/g, (_, name: string, argumentsText: string) => {
    const macro = macros.get(name);
    if (!macro) return "";
    const argumentsList = argumentsText.split(",").map((item) => item.trim());
    const macroContext: BindingContext = { ...context };
    macro.parameters.forEach((parameter, index) => {
      macroContext[parameter] = argumentsList[index] ? resolveBindingExpression(context, argumentsList[index].replace(/^['"]|['"]$/g, "")) : undefined;
    });
    return resolveBindings(macro.body, macroContext);
  });
  output = renderIf(output, context);
  output = renderFor(output, context);
  output = resolveBindings(output, context);
  const warnings: string[] = [];
  if (/{%\s*macro\b/.test(output)) warnings.push("Macro rendering is reserved for a future Jinja pass.");
  if (/{%\s*\w+/.test(output) || /\{\{/.test(output)) warnings.push("Unresolved Jinja syntax remains.");
  return { output, warnings };
}
