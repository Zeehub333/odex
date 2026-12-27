export type { SyncStatusBannerSpec } from "./specs";
export { createDefaultSyncStatusBannerSpec, validateSyncStatusBannerSpec } from "./specs";
import { createDefaultSyncStatusBannerSpec } from "./specs";
export const defaultLayout = createDefaultSyncStatusBannerSpec().layout;
