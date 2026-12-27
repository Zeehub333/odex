export type { AttachmentUploaderSpec, AttachmentUploaderSyncState } from "./specs";
export { createDefaultAttachmentUploaderSpec, validateAttachmentUploaderSpec } from "./specs";
import { createDefaultAttachmentUploaderSpec } from "./specs";
export const defaultLayout = createDefaultAttachmentUploaderSpec().layout;
