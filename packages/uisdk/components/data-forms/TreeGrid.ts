export type { TreeGridSpec } from "./specs";
export { createDefaultTreeGridSpec, validateTreeGridSpec } from "./specs";
import { createDefaultTreeGridSpec } from "./specs";
export const defaultLayout = createDefaultTreeGridSpec().layout;
