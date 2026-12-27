import { introspectContracts, type ComponentManifest, type ComponentManifestEntry } from "../reflection/contract_introspector";
import { UISDK_DEFAULT_SPECS, type UISDKKind } from "../../../packages/uisdk/components/specs";
import type { FreeLayoutContract } from "../../../packages/uisdk/contracts/layout";

export type ResolvedComponentContract = {
  name: string;
  entry: ComponentManifestEntry;
  defaultSpec: Record<string, unknown>;
  layout: FreeLayoutContract;
};

export function resolveComponentContract(name: string): ResolvedComponentContract | null {
  const manifest: ComponentManifest = introspectContracts();
  const entry = manifest[name];
  if (!entry) return null;

  const defaultSpec = UISDK_DEFAULT_SPECS[name as UISDKKind] as unknown as Record<string, unknown>;
  const layout = (defaultSpec.layout as FreeLayoutContract) ?? ({
    positioning: { mode: "flow", x: 0, y: 0, zIndex: 0, anchor: "top-start" },
    sizing: { width: "fill", height: "auto", minWidth: "fit", maxWidth: "fill", minHeight: "fit", maxHeight: "fill", aspectRatio: "none" },
    spacing: { marginToken: "space.none", paddingToken: "space.sm", gapToken: "space.sm", radiusToken: "radius.md" },
    responsive: { breakpoints: {}, snapToGrid: true, lockAspect: false, resizable: true, draggable: false },
    overflow: { clip: false, scrollAxis: "none", pinToEdge: "none" },
  } as FreeLayoutContract);

  return { name, entry, defaultSpec, layout };
}
