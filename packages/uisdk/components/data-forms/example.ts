import { createDefaultDataTableSpec } from "./specs";
import { createDefaultLayout } from "../../contracts/layout";
import { createDefaultSemanticSearch } from "../../contracts/semantic_search";

export const dataTableExample = createDefaultDataTableSpec({
  columns: [
    { id: "name", header: "الاسم", field: "name", sortable: true, filterable: true },
    { id: "balance", header: "الرصيد", field: "balance", sortable: true, filterable: true },
  ],
  rows: [
    { id: "1", name: "حساب القاهرة", balance: 125000 },
    { id: "2", name: "حساب الرياض", balance: 89000 },
  ],
  rowKey: "id",
  selectionMode: "multi",
  density: "comfortable",
  virtualized: true,
  layout: createDefaultLayout({
    sizing: { width: "fill", height: "auto", minWidth: "fit", maxWidth: "fill", minHeight: "fit", maxHeight: "fill", aspectRatio: "none" },
  }),
  semanticSearch: createDefaultSemanticSearch({
    enabled: true,
    mode: "hybrid",
    threshold: 0.6,
    synonyms: ["الرصيد", "المبلغ", "الحساب"],
  }),
});
