import type {
  EntityDefinitionSpec,
  EntityDefinitionValidationContext,
  EntityType,
  FieldPropertySpec,
} from "../../packages/shared/contracts/entity_definition";
import { validateEntityDefinition } from "../../packages/shared/contracts/entity_definition";

export type EntityManagerControl =
  | { key: string; label_ar: string; kind: "text" | "select" | "status" | "icon"; readonly: boolean; required: boolean }
  | { key: string; label_ar: string; kind: "field-editor"; readonly: false }
  | { key: string; label_ar: string; kind: "accrual-editor" | "accrual-posting-editor" | "document-link-editor" | "role-permission-editor"; readonly: false }
  | { key: string; label_ar: string; kind: "xsql-editor"; readonly: boolean; admin_only: true };

export interface EntityManagerSection {
  key: "identity" | "classification" | "fields" | "accruals" | "documents" | "roles" | "report";
  title_ar: string;
  controls: EntityManagerControl[];
}

export interface EntityManagerFormModel {
  entity_key: string;
  entity_type: EntityType;
  sections: EntityManagerSection[];
  derived_fields: FieldPropertySpec[];
  icon_max_bytes: number;
  can_submit: boolean;
}

export interface EntityManagerCorePort {
  upsertEntityDefinition(
    definition: EntityDefinitionSpec,
    iconSvg?: string,
  ): Promise<{ definition?: EntityDefinitionSpec; issues?: ReturnType<typeof validateEntityDefinition> }>;
  transferEntityApp(entityKey: string, appKey: string): Promise<void>;
  readEntityDefinition(entityKey: string): Promise<EntityDefinitionSpec>;
  exportEntityBindingMap(entityKey: string, actualColumns: readonly string[]): Promise<unknown>;
}

const CONTACT_DERIVED_FIELDS: FieldPropertySpec[] = [
  {
    field_key: "id",
    column_ref: "id",
    access: "readonly",
    is_primary_key: true,
    is_derived: true,
    data_type: "text",
    required: true,
    unique: true,
    nullable: false,
    searchable: true,
    filterable: true,
    display_config: { label: "المعرّف", visible: true },
  },
  {
    field_key: "full_name",
    column_ref: "full_name",
    access: "readonly",
    is_primary_key: false,
    is_derived: true,
    data_type: "text",
    required: true,
    unique: false,
    nullable: false,
    searchable: true,
    filterable: true,
    display_config: { label: "الاسم الكامل", visible: true },
  },
  {
    field_key: "created_at",
    column_ref: "created_at",
    access: "readonly",
    is_primary_key: false,
    is_derived: true,
    data_type: "datetime",
    required: true,
    unique: false,
    nullable: false,
    searchable: false,
    filterable: true,
    display_config: { label: "تاريخ الإنشاء", format: "datetime", visible: true },
  },
];

const CONTACT_PERSON_FIELDS: Array<{ key: string; label: string; type?: FieldPropertySpec["data_type"]; required?: boolean; searchable?: boolean; options?: string[] }> = [
  { key: "first_name", label: "الاسم الأول", required: true, searchable: true },
  { key: "middle_name", label: "الاسم الأوسط" },
  { key: "last_name", label: "اسم العائلة", required: true, searchable: true },
  { key: "date_of_birth", label: "تاريخ الميلاد", type: "date", required: true },
  { key: "age", label: "العمر", type: "integer", required: true },
  { key: "gender", label: "الجنس", type: "select", required: true, options: ["female", "male", "non-binary", "prefer-not-to-say"] },
  { key: "email", label: "البريد الإلكتروني", required: true, searchable: true },
  { key: "phone_number", label: "رقم الهاتف", required: true },
  { key: "street_address", label: "عنوان الشارع", required: true },
  { key: "city", label: "المدينة", required: true },
  { key: "state_or_province", label: "الولاية أو المحافظة", required: true },
  { key: "postal_code", label: "الرمز البريدي", required: true },
  { key: "country", label: "الدولة", required: true },
  { key: "nationality", label: "الجنسية", required: true },
  { key: "occupation", label: "المهنة", required: true },
  { key: "company", label: "الشركة" },
  { key: "is_active", label: "نشط", type: "boolean" },
];

export function contactPersonFields(): FieldPropertySpec[] {
  return CONTACT_PERSON_FIELDS.map(({ key, label, type, required, searchable, options }) => ({
    field_key: key, column_ref: key, access: "read_write", is_primary_key: false,
    is_derived: false, data_type: type ?? "text", required: Boolean(required),
    unique: false, nullable: !required, searchable: Boolean(searchable), filterable: false,
    ...(options ? { options: [...options] } : {}),
    ...(key === "is_active" ? { default_value: true } : {}),
    display_config: { label, visible: true },
  }));
}

export function derivedFieldsFor(type: EntityType): FieldPropertySpec[] {
  return type === "contact" ? CONTACT_DERIVED_FIELDS.map((field) => ({ ...field })) : [];
}

