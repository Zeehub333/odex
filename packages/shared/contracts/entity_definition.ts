export const ENTITY_TYPES = ["standard", "contact", "report", "accrual"] as const;
export type EntityType = (typeof ENTITY_TYPES)[number];
export type ContactKind = "employee" | "customer" | "supplier" | "partner";
export type EntityStatus = "active" | "inactive" | "locked" | "archived";
export type FieldAccess = "read" | "read_write" | "readonly";
export type FieldDataType =
  | "text" | "integer" | "decimal" | "boolean" | "date" | "datetime" | "time"
  | "json" | "select" | "multi_select" | "reference";

export interface FieldPropertySpec {
  field_key: string;
  column_ref: string;
  access: FieldAccess;
  is_primary_key: boolean;
  is_derived: boolean;
  data_type: FieldDataType;
  required: boolean;
  unique: boolean;
  nullable: boolean;
  reference_entity?: string;
  searchable: boolean;
  filterable: boolean;
  default_value?: string | number | boolean | null;
  options?: string[];
  length?: number;
  precision_scale?: { precision: number; scale: number };
  display_config?: {
    label?: string;
    order?: number;
    width?: number;
    format?: "plain" | "number" | "currency" | "date" | "datetime";
    visible?: boolean;
  };
  import_config?: {
    included?: boolean;
    source_header?: string;
    transform_rule_ref?: string;
  };
}

export interface AccrualDefinitionSpec {
  accrual_key: string;
  metric_kind: "financial" | "quantitative" | "temporal";
  label?: string;
  unit?: string;
  is_weight?: boolean;
  entry_kind: "simple" | "double" | "compound";
  currency_field_key?: string;
  statement_template: string;
  rules_ref: string;
}

export interface DocumentImpactBinding {
  document_key: string;
  source_field_key: string;
  accrual_key: string;
  direction: "credit" | "debit";
  entry_kind: "simple" | "double" | "compound";
  active: boolean;
}

export interface DocumentFieldSpec {
  field_key: string;
  data_type: "text" | "integer" | "decimal" | "boolean" | "date" | "datetime" | "time" | "reference" | "dynamic_reference" | "table";
  reference_entity?: string;
  child_document?: string;
}

export interface DocumentDefinitionSpec {
  document_key: string;
  submittable: boolean;
  is_table: boolean;
  fields: DocumentFieldSpec[];
}

interface AccrualPostingBase {
  category: "financial" | "quantitative" | "temporal";
  document: string;
  statement_template: string;
  exchange_kind?: "buy" | "sell";
}

export type AccrualPostingDefinition = AccrualPostingBase & (
  | {
    entry_kind: "simple";
    amount_field: string;
    credit_entity: string;
    credit_field: string;
    credit_entitlement: string;
    debit_entity: string;
    debit_field: string;
    debit_entitlement: string;
    currency_field?: string;
  }
  | {
    entry_kind: "compound";
    grid_field: string;
    party_entities: string[];
    line_entity_field: string;
    line_entitlement_field: string;
    line_account_field: string;
    line_amount_field: string;
    line_direction_field: string;
    line_description_field: string;
    line_currency_field?: string;
  }
);

export interface EntityRolePermission {
  role_key: string;
  inherit: boolean;
  permissions: {
    view: boolean;
    create: boolean;
    update_properties: boolean;
    lock_unlock: boolean;
    archive: boolean;
    view_entitlements: boolean;
    post_operations: boolean;
  };
}

export interface EntityDefinitionSpec {
  entity_key: string;
  entity_type: EntityType;
  contact_kind?: ContactKind;
  datasource_id: string;
  app_key: string;
  label: string;
  status: EntityStatus;
  classification: { primary?: string; parent_entity?: string };
  icon_asset_ref?: string;
  fields: FieldPropertySpec[];
  accruals: AccrualDefinitionSpec[];
  document_impact_bindings: DocumentImpactBinding[];
  role_permissions: EntityRolePermission[];
  report?: { xsql_query: string };
  accrual_posting?: AccrualPostingDefinition;
}

export interface EntityDefinitionIssue {
  code: string;
  severity: "error" | "warning";
  message_raw: string;
  message_ar: string;
  hint_only: string;
  resolution_ar: string;
  verify_step_ar: string;
  path?: string;
}

export interface EntityDefinitionValidationContext {
  existing?: Pick<EntityDefinitionSpec, "entity_key" | "entity_type">;
  actor_role?: string;
  icon_svg?: string;
}

