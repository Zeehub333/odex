export type { PivotGridSpec } from "./specs";
export { createDefaultPivotGridSpec, validatePivotGridSpec } from "./specs";
import { createDefaultPivotGridSpec } from "./specs";
export const defaultLayout = createDefaultPivotGridSpec().layout;
