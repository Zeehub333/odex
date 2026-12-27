# Entity Manager: entity design contract

## Core concepts

- **Entity** is a stable logical identity and schema definition for a subject or record type, such as a customer, supplier, item, or child entity. It describes fields and bindings; it is not the everyday CRUD screen for entity records. `entity_key` and `entity_type` (`standard`, `contact`, `report`, `accrual`) are fixed after creation.
- **Entity accrual** is a cumulative financial, quantitative, or temporal measure associated with an entity and one or more documents. The definition records its simple/double/compound entry kind, optional currency field, and a plain-text statement template. Changing business behavior belongs in a referenced `rules_ref`, not in the entity contract.
- **Field properties** describe a logical value and its physical datasource column. `field_key` is the stable XAML-facing name; `column_ref` is the actual column name. Metadata flags do not create or alter columns in the user's datasource.
- **Document impact binding** maps a document field and direction to an entity accrual. It is a declarative relationship, not an embedded posting algorithm.

## Contract

The shared TypeScript contract lives in `packages/shared/contracts/entity_definition.ts`.

### `EntityDefinitionSpec`

```ts
interface EntityDefinitionSpec {
  entity_key: string;
  entity_type: "standard" | "contact" | "report" | "accrual";
  contact_kind?: "employee" | "customer" | "supplier" | "partner";
  datasource_id: string;
  app_key: string;
  label: string;
  status: "active" | "inactive" | "locked" | "archived";
  classification: { primary?: string; parent_entity?: string };
  icon_asset_ref?: string;
  fields: FieldPropertySpec[];
  accruals: AccrualDefinitionSpec[];
  document_impact_bindings: DocumentImpactBinding[];
  role_permissions: EntityRolePermission[];
  report?: { xsql_query: string };
  accrual_posting?: AccrualPostingDefinition;
}
```

`icon_asset_ref` is a local reference to an SVG asset, never inline markup. The report query is stored as data only; the entity form and registry do not execute it. The OSM boundary accepts report changes only when its trusted caller identifies the actor as `admin`.

### `FieldPropertySpec`

The contract separates stable logical names from database references and prohibits embedded HTML/CSS configuration:

```ts
interface FieldPropertySpec {
  field_key: string;
  column_ref: string;
  access: "read" | "read_write" | "readonly";
  is_primary_key: boolean;
  is_derived: boolean;
  data_type:
    | "text" | "integer" | "decimal" | "boolean" | "date" | "datetime" | "time"
    | "json" | "select" | "multi_select" | "reference";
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
    label?: string; order?: number; width?: number;
    format?: "plain" | "number" | "currency" | "date" | "datetime";
    visible?: boolean;
  };
  import_config?: {
    included?: boolean; source_header?: string; transform_rule_ref?: string;
  };
}
```

`validateEntityDefinition` checks key/type stability, field and column references, type/constraint consistency, derived-field write access, accrual and document references, role actions, plain-text settings, report permissions, and SVG input size/safety. For `contact`, the form supplies `id`, `full_name`, and `created_at` as derived read-only fields. On creation it also supplies the source project's person fields, including names, contact details, address, and `is_active`; existing fields are preserved on edits. Their default column references must be checked against the actual datasource. `contact_kind` is optional for compatibility with existing definitions; when provided it must be `employee`, `customer`, `supplier`, or `partner`.

The Go registry additionally runs a structural XSQL check for report definitions: it accepts a single `SELECT` or `WITH` statement, checks balanced parentheses and closed comments/quoted values, and extracts unique `{{parameter_name}}` placeholders with simple type/label inference. This is not a SQL semantic parser, authorization mechanism, read-only guarantee, or execution sandbox. XSQL is stored as data and is never executed by the form or registry.

Inspect a standalone query with `osm entity xsql-inspect --query <path>` or pass it on standard input using `--query -`. The command returns inferred parameter keys, labels, and input types; it performs no database connection or query execution. Use `osm entity validate --definition <path>` to validate a report as part of its complete entity definition.

