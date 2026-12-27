export type { StepperWizardSpec } from "./specs";
export { createDefaultStepperWizardSpec, validateStepperWizardSpec } from "./specs";
import { createDefaultStepperWizardSpec } from "./specs";
export const defaultLayout = createDefaultStepperWizardSpec().layout;
