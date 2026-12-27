export type {
  DataTableColumn,
  DataTableRow,
  SelectionMode,
  DataDensity,
  DataTableSpec,
} from "./specs";
export {
  createDefaultDataTableSpec,
  validateDataTableSpec,
} from "./specs";
import { createDefaultDataTableSpec } from "./specs";
export const defaultLayout = createDefaultDataTableSpec().layout;