### `AccrualDefinitionSpec` and `DocumentImpactBinding`

```ts
interface AccrualDefinitionSpec {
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

interface DocumentImpactBinding {
  document_key: string;
  source_field_key: string;
  accrual_key: string;
  direction: "credit" | "debit";
  entry_kind: "simple" | "double" | "compound";
  active: boolean;
}
```

Weight is represented as a quantitative measure with `is_weight: true`; its label and unit are optional plain text. The existing required `rules_ref` and entry metadata remain unchanged. This represents measure metadata, not the source application's full accrual-posting definition.

The form keeps accrual setup, document links, field properties, classification, and role permissions in separate sections. It does not permit direct entity deletion; deactivate, lock, or archive instead. Changing an entity's key or type requires a separately approved migration.

## Planned package-scoped storage

**Status: planned, not implemented.** The current storage and OSM behavior are described in the following sections. The proposed replacement puts one local registry per package at:

```text
<project-root>/pkgs/<pkgName>/data/package.sqlite
```

`pkgName` must resolve to an OSM-registered package and be validated as a safe path component. The registry belongs to the package, not to an application or an external datasource. Each package's database is isolated from other packages and remains outside `packages/rex/apps/`. OSM is the authority for package lookup, access control, and storage operations.

The package registry is planned to contain:

| Data | Intended tables or ownership |
|---|---|
| Entity definitions and bindings | `entities`, `entity_fields`, `entity_accruals`, `entity_document_links`, and schema migrations. |
| Datasource connections | A package-scoped connections table with connection identity, engine, host, port, database name, username, and a protected credential or secret reference. The external database itself remains in its configured location. |
| Users | Package-scoped `users` and role associations. Passwords are one-way password hashes, not encrypted passwords. |
| Audit | Package-scoped `audit_log` events for entity, connection, user, rule, and application-state operations. Events never include credentials or secret values. |
| Rules | Package-scoped rules or references, integrated with the existing rules authority; this does not introduce a second rules engine. |
| Application status | A package-scoped `app_status` table keyed by application identity. |

`datasource_id` is unique within its package, and entity bindings resolve through that package's registered connections. Application transfer within a package preserves the entity identity; cross-package transfer requires an explicit migration of dependencies, permissions, and audit history rather than a silent move.

The proposed CLI is `osm add-db <name> --package <pkgName> --engine <engine> --host <host> --port <port> --username <user> --dbname <database>`. Passwords must be supplied through a secure prompt or another protected input, not a command-line argument, so they are not exposed in process listings or shell history. Existing commands need an explicit compatibility and migration strategy.

There is **no AES-1024 standard**. Subject to approval, use a well-supported authenticated encryption scheme such as AES-256-GCM for recoverable connection credentials and other designated secrets. Protect encryption keys outside the SQLite file using the host's OS-backed key store, and define key rotation, backup, and recovery before deployment. User passwords instead use a modern salted password hash such as Argon2id. Encrypting selected secrets does not encrypt the rest of the SQLite file; full-database encryption would require a separately selected and supported implementation.

Implementation must migrate the existing global entity registry and OSM connection records without silently overwriting package data: identify package ownership, require resolution of ambiguous ownership, verify migrated records, and retain a protected rollback copy until explicitly removed. Existing OSM `create-db` currently accepts `--password` and persists the password in the OSM JSON store; the package-scoped encrypted storage and secure input above are **not yet available**. Protect existing files in the meantime, and exclude databases, secrets, and key material from source control.

## Local core SQLite registry

OSM initializes or upgrades `data/entity_registry.sqlite` from the project root. The database is outside `packages/rex/apps/`. It is managed by `core/osm/storage/entity_registry.go`; schema upgrades use the migration table and idempotent table/index creation.