const KEY_PATTERN = /^[a-z][a-z0-9_]{1,63}$/;
const COLUMN_PATTERN = /^[A-Za-z_][A-Za-z0-9_]{0,62}$/;
const ICON_REF_PATTERN = /^data\/entity-icons\/[a-z][a-z0-9_]{1,63}-[a-f0-9]{64}\.svg$/;
const SVG_MAX_BYTES = 2_000_000;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function issue(
  code: string,
  message_raw: string,
  message_ar: string,
  resolution_ar: string,
  verify_step_ar: string,
  path?: string,
): EntityDefinitionIssue {
  return {
    code: `LGC-EENTITY-${code}`,
    severity: "error",
    message_raw,
    message_ar,
    hint_only: "",
    resolution_ar,
    verify_step_ar,
    ...(path ? { path } : {}),
  };
}

function isPlainText(value: unknown): value is string {
  return typeof value === "string" && !/[<>]/.test(value);
}

function validSvg(svg: string): boolean {
  if (!/<svg(?:\s|>)/i.test(svg) || !/<\/svg\s*>/i.test(svg)) return false;
  return !/<\s*(script|foreignObject)\b|\bon[a-z]+\s*=|javascript\s*:|<\?xml-stylesheet|<!entity/i.test(svg) &&
    !/\b(?:href|xlink:href)\s*=\s*["']\s*(?:https?:|\/\/|data:|javascript:)/i.test(svg);
}

export function validateEntityDefinition(
  input: unknown,
  context: EntityDefinitionValidationContext = {},
): EntityDefinitionIssue[] {
  const issues: EntityDefinitionIssue[] = [];
  if (!isRecord(input)) {
    return [issue(
      "SPEC-SHAPE",
      "Entity definition must be an object.",
      "تعريف الكيان يجب أن يكون كائنًا صالحًا.",
      "أرسل تعريفًا مطابقًا لعقد الكيان.",
      "تحقق من أن الطلب يحتوي كائن تعريف كاملًا.",
    )];
  }

  const spec = input;
  const entityKey = spec.entity_key;
  const entityType = spec.entity_type;
  const fields = spec.fields;
  const definedFieldKeys = new Set<string>();
  const definedAccrualKeys = new Set<string>();

  if (typeof entityKey !== "string" || !KEY_PATTERN.test(entityKey)) {
    issues.push(issue(
      "KEY-FORMAT",
      "entity_key has an invalid format.",
      "مفتاح الكيان غير صالح.",
      "استخدم حروفًا إنجليزية صغيرة وأرقامًا وشرطة سفلية، وابدأ بحرف.",
      "أعد التحقق من entity_key قبل الحفظ.",
      "entity_key",
    ));
  }
  if (typeof entityType !== "string" || !(ENTITY_TYPES as readonly string[]).includes(entityType)) {
    issues.push(issue(
      "TYPE-UNSUPPORTED",
      "entity_type is not supported.",
      "نوع الكيان غير مدعوم.",
      "اختر standard أو contact أو report أو accrual.",
      "تحقق من نوع الكيان في النموذج.",
      "entity_type",
    ));
  }
  if ((spec.contact_kind !== undefined &&
      (entityType !== "contact" || !["employee", "customer", "supplier", "partner"].includes(String(spec.contact_kind))))) {
    issues.push(issue(
      "CONTACT-KIND", "contact_kind is invalid for this entity.",
      "تصنيف جهة الاتصال غير صالح.", "اختر موظفًا أو عميلًا أو موردًا أو شريكًا لجهة الاتصال فقط.",
      "تحقق من contact_kind ونوع الكيان.", "contact_kind",
    ));
  }
  if (spec.accrual_posting !== undefined) {
    const posting = spec.accrual_posting;
    const common = ["document"];
    const simple = ["amount_field", "credit_entity", "credit_field", "credit_entitlement", "debit_entity", "debit_field", "debit_entitlement"];
    const compound = ["grid_field", "line_entity_field", "line_entitlement_field", "line_account_field", "line_amount_field", "line_direction_field", "line_description_field"];
    const required = isRecord(posting) && posting.entry_kind === "simple" ? simple : compound;
    const currencyField = isRecord(posting) && posting.entry_kind === "simple" ? "currency_field" : "line_currency_field";
    if (entityType !== "accrual" || !isRecord(posting) ||
        !["financial", "quantitative", "temporal"].includes(String(posting.category)) ||
        !["simple", "compound"].includes(String(posting.entry_kind)) ||
        [...common, ...required].some((key) => typeof posting[key] !== "string" || !KEY_PATTERN.test(posting[key] as string)) ||
        typeof posting.statement_template !== "string" || !posting.statement_template.trim() ||
        Array.from(posting.statement_template).length > 10_000 || /[<>]/.test(posting.statement_template) ||
        (posting.entry_kind === "compound" && (!Array.isArray(posting.party_entities) ||
          posting.party_entities.length === 0 || posting.party_entities.some((key) => typeof key !== "string" || !KEY_PATTERN.test(key)) ||
          new Set(posting.party_entities).size !== posting.party_entities.length)) ||
        (posting[currencyField] !== undefined &&
          (typeof posting[currencyField] !== "string" || !KEY_PATTERN.test(posting[currencyField] as string) ||
            posting.category !== "financial" || !["buy", "sell"].includes(String(posting.exchange_kind)))) ||
        (posting[currencyField] === undefined && posting.exchange_kind !== undefined)) {
      issues.push(issue(
        "ACCRUAL-POSTING", "Accrual posting definition is invalid.",
        "تعريف قيد الاستحقاق غير صالح.", "أكمل حقول القيد والمستند والأطراف والعملة عند الحاجة.",
        "تحقق من نوع القيد وحقوله ثم اعتمد المراجع عبر OSM.", "accrual_posting",
      ));
    }
  }
  if (context.existing) {
    if (entityKey !== context.existing.entity_key) {
      issues.push(issue(
        "KEY-IMMUTABLE",
        "entity_key cannot change after creation.",
        "لا يمكن تغيير مفتاح الكيان بعد إنشائه.",
        "أنشئ تعريفًا منفصلًا إذا كان المفتاح الجديد مطلوبًا.",
        "قارن entity_key بالمفتاح المسجل قبل إرسال التعديل.",
        "entity_key",
      ));
    }
    if (entityType !== context.existing.entity_type) {
      issues.push(issue(
        "TYPE-IMMUTABLE",
        "entity_type cannot change after creation.",
        "لا يمكن تغيير نوع الكيان بعد إنشائه.",
        "احتفظ بالنوع الأصلي أو أنشئ كيانًا جديدًا بعد ترحيل معتمد.",
        "تحقق من النوع المسجل للكيان قبل الحفظ.",
        "entity_type",
      ));
    }
  }

  if (!isPlainText(spec.datasource_id) || !spec.datasource_id.trim()) {
    issues.push(issue(
      "DATASOURCE-REQUIRED",
      "datasource_id is required.",
      "مصدر البيانات مطلوب.",
      "اختر مصدر بيانات مسجلًا في مدير الكور.",
      "تحقق من datasource_id مقابل مصادر البيانات المعتمدة.",
      "datasource_id",
    ));
  }
  if (!isPlainText(spec.app_key) || !KEY_PATTERN.test(spec.app_key)) {
    issues.push(issue(
      "APP-KEY",
      "app_key has an invalid format.",
      "مفتاح التطبيق غير صالح.",
      "استخدم مفتاح تطبيق ثابتًا بصيغة الحروف الصغيرة والأرقام والشرطة السفلية.",
      "تحقق من app_key قبل نقل الكيان أو حفظه.",
      "app_key",
    ));
  }
  if (!isPlainText(spec.label) || !spec.label.trim()) {
    issues.push(issue(
      "LABEL-REQUIRED",
      "Entity label is required and must be plain text.",
      "اسم الكيان مطلوب ويجب أن يكون نصًا عاديًا.",
      "أدخل اسمًا نصيًا دون وسوم أو تعليمات تنسيق.",
      "تحقق من اسم الكيان قبل الحفظ.",
      "label",
    ));
  }
  if (!["active", "inactive", "locked", "archived"].includes(String(spec.status))) {
    issues.push(issue(
      "STATUS-INVALID",
      "Entity status is invalid.",
      "حالة الكيان غير صالحة.",
      "استخدم حالة فعالة أو موقوفة أو مقفلة أو مؤرشفة؛ لا تحذف التعريف مباشرة.",
      "تحقق من حالة الكيان قبل الحفظ.",
      "status",
    ));
  }
  if (!isRecord(spec.classification) ||
      (spec.classification.primary !== undefined && !isPlainText(spec.classification.primary)) ||
      (spec.classification.parent_entity !== undefined &&
        (typeof spec.classification.parent_entity !== "string" || !KEY_PATTERN.test(spec.classification.parent_entity)))) {
    issues.push(issue(
      "CLASSIFICATION-INVALID",
      "Entity classification is invalid.",
      "تصنيف الكيان غير صالح.",
      "اختر تصنيفًا نصيًا أو entity_key صالحًا للكيان الأب.",
      "تحقق من classification قبل الحفظ.",
      "classification",
    ));
  }
  if (spec.icon_asset_ref !== undefined &&
      (!isPlainText(spec.icon_asset_ref) || !ICON_REF_PATTERN.test(spec.icon_asset_ref))) {
    issues.push(issue(
      "ICON-REFERENCE",
      "icon_asset_ref must be a local asset reference.",
      "مرجع الأيقونة غير صالح.",
      "استخدم مرجع SVG محليًا صادرًا عن مخزن أصول الكور.",
      "تحقق من مرجع ملف الأيقونة قبل الحفظ.",
      "icon_asset_ref",
    ));
  }
  if (context.icon_svg !== undefined) {
    const bytes = new TextEncoder().encode(context.icon_svg).byteLength;
    if (bytes > SVG_MAX_BYTES || !validSvg(context.icon_svg)) {
      issues.push(issue(
        "ICON-SVG-UNSAFE",
        "SVG icon is oversized or unsafe.",
        "أيقونة SVG أكبر من الحد أو تحتوي محتوى غير آمن.",
        "استخدم SVG صالحًا وآمنًا لا يتجاوز 2MB.",
        "أعد رفع الأيقونة ثم تحقق منها على الخادم قبل حفظ مرجعها.",
        "icon_svg",
      ));
    }
  }

  if (!Array.isArray(fields) || fields.length === 0) {
    issues.push(issue(
      "FIELDS-REQUIRED",
      "At least one entity field is required.",
      "يجب تعريف خاصية واحدة على الأقل للكيان.",
      "أضف حقلًا منطقيًا واحدًا على الأقل واربطه بعمود مصدر البيانات.",
      "تحقق من قائمة الحقول قبل الحفظ.",
      "fields",
    ));
  } else {
    const columns = new Set<string>();
    let primaryCount = 0;
    for (const [index, rawField] of fields.entries()) {
      const path = `fields[${index}]`;
      if (!isRecord(rawField)) {
        issues.push(issue(
          "FIELD-SHAPE",
          "Field definition must be an object.",
          "تعريف الحقل غير صالح.",
          "أعد إنشاء الحقل من محرر الخصائص.",
          "تحقق من بنية كل عنصر في fields.",
          path,
        ));
        continue;
      }
      const field = rawField;
      const fieldKey = field.field_key;
      const columnRef = field.column_ref;
      if (typeof fieldKey !== "string" || !KEY_PATTERN.test(fieldKey)) {
        issues.push(issue(
          "FIELD-KEY",
          "field_key has an invalid format.",
          "مفتاح الحقل غير صالح.",
          "استخدم معرفًا ثابتًا بحروف صغيرة وأرقام وشرطة سفلية.",
          "تحقق من field_key في محرر الخصائص.",
          `${path}.field_key`,
        ));
      } else if (definedFieldKeys.has(fieldKey)) {
        issues.push(issue(
          "FIELD-KEY-DUPLICATE",
          "field_key is duplicated.",
          "مفتاح الحقل مكرر.",
          "اجعل لكل خاصية field_key فريدًا داخل الكيان.",
          "أزل التكرار من قائمة الحقول.",
          `${path}.field_key`,
        ));
      } else {
        definedFieldKeys.add(fieldKey);
      }
      if (typeof columnRef !== "string" || !COLUMN_PATTERN.test(columnRef)) {
        issues.push(issue(
          "COLUMN-REFERENCE",
          "column_ref is not a valid database column reference.",
          "مرجع عمود قاعدة البيانات غير صالح.",
          "اربط الحقل باسم عمود فعلي صالح في مصدر البيانات.",
          "تحقق من العمود في المخطط الفعلي لمصدر البيانات.",
          `${path}.column_ref`,
        ));
      } else if (columns.has(columnRef)) {
        issues.push(issue(
          "COLUMN-DUPLICATE",
          "column_ref is mapped more than once.",
          "تم ربط أكثر من حقل بالعمود نفسه.",
          "خصص لكل حقل عمودًا فريدًا أو صرّح بالربط المشترك في مخطط معتمد.",
          "راجع روابط الأعمدة قبل الحفظ.",
          `${path}.column_ref`,
        ));
      } else {
        columns.add(columnRef);
      }

      if (field.is_primary_key === true) primaryCount++;
      if (field.is_derived === true && field.access === "read_write") {
        issues.push(issue(
          "DERIVED-WRITABLE",
          "Derived fields cannot be writable.",
          "الخاصية المشتقة لا يمكن أن تكون قابلة للكتابة.",
          "اجعل الخاصية المشتقة للقراءة فقط.",
          "تحقق من access وis_derived في الحقل.",
          path,
        ));
      }
      if (field.required === true && field.nullable === true) {
        issues.push(issue(
          "REQUIRED-NULLABLE",
          "A required field cannot be nullable.",
          "الحقل الإلزامي لا يمكن أن يقبل قيمة فارغة.",
          "أوقف nullable للحقل الإلزامي أو اجعله اختياريًا.",
          "تحقق من required وnullable في الحقل.",
          path,
        ));
      }
      if (field.data_type === "reference" && (typeof field.reference_entity !== "string" || !KEY_PATTERN.test(field.reference_entity))) {
        issues.push(issue(
          "REFERENCE-ENTITY",
          "Reference fields require a valid reference_entity.",
          "حقل المرجع يحتاج إلى كيان مرجعي صالح.",
          "اختر entity_key موجودًا للحقل المرجعي.",
          "تحقق من مرجع الحقل في مدير الكيانات.",
          `${path}.reference_entity`,
        ));
      }
      if (field.data_type !== "reference" && field.reference_entity !== undefined) {
        issues.push(issue(
          "REFERENCE-TYPE",
          "Only reference fields may specify reference_entity.",
          "لا يجوز تحديد كيان مرجعي لحقل غير مرجعي.",
          "اختر نوع reference أو أزل reference_entity.",
          "تحقق من اتساق نوع الحقل مع المرجع.",
          `${path}.reference_entity`,
        ));
      }
      if (field.options !== undefined &&
          (field.data_type !== "select" && field.data_type !== "multi_select" ||
            !Array.isArray(field.options) || field.options.some((option) => !isPlainText(option)))) {
        issues.push(issue(
          "OPTIONS-INVALID",
          "options are only valid as plain-text values for select fields.",
          "خيارات الحقل غير صالحة.",
          "استخدم قائمة نصية عادية مع select أو multi_select فقط.",
          "تحقق من النوع ومحتوى options.",
          `${path}.options`,
        ));
      }
      if (field.display_config !== undefined) {
        const display = field.display_config;
        const allowed = new Set(["label", "order", "width", "format", "visible"]);
        if (!isRecord(display) || Object.keys(display).some((key) => !allowed.has(key)) ||
            (display.label !== undefined && !isPlainText(display.label)) ||
            (display.order !== undefined && !Number.isInteger(display.order)) ||
            (display.width !== undefined &&
              (!Number.isInteger(display.width) || Number(display.width) < 1 || Number(display.width) > 2000)) ||
            (display.visible !== undefined && typeof display.visible !== "boolean") ||
            (display.format !== undefined &&
              !["plain", "number", "currency", "date", "datetime"].includes(String(display.format)))) {
          issues.push(issue(
            "DISPLAY-CONFIG",
            "display_config contains unsupported or non-plain values.",
            "إعدادات العرض تحتوي خصائص غير مدعومة أو قيمة غير نصية.",
            "استخدم label وorder وwidth وformat وvisible فقط دون CSS أو HTML.",
            "تحقق من مفاتيح وقيم display_config.",
            `${path}.display_config`,
          ));
        }
      }
      if (field.import_config !== undefined) {
        const config = field.import_config;
        const allowed = new Set(["included", "source_header", "transform_rule_ref"]);
        if (!isRecord(config) || Object.keys(config).some((key) => !allowed.has(key)) ||
            (config.included !== undefined && typeof config.included !== "boolean") ||
            (config.source_header !== undefined && !isPlainText(config.source_header)) ||
            (config.transform_rule_ref !== undefined &&
              (typeof config.transform_rule_ref !== "string" || !KEY_PATTERN.test(config.transform_rule_ref)))) {
          issues.push(issue(
            "IMPORT-CONFIG",
            "import_config contains unsupported values.",
            "إعدادات الاستيراد تحتوي خصائص غير مدعومة.",
            "استخدم included وsource_header وtransform_rule_ref فقط، وأبقِ التحويلات في rules.",
            "تحقق من مفاتيح وقيم import_config.",
            `${path}.import_config`,
          ));
        }
      }
      if (field.length !== undefined && (!Number.isInteger(field.length) || Number(field.length) < 1 || Number(field.length) > 1_000_000)) {
        issues.push(issue(
          "LENGTH-INVALID",
          "Field length must be a positive bounded integer.",
          "طول الحقل غير صالح.",
          "أدخل طولًا صحيحًا موجبًا ضمن الحد المسموح.",
          "تحقق من length في خصائص الحقل.",
          `${path}.length`,
        ));
      }
      if (field.precision_scale !== undefined) {
        const precisionScale = field.precision_scale;
        if (!isRecord(precisionScale) ||
            !Number.isInteger(precisionScale.precision) || Number(precisionScale.precision) < 1 ||
            !Number.isInteger(precisionScale.scale) || Number(precisionScale.scale) < 0 ||
            Number(precisionScale.scale) > Number(precisionScale.precision) ||
            field.data_type !== "decimal") {
          issues.push(issue(
            "PRECISION-SCALE",
            "precision_scale must be valid and only applies to decimal fields.",
            "دقة ومقياس الحقل غير صالحين.",
            "حدد precision وscale صحيحين لحقل عشري فقط.",
            "تحقق من نوع الحقل وحدود precision_scale.",
            `${path}.precision_scale`,
          ));
        }
      }
      if (field.access !== "read" && field.access !== "read_write" && field.access !== "readonly") {
        issues.push(issue(
          "ACCESS-INVALID",
          "Field access mode is invalid.",
          "وضع الوصول إلى الحقل غير صالح.",
          "اختر read أو read_write أو readonly.",
          "تحقق من وضع الوصول لكل خاصية.",
          `${path}.access`,
        ));
      }
      if (typeof field.data_type !== "string" ||
          !["text", "integer", "decimal", "boolean", "date", "datetime", "time", "json", "select", "multi_select", "reference"].includes(field.data_type)) {
        issues.push(issue(
          "DATA-TYPE",
          "Field data_type is unsupported.",
          "نوع بيانات الحقل غير مدعوم.",
          "اختر نوعًا مدعومًا في عقد الكيان.",
          "تحقق من data_type لكل خاصية.",
          `${path}.data_type`,
        ));
      }
      for (const requiredBoolean of ["is_primary_key", "is_derived", "required", "unique", "nullable", "searchable", "filterable"] as const) {
        if (typeof field[requiredBoolean] !== "boolean") {
          issues.push(issue(
            "FIELD-FLAG",
            `${requiredBoolean} must be a boolean.`,
            `قيمة ${requiredBoolean} يجب أن تكون نعم أو لا.`,
            "أرسل قيمة منطقية صريحة لكل خاصية.",
            "تحقق من أعلام الحقل قبل الحفظ.",
            `${path}.${requiredBoolean}`,
          ));
        }
      }
    }
    if (primaryCount !== 1) {
      issues.push(issue(
        "PRIMARY-KEY-COUNT",
        "An entity must have exactly one primary key.",
        "يجب أن يحتوي الكيان على مفتاح أساسي واحد فقط.",
        "حدد حقلًا واحدًا بوصفه المفتاح الأساسي.",
        "تحقق من is_primary_key في محرر الخصائص.",
        "fields",
      ));
    }
    if (entityType === "contact") {
      for (const [fieldKey, columnRef] of [["id", "id"], ["full_name", "full_name"], ["created_at", "created_at"]]) {
        const managed = fields.find((field) => isRecord(field) && field.field_key === fieldKey);
        if (!isRecord(managed) || managed.column_ref !== columnRef ||
            managed.is_derived !== true || managed.access !== "readonly") {
          issues.push(issue(
            "CONTACT-DERIVED-FIELD",
            `Contact field ${fieldKey} must be a managed, derived, read-only field.`,
            `خاصية جهة الاتصال ${fieldKey} يجب أن تكون مشتقة وتلقائية وللقراءة فقط.`,
            "أعد الحقول النظامية من النموذج ولا تعدل روابطها أو صلاحيات كتابتها.",
            "تحقق من وجود id وfull_name وcreated_at كخصائص مشتقة للقراءة فقط.",
            `fields.${fieldKey}`,
          ));
        }
      }
    }
  }

  const accruals = spec.accruals;
  if (!Array.isArray(accruals)) {
    issues.push(issue(
      "ACCRUALS-SHAPE",
      "accruals must be an array.",
      "قائمة الاستحقاقات غير صالحة.",
      "أرسل قائمة الاستحقاقات حتى إن كانت فارغة.",
      "تحقق من accruals في تعريف الكيان.",
      "accruals",
    ));
  } else {
    for (const [index, rawAccrual] of accruals.entries()) {
      const path = `accruals[${index}]`;
      if (!isRecord(rawAccrual)) {
        issues.push(issue(
          "ACCRUAL-SHAPE",
          "Accrual definition must be an object.",
          "تعريف الاستحقاق غير صالح.",
          "أعد إنشاء الاستحقاق من نموذج تعريف الكيان.",
          "تحقق من بنية accruals.",
          path,
        ));
        continue;
      }
      const accrual = rawAccrual;
      if ((accrual.label !== undefined && !isPlainText(accrual.label)) ||
          (accrual.unit !== undefined && !isPlainText(accrual.unit)) ||
          (accrual.is_weight !== undefined &&
            (typeof accrual.is_weight !== "boolean" || (accrual.is_weight && accrual.metric_kind !== "quantitative")))) {
        issues.push(issue(
          "ACCRUAL-DETAILS", "accrual label, unit, or weight classification is invalid.",
          "اسم الاستحقاق أو وحدته أو تصنيف الوزن غير صالح.",
          "استخدم نصًا عاديًا وصنف الوزن كمقياس كمي.",
          "تحقق من label وunit وis_weight.", path,
        ));
      }
      if (typeof accrual.accrual_key !== "string" || !KEY_PATTERN.test(accrual.accrual_key) || definedAccrualKeys.has(accrual.accrual_key)) {
        issues.push(issue(
          "ACCRUAL-KEY",
          "accrual_key is invalid or duplicated.",
          "مفتاح الاستحقاق غير صالح أو مكرر.",
          "استخدم مفتاحًا فريدًا للاستحقاق داخل الكيان.",
          "تحقق من مفاتيح الاستحقاقات.",
          `${path}.accrual_key`,
        ));
      }
      if (typeof accrual.accrual_key === "string") definedAccrualKeys.add(accrual.accrual_key);
      if (!["financial", "quantitative", "temporal"].includes(String(accrual.metric_kind)) ||
          !["simple", "double", "compound"].includes(String(accrual.entry_kind))) {
        issues.push(issue(
          "ACCRUAL-KIND",
          "Accrual metric or entry kind is invalid.",
          "نوع مقياس الاستحقاق أو القيد غير صالح.",
          "اختر مقياسًا ماليًا أو كميًا أو زمنيًا، ونمط قيد مدعومًا.",
          "تحقق من metric_kind وentry_kind.",
          path,
        ));
      }
      if (typeof accrual.rules_ref !== "string" || !KEY_PATTERN.test(accrual.rules_ref)) {
        issues.push(issue(
          "ACCRUAL-RULES-REF",
          "Accrual business behavior must reference a rules entry.",
          "يجب أن تشير قواعد الاستحقاق المتغيرة إلى مورد rules.",
          "أضف rules_ref صالحًا بدل تضمين قواعد الأعمال في تعريف الكيان.",
          "تحقق من وجود القاعدة المشار إليها في مصدر rules.",
          `${path}.rules_ref`,
        ));
      }
      if (typeof accrual.statement_template !== "string" || /<\s*\/?\s*[a-z][^>]*>/i.test(accrual.statement_template)) {
        issues.push(issue(
          "ACCRUAL-TEMPLATE",
          "Accrual statement template must be plain text, not markup.",
          "قالب بيان الاستحقاق يجب أن يكون نصًا عاديًا دون وسوم.",
          "استخدم قالب نصي فقط دون HTML أو CSS.",
          "تحقق من محتوى statement_template قبل الحفظ.",
          `${path}.statement_template`,
        ));
      }
      if (typeof accrual.currency_field_key === "string" &&
          !definedFieldKeys.has(accrual.currency_field_key) && !(Array.isArray(fields) && fields.some(
            (field) => isRecord(field) && field.field_key === accrual.currency_field_key,
          ))) {
        issues.push(issue(
          "ACCRUAL-CURRENCY-FIELD",
          "currency_field_key does not reference an entity field.",
          "حقل العملة لا يشير إلى خاصية معرفة في الكيان.",
          "اختر حقل العملة من خصائص الكيان الحالية.",
          "تحقق من وجود currency_field_key في fields.",
          `${path}.currency_field_key`,
        ));
      }
    }
  }

  if (Array.isArray(spec.document_impact_bindings)) {
    for (const [index, rawBinding] of spec.document_impact_bindings.entries()) {
      const path = `document_impact_bindings[${index}]`;
      if (!isRecord(rawBinding) ||
          typeof rawBinding.document_key !== "string" || !KEY_PATTERN.test(rawBinding.document_key) ||
          typeof rawBinding.source_field_key !== "string" || !KEY_PATTERN.test(rawBinding.source_field_key) ||
          typeof rawBinding.accrual_key !== "string" || !KEY_PATTERN.test(rawBinding.accrual_key) ||
          (rawBinding.direction !== "credit" && rawBinding.direction !== "debit") ||
          !["simple", "double", "compound"].includes(String(rawBinding.entry_kind)) ||
          typeof rawBinding.active !== "boolean") {
        issues.push(issue(
          "DOCUMENT-BINDING",
          "Document impact binding has invalid or incomplete references.",
          "ربط تأثير المستند غير مكتمل أو يحتوي مرجعًا غير صالح.",
          "تحقق من المستند والحقل والاستحقاق ونمط القيد وحالة الربط.",
          "قارن المراجع بكيانات ومستندات واستحقاقات مسجلة.",
          path,
        ));
      } else {
        if (!definedFieldKeys.has(rawBinding.source_field_key as string)) {
          issues.push(issue(
            "DOCUMENT-SOURCE-FIELD",
            "source_field_key does not reference an entity field.",
            "حقل المصدر في ربط المستند غير معرف في الكيان.",
            "اختر حقل مصدر موجودًا في محرر الخصائص.",
            "تحقق من source_field_key في fields.",
            `${path}.source_field_key`,
          ));
        }
        if (!definedAccrualKeys.has(rawBinding.accrual_key as string)) {
          issues.push(issue(
            "DOCUMENT-ACCRUAL",
            "accrual_key does not reference an entity accrual.",
            "رابط المستند يشير إلى استحقاق غير معرف.",
            "اختر استحقاقًا معرفًا في قسم الاستحقاقات.",
            "تحقق من accrual_key في accruals.",
            `${path}.accrual_key`,
          ));
        }
      }
    }
  } else {
    issues.push(issue(
      "DOCUMENT-BINDINGS-SHAPE",
      "document_impact_bindings must be an array.",
      "قائمة روابط المستندات غير صالحة.",
      "أرسل قائمة روابط المستندات حتى إن كانت فارغة.",
      "تحقق من document_impact_bindings.",
      "document_impact_bindings",
    ));
  }

  if (!Array.isArray(spec.role_permissions)) {
    issues.push(issue(
      "ROLE-PERMISSIONS-SHAPE",
      "role_permissions must be an array.",
      "قائمة صلاحيات الأدوار غير صالحة.",
      "أرسل قائمة صلاحيات الأدوار حتى إن كانت فارغة.",
      "تحقق من role_permissions.",
      "role_permissions",
    ));
  } else {
    const actions = new Set([
      "view", "create", "update_properties", "lock_unlock",
      "archive", "view_entitlements", "post_operations",
    ]);
    for (const [index, rawPermission] of spec.role_permissions.entries()) {
      const path = `role_permissions[${index}]`;
      if (!isRecord(rawPermission) || typeof rawPermission.role_key !== "string" ||
          !KEY_PATTERN.test(rawPermission.role_key) || typeof rawPermission.inherit !== "boolean" ||
          !isRecord(rawPermission.permissions) ||
          Object.keys(rawPermission.permissions).some((action) => !actions.has(action)) ||
          Object.values(rawPermission.permissions).some((allowed) => typeof allowed !== "boolean")) {
        issues.push(issue(
          "ROLE-PERMISSION",
          "Role permissions contain an invalid role or action.",
          "صلاحيات الدور تحتوي دورًا أو إجراءً غير صالح.",
          "استخدم دورًا معرفًا وإجراءات الصلاحيات المعتمدة.",
          "تحقق من role_key وinherit وpermissions.",
          path,
        ));
      }
    }
  }

  if (entityType === "report") {
    if (context.actor_role !== "admin") {
      issues.push(issue(
        "XSQL-ADMIN-ONLY",
        "Only an admin may define or update XSQL.",
        "إنشاء تعريف تقرير XSQL أو تعديله مقصور على مسؤول النظام.",
        "استخدم حساب admin المخول ثم أعد إرسال التعريف.",
        "تحقق من دور المستخدم من مصدر مصادقة موثوق في الكور.",
        "report.xsql_query",
      ));
    }
    const report = spec.report;
    if (!isRecord(report) || typeof report.xsql_query !== "string" || !report.xsql_query.trim()) {
      issues.push(issue(
        "XSQL-REQUIRED",
        "Report definition requires a non-empty XSQL query.",
        "تعريف التقرير يحتاج إلى استعلام XSQL غير فارغ.",
        "أدخل نص الاستعلام واحفظه كتعريف فقط؛ لا تنفذه من النموذج.",
        "تحقق من استعلام التقرير قبل الحفظ.",
        "report.xsql_query",
      ));
    }
  } else if (spec.report !== undefined) {
    issues.push(issue(
      "XSQL-TYPE",
      "Only report entities may contain XSQL.",
      "يُسمح بتعريف XSQL للتقارير فقط.",
      "أزل report من الأنواع الأخرى.",
      "تحقق من نوع الكيان ومحتوى التقرير.",
      "report",
    ));
  }

  return issues;
}
