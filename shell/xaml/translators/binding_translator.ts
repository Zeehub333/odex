export type HydrationBinding = {
  attribute: string;
  binding: string;
  kind: "text" | "attribute" | "event";
};

export type BrowserEventDescriptor = {
  event: string;
  channel: string;
  sourceAttribute?: string;
};

export type HydrationDescriptor = {
  bindings: HydrationBinding[];
  events: BrowserEventDescriptor[];
  telemetry: Record<string, unknown>;
  slots: Array<{ name: string; binding?: string }>;
};

export type DiagnosticRouteBinding = {
  surfaceKind: string;
  targetSlot: string;
  dedupeKey: string;
  priority: "low" | "medium" | "high" | "critical";
  preemptToastStack: boolean;
  blocking: boolean;
  attributes: Record<string, unknown>;
};

export function translateDiagnosticRouteBinding(
  route: DiagnosticRouteBinding,
): HydrationDescriptor {
  return {
    bindings: Object.entries(route.attributes).map(([attribute, value]) => ({
      attribute,
      binding: typeof value === "string" && value.startsWith("{{")
        ? value
        : String(value),
      kind: "attribute",
    })),
    events: [],
    telemetry: {
      diagnosticSurface: route.surfaceKind,
      diagnosticPriority: route.priority,
      dedupeKey: route.dedupeKey,
    },
    slots: [{
      name: route.targetSlot,
      binding: route.blocking ? "blocking" : "active",
    }],
  };
}

export function translateBindings(
  attributes: Array<{ name: string; value: unknown; binding?: string }>,
  events: Array<{ name: string; channel?: string }> = [],
  telemetry: Record<string, unknown> = {},
  slots: Array<{ name: string; binding?: string }> = [],
): HydrationDescriptor {
  const bindings: HydrationBinding[] = [];
  for (const attribute of attributes) {
    if (attribute.binding) {
      bindings.push({ attribute: attribute.name, binding: attribute.binding, kind: "attribute" });
    } else if (typeof attribute.value === "string" && /\{\{\s*[^}]+\s*\}\}/.test(attribute.value)) {
      const binding = attribute.value.match(/\{\{\s*([^}]+)\s*\}\}/)?.[1]?.trim();
      if (binding) bindings.push({ attribute: attribute.name, binding, kind: "attribute" });
    }
  }

  return {
    bindings,
    events: events.map((event) => ({
      event: event.name,
      channel: event.channel ?? `uisdk.event.${event.name}`,
    })),
    telemetry,
    slots,
  };
}