| Table | Contents |
|---|---|
| `entities` | Stable key/type, optional contact kind, `datasource_id`, app, label, status, classification, icon asset reference, report query text, role-permission JSON, version and timestamps. |
| `entity_fields` | One row per logical field: `field_key` to `column_ref`, access, key/derived flags, datatype and constraints, reference, defaults/options, display/import configuration. |
| `entity_accruals` | Accrual kind, optional label/unit and weight flag, entry mode, currency field, statement template, and `rules_ref`; no mutable business rule implementation. |
| `entity_document_links` | Document/source-field/accrual relationships, direction, entry mode, enabled state, and timestamps. |
| `entity_audit_log` | Create/update/link/transfer audit events with actor, datasource, action, details, and timestamp. Registry operations append these events transactionally. |
| `entity_registry_migrations` | Applied schema versions used for automatic upgrade tracking. |

`datasource_id` refers to a datasource already registered by OSM (currently the registered database name, with `metadata.datasource_id` supported as an alias). The registry does not duplicate that datasource catalogue. OSM checks the reference before saving. The binding-map API requires the caller to supply the datasource's actual column names (`--columns` in the current CLI); it never guesses or creates missing columns.

### Document and posting definitions

OSM stores document definitions in the `documents` table of the same registry. Each definition has `document_key`, `submittable`, `is_table`, and `fields`. A field has `field_key`, `data_type`, and, for references and tables respectively, `reference_entity` or `child_document`. Register a child document before a parent that references it. A child document must be marked `is_table`; a posting's main document must be submittable and cannot be a table.

An accrual entity may optionally contain `accrual_posting` for compatibility with existing definitions. Omitting it when editing preserves the existing posting definition. It specifies `category`, `entry_kind`, `document`, and `statement_template`. A simple definition identifies `amount_field`, each party's entity, document reference field and accrual measure, and optional `currency_field`/`exchange_kind`. A compound definition identifies `grid_field`, `party_entities`, line entity/measure/account/amount/direction/description fields, and optional `line_currency_field`/`exchange_kind`.

The registry validates references against the saved document definitions and party entities in the same SQLite transaction. Amount fields must be numeric, simple party fields must reference their selected entity, and each party must have a matching measure. Financial currency fields must reference `currencies` and specify `buy` or `sell`. Editing a referenced document or party measure is rejected atomically if it invalidates a saved posting definition. Weight measures match the quantitative category. `osm entity validate` performs the same transactional checks and rolls back its changes.

Use `osm document upsert --definition <path>` or `--definition -` for JSON on stdin, and `osm document read <document_key>` to read a definition. These are definition operations only; application integration must supply the actual document schemas. New or explicitly edited posting templates are parsed by the Go Jinja-compatible parser without execution. The supported subset permits expressions, filters, `if`/`elif`/`else`, and up to two nested `for` loops. Function and method calls, private attributes, imports, includes, macros, raw blocks, HTML markup, and other control statements are rejected. The limit is 10,000 Unicode characters and 1,000 lexer tokens. This subset is not fully compatible with Python Jinja2; previously saved templates are not revalidated unless explicitly supplied in an update. Rendering remains unimplemented.

The source application's document lifecycle, currency conversion, journal, reversal, and balance projection have **not** been ported. REX does not yet have the document and currency runtime required to execute them safely; no posting or lifecycle API is supplied by this definition-only change.

### Atomic core operations

`EntityRegistry` exposes:

- `UpsertEntityDefinition`: validates, preserves immutable identity/type, and writes the entity, fields, accruals, document links, and audit event in one SQLite transaction.
- `LinkEntityAccrual` and `LinkEntityDocument`: atomically add/update one relationship and its audit entry.
- `TransferEntityApp`: changes only app ownership and version, and audits the transfer.
- `ExportEntityBindingMap`: returns `field_key -> column_ref` plus `drifted` flags from the datasource adapter's actual column list.

SQLite triggers also reject direct changes to `entity_key`/`entity_type` and direct entity deletion. A locked entity cannot be changed by a non-admin actor; inactive and archived states remain auditable.

