export type BindingContext = Record<string, unknown>;

export function getBindingPath(context: BindingContext, path: string): unknown {
  return path.split(".").reduce<unknown>((value, segment) => {
    if (value !== null && typeof value === "object") {
      return (value as Record<string, unknown>)[segment];
    }
    return undefined;
  }, context);
}

export function resolveBindings(template: string, context: BindingContext): string {
  return template.replace(/\{\{\s*([^}]+?)\s*\}\}/g, (_, expression: string) => {
    const [pathText, ...filterNames] = expression.trim().split("|").map((part) => part.trim());
    let value = getBindingPath(context, pathText);
    for (const filterName of filterNames) {
      if (filterName === "escape_xml") {
        value = String(value ?? "")
          .replace(/&/g, "&amp;")
          .replace(/</g, "&lt;")
          .replace(/>/g, "&gt;")
          .replace(/"/g, "&quot;");
      } else if (filterName === "format_num") {
        value = typeof value === "number" ? value.toLocaleString("ar-EG") : value;
      } else if (filterName === "default") {
        if (value === null || value === undefined || value === "") value = "default";
      } else if (filterName === "json") {
        value = JSON.stringify(value);
      }
    }
    if (value === null || value === undefined) return "";
    if (typeof value === "object") {
      return JSON.stringify(value).replace(/&/g, "&amp;").replace(/"/g, "&quot;");
    }
    return String(value);
  });
}
