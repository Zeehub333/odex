export type { SmartCommandBarSpec } from "./specs";
export { createDefaultSmartCommandBarSpec, validateSmartCommandBarSpec } from "./specs";
import { createDefaultSmartCommandBarSpec } from "./specs";
export const defaultLayout = createDefaultSmartCommandBarSpec().layout;
