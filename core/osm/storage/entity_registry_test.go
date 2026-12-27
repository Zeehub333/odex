package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testEntitySpec() EntityDefinitionSpec {
	return EntityDefinitionSpec{
		EntityKey:    "customers",
		EntityType:   "standard",
		DatasourceID: "primary-db",
		AppKey:       "crm",
		Label:        "العملاء",
		Status:       "active",
		Classification: EntityClassification{
			Primary: "operational",
		},
		Fields: []FieldPropertySpec{
			{
				FieldKey: "customer_id", ColumnRef: "customer_id", Access: "readonly",
				IsPrimaryKey: true, DataType: "text", Required: true, Unique: true,
				Nullable: false, Searchable: true, Filterable: true,
			},
			{
				FieldKey: "balance", ColumnRef: "balance", Access: "read",
				DataType: "decimal", Required: false, Unique: false, Nullable: true,
				Searchable: false, Filterable: true,
				PrecisionScale: &PrecisionScale{Precision: 12, Scale: 2},
			},
		},
		Accruals: []AccrualDefinitionSpec{
			{
				AccrualKey: "balance", MetricKind: "financial", EntryKind: "double",
				CurrencyFieldKey: "currency", StatementTemplate: "الرصيد {{ amount }}",
				RulesRef: "customer_balance",
			},
		},
		DocumentImpactBindings: []DocumentImpactBinding{
			{
				DocumentKey: "payment", SourceFieldKey: "customer_id", AccrualKey: "balance",
				Direction: "credit", EntryKind: "double", Active: true,
			},
		},
		RolePermissions: []EntityRolePermission{
			{RoleKey: "admin", Inherit: false, Permissions: map[string]bool{"view": true, "create": true}},
		},
	}
}

func TestOpenEntityRegistryCreatesAndUpgradesSchema(t *testing.T) {
	root := t.TempDir()
	registry, err := OpenEntityRegistryAt(root)
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	if registry.Path() != filepath.Join(root, filepath.FromSlash(EntityRegistryRelativePath)) {
		t.Fatalf("unexpected registry path: %s", registry.Path())
	}
	info, err := os.Stat(registry.Path())
	if err != nil {
		t.Fatal(err)
	}
	if info.IsDir() {
		t.Fatal("registry path is a directory")
	}

	rows, err := registry.db.QueryContext(context.Background(),
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name IN
		 ('entities','entity_fields','entity_accruals','entity_document_links','entity_audit_log')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	found := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		found[name] = true
	}
	if len(found) != 5 {
		t.Fatalf("expected five registry tables, got %v", found)
	}
	var migrationVersion int
	if err := registry.db.QueryRowContext(context.Background(),
		`SELECT version FROM entity_registry_migrations ORDER BY version DESC LIMIT 1`).Scan(&migrationVersion); err != nil {
		t.Fatal(err)
	}
	if migrationVersion != entityRegistrySchemaVersion {
		t.Fatalf("expected schema version %d, got %d", entityRegistrySchemaVersion, migrationVersion)
	}
}

func TestOpenEntityRegistryAddsMissingSchemaColumn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entity_registry.sqlite")
	oldDB, err := sql.Open("sqlite", filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	_, err = oldDB.Exec(`CREATE TABLE entities (
		entity_key TEXT PRIMARY KEY, entity_type TEXT NOT NULL, datasource_id TEXT NOT NULL,
		app_key TEXT NOT NULL, label TEXT NOT NULL, status TEXT NOT NULL,
		primary_classification TEXT NOT NULL DEFAULT '', parent_entity TEXT NOT NULL DEFAULT '',
		icon_asset_ref TEXT NOT NULL DEFAULT '', xsql_query TEXT NOT NULL DEFAULT '',
		version INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL, updated_at TEXT NOT NULL
	)`)
	if err != nil {
		t.Fatal(err)
	}
	if err := oldDB.Close(); err != nil {
		t.Fatal(err)
	}

	registry, err := OpenEntityRegistry(path)
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	var columnFound int
	if err := registry.db.QueryRowContext(context.Background(), `
		SELECT COUNT(*) FROM pragma_table_info('entities') WHERE name = 'role_permissions_json'`).Scan(&columnFound); err != nil {
		t.Fatal(err)
	}
	if columnFound != 1 {
		t.Fatal("registry migration did not add role_permissions_json")
	}
}