## Framework form and OSM flow

`framework/core/entity_manager.ts` supplies a serializable form model with separate identity, classification, field, accrual, document, role, and report sections. `framework/shell/entity_manager.ts` exposes it to the framework shell. The OSM page at `/core/entities` provides a contract-oriented data-entry form and JSON export. It does not save directly over HTTP: the exported JSON is checked and saved through the OSM CLI, which applies the registry validations and role checks. The legacy `/api/entities` endpoint that wrote an alternate package JSON registry was removed; entity definitions continue to use the SQLite registry. This is a design/command surface, not a Canvas renderer; it does not fill the Canvas host or the dynamic workspace renderer.

`OSMEntityManagerPort` sends the JSON definition through an injected argument-vector command transport, not a shell-interpolated string:

1. The form applies the 2MB selection limit, inserts managed contact fields, and calls `validateEntityDefinition`.
2. The OSM transport invokes `entity upsert --definition -`, passing the definition envelope on standard input.
3. OSM checks the registered datasource, field/schema constraints, report role, and SVG safety; it stores SVG bytes under `data/entity-icons/` and stores only the generated asset reference in the entity row.
4. The registry commits entity metadata, child rows, and audit event atomically.
5. The caller supplies actual columns from the datasource. OSM exports the binding map; the XAML helper projects a row into `entity.<field_key>` values without manual component registration.
6. Missing physical columns are omitted from the projected context and routed through the existing `DiagnosticRouter`. No new diagnostic catalog or copy of OSM is introduced.

### Binding and drift example

Definition:

```json
{
  "field_key": "display_name",
  "column_ref": "full_name",
  "access": "read",
  "is_derived": true
}
```

When the datasource reports `full_name`, XAML can resolve `{{ entity.display_name }}` from the record's `full_name` column. If `full_name` is absent, `exportEntityBindingMap` returns `drifted: true`, omits the stale value from the XAML context, and emits a dynamic logic diagnostic such as:

```json
{
  "code": "LGC-EENTITY-COLUMN-DRIFT",
  "severity": "error",
  "message_ar": "العمود المتوقع full_name للحقل display_name غير موجود في مصدر البيانات.",
  "resolution_ar": "راجع مخطط مصدر البيانات أو صحح column_ref؛ لا تنشئ العمود تلقائيًا من شاشة الربط.",
  "verify_step_ar": "أعد قراءة قائمة الأعمدة الفعلية للمصدر ثم صدّر خريطة الربط مرة أخرى."
}
```

`routeEntityDefinitionIssues` converts validation/drift issues using the shared diagnostic contract and sends them to the existing `shell/runtime/diagnostic_router.ts`, preserving `resolution_ar` and `verify_step_ar`. Dynamic `LGC` diagnostics remain rule-driven; `packages/shared/diagnostics/catalog.json` is unchanged.

## Security and boundaries

- Entity and column identifiers are validated before they reach SQL or filesystem paths; SQL values are parameterized.
- SVG data is accepted only at the OSM boundary, limited to 2MB, checked for script/event/external-resource markup, written as a local asset, and referenced indirectly in the contract.
- XSQL is restricted to the trusted OSM admin context and is stored, not executed, by this flow. In the current CLI, `REX_OPERATOR_ROLE` is a caller-provided role hint, not an authentication mechanism; a host must set it from its trusted identity context and must not expose the CLI to untrusted callers.
- Business behavior belongs in `rules`; `EntityDefinitionSpec` describes structure and links only.
- The framework emits definitions to OSM. OSM remains the single validation, persistence, audit, and workspace-governance path.

## Verification commands

From `core/`:

```powershell
go test ./...
```

From `shell/`:

```powershell
npm run build
node --import tsx --test ..\packages\shared\contracts\entity_definition.test.ts ..\framework\core\entity_manager.test.ts ..\framework\core\entity_manager_port.test.ts .\xaml\entity_binding_map.test.ts
```
