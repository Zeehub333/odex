export type { SmartCommandBarSpec as SemanticSearchInputSpec } from "./specs";
export { createDefaultSemanticSearchInputSpec, validateSemanticSearchInputSpec } from "./specs";
import { createDefaultSemanticSearchInputSpec } from "./specs";
export const defaultLayout = createDefaultSemanticSearchInputSpec().layout;