func TestUpsertReadTransferAndExportBindings(t *testing.T) {
	registry, err := OpenEntityRegistryAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	ctx := context.Background()
	spec := testEntitySpec()
	spec.Accruals[0].CurrencyFieldKey = ""
	spec.Accruals[0].Label = "الوزن"
	spec.Accruals[0].Unit = "kg"
	spec.Accruals[0].MetricKind = "quantitative"
	spec.Accruals[0].IsWeight = true
	if err := registry.UpsertEntityDefinition(ctx, spec, "test-operator", "admin"); err != nil {
		t.Fatal(err)
	}

	read, err := registry.ReadEntityDefinition(ctx, spec.EntityKey)
	if err != nil {
		t.Fatal(err)
	}
	if read.EntityKey != spec.EntityKey || read.EntityType != spec.EntityType || len(read.Fields) != 2 || len(read.Accruals) != 1 {
		t.Fatalf("definition did not round-trip: %#v", read)
	}
	if read.Accruals[0].Label != "الوزن" || read.Accruals[0].Unit != "kg" || !read.Accruals[0].IsWeight {
		t.Fatalf("accrual details did not round-trip: %#v", read.Accruals[0])
	}
	if read.RolePermissions[0].Permissions["create"] != true {
		t.Fatalf("role permissions did not round-trip: %#v", read.RolePermissions)
	}

	bindingMap, err := registry.ExportEntityBindingMap(ctx, spec.EntityKey, []string{"customer_id"})
	if err != nil {
		t.Fatal(err)
	}
	if len(bindingMap.Bindings) != 2 || bindingMap.Bindings[0].Drifted || !bindingMap.Bindings[1].Drifted {
		t.Fatalf("unexpected drift map: %#v", bindingMap.Bindings)
	}

	if err := registry.TransferEntityApp(ctx, spec.EntityKey, "billing", "test-operator"); err != nil {
		t.Fatal(err)
	}
	read, err = registry.ReadEntityDefinition(ctx, spec.EntityKey)
	if err != nil {
		t.Fatal(err)
	}
	if read.AppKey != "billing" || read.EntityKey != spec.EntityKey || read.EntityType != spec.EntityType {
		t.Fatalf("transfer changed identity or failed: %#v", read)
	}

	var auditCount int
	if err := registry.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM entity_audit_log WHERE entity_key = ?`, spec.EntityKey).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 2 {
		t.Fatalf("expected create and transfer audit entries, got %d", auditCount)
	}
	definitions, err := registry.ListEntityDefinitions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions) != 1 || definitions[0].AppKey != "billing" {
		t.Fatalf("unexpected entity list: %#v", definitions)
	}
}

func TestDatabaseEnforcesIdentityDeletionAndLockedWrites(t *testing.T) {
	registry, err := OpenEntityRegistryAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	ctx := context.Background()
	spec := testEntitySpec()
	spec.Accruals[0].CurrencyFieldKey = ""
	if err := registry.UpsertEntityDefinition(ctx, spec, "test-operator", "admin"); err != nil {
		t.Fatal(err)
	}

	if _, err := registry.db.ExecContext(ctx, `UPDATE entities SET entity_key = 'renamed' WHERE entity_key = ?`, spec.EntityKey); err == nil {
		t.Fatal("SQLite allowed direct entity_key mutation")
	}
	if _, err := registry.db.ExecContext(ctx, `UPDATE entities SET entity_type = 'contact' WHERE entity_key = ?`, spec.EntityKey); err == nil {
		t.Fatal("SQLite allowed direct entity_type mutation")
	}
	if _, err := registry.db.ExecContext(ctx, `DELETE FROM entities WHERE entity_key = ?`, spec.EntityKey); err == nil {
		t.Fatal("SQLite allowed direct entity deletion")
	}

	spec.Status = "locked"
	if err := registry.UpsertEntityDefinition(ctx, spec, "test-operator", "admin"); err != nil {
		t.Fatal(err)
	}
	spec.Label = "Changed while locked"
	err = registry.UpsertEntityDefinition(ctx, spec, "test-operator", "user")
	var validationError *EntityDefinitionValidationError
	if !errors.As(err, &validationError) || validationError.Issues[0].Code != "LGC-EENTITY-ENTITY-LOCKED" {
		t.Fatalf("expected locked-entity protection, got %v", err)
	}
	if err := registry.UpsertEntityDefinition(ctx, spec, "test-operator", "admin"); err != nil {
		t.Fatalf("admin could not modify locked entity: %v", err)
	}
}

func TestContactKindPersistsAndAccrualDetailsAreValidated(t *testing.T) {
	registry, err := OpenEntityRegistryAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	spec := testEntitySpec()
	spec.EntityType = "contact"
	spec.ContactKind = "customer"
	spec.Accruals = nil
	spec.DocumentImpactBindings = nil
	spec.Fields = []FieldPropertySpec{
		{FieldKey: "id", ColumnRef: "id", Access: "readonly", IsPrimaryKey: true, IsDerived: true, DataType: "text"},
		{FieldKey: "full_name", ColumnRef: "full_name", Access: "readonly", IsDerived: true, DataType: "text"},
		{FieldKey: "created_at", ColumnRef: "created_at", Access: "readonly", IsDerived: true, DataType: "datetime"},
	}
	if err := registry.UpsertEntityDefinition(context.Background(), spec, "test-operator", "admin"); err != nil {
		t.Fatal(err)
	}
	read, err := registry.ReadEntityDefinition(context.Background(), spec.EntityKey)
	if err != nil || read.ContactKind != "customer" {
		t.Fatalf("contact category did not round-trip: %#v, %v", read, err)
	}
	spec.ContactKind = "invalid"
	issues := ValidateEntityDefinition(spec, "admin")
	if len(issues) != 1 || issues[0].Code != "LGC-EENTITY-CONTACT-KIND" {
		t.Fatalf("invalid category was accepted: %#v", issues)
	}
	spec.ContactKind = "customer"
	spec.Accruals = []AccrualDefinitionSpec{{
		AccrualKey: "weight", MetricKind: "financial", EntryKind: "simple", RulesRef: "weight_rule", IsWeight: true,
	}}
	issues = ValidateEntityDefinition(spec, "admin")
	if len(issues) != 1 || issues[0].Code != "LGC-EENTITY-ACCRUAL-DETAILS" {
		t.Fatalf("financial weight was accepted: %#v", issues)
	}
}

func TestEntityTypeIsImmutableAndReportRequiresAdmin(t *testing.T) {
	registry, err := OpenEntityRegistryAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	ctx := context.Background()
	spec := testEntitySpec()
	spec.Accruals[0].CurrencyFieldKey = ""
	if err := registry.UpsertEntityDefinition(ctx, spec, "test-operator", "admin"); err != nil {
		t.Fatal(err)
	}
	spec.EntityType = "report"
	spec.Report = &ReportDefinitionSpec{XSQLQuery: "SELECT 1"}
	err = registry.UpsertEntityDefinition(ctx, spec, "test-operator", "admin")
	if err == nil {
		t.Fatal("expected entity_type immutability error")
	}
	var validationError *EntityDefinitionValidationError
	if !errors.As(err, &validationError) || validationError.Issues[0].Code != "LGC-EENTITY-TYPE-IMMUTABLE" {
		t.Fatalf("unexpected immutability error: %v", err)
	}

	report := testEntitySpec()
	report.EntityKey = "sales_report"
	report.EntityType = "report"
	report.Report = &ReportDefinitionSpec{XSQLQuery: "SELECT 1"}
	issues := ValidateEntityDefinition(report, "user")
	adminIssueFound := false
	for _, issue := range issues {
		if issue.Code == "LGC-EENTITY-XSQL-ADMIN-ONLY" {
			adminIssueFound = true
			break
		}
	}
	if !adminIssueFound {
		t.Fatalf("expected admin-only report validation, got %#v", issues)
	}
	contact := testEntitySpec()
	contact.EntityType = "contact"
	contact.Accruals = nil
	contact.DocumentImpactBindings = nil
	issues = ValidateEntityDefinition(contact, "admin")
	managedCount := 0
	for _, issue := range issues {
		if issue.Code == "LGC-EENTITY-CONTACT-DERIVED-FIELD" {
			managedCount++
		}
	}
	if managedCount != 3 {
		t.Fatalf("expected all three contact fields to be managed and read-only, got %d: %#v", managedCount, issues)
	}
}

func TestLinkOperationsAndSVGValidation(t *testing.T) {
	registry, err := OpenEntityRegistryAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	ctx := context.Background()
	spec := testEntitySpec()
	spec.Accruals[0].CurrencyFieldKey = ""
	if err := registry.UpsertEntityDefinition(ctx, spec, "test-operator", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := registry.LinkEntityAccrual(ctx, spec.EntityKey, spec.Accruals[0], "test-operator"); err != nil {
		t.Fatal(err)
	}
	if err := registry.LinkEntityDocument(ctx, spec.EntityKey, spec.DocumentImpactBindings[0], "test-operator"); err != nil {
		t.Fatal(err)
	}

	validSVG := `<svg xmlns="http://www.w3.org/2000/svg"></svg>`
	if err := ValidateEntityIconSVG([]byte(validSVG)); err != nil {
		t.Fatalf("safe SVG rejected: %v", err)
	}
	if err := ValidateEntityIconSVG([]byte(`<svg><script>alert(1)</script></svg>`)); err == nil {
		t.Fatal("unsafe SVG was accepted")
	}
	if err := ValidateEntityIconSVG([]byte(`<svg><style>body{color:red}</style></svg>`)); err == nil {
		t.Fatal("SVG with inline CSS was accepted")
	}
	exactLimitSVG := "<svg>" + strings.Repeat("x", entityIconMaxBytes-len("<svg></svg>")) + "</svg>"
	if err := ValidateEntityIconSVG([]byte(exactLimitSVG)); err != nil {
		t.Fatalf("SVG at the exact byte limit was rejected: %v", err)
	}
	if err := ValidateEntityIconSVG(make([]byte, entityIconMaxBytes+1)); err == nil {
		t.Fatal("oversized SVG was accepted")
	}

	var auditDetails string
	if err := registry.db.QueryRowContext(ctx, `
		SELECT details_json FROM entity_audit_log WHERE action = 'entity.document.link'`).Scan(&auditDetails); err != nil {
		t.Fatal(err)
	}
	var details map[string]string
	if err := json.Unmarshal([]byte(auditDetails), &details); err != nil {
		t.Fatal(err)
	}
	if details["document_key"] != "payment" {
		t.Fatalf("unexpected document audit details: %#v", details)
	}
}

func TestDetectSelfReferentialParentFieldPriority(t *testing.T) {
	fields := []FieldPropertySpec{
		{FieldKey: "id", ColumnRef: "id", IsPrimaryKey: true},
		{FieldKey: "PID", ColumnRef: "PID"},
		{FieldKey: "p_id", ColumnRef: "p_id"},
		{FieldKey: "parent", ColumnRef: "parent"},
		{FieldKey: "parent_id", ColumnRef: "parent_id"},
	}
	got, ok := DetectSelfReferentialParentField(fields)
	if !ok || got != "parent_id" {
		t.Fatalf("expected parent_id, got %q (ok=%v)", got, ok)
	}

	got2, ok2 := DetectSelfReferentialParentField([]FieldPropertySpec{
		{FieldKey: "id", ColumnRef: "id", IsPrimaryKey: true},
		{FieldKey: "PID", ColumnRef: "PID"},
	})
	if !ok2 || got2 != "PID" {
		t.Fatalf("expected PID, got %q (ok=%v)", got2, ok2)
	}

	if _, ok3 := DetectSelfReferentialParentField([]FieldPropertySpec{{FieldKey: "code", ColumnRef: "code"}}); ok3 {
		t.Fatal("expected false when no self-referential parent field exists")
	}
}

