export type { NumberInputSpec } from "./specs";
export { createDefaultNumberInputSpec, validateNumberInputSpec } from "./specs";
import { createDefaultNumberInputSpec } from "./specs";
export const defaultLayout = createDefaultNumberInputSpec().layout;
