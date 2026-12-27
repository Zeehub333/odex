export type { SwitchSpec } from "./specs";
export { createDefaultSwitchSpec, validateSwitchSpec } from "./specs";
import { createDefaultSwitchSpec } from "./specs";
export const defaultLayout = createDefaultSwitchSpec().layout;
