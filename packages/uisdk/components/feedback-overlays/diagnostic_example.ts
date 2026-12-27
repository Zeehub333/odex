import { routeDiagnosticSurface } from "../../contracts/diagnostic_surface";
import { createDefaultErrorDialogSpec, createDefaultErrorModalSpec } from "./diagnostic_specs";

export const uncHighRoute = routeDiagnosticSurface({
  severity: "high",
  blocking: false,
  category: "UNC",
}, true);

export const osmCriticalRoute = routeDiagnosticSurface({
  severity: "critical",
  blocking: true,
  category: "OSM",
}, false);

export const uncErrorDialogExample = createDefaultErrorDialogSpec({
  code: "UNC-E006",
  category: "UNC",
  severity: "high",
  kind: "error",
  messageAr: "فشل طلب الشبكة أو fetch.",
  hintOnly: "افحص URL وCORS والحالة والخدمة.",
  resolutionAr: "تحقق من endpoint والحالة والشبكة وCORS، نفذ retry محدودًا إذا كان آمنًا.",
  verifyStepAr: "أعد الطلب وتحقق من HTTP success.",
  actions: ["retry", "acknowledge", "copyCode"],
});

export const osmErrorModalExample = createDefaultErrorModalSpec({
  code: "OSM-E001",
  category: "OSM",
  severity: "critical",
  kind: "error",
  messageAr: "فشل تنفيذ أمر بناء أو مدير الحزم OSM.",
  hintOnly: "تحقق من أمر OSM ومن ملف Go الذي ظهر في المخرجات.",
  resolutionAr: "افحص سطر الخطأ، وتحقق من صحة أمر الحزمة ومسار core.",
  verifyStepAr: "نفّذ osm build core وتأكد من عدم ظهور OSM-E001.",
  blocking: true,
  correlationId: "osm-build-001",
  allowEscClose: false,
});
