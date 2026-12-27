export type { AccordionSectionSpec } from "./specs";
export { createDefaultAccordionSectionSpec, validateAccordionSectionSpec } from "./specs";
import { createDefaultAccordionSectionSpec } from "./specs";
export const defaultLayout = createDefaultAccordionSectionSpec().layout;
