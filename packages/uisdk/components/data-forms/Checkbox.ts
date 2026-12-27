export type { CheckboxSpec } from "./specs";
export { createDefaultCheckboxSpec, validateCheckboxSpec } from "./specs";
import { createDefaultCheckboxSpec } from "./specs";
export const defaultLayout = createDefaultCheckboxSpec().layout;
