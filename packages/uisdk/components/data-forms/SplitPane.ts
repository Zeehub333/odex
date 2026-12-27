export type { SplitPaneSpec } from "./specs";
export { createDefaultSplitPaneSpec, validateSplitPaneSpec } from "./specs";
import { createDefaultSplitPaneSpec } from "./specs";
export const defaultLayout = createDefaultSplitPaneSpec().layout;
