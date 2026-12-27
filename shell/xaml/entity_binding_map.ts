import type {
  EntityDefinitionIssue,
  EntityDefinitionSpec,
  FieldPropertySpec,
} from "../../packages/shared/contracts/entity_definition";
import { createLogicDiagnostic } from "../../packages/shared/diagnostics/contracts";
import { DiagnosticRouter, type DiagnosticRouteContext } from "../runtime/diagnostic_router";
import { resolveBindings, type BindingContext } from "./jinja/binding_resolver";

export interface EntityFieldBinding {
  field_key: string;
  column_ref: string;
  access: FieldPropertySpec["access"];
  is_derived: boolean;
  drifted: boolean;
}

export interface EntityBindingMap {
  entity_key: string;
  datasource_id: string;
  bindings: EntityFieldBinding[];
  issues: EntityDefinitionIssue[];
}

export function exportEntityBindingMap(
  definition: EntityDefinitionSpec,
  actualColumns: readonly string[],
): EntityBindingMap {
  const actual = new Set(actualColumns);
  const issues: EntityDefinitionIssue[] = [];
  const bindings = definition.fields.map((field) => {
    const drifted = !actual.has(field.column_ref);
    if (drifted) {
      issues.push({
        code: "LGC-EENTITY-COLUMN-DRIFT",
        severity: "error",
        message_raw: `Expected column "${field.column_ref}" for field "${field.field_key}" is missing from datasource "${definition.datasource_id}".`,
        message_ar: `العمود المتوقع ${field.column_ref} للحقل ${field.field_key} غير موجود في مصدر البيانات.`,
        hint_only: "",
        resolution_ar: "راجع مخطط مصدر البيانات أو صحح column_ref؛ لا تنشئ العمود تلقائيًا من شاشة الربط.",
        verify_step_ar: "أعد قراءة قائمة الأعمدة الفعلية للمصدر ثم صدّر خريطة الربط مرة أخرى.",
        path: `fields.${field.field_key}.column_ref`,
      });
    }
    return {
      field_key: field.field_key,
      column_ref: field.column_ref,
      access: field.access,
      is_derived: field.is_derived,
      drifted,
    };
  });
  return { entity_key: definition.entity_key, datasource_id: definition.datasource_id, bindings, issues };
}

export function buildXamlEntityContext(
  bindingMap: EntityBindingMap,
  record: Readonly<Record<string, unknown>>,
  baseContext: BindingContext = {},
): BindingContext {
  const entity: Record<string, unknown> = {};
  for (const binding of bindingMap.bindings) {
    if (!binding.drifted && Object.prototype.hasOwnProperty.call(record, binding.column_ref)) {
      entity[binding.field_key] = record[binding.column_ref];
    }
  }
  return { ...baseContext, entity };
}

export function resolveEntityXamlBindings(
  template: string,
  bindingMap: EntityBindingMap,
  record: Readonly<Record<string, unknown>>,
  baseContext: BindingContext = {},
): string {
  return resolveBindings(template, buildXamlEntityContext(bindingMap, record, baseContext));
}

export function routeEntityDefinitionIssues(
  issues: readonly EntityDefinitionIssue[],
  router: DiagnosticRouter,
  context: DiagnosticRouteContext = {},
) {
  return issues.map((issue, index) => {
    const diagnostic = createLogicDiagnostic(
      issue.code,
      issue.severity,
      "logic",
      issue.path ?? "entity-definition",
      index + 1,
      0,
      issue.message_raw,
      issue.message_ar,
      issue.hint_only,
      issue.resolution_ar,
      issue.verify_step_ar,
    );
    return router.route(diagnostic, {
      ...context,
      correlationId: context.correlationId
        ? `${context.correlationId}:${issue.path ?? index}`
        : `${issue.code}:${issue.path ?? index}`,
    });
  });
}
