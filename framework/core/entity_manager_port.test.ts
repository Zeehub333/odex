import assert from "node:assert/strict";
import test from "node:test";
import type { EntityDefinitionSpec } from "../../packages/shared/contracts/entity_definition";
import { OSMEntityManagerPort } from "./entity_manager_port";

const definition: EntityDefinitionSpec = {
  entity_key: "customer",
  entity_type: "standard",
  datasource_id: "primary_db",
  app_key: "sales",
  label: "Customer",
  status: "active",
  classification: {},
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

test("OSM upsert sends JSON as stdin with an argument-vector command", async () => {
  let receivedArgs: readonly string[] = [];
  let receivedInput = "";
  const port = new OSMEntityManagerPort(async (args, stdin) => {
    receivedArgs = args;
    receivedInput = stdin ?? "";
    return { exit_code: 0, stdout: JSON.stringify(definition), stderr: "" };
  });

  const result = await port.upsertEntityDefinition(definition, "<svg></svg>");

  assert.deepEqual(receivedArgs, ["entity", "upsert", "--definition", "-"]);
  assert.deepEqual(JSON.parse(receivedInput), { definition, icon_svg: "<svg></svg>" });
  assert.equal(result.definition?.entity_key, definition.entity_key);
});

test("document definitions are sent to the OSM registry", async () => {
  const document = {
    document_key: "invoice",
    submittable: true,
    is_table: false,
    fields: [{ field_key: "amount", data_type: "decimal" as const }],
  };
  const port = new OSMEntityManagerPort(async (args, stdin) => {
    assert.deepEqual(args, ["document", "upsert", "--definition", "-"]);
    assert.deepEqual(JSON.parse(stdin ?? ""), document);
    return { exit_code: 0, stdout: JSON.stringify(document), stderr: "" };
  });
  await port.upsertDocumentDefinition(document);
});