export function createEntityManagerFormModel(
  definition: EntityDefinitionSpec,
  options: { editing?: boolean; actor_role?: string } = {},
): EntityManagerFormModel {
  const sections: EntityManagerSection[] = [
    {
      key: "identity",
      title_ar: "الهوية ومصدر البيانات",
      controls: [
        { key: "entity_key", label_ar: "مفتاح الكيان", kind: "text", readonly: Boolean(options.editing), required: true },
        { key: "entity_type", label_ar: "نوع الكيان", kind: "select", readonly: Boolean(options.editing), required: true },
        { key: "datasource_id", label_ar: "مصدر البيانات", kind: "select", readonly: false, required: true },
        { key: "app_key", label_ar: "التطبيق", kind: "select", readonly: false, required: true },
        { key: "label", label_ar: "اسم الكيان", kind: "text", readonly: false, required: true },
        { key: "icon_asset_ref", label_ar: "أيقونة SVG", kind: "icon", readonly: false, required: false },
      ],
    },
    {
      key: "classification",
      title_ar: "التصنيف والحالة",
      controls: [
        { key: "classification", label_ar: "التصنيف", kind: "select", readonly: false, required: true },
        { key: "status", label_ar: "الحالة أو القفل", kind: "status", readonly: false, required: true },
      ],
    },
    {
      key: "fields",
      title_ar: "خصائص الحقول",
      controls: [{ key: "fields", label_ar: "محرر الحقول وروابط الأعمدة", kind: "field-editor", readonly: false }],
    },
    {
      key: "accruals",
      title_ar: "استحقاقات الكيان",
      controls: [{ key: "accruals", label_ar: "مقاييس الاستحقاق وقواعدها", kind: "accrual-editor", readonly: false }],
    },
    {
      key: "documents",
      title_ar: "ربط المستندات المؤثرة",
      controls: [{ key: "document_impact_bindings", label_ar: "روابط المستندات", kind: "document-link-editor", readonly: false }],
    },
    {
      key: "roles",
      title_ar: "صلاحيات الأدوار",
      controls: [{ key: "role_permissions", label_ar: "الصلاحيات", kind: "role-permission-editor", readonly: false }],
    },
  ];

  if (definition.entity_type === "report") {
    sections.push({
      key: "report",
      title_ar: "تعريف التقرير",
      controls: [{
        key: "report.xsql_query",
        label_ar: "استعلام XSQL (حفظ فقط، دون تنفيذ)",
        kind: "xsql-editor",
        readonly: options.actor_role !== "admin",
        admin_only: true,
      }],
    });
  }
  if (definition.entity_type === "contact") {
    sections[0].controls.push({
      key: "contact_kind", label_ar: "تصنيف جهة الاتصال", kind: "select", readonly: false, required: false,
    });
  }
  if (definition.entity_type === "accrual") {
    sections[3].controls.push({
      key: "accrual_posting", label_ar: "تعريف القيد البسيط أو المركب", kind: "accrual-posting-editor", readonly: false,
    });
  }

  return {
    entity_key: definition.entity_key,
    entity_type: definition.entity_type,
    sections,
    derived_fields: derivedFieldsFor(definition.entity_type),
    icon_max_bytes: 2_000_000,
    can_submit: definition.entity_type !== "report" || options.actor_role === "admin",
  };
}

export function validateEntityManagerSubmission(
  definition: unknown,
  context: EntityDefinitionValidationContext,
) {
  return validateEntityDefinition(definition, context);
}

export function validateIconFileSize(size: number): { valid: boolean; resolution_ar?: string } {
  return size >= 0 && size <= 2_000_000
    ? { valid: true }
    : {
      valid: false,
      resolution_ar: "اختر ملف SVG لا يتجاوز حجمه 2MB، ثم أرسله للتحقق الآمن على الخادم.",
    };
}

export async function submitEntityManagerForm(
  definition: EntityDefinitionSpec,
  port: EntityManagerCorePort,
  context: EntityDefinitionValidationContext,
): Promise<{ definition?: EntityDefinitionSpec; issues: ReturnType<typeof validateEntityDefinition> }> {
  const managedContactKeys = new Set(["id", "full_name", "created_at"]);
  const normalized = definition.entity_type === "contact"
    ? {
      ...definition,
      fields: [
        ...derivedFieldsFor("contact"),
        ...(!context.existing ? contactPersonFields().filter((field) =>
          !definition.fields.some((existing) => existing.field_key === field.field_key)) : []),
        ...definition.fields
          .filter((field) => !managedContactKeys.has(field.field_key))
          .map((field) => ({ ...field, is_primary_key: false })),
      ],
    }
    : definition;
  const issues = validateEntityDefinition(normalized, context);
  if (issues.length > 0) return { issues };
  const response = await port.upsertEntityDefinition(normalized, context.icon_svg);
  return { definition: response.definition, issues: response.issues ?? [] };
}
