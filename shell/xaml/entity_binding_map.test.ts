import assert from "node:assert/strict";
import test from "node:test";
import type { EntityDefinitionSpec } from "../../packages/shared/contracts/entity_definition";
import { DiagnosticRouter } from "../runtime/diagnostic_router";
import {
  buildXamlEntityContext,
  exportEntityBindingMap,
  resolveEntityXamlBindings,
  routeEntityDefinitionIssues,
} from "./entity_binding_map";

const definition: EntityDefinitionSpec = {
  entity_key: "customers",
  entity_type: "standard",
  datasource_id: "primary_db",
  app_key: "crm",
  label: "العملاء",
  status: "active",
  classification: {},
  fields: [{
    field_key: "display_name",
    column_ref: "full_name",
    access: "read",
    is_primary_key: false,
    is_derived: true,
    data_type: "text",
    required: false,
    unique: false,
    nullable: true,
    searchable: true,
    filterable: true,
  }, {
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

test("resolves logical XAML field keys through physical datasource columns", () => {
  const map = exportEntityBindingMap(definition, ["full_name", "customer_id"]);
  const context = buildXamlEntityContext(map, { full_name: "Mona", customer_id: "C-7" });
  assert.equal(resolveEntityXamlBindings("{{ entity.display_name }} ({{ entity.customer_id }})", map, {
    full_name: "Mona",
    customer_id: "C-7",
  }), "Mona (C-7)");
  assert.equal((context.entity as Record<string, unknown>).display_name, "Mona");
});

test("flags schema drift, hides stale values, and routes Arabic repair guidance", () => {
  const map = exportEntityBindingMap(definition, ["customer_id"]);
  assert.equal(map.bindings[0].drifted, true);
  assert.equal(map.issues.length, 1);
  assert.equal(resolveEntityXamlBindings("{{ entity.display_name }}", map, { full_name: "stale" }), "");

  const router = new DiagnosticRouter();
  const decision = routeEntityDefinitionIssues(map.issues, router, {
    workspaceId: "workspace-1",
    routeKey: "/entity-manager",
  })[0];
  assert.equal(decision.xamlContract["resolutionAr"], map.issues[0].resolution_ar);
  assert.equal(decision.xamlContract["verifyStepAr"], map.issues[0].verify_step_ar);
  assert.equal(decision.blocking, false);
});
