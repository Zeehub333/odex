import type { FreeLayoutContract } from "../../../packages/uisdk/contracts/layout";
import { createDefaultLayout } from "../../../packages/uisdk/contracts/layout";

export type BrowserStyleDescriptor = {
  cssVariables: Record<string, string>;
  dataAttributes: Record<string, string>;
  styleBindings: Record<string, string>;
};

export function mergeLayoutOverrides(
  layout: FreeLayoutContract,
  overrides: Partial<FreeLayoutContract> = {},
): FreeLayoutContract {
  return createDefaultLayout({
    positioning: { ...layout.positioning, ...overrides.positioning },
    sizing: { ...layout.sizing, ...overrides.sizing },
    spacing: { ...layout.spacing, ...overrides.spacing },
    responsive: { ...layout.responsive, ...overrides.responsive },
    overflow: { ...layout.overflow, ...overrides.overflow },
  });
}

function layoutToken(value: unknown): string {
  if (value === null || value === undefined) return "";
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}

export function translateBrowserStyle(layout: FreeLayoutContract): BrowserStyleDescriptor {
  const cssVariables: Record<string, string> = {
    "--uisdk-layout-mode": layout.positioning.mode,
    "--uisdk-layout-x": layoutToken(layout.positioning.x),
    "--uisdk-layout-y": layoutToken(layout.positioning.y),
    "--uisdk-layout-z-index": String(layout.positioning.zIndex),
    "--uisdk-layout-anchor": layout.positioning.anchor,
    "--uisdk-width": layoutToken(layout.sizing.width),
    "--uisdk-height": layoutToken(layout.sizing.height),
    "--uisdk-min-width": layoutToken(layout.sizing.minWidth),
    "--uisdk-max-width": layoutToken(layout.sizing.maxWidth),
    "--uisdk-min-height": layoutToken(layout.sizing.minHeight),
    "--uisdk-max-height": layoutToken(layout.sizing.maxHeight),
    "--uisdk-margin": layout.spacing.marginToken,
    "--uisdk-padding": layout.spacing.paddingToken,
    "--uisdk-gap": layout.spacing.gapToken,
    "--uisdk-radius": layout.spacing.radiusToken,
    "--uisdk-scroll-axis": layout.overflow.scrollAxis,
  };

  const dataAttributes: Record<string, string> = {
    "data-layout-mode": layout.positioning.mode,
    "data-layout-anchor": layout.positioning.anchor,
    "data-layout-snap": String(layout.responsive.snapToGrid),
    "data-layout-lock-aspect": String(layout.responsive.lockAspect),
    "data-layout-resizable": String(layout.responsive.resizable),
    "data-layout-draggable": String(layout.responsive.draggable),
    "data-layout-scroll": layout.overflow.scrollAxis,
  };

  const styleBindings: Record<string, string> = {};
  for (const [name, value] of Object.entries(cssVariables)) {
    styleBindings[name] = value;
  }
  return { cssVariables, dataAttributes, styleBindings };
}
