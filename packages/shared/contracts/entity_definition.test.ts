import assert from "node:assert/strict";
import test from "node:test";
import { validateEntityDefinition, type EntityDefinitionSpec } from "./entity_definition";

function validDefinition(): EntityDefinitionSpec {
  return {
    entity_key: "customers",
    entity_type: "standard",
    datasource_id: "primary_db",
    app_key: "crm",
    label: "العملاء",
    status: "active",
    classification: { primary: "operational" },
    fields: [{
      field_key: "customer_id",
      column_ref: "customer_id",
      access: "readonly",
      is_primary_key: true,
      is_derived: false,
      data_type: "text",
      required: true,
      unique: true,
      nullable: false,
      searchable: true,
      filterable: true,
    }],
    accruals: [],
    document_impact_bindings: [],
    role_permissions: [],
  };
}

test("accepts a valid entity definition and rejects key/type mutation", () => {
  const definition = validDefinition();
  assert.deepEqual(validateEntityDefinition(definition), []);
  const issues = validateEntityDefinition(definition, {
    existing: { entity_key: "vendors", entity_type: "contact" },
  });
  assert.ok(issues.some((item) => item.code === "LGC-EENTITY-KEY-IMMUTABLE"));
  assert.ok(issues.some((item) => item.code === "LGC-EENTITY-TYPE-IMMUTABLE"));
});

test("rejects writable derived fields and invalid field-to-column mappings", () => {
  const definition = validDefinition();
  definition.fields[0] = {
    ...definition.fields[0],
    column_ref: "orders;DROP_TABLE",
    access: "read_write",
    is_derived: true,
  };
  const issues = validateEntityDefinition(definition);
  assert.ok(issues.some((item) => item.code === "LGC-EENTITY-COLUMN-REFERENCE"));
  assert.ok(issues.some((item) => item.code === "LGC-EENTITY-DERIVED-WRITABLE"));
});

test("XSQL requires admin, and SVG checks size and unsafe markup", () => {
  const definition = validDefinition();
  definition.entity_type = "report";
  definition.report = { xsql_query: "SELECT 1" };
  assert.ok(validateEntityDefinition(definition).some((item) => item.code === "LGC-EENTITY-XSQL-ADMIN-ONLY"));
  assert.deepEqual(validateEntityDefinition(definition, { actor_role: "admin" }), []);
  assert.ok(validateEntityDefinition(validDefinition(), {
    icon_svg: '<svg><script>alert(1)</script></svg>',
  }).some((item) => item.code === "LGC-EENTITY-ICON-SVG-UNSAFE"));
});

test("validates contact categories and weight measures", () => {
  const definition = validDefinition();
  definition.contact_kind = "customer";
  assert.ok(validateEntityDefinition(definition).some((item) => item.code === "LGC-EENTITY-CONTACT-KIND"));
  delete definition.contact_kind;
  definition.accruals = [{
    accrual_key: "weight", metric_kind: "quantitative", is_weight: true, label: "الوزن",
    unit: "kg", entry_kind: "simple", statement_template: "", rules_ref: "weight_rule",
  }];
  assert.deepEqual(validateEntityDefinition(definition), []);
  definition.accruals[0].metric_kind = "financial";
  assert.ok(validateEntityDefinition(definition).some((item) => item.code === "LGC-EENTITY-ACCRUAL-DETAILS"));
});

test("validates the shape of simple and compound accrual definitions", () => {
  const definition = validDefinition();
  definition.entity_type = "accrual";
  definition.accrual_posting = {
    category: "financial", entry_kind: "simple", document: "invoice", statement_template: "{{ amount }}",
    amount_field: "amount", credit_entity: "customers", credit_field: "customer", credit_entitlement: "balance",
    debit_entity: "suppliers", debit_field: "supplier", debit_entitlement: "balance",
    currency_field: "currency", exchange_kind: "buy",
  };
  assert.deepEqual(validateEntityDefinition(definition), []);
  definition.accrual_posting.statement_template = "س".repeat(10_000);
  assert.deepEqual(validateEntityDefinition(definition), []);
  definition.accrual_posting.statement_template = "س".repeat(10_001);
  assert.ok(validateEntityDefinition(definition).some((item) => item.code === "LGC-EENTITY-ACCRUAL-POSTING"));
  definition.accrual_posting.statement_template = "{{ amount }}";
  definition.accrual_posting.exchange_kind = undefined;
  assert.ok(validateEntityDefinition(definition).some((item) => item.code === "LGC-EENTITY-ACCRUAL-POSTING"));
  definition.accrual_posting = {
    category: "quantitative", entry_kind: "compound", document: "invoice", statement_template: "{{ amount }}",
    grid_field: "lines", party_entities: ["customers", "suppliers"], line_entity_field: "entity",
    line_entitlement_field: "measure", line_account_field: "account", line_amount_field: "amount",
    line_direction_field: "direction", line_description_field: "description",
  };
  assert.deepEqual(validateEntityDefinition(definition), []);
  definition.accrual_posting.party_entities = [];
  assert.ok(validateEntityDefinition(definition).some((item) => item.code === "LGC-EENTITY-ACCRUAL-POSTING"));
});
