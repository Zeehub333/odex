export type { TextAreaSpec } from "./specs";
export { createDefaultTextAreaSpec, validateTextAreaSpec } from "./specs";
import { createDefaultTextAreaSpec } from "./specs";
export const defaultLayout = createDefaultTextAreaSpec().layout;
