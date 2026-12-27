import assert from "node:assert/strict";
import test from "node:test";
import type { EntityDefinitionSpec } from "../../packages/shared/contracts/entity_definition";
import {
  createEntityManagerFormModel,
  derivedFieldsFor,
  submitEntityManagerForm,
  validateIconFileSize,
} from "./entity_manager";

function definition(entityType: EntityDefinitionSpec["entity_type"]): EntityDefinitionSpec {
  return {
    entity_key: "employees",
    entity_type: entityType,
    datasource_id: "primary_db",
    app_key: "hr",
    label: "الموظفون",
    status: "active",
    classification: {},
    fields: [],
    accruals: [],
    document_impact_bindings: [],
    role_permissions: [],
    ...(entityType === "report" ? { report: { xsql_query: "SELECT 1" } } : {}),
  };
}

test("the form keeps identity immutable and exposes the design sections", () => {
  const model = createEntityManagerFormModel(definition("standard"), { editing: true });
  assert.deepEqual(model.sections.map((section) => section.key), [
    "identity", "classification", "fields", "accruals", "documents", "roles",
  ]);
  assert.equal(model.sections[0].controls[0].readonly, true);
});

test("contact-derived identity fields are read-only and report query requires admin", () => {
  const contactFields = derivedFieldsFor("contact");
  assert.deepEqual(contactFields.map((field) => field.field_key), ["id", "full_name", "created_at"]);
  assert.ok(contactFields.every((field) => field.is_derived && field.access === "readonly"));
  assert.equal(createEntityManagerFormModel(definition("report"), { actor_role: "user" }).can_submit, false);
  assert.equal(createEntityManagerFormModel(definition("report"), { actor_role: "admin" }).can_submit, true);
});

test("accrual form exposes the posting-definition editor", () => {
  const model = createEntityManagerFormModel(definition("accrual"));
  assert.ok(model.sections.find((section) => section.key === "accruals")?.controls.some(
    (control) => control.key === "accrual_posting" && control.kind === "accrual-posting-editor",
  ));
});

test("icon selection size is bounded at 2MB", () => {
  assert.equal(validateIconFileSize(2_000_000).valid, true);
  assert.equal(validateIconFileSize(2_000_001).valid, false);
});

test("submits contact definitions with managed read-only fields through the core port", async () => {
  let submitted: EntityDefinitionSpec | undefined;
  const port = {
    async upsertEntityDefinition(value: EntityDefinitionSpec) {
      submitted = value;
      return { definition: value };
    },
    async transferEntityApp() {},
    async readEntityDefinition() {
      return definition("contact");
    },
    async exportEntityBindingMap() {
      return {};
    },
  };
  const result = await submitEntityManagerForm(definition("contact"), port, { actor_role: "user" });
  assert.deepEqual(result.issues, []);
  assert.ok(["id", "full_name", "created_at"].every((key) =>
    submitted?.fields.some((field) => field.field_key === key && field.is_derived && field.access === "readonly")));
  assert.ok(["first_name", "email", "phone_number", "country"].every((key) =>
    submitted?.fields.some((field) => field.field_key === key && field.access === "read_write")));
});
