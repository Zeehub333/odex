export type { RadioGroupSpec } from "./specs";
export { createDefaultRadioGroupSpec, validateRadioGroupSpec } from "./specs";
import { createDefaultRadioGroupSpec } from "./specs";
export const defaultLayout = createDefaultRadioGroupSpec().layout;
