package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	EntityRegistryRelativePath  = "data/entity_registry.sqlite"
	entityRegistrySchemaVersion = 4
	entityIconMaxBytes          = 2_000_000
)

var (
	entityKeyPattern  = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)
	columnRefPattern  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)
	iconRefPattern    = regexp.MustCompile(`^data/entity-icons/[a-z][a-z0-9_]{1,63}-[a-f0-9]{64}\.svg$`)
	entityTypes       = map[string]bool{"standard": true, "contact": true, "report": true, "accrual": true}
	entityStatuses    = map[string]bool{"active": true, "inactive": true, "locked": true, "archived": true}
	entityDataTypes   = map[string]bool{"text": true, "integer": true, "decimal": true, "boolean": true, "date": true, "datetime": true, "time": true, "json": true, "select": true, "multi_select": true, "reference": true}
	entityAccessModes = map[string]bool{"read": true, "read_write": true, "readonly": true}
)

type EntityDefinitionSpec struct {
	EntityKey              string                    `json:"entity_key"`
	EntityType             string                    `json:"entity_type"`
	ContactKind            string                    `json:"contact_kind,omitempty"`
	DatasourceID           string                    `json:"datasource_id"`
	AppKey                 string                    `json:"app_key"`
	Label                  string                    `json:"label"`
	Status                 string                    `json:"status"`
	Classification         EntityClassification      `json:"classification"`
	IconAssetRef           string                    `json:"icon_asset_ref,omitempty"`
	Fields                 []FieldPropertySpec       `json:"fields"`
	Accruals               []AccrualDefinitionSpec   `json:"accruals"`
	DocumentImpactBindings []DocumentImpactBinding   `json:"document_impact_bindings"`
	RolePermissions        []EntityRolePermission    `json:"role_permissions"`
	Report                 *ReportDefinitionSpec     `json:"report,omitempty"`
	AccrualPosting         *AccrualPostingDefinition `json:"accrual_posting,omitempty"`
}

var selfReferentialParentPriority = []string{"parent_id", "parent", "p_id", "pid"}

func DetectSelfReferentialParentField(fields []FieldPropertySpec) (string, bool) {
	lowerToName := make(map[string]string, len(fields)*2)
	for _, field := range fields {
		for _, candidateName := range []string{field.FieldKey, field.ColumnRef} {
			lower := strings.ToLower(strings.TrimSpace(candidateName))
			if lower != "" {
				if _, exists := lowerToName[lower]; !exists {
					lowerToName[lower] = candidateName
				}
			}
		}
	}
	for _, candidate := range selfReferentialParentPriority {
		if actual, ok := lowerToName[candidate]; ok {
			return actual, true
		}
	}
	return "", false
}

type EntityClassification struct {
	Primary      string `json:"primary,omitempty"`
	ParentEntity string `json:"parent_entity,omitempty"`
}

type FieldPropertySpec struct {
	FieldKey        string          `json:"field_key"`
	ColumnRef       string          `json:"column_ref"`
	Access          string          `json:"access"`
	IsPrimaryKey    bool            `json:"is_primary_key"`
	IsDerived       bool            `json:"is_derived"`
	DataType        string          `json:"data_type"`
	Required        bool            `json:"required"`
	Unique          bool            `json:"unique"`
	Nullable        bool            `json:"nullable"`
	ReferenceEntity string          `json:"reference_entity,omitempty"`
	Searchable      bool            `json:"searchable"`
	Filterable      bool            `json:"filterable"`
	DefaultValue    any             `json:"default_value,omitempty"`
	Options         []string        `json:"options,omitempty"`
	Length          *int            `json:"length,omitempty"`
	PrecisionScale  *PrecisionScale `json:"precision_scale,omitempty"`
	DisplayConfig   DisplayConfig   `json:"display_config,omitempty"`
	ImportConfig    ImportConfig    `json:"import_config,omitempty"`
}

type PrecisionScale struct {
	Precision int `json:"precision"`
	Scale     int `json:"scale"`
}

type DisplayConfig struct {
	Label   string `json:"label,omitempty"`
	Order   *int   `json:"order,omitempty"`
	Width   *int   `json:"width,omitempty"`
	Format  string `json:"format,omitempty"`
	Visible *bool  `json:"visible,omitempty"`
}

type ImportConfig struct {
	Included         *bool  `json:"included,omitempty"`
	SourceHeader     string `json:"source_header,omitempty"`
	TransformRuleRef string `json:"transform_rule_ref,omitempty"`
}

type AccrualDefinitionSpec struct {
	AccrualKey        string `json:"accrual_key"`
	MetricKind        string `json:"metric_kind"`
	Label             string `json:"label,omitempty"`
	Unit              string `json:"unit,omitempty"`
	IsWeight          bool   `json:"is_weight,omitempty"`
	EntryKind         string `json:"entry_kind"`
	CurrencyFieldKey  string `json:"currency_field_key,omitempty"`
	StatementTemplate string `json:"statement_template"`
	RulesRef          string `json:"rules_ref"`
}

type DocumentImpactBinding struct {
	DocumentKey    string `json:"document_key"`
	SourceFieldKey string `json:"source_field_key"`
	AccrualKey     string `json:"accrual_key"`
	Direction      string `json:"direction"`
	EntryKind      string `json:"entry_kind"`
	Active         bool   `json:"active"`
}

type EntityRolePermission struct {
	RoleKey     string          `json:"role_key"`
	Inherit     bool            `json:"inherit"`
	Permissions map[string]bool `json:"permissions"`
}

type ReportDefinitionSpec struct {
	XSQLQuery string `json:"xsql_query"`
}

type EntityDefinitionIssue struct {
	Code         string `json:"code"`
	Severity     string `json:"severity"`
	MessageRaw   string `json:"message_raw"`
	MessageAr    string `json:"message_ar"`
	HintOnly     string `json:"hint_only"`
	ResolutionAr string `json:"resolution_ar"`
	VerifyStepAr string `json:"verify_step_ar"`
	Path         string `json:"path,omitempty"`
}

type EntityDefinitionValidationError struct {
	Issues []EntityDefinitionIssue `json:"issues"`
}

func (e *EntityDefinitionValidationError) Error() string {
	if len(e.Issues) == 0 {
		return "entity definition validation failed"
	}
	return e.Issues[0].MessageRaw
}

type EntityFieldBinding struct {
	FieldKey  string `json:"field_key"`
	ColumnRef string `json:"column_ref"`
	Access    string `json:"access"`
	IsDerived bool   `json:"is_derived"`
	Drifted   bool   `json:"drifted"`
}

type EntityBindingMap struct {
	EntityKey    string               `json:"entity_key"`
	DatasourceID string               `json:"datasource_id"`
	Bindings     []EntityFieldBinding `json:"bindings"`
}

type EntityRegistry struct {
	db   *sql.DB
	path string
}

func OpenEntityRegistryAt(projectRoot string) (*EntityRegistry, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve project root: %w", err)
	}
	return OpenEntityRegistry(filepath.Join(root, filepath.FromSlash(EntityRegistryRelativePath)))
}

func OpenEntityRegistry(path string) (*EntityRegistry, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve entity registry path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0700); err != nil {
		return nil, fmt.Errorf("create entity registry directory: %w", err)
	}
	db, err := sql.Open("sqlite", filepath.ToSlash(absolutePath))
	if err != nil {
		return nil, fmt.Errorf("open entity registry: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	registry := &EntityRegistry{db: db, path: absolutePath}
	if err := registry.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := os.Chmod(absolutePath, 0600); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("secure entity registry file: %w", err)
	}
	return registry, nil
}

func (r *EntityRegistry) Path() string {
	return r.path
}

func (r *EntityRegistry) Close() error {
	return r.db.Close()
}

func (r *EntityRegistry) migrate(ctx context.Context) error {
	statements := []string{
		`PRAGMA foreign_keys = ON`,
		`PRAGMA busy_timeout = 5000`,
		`CREATE TABLE IF NOT EXISTS entity_registry_migrations (
			version INTEGER PRIMARY KEY,
			applied_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS documents (
			document_key TEXT PRIMARY KEY,
			definition_json TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS entities (
			entity_key TEXT PRIMARY KEY,
			entity_type TEXT NOT NULL CHECK (entity_type IN ('standard','contact','report','accrual')),
			datasource_id TEXT NOT NULL,
			app_key TEXT NOT NULL,
			label TEXT NOT NULL,
			status TEXT NOT NULL CHECK (status IN ('active','inactive','locked','archived')),
			primary_classification TEXT NOT NULL DEFAULT '',
			parent_entity TEXT NOT NULL DEFAULT '',
			icon_asset_ref TEXT NOT NULL DEFAULT '',
			xsql_query TEXT NOT NULL DEFAULT '',
			role_permissions_json TEXT NOT NULL DEFAULT '[]',
			version INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS entity_fields (
			entity_key TEXT NOT NULL REFERENCES entities(entity_key) ON UPDATE CASCADE ON DELETE CASCADE,
			field_key TEXT NOT NULL,
			column_ref TEXT NOT NULL,
			access TEXT NOT NULL CHECK (access IN ('read','read_write','readonly')),
			is_primary_key INTEGER NOT NULL CHECK (is_primary_key IN (0,1)),
			is_derived INTEGER NOT NULL CHECK (is_derived IN (0,1)),
			data_type TEXT NOT NULL,
			required INTEGER NOT NULL CHECK (required IN (0,1)),
			unique_value INTEGER NOT NULL CHECK (unique_value IN (0,1)),
			nullable INTEGER NOT NULL CHECK (nullable IN (0,1)),
			reference_entity TEXT NOT NULL DEFAULT '',
			searchable INTEGER NOT NULL CHECK (searchable IN (0,1)),
			filterable INTEGER NOT NULL CHECK (filterable IN (0,1)),
			default_value_json TEXT,
			options_json TEXT NOT NULL DEFAULT '[]',
			length INTEGER,
			precision INTEGER,
			scale INTEGER,
			display_config_json TEXT NOT NULL DEFAULT '{}',
			import_config_json TEXT NOT NULL DEFAULT '{}',
			PRIMARY KEY (entity_key, field_key),
			UNIQUE (entity_key, column_ref)
		)`,
		`CREATE TABLE IF NOT EXISTS entity_accruals (
			entity_key TEXT NOT NULL REFERENCES entities(entity_key) ON UPDATE CASCADE ON DELETE CASCADE,
			accrual_key TEXT NOT NULL,
			metric_kind TEXT NOT NULL CHECK (metric_kind IN ('financial','quantitative','temporal')),
			entry_kind TEXT NOT NULL CHECK (entry_kind IN ('simple','double','compound')),
			currency_field_key TEXT NOT NULL DEFAULT '',
			statement_template TEXT NOT NULL DEFAULT '',
			rules_ref TEXT NOT NULL,
			PRIMARY KEY (entity_key, accrual_key)
		)`,
		`CREATE TABLE IF NOT EXISTS entity_document_links (
			entity_key TEXT NOT NULL REFERENCES entities(entity_key) ON UPDATE CASCADE ON DELETE CASCADE,
			document_key TEXT NOT NULL,
			source_field_key TEXT NOT NULL,
			accrual_key TEXT NOT NULL,
			direction TEXT NOT NULL CHECK (direction IN ('credit','debit')),
			entry_kind TEXT NOT NULL CHECK (entry_kind IN ('simple','double','compound')),
			active INTEGER NOT NULL CHECK (active IN (0,1)),
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			PRIMARY KEY (entity_key, document_key, source_field_key, accrual_key, direction),
			FOREIGN KEY (entity_key, accrual_key) REFERENCES entity_accruals(entity_key, accrual_key) ON UPDATE CASCADE ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS entity_audit_log (
			audit_id INTEGER PRIMARY KEY AUTOINCREMENT,
			entity_key TEXT NOT NULL,
			datasource_id TEXT NOT NULL,
			action TEXT NOT NULL,
			actor TEXT NOT NULL,
			details_json TEXT NOT NULL DEFAULT '{}',
			occurred_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_entities_datasource_app ON entities(datasource_id, app_key)`,
		`CREATE INDEX IF NOT EXISTS idx_entity_fields_column ON entity_fields(entity_key, column_ref)`,
		`CREATE INDEX IF NOT EXISTS idx_entity_links_document ON entity_document_links(document_key, active)`,
		`CREATE INDEX IF NOT EXISTS idx_entity_audit_entity_time ON entity_audit_log(entity_key, occurred_at)`,
		`CREATE TRIGGER IF NOT EXISTS trg_entities_identity_immutable
			BEFORE UPDATE OF entity_key, entity_type ON entities
			WHEN OLD.entity_key != NEW.entity_key OR OLD.entity_type != NEW.entity_type
			BEGIN SELECT RAISE(ABORT, 'entity key and type are immutable'); END`,
		`CREATE TRIGGER IF NOT EXISTS trg_entities_delete_prohibited
			BEFORE DELETE ON entities
			BEGIN SELECT RAISE(ABORT, 'entities cannot be deleted; change status instead'); END`,
	}
	for _, statement := range statements {
		if _, err := r.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("migrate entity registry schema with %q: %w", statement, err)
		}
	}
	if err := ensureSQLiteColumn(ctx, r.db, "entities", "role_permissions_json",
		`ALTER TABLE entities ADD COLUMN role_permissions_json TEXT NOT NULL DEFAULT '[]'`); err != nil {
		return fmt.Errorf("upgrade entity role permissions column: %w", err)
	}
	for _, column := range []struct{ table, name, statement string }{
		{"entities", "contact_kind", `ALTER TABLE entities ADD COLUMN contact_kind TEXT NOT NULL DEFAULT ''`},
		{"entities", "accrual_posting_json", `ALTER TABLE entities ADD COLUMN accrual_posting_json TEXT NOT NULL DEFAULT ''`},
		{"entity_accruals", "label", `ALTER TABLE entity_accruals ADD COLUMN label TEXT NOT NULL DEFAULT ''`},
		{"entity_accruals", "unit", `ALTER TABLE entity_accruals ADD COLUMN unit TEXT NOT NULL DEFAULT ''`},
		{"entity_accruals", "is_weight", `ALTER TABLE entity_accruals ADD COLUMN is_weight INTEGER NOT NULL DEFAULT 0`},
	} {
		if err := ensureSQLiteColumn(ctx, r.db, column.table, column.name, column.statement); err != nil {
			return fmt.Errorf("upgrade %s.%s: %w", column.table, column.name, err)
		}
	}
	if _, err := r.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO entity_registry_migrations(version, applied_at) VALUES (?, ?)`,
		entityRegistrySchemaVersion, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return fmt.Errorf("record entity registry migration: %w", err)
	}
	return nil
}

func ensureSQLiteColumn(ctx context.Context, db *sql.DB, table, column, alter string) error {
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(`+table+`)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var sequence, notNull, primary int
		var name, dataType string
		var defaultValue any
		if err := rows.Scan(&sequence, &name, &dataType, &notNull, &defaultValue, &primary); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, alter); err != nil {
		return err
	}
	return nil
}

func entityIssue(code, raw, message, resolution, verify, path string) EntityDefinitionIssue {
	return EntityDefinitionIssue{
		Code:         "LGC-EENTITY-" + code,
		Severity:     "error",
		MessageRaw:   raw,
		MessageAr:    message,
		ResolutionAr: resolution,
		VerifyStepAr: verify,
		Path:         path,
	}
}

func ValidateEntityDefinition(spec EntityDefinitionSpec, actorRole string) []EntityDefinitionIssue {
	var issues []EntityDefinitionIssue
	if !entityKeyPattern.MatchString(spec.EntityKey) {
		issues = append(issues, entityIssue("KEY-FORMAT", "entity_key has an invalid format.", "مفتاح الكيان غير صالح.", "استخدم حروفًا صغيرة وأرقامًا وشرطة سفلية وابدأ بحرف.", "أعد التحقق من entity_key.", "entity_key"))
	}
	if !entityTypes[spec.EntityType] {
		issues = append(issues, entityIssue("TYPE-UNSUPPORTED", "entity_type is not supported.", "نوع الكيان غير مدعوم.", "اختر standard أو contact أو report أو accrual.", "تحقق من نوع الكيان.", "entity_type"))
	}
	if spec.ContactKind != "" && (spec.EntityType != "contact" ||
		(spec.ContactKind != "employee" && spec.ContactKind != "customer" && spec.ContactKind != "supplier" && spec.ContactKind != "partner")) {
		issues = append(issues, entityIssue("CONTACT-KIND", "contact_kind is invalid for this entity.", "تصنيف جهة الاتصال غير صالح.", "اختر موظفًا أو عميلًا أو موردًا أو شريكًا لجهة الاتصال فقط.", "تحقق من contact_kind ونوع الكيان.", "contact_kind"))
	}
	if spec.AccrualPosting != nil && spec.EntityType != "accrual" {
		issues = append(issues, entityIssue("ACCRUAL-POSTING-TYPE", "only accrual entities may define accrual posting.", "تعريف قيد الاستحقاق متاح لكيان الاستحقاق فقط.", "انقل التعريف إلى كيان من نوع accrual.", "تحقق من entity_type.", "accrual_posting"))
	}
	if spec.AccrualPosting != nil {
		if err := validateStatementTemplate(spec.AccrualPosting.StatementTemplate); err != nil {
			issues = append(issues, entityIssue("ACCRUAL-TEMPLATE-SYNTAX", err.Error(), "قالب بيان الاستحقاق غير صالح.", "صحح صيغة القالب واستخدم عناصر التحكم الآمنة فقط.", "تحقق من تعبيرات القالب والحلقات قبل الحفظ.", "accrual_posting.statement_template"))
		}
	}
	if strings.TrimSpace(spec.DatasourceID) == "" {
		issues = append(issues, entityIssue("DATASOURCE-REQUIRED", "datasource_id is required.", "مصدر البيانات مطلوب.", "اختر مصدر بيانات معتمدًا من مدير الكور.", "تحقق من datasource_id مقابل سجل مصادر البيانات.", "datasource_id"))
	}
	if !entityKeyPattern.MatchString(spec.AppKey) {
		issues = append(issues, entityIssue("APP-KEY", "app_key has an invalid format.", "مفتاح التطبيق غير صالح.", "استخدم مفتاح تطبيق ثابتًا.", "تحقق من app_key.", "app_key"))
	}
	if strings.TrimSpace(spec.Label) == "" || strings.ContainsAny(spec.Label, "<>") {
		issues = append(issues, entityIssue("LABEL-INVALID", "label must be non-empty plain text.", "اسم الكيان مطلوب كنص عادي.", "أدخل اسمًا دون وسوم أو تعليمات تنسيق.", "تحقق من label.", "label"))
	}
	if !entityStatuses[spec.Status] {
		issues = append(issues, entityIssue("STATUS-INVALID", "status is invalid.", "حالة الكيان غير صالحة.", "استخدم active أو inactive أو locked أو archived بدل الحذف المباشر.", "تحقق من status.", "status"))
	}
	if spec.IconAssetRef != "" && !iconRefPattern.MatchString(spec.IconAssetRef) {
		issues = append(issues, entityIssue("ICON-REFERENCE", "icon_asset_ref must be a local asset reference.", "مرجع الأيقونة غير صالح.", "استخدم مرجع أصل محليًا لا مسارًا صاعدًا أو عنوانًا خارجيًا.", "تحقق من مرجع SVG.", "icon_asset_ref"))
	}

	fieldKeys, columns, primaryKeys := map[string]bool{}, map[string]bool{}, 0
	for index, field := range spec.Fields {
		path := fmt.Sprintf("fields[%d]", index)
		if !entityKeyPattern.MatchString(field.FieldKey) || fieldKeys[field.FieldKey] {
			issues = append(issues, entityIssue("FIELD-KEY", "field_key is invalid or duplicated.", "مفتاح الحقل غير صالح أو مكرر.", "استخدم مفتاحًا فريدًا صالحًا لكل حقل.", "تحقق من field_key.", path+".field_key"))
		}
		fieldKeys[field.FieldKey] = true
		if !columnRefPattern.MatchString(field.ColumnRef) || columns[field.ColumnRef] {
			issues = append(issues, entityIssue("COLUMN-REFERENCE", "column_ref is invalid or duplicated.", "مرجع العمود غير صالح أو مكرر.", "اربط كل حقل بعمود فعلي صالح وفريد.", "قارن column_ref بمخطط مصدر البيانات.", path+".column_ref"))
		}
		columns[field.ColumnRef] = true
		if !entityAccessModes[field.Access] {
			issues = append(issues, entityIssue("ACCESS-INVALID", "field access mode is invalid.", "وضع الوصول إلى الحقل غير صالح.", "اختر read أو read_write أو readonly.", "تحقق من access.", path+".access"))
		}
		if !entityDataTypes[field.DataType] {
			issues = append(issues, entityIssue("DATA-TYPE", "field data_type is unsupported.", "نوع بيانات الحقل غير مدعوم.", "اختر نوع بيانات مدعومًا.", "تحقق من data_type.", path+".data_type"))
		}
		if field.IsPrimaryKey {
			primaryKeys++
		}
		if field.IsDerived && field.Access == "read_write" {
			issues = append(issues, entityIssue("DERIVED-WRITABLE", "derived fields must be read-only.", "الخاصية المشتقة يجب أن تكون للقراءة فقط.", "غيّر access إلى readonly أو read.", "تحقق من is_derived وaccess.", path))
		}
		if field.Required && field.Nullable {
			issues = append(issues, entityIssue("REQUIRED-NULLABLE", "required fields cannot be nullable.", "الحقل الإلزامي لا يقبل قيمة فارغة.", "أوقف nullable أو اجعل الحقل اختياريًا.", "تحقق من required وnullable.", path))
		}
		if field.DataType == "reference" && !entityKeyPattern.MatchString(field.ReferenceEntity) {
			issues = append(issues, entityIssue("REFERENCE-ENTITY", "reference fields require a valid reference_entity.", "الحقل المرجعي يحتاج إلى كيان صالح.", "اختر entity_key موجودًا.", "تحقق من reference_entity.", path+".reference_entity"))
		}
		if field.DataType != "reference" && field.ReferenceEntity != "" {
			issues = append(issues, entityIssue("REFERENCE-TYPE", "only reference fields may specify reference_entity.", "لا يجوز تحديد كيان مرجعي لحقل غير مرجعي.", "أزل reference_entity أو غيّر النوع إلى reference.", "تحقق من نوع الحقل.", path+".reference_entity"))
		}
		if len(field.Options) > 0 && field.DataType != "select" && field.DataType != "multi_select" {
			issues = append(issues, entityIssue("OPTIONS-TYPE", "options only apply to select fields.", "الخيارات تستخدم مع select أو multi_select فقط.", "صحح نوع الحقل أو أزل الخيارات.", "تحقق من options.", path+".options"))
		}
		for _, option := range field.Options {
			if strings.ContainsAny(option, "<>") {
				issues = append(issues, entityIssue("OPTIONS-MARKUP", "field options must be plain text.", "خيارات الحقل يجب أن تكون نصًا عاديًا.", "أزل الوسوم من القيم.", "تحقق من نصوص الخيارات.", path+".options"))
				break
			}
		}
		if field.Length != nil && (*field.Length < 1 || *field.Length > 1_000_000) {
			issues = append(issues, entityIssue("LENGTH-INVALID", "field length must be a bounded positive integer.", "طول الحقل غير صالح.", "أدخل طولًا صحيحًا موجبًا ضمن الحد.", "تحقق من length.", path+".length"))
		}
		if field.PrecisionScale != nil && (field.DataType != "decimal" || field.PrecisionScale.Precision < 1 || field.PrecisionScale.Scale < 0 || field.PrecisionScale.Scale > field.PrecisionScale.Precision) {
			issues = append(issues, entityIssue("PRECISION-SCALE", "precision_scale is invalid for this field.", "دقة ومقياس الحقل غير صالحين.", "حدد قيمًا صحيحة لحقل عشري فقط.", "تحقق من precision_scale.", path+".precision_scale"))
		}
	}
	if len(spec.Fields) == 0 {
		issues = append(issues, entityIssue("FIELDS-REQUIRED", "at least one field is required.", "يجب تعريف خاصية واحدة على الأقل.", "أضف حقلًا واربطه بعمود فعلي.", "تحقق من قائمة fields.", "fields"))
	} else if primaryKeys != 1 {
		issues = append(issues, entityIssue("PRIMARY-KEY-COUNT", "exactly one primary key is required.", "يجب تحديد مفتاح أساسي واحد فقط.", "حدد حقلًا واحدًا كمفتاح أساسي.", "تحقق من is_primary_key.", "fields"))
	}
	if spec.EntityType == "contact" {
		managedFields := map[string]string{"id": "id", "full_name": "full_name", "created_at": "created_at"}
		for fieldKey, columnRef := range managedFields {
			managed := false
			for _, field := range spec.Fields {
				if field.FieldKey == fieldKey && field.ColumnRef == columnRef &&
					field.IsDerived && field.Access == "readonly" {
					managed = true
					break
				}
			}
			if !managed {
				issues = append(issues, entityIssue(
					"CONTACT-DERIVED-FIELD",
					"contact fields "+fieldKey+" must be managed, derived, and read-only.",
					"خاصية جهة الاتصال "+fieldKey+" يجب أن تكون مشتقة وتلقائية وللقراءة فقط.",
					"أعد الحقول النظامية من النموذج ولا تعدل روابطها أو صلاحيات كتابتها.",
					"تحقق من وجود id وfull_name وcreated_at كخصائص مشتقة للقراءة فقط.",
					"fields."+fieldKey,
				))
			}
		}
	}

	accrualKeys := map[string]bool{}
	for index, accrual := range spec.Accruals {
		path := fmt.Sprintf("accruals[%d]", index)
		if !entityKeyPattern.MatchString(accrual.AccrualKey) || accrualKeys[accrual.AccrualKey] {
			issues = append(issues, entityIssue("ACCRUAL-KEY", "accrual_key is invalid or duplicated.", "مفتاح الاستحقاق غير صالح أو مكرر.", "استخدم مفتاحًا فريدًا صالحًا.", "تحقق من accrual_key.", path))
		}
		accrualKeys[accrual.AccrualKey] = true
		if accrual.MetricKind != "financial" && accrual.MetricKind != "quantitative" && accrual.MetricKind != "temporal" {
			issues = append(issues, entityIssue("ACCRUAL-METRIC", "accrual metric_kind is invalid.", "نوع مقياس الاستحقاق غير صالح.", "اختر financial أو quantitative أو temporal.", "تحقق من metric_kind.", path))
		}
		if strings.ContainsAny(accrual.Label, "<>") || strings.ContainsAny(accrual.Unit, "<>") || (accrual.IsWeight && accrual.MetricKind != "quantitative") {
			issues = append(issues, entityIssue("ACCRUAL-DETAILS", "accrual label, unit, or weight classification is invalid.", "اسم الاستحقاق أو وحدته أو تصنيف الوزن غير صالح.", "استخدم نصًا عاديًا وصنف الوزن كمقياس كمي.", "تحقق من label وunit وis_weight.", path))
		}
		if accrual.EntryKind != "simple" && accrual.EntryKind != "double" && accrual.EntryKind != "compound" {
			issues = append(issues, entityIssue("ACCRUAL-ENTRY-KIND", "accrual entry_kind is invalid.", "نوع قيد الاستحقاق غير صالح.", "اختر simple أو double أو compound.", "تحقق من entry_kind.", path))
		}
		if !entityKeyPattern.MatchString(accrual.RulesRef) {
			issues = append(issues, entityIssue("ACCRUAL-RULES-REF", "accrual requires a valid rules_ref.", "يجب أن يشير الاستحقاق إلى قاعدة rules صالحة.", "انقل قواعد الأعمال إلى rules وحدد rules_ref.", "تحقق من وجود القاعدة المشار إليها.", path+".rules_ref"))
		}
		if strings.ContainsAny(accrual.StatementTemplate, "<>") {
			issues = append(issues, entityIssue("ACCRUAL-TEMPLATE", "statement_template must be plain text.", "قالب البيان يجب أن يكون نصًا عاديًا.", "أزل HTML وCSS من قالب البيان.", "تحقق من statement_template.", path+".statement_template"))
		}
		if accrual.CurrencyFieldKey != "" && !fieldKeys[accrual.CurrencyFieldKey] {
			issues = append(issues, entityIssue("ACCRUAL-CURRENCY-FIELD", "currency_field_key does not reference an entity field.", "حقل العملة غير معرف في الكيان.", "اختر حقل العملة من fields.", "تحقق من currency_field_key.", path+".currency_field_key"))
		}
	}
	for index, binding := range spec.DocumentImpactBindings {
		path := fmt.Sprintf("document_impact_bindings[%d]", index)
		if !entityKeyPattern.MatchString(binding.DocumentKey) || !fieldKeys[binding.SourceFieldKey] || !accrualKeys[binding.AccrualKey] {
			issues = append(issues, entityIssue("DOCUMENT-BINDING", "document impact binding references an unknown document, field, or accrual.", "ربط المستند يشير إلى مستند أو حقل أو استحقاق غير معروف.", "اختر مراجع موجودة في التعريفات المعتمدة.", "تحقق من document_key وsource_field_key وaccrual_key.", path))
		}
		if binding.Direction != "credit" && binding.Direction != "debit" {
			issues = append(issues, entityIssue("DOCUMENT-DIRECTION", "document direction is invalid.", "اتجاه تأثير المستند غير صالح.", "اختر credit أو debit.", "تحقق من direction.", path+".direction"))
		}
		if binding.EntryKind != "simple" && binding.EntryKind != "double" && binding.EntryKind != "compound" {
			issues = append(issues, entityIssue("DOCUMENT-ENTRY-KIND", "document entry kind is invalid.", "نمط قيد المستند غير صالح.", "اختر نمط قيد مدعومًا.", "تحقق من entry_kind.", path+".entry_kind"))
		}
	}
	allowedRolePermissions := map[string]bool{
		"view": true, "create": true, "update_properties": true, "lock_unlock": true,
		"archive": true, "view_entitlements": true, "post_operations": true,
	}
	for index, permission := range spec.RolePermissions {
		path := fmt.Sprintf("role_permissions[%d]", index)
		if !entityKeyPattern.MatchString(permission.RoleKey) {
			issues = append(issues, entityIssue("ROLE-KEY", "role_key is invalid.", "مفتاح الدور غير صالح.", "اختر دورًا معرفًا في مدير الكور.", "تحقق من role_key.", path+".role_key"))
		}
		for action := range permission.Permissions {
			if !allowedRolePermissions[action] {
				issues = append(issues, entityIssue("ROLE-ACTION", "role permission action is unsupported.", "إجراء الصلاحية غير مدعوم.", "استخدم إجراءً معرفًا في عقد الكيان.", "تحقق من أسماء الصلاحيات قبل الحفظ.", path+".permissions"))
			}
		}
	}
	if spec.EntityType == "report" {
		if actorRole != "admin" {
			issues = append(issues, entityIssue("XSQL-ADMIN-ONLY", "only admin may define or update XSQL.", "تعريف XSQL وتعديله مقصور على مسؤول النظام.", "استخدم دور admin موثوقًا ثم أعد المحاولة.", "تحقق من الدور في طبقة مصادقة الكور.", "report.xsql_query"))
		}
		if spec.Report == nil || strings.TrimSpace(spec.Report.XSQLQuery) == "" {
			issues = append(issues, entityIssue("XSQL-REQUIRED", "report requires a non-empty XSQL definition.", "التقرير يحتاج إلى استعلام XSQL غير فارغ.", "أدخل تعريف الاستعلام واحفظه دون تنفيذه.", "تحقق من report.xsql_query.", "report.xsql_query"))
		} else if _, err := AnalyzeXSQL(spec.Report.XSQLQuery); err != nil {
			issues = append(issues, entityIssue("XSQL-SYNTAX", err.Error(), "بنية استعلام XSQL غير صالحة.", "استخدم استعلام SELECT أو WITH واحدًا مع معاملات {{name}} صحيحة، دون تنفيذه من النموذج.", "تحقق من علامات الاقتباس والتعليقات والأقواس ونهاية الاستعلام.", "report.xsql_query"))
		}
	} else if spec.Report != nil {
		issues = append(issues, entityIssue("XSQL-TYPE", "only report entities may define XSQL.", "تعريف XSQL متاح للتقارير فقط.", "أزل قسم التقرير من هذا النوع.", "تحقق من entity_type.", "report"))
	}
	return issues
}

func ValidateEntityIconSVG(svg []byte) error {
	if len(svg) > entityIconMaxBytes {
		return fmt.Errorf("SVG icon exceeds the 2MB limit")
	}
	text := strings.ToLower(string(svg))
	if !strings.Contains(text, "<svg") || !strings.Contains(text, "</svg>") ||
		strings.Contains(text, "<script") || strings.Contains(text, "<foreignobject") ||
		strings.Contains(text, "<style") || strings.Contains(text, "style=") ||
		strings.Contains(text, "javascript:") || strings.Contains(text, "<!doctype") ||
		strings.Contains(text, "<!entity") || regexp.MustCompile(`\bon[a-z]+\s*=`).MatchString(text) {
		return errors.New("SVG icon is invalid or contains unsafe markup")
	}
	if regexp.MustCompile(`(?:href|xlink:href)\s*=\s*["']\s*(?:https?:|//|data:|javascript:)`).MatchString(text) {
		return errors.New("SVG icon cannot reference external or executable resources")
	}
	return nil
}

func (r *EntityRegistry) UpsertEntityDefinition(ctx context.Context, spec EntityDefinitionSpec, actor, actorRole string) error {
	return r.upsertEntityDefinition(ctx, spec, actor, actorRole, false)
}

func (r *EntityRegistry) ValidateEntityDefinition(ctx context.Context, spec EntityDefinitionSpec, actor, actorRole string) error {
	return r.upsertEntityDefinition(ctx, spec, actor, actorRole, true)
}

func (r *EntityRegistry) upsertEntityDefinition(ctx context.Context, spec EntityDefinitionSpec, actor, actorRole string, dryRun bool) error {
	if issues := ValidateEntityDefinition(spec, actorRole); len(issues) > 0 {
		return &EntityDefinitionValidationError{Issues: issues}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin entity definition transaction: %w", err)
	}
	defer tx.Rollback()

	var existingType, existingStatus, existingPostingJSON string
	err = tx.QueryRowContext(ctx, `SELECT entity_type, status, accrual_posting_json FROM entities WHERE entity_key = ?`, spec.EntityKey).Scan(&existingType, &existingStatus, &existingPostingJSON)
	isNew := errors.Is(err, sql.ErrNoRows)
	if err != nil && !isNew {
		return fmt.Errorf("read existing entity definition: %w", err)
	}
	if !isNew && existingType != spec.EntityType {
		return &EntityDefinitionValidationError{Issues: []EntityDefinitionIssue{
			entityIssue("TYPE-IMMUTABLE", "entity_type cannot change after creation.", "لا يمكن تغيير نوع الكيان بعد إنشائه.", "أنشئ كيانًا جديدًا بعد ترحيل معتمد بدل تغيير النوع.", "قارن entity_type بالنوع المسجل.", "entity_type"),
		}}
	}
	if existingStatus == "locked" && actorRole != "admin" {
		return &EntityDefinitionValidationError{Issues: []EntityDefinitionIssue{
			entityIssue("ENTITY-LOCKED", "locked entities require admin to change.", "الكيان المقفل يحتاج إلى مسؤول النظام لتعديله أو تغيير حالته.", "استخدم دور admin موثوقًا لإجراء التغيير أو اترك التعريف دون تعديل.", "تحقق من الدور والحالة الحالية للكيان.", "status"),
		}}
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	rolePermissionsJSON, err := json.Marshal(spec.RolePermissions)
	if err != nil {
		return fmt.Errorf("encode entity role permissions: %w", err)
	}
	postingJSON := existingPostingJSON
	if spec.AccrualPosting != nil {
		encoded, err := json.Marshal(spec.AccrualPosting)
		if err != nil {
			return fmt.Errorf("encode accrual posting: %w", err)
		}
		postingJSON = string(encoded)
	}
	if isNew {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO entities(entity_key, entity_type, datasource_id, app_key, label, status,
				primary_classification, parent_entity, icon_asset_ref, xsql_query, role_permissions_json, contact_kind, accrual_posting_json,
				version, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
			spec.EntityKey, spec.EntityType, spec.DatasourceID, spec.AppKey, spec.Label, spec.Status,
			spec.Classification.Primary, spec.Classification.ParentEntity, spec.IconAssetRef, reportQuery(spec), string(rolePermissionsJSON), spec.ContactKind, postingJSON, now, now)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE entities SET datasource_id = ?, app_key = ?, label = ?, status = ?,
				primary_classification = ?, parent_entity = ?, icon_asset_ref = ?, xsql_query = ?,
				role_permissions_json = ?, contact_kind = ?, accrual_posting_json = ?, version = version + 1, updated_at = ?
			WHERE entity_key = ?`,
			spec.DatasourceID, spec.AppKey, spec.Label, spec.Status,
			spec.Classification.Primary, spec.Classification.ParentEntity, spec.IconAssetRef, reportQuery(spec),
			string(rolePermissionsJSON), spec.ContactKind, postingJSON, now, spec.EntityKey)
	}
	if err != nil {
		return fmt.Errorf("save entity definition: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM entity_fields WHERE entity_key = ?`, spec.EntityKey); err != nil {
		return fmt.Errorf("replace entity fields: %w", err)
	}
	for _, field := range spec.Fields {
		if err := insertEntityField(ctx, tx, spec.EntityKey, field); err != nil {
			return fmt.Errorf("save field %s: %w", field.FieldKey, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM entity_document_links WHERE entity_key = ?`, spec.EntityKey); err != nil {
		return fmt.Errorf("replace entity document links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM entity_accruals WHERE entity_key = ?`, spec.EntityKey); err != nil {
		return fmt.Errorf("replace entity accruals: %w", err)
	}
	for _, accrual := range spec.Accruals {
		if err := insertEntityAccrual(ctx, tx, spec.EntityKey, accrual); err != nil {
			return fmt.Errorf("save accrual %s: %w", accrual.AccrualKey, err)
		}
	}
	for _, binding := range spec.DocumentImpactBindings {
		if err := insertEntityDocumentLink(ctx, tx, spec.EntityKey, binding); err != nil {
			return fmt.Errorf("save document link %s: %w", binding.DocumentKey, err)
		}
	}
	if err := validateAllPostingDefinitions(ctx, tx); err != nil {
		return &EntityDefinitionValidationError{Issues: []EntityDefinitionIssue{
			entityIssue("ACCRUAL-POSTING", err.Error(), "تعريف قيد الاستحقاق أو أحد مراجعه غير صالح.", "راجع المستند وأطراف القيد ومقاييس الاستحقاق قبل الحفظ.", "تحقق من تعريف المستند والحقول والأطراف المسجلة.", "accrual_posting"),
		}}
	}
	details, err := json.Marshal(map[string]any{
		"entity_type": spec.EntityType, "version_action": map[bool]string{true: "create", false: "update"}[isNew],
		"fields": len(spec.Fields), "accruals": len(spec.Accruals), "document_links": len(spec.DocumentImpactBindings),
	})
	if err != nil {
		return fmt.Errorf("encode entity audit details: %w", err)
	}
	if err := insertAudit(ctx, tx, spec.EntityKey, spec.DatasourceID, map[bool]string{true: "entity.create", false: "entity.update"}[isNew], actor, string(details), now); err != nil {
		return err
	}
	if dryRun {
		return tx.Rollback()
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit entity definition: %w", err)
	}
	return nil
}

func reportQuery(spec EntityDefinitionSpec) string {
	if spec.Report == nil {
		return ""
	}
	return spec.Report.XSQLQuery
}

func insertEntityField(ctx context.Context, tx *sql.Tx, entityKey string, field FieldPropertySpec) error {
	defaultJSON, err := optionalJSON(field.DefaultValue)
	if err != nil {
		return err
	}
	optionsJSON, err := json.Marshal(field.Options)
	if err != nil {
		return err
	}
	displayJSON, err := json.Marshal(field.DisplayConfig)
	if err != nil {
		return err
	}
	importJSON, err := json.Marshal(field.ImportConfig)
	if err != nil {
		return err
	}
	var precision, scale any
	if field.PrecisionScale != nil {
		precision, scale = field.PrecisionScale.Precision, field.PrecisionScale.Scale
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO entity_fields(entity_key, field_key, column_ref, access, is_primary_key, is_derived,
			data_type, required, unique_value, nullable, reference_entity, searchable, filterable,
			default_value_json, options_json, length, precision, scale, display_config_json, import_config_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entityKey, field.FieldKey, field.ColumnRef, field.Access, field.IsPrimaryKey, field.IsDerived,
		field.DataType, field.Required, field.Unique, field.Nullable, field.ReferenceEntity,
		field.Searchable, field.Filterable, defaultJSON, string(optionsJSON), field.Length, precision, scale,
		string(displayJSON), string(importJSON))
	return err
}

func insertEntityAccrual(ctx context.Context, tx *sql.Tx, entityKey string, accrual AccrualDefinitionSpec) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO entity_accruals(entity_key, accrual_key, metric_kind, entry_kind, currency_field_key, statement_template, rules_ref, label, unit, is_weight)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(entity_key, accrual_key) DO UPDATE SET
			metric_kind = excluded.metric_kind, entry_kind = excluded.entry_kind,
			currency_field_key = excluded.currency_field_key,
			statement_template = excluded.statement_template, rules_ref = excluded.rules_ref,
			label = excluded.label, unit = excluded.unit, is_weight = excluded.is_weight`,
		entityKey, accrual.AccrualKey, accrual.MetricKind, accrual.EntryKind, accrual.CurrencyFieldKey,
		accrual.StatementTemplate, accrual.RulesRef, accrual.Label, accrual.Unit, accrual.IsWeight)
	return err
}

func insertEntityDocumentLink(ctx context.Context, tx *sql.Tx, entityKey string, binding DocumentImpactBinding) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO entity_document_links(entity_key, document_key, source_field_key, accrual_key, direction, entry_kind, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(entity_key, document_key, source_field_key, accrual_key, direction) DO UPDATE SET
			entry_kind = excluded.entry_kind, active = excluded.active, updated_at = excluded.updated_at`,
		entityKey, binding.DocumentKey, binding.SourceFieldKey, binding.AccrualKey, binding.Direction,
		binding.EntryKind, binding.Active, now, now)
	return err
}

func insertAudit(ctx context.Context, tx *sql.Tx, entityKey, datasourceID, action, actor, details, occurredAt string) error {
	if strings.TrimSpace(actor) == "" {
		actor = "system"
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO entity_audit_log(entity_key, datasource_id, action, actor, details_json, occurred_at)
		VALUES (?, ?, ?, ?, ?, ?)`, entityKey, datasourceID, action, actor, details, occurredAt); err != nil {
		return fmt.Errorf("write entity audit log: %w", err)
	}
	return nil
}

func optionalJSON(value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return string(encoded), nil
}

func (r *EntityRegistry) LinkEntityAccrual(ctx context.Context, entityKey string, accrual AccrualDefinitionSpec, actor string) error {
	if !entityKeyPattern.MatchString(entityKey) || !entityKeyPattern.MatchString(accrual.AccrualKey) ||
		!entityKeyPattern.MatchString(accrual.RulesRef) {
		return errors.New("entity_key, accrual_key, and rules_ref must use the supported format")
	}
	if (accrual.MetricKind != "financial" && accrual.MetricKind != "quantitative" && accrual.MetricKind != "temporal") ||
		(accrual.EntryKind != "simple" && accrual.EntryKind != "double" && accrual.EntryKind != "compound") ||
		strings.ContainsAny(accrual.Label, "<>") || strings.ContainsAny(accrual.Unit, "<>") || (accrual.IsWeight && accrual.MetricKind != "quantitative") {
		return errors.New("accrual metric_kind or entry_kind is invalid")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin accrual link transaction: %w", err)
	}
	defer tx.Rollback()
	if err := insertEntityAccrual(ctx, tx, entityKey, accrual); err != nil {
		return fmt.Errorf("link entity accrual: %w", err)
	}
	if err := validateAllPostingDefinitions(ctx, tx); err != nil {
		return &EntityDefinitionValidationError{Issues: []EntityDefinitionIssue{
			entityIssue("ACCRUAL-POSTING", err.Error(), "تعديل المقياس يتعارض مع تعريف قيد استحقاق.", "راجع مقاييس الأطراف المرتبطة بالقيد.", "تحقق من نوع المقياس ومراجع القيود.", "accruals"),
		}}
	}
	var datasourceID string
	if err := tx.QueryRowContext(ctx, `SELECT datasource_id FROM entities WHERE entity_key = ?`, entityKey).Scan(&datasourceID); err != nil {
		return fmt.Errorf("read entity for accrual link: %w", err)
	}
	details, _ := json.Marshal(map[string]string{"accrual_key": accrual.AccrualKey})
	if err := insertAudit(ctx, tx, entityKey, datasourceID, "entity.accrual.link", actor, string(details), time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit accrual link: %w", err)
	}
	return nil
}

func (r *EntityRegistry) LinkEntityDocument(ctx context.Context, entityKey string, binding DocumentImpactBinding, actor string) error {
	if !entityKeyPattern.MatchString(entityKey) || !entityKeyPattern.MatchString(binding.DocumentKey) ||
		!entityKeyPattern.MatchString(binding.SourceFieldKey) || !entityKeyPattern.MatchString(binding.AccrualKey) {
		return errors.New("entity_key and document binding references must use the supported format")
	}
	if (binding.Direction != "credit" && binding.Direction != "debit") ||
		(binding.EntryKind != "simple" && binding.EntryKind != "double" && binding.EntryKind != "compound") {
		return errors.New("document impact direction or entry_kind is invalid")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin document link transaction: %w", err)
	}
	defer tx.Rollback()
	var fieldExists bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM entity_fields WHERE entity_key = ? AND field_key = ?)`,
		entityKey, binding.SourceFieldKey).Scan(&fieldExists); err != nil {
		return fmt.Errorf("verify document source field: %w", err)
	}
	if !fieldExists {
		return errors.New("document source field is not defined on the entity")
	}
	if err := insertEntityDocumentLink(ctx, tx, entityKey, binding); err != nil {
		return fmt.Errorf("link entity document: %w", err)
	}
	var datasourceID string
	if err := tx.QueryRowContext(ctx, `SELECT datasource_id FROM entities WHERE entity_key = ?`, entityKey).Scan(&datasourceID); err != nil {
		return fmt.Errorf("read entity for document link: %w", err)
	}
	details, _ := json.Marshal(map[string]string{"document_key": binding.DocumentKey, "accrual_key": binding.AccrualKey})
	if err := insertAudit(ctx, tx, entityKey, datasourceID, "entity.document.link", actor, string(details), time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit document link: %w", err)
	}
	return nil
}

func (r *EntityRegistry) TransferEntityApp(ctx context.Context, entityKey, targetApp, actor string) error {
	if !entityKeyPattern.MatchString(entityKey) || !entityKeyPattern.MatchString(targetApp) {
		return errors.New("entity_key and target app key must use the supported format")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin entity app transfer: %w", err)
	}
	defer tx.Rollback()
	var datasourceID, previousApp string
	if err := tx.QueryRowContext(ctx, `SELECT datasource_id, app_key FROM entities WHERE entity_key = ?`, entityKey).Scan(&datasourceID, &previousApp); err != nil {
		return fmt.Errorf("read entity for app transfer: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE entities SET app_key = ?, version = version + 1, updated_at = ? WHERE entity_key = ?`,
		targetApp, time.Now().UTC().Format(time.RFC3339Nano), entityKey); err != nil {
		return fmt.Errorf("transfer entity app: %w", err)
	}
	details, _ := json.Marshal(map[string]string{"from": previousApp, "to": targetApp})
	if err := insertAudit(ctx, tx, entityKey, datasourceID, "entity.app.transfer", actor, string(details), time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit entity app transfer: %w", err)
	}
	return nil
}

func (r *EntityRegistry) ExportEntityBindingMap(ctx context.Context, entityKey string, actualColumns []string) (EntityBindingMap, error) {
	var result EntityBindingMap
	result.EntityKey = entityKey
	if err := r.db.QueryRowContext(ctx, `SELECT datasource_id FROM entities WHERE entity_key = ?`, entityKey).Scan(&result.DatasourceID); err != nil {
		return result, fmt.Errorf("read entity binding owner: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT field_key, column_ref, access, is_derived FROM entity_fields WHERE entity_key = ? ORDER BY rowid`, entityKey)
	if err != nil {
		return result, fmt.Errorf("read entity field bindings: %w", err)
	}
	defer rows.Close()
	columns := make(map[string]bool, len(actualColumns))
	for _, column := range actualColumns {
		columns[column] = true
	}
	for rows.Next() {
		var binding EntityFieldBinding
		if err := rows.Scan(&binding.FieldKey, &binding.ColumnRef, &binding.Access, &binding.IsDerived); err != nil {
			return result, fmt.Errorf("scan entity field binding: %w", err)
		}
		binding.Drifted = !columns[binding.ColumnRef]
		result.Bindings = append(result.Bindings, binding)
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("iterate entity field bindings: %w", err)
	}
	return result, nil
}

func (r *EntityRegistry) ListEntityDefinitions(ctx context.Context) ([]EntityDefinitionSpec, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT entity_key FROM entities ORDER BY entity_key`)
	if err != nil {
		return nil, fmt.Errorf("list entity definitions: %w", err)
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, fmt.Errorf("scan entity key: %w", err)
		}
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entity definitions: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close entity list rows: %w", err)
	}
	definitions := make([]EntityDefinitionSpec, 0, len(keys))
	for _, key := range keys {
		spec, err := r.ReadEntityDefinition(ctx, key)
		if err != nil {
			return nil, err
		}
		definitions = append(definitions, spec)
	}
	return definitions, nil
}

func (r *EntityRegistry) ReadEntityDefinition(ctx context.Context, entityKey string) (EntityDefinitionSpec, error) {
	var spec EntityDefinitionSpec
	var query, rolePermissionsJSON, postingJSON string
	if err := r.db.QueryRowContext(ctx, `
		SELECT entity_key, entity_type, datasource_id, app_key, label, status, primary_classification,
			parent_entity, icon_asset_ref, xsql_query, role_permissions_json, contact_kind, accrual_posting_json
		FROM entities WHERE entity_key = ?`, entityKey).Scan(
		&spec.EntityKey, &spec.EntityType, &spec.DatasourceID, &spec.AppKey, &spec.Label, &spec.Status,
		&spec.Classification.Primary, &spec.Classification.ParentEntity, &spec.IconAssetRef, &query, &rolePermissionsJSON, &spec.ContactKind, &postingJSON); err != nil {
		return spec, fmt.Errorf("read entity definition: %w", err)
	}
	if err := json.Unmarshal([]byte(rolePermissionsJSON), &spec.RolePermissions); err != nil {
		return spec, fmt.Errorf("decode role permissions: %w", err)
	}
	if spec.EntityType == "report" {
		spec.Report = &ReportDefinitionSpec{XSQLQuery: query}
	}
	if postingJSON != "" {
		spec.AccrualPosting = &AccrualPostingDefinition{}
		if err := json.Unmarshal([]byte(postingJSON), spec.AccrualPosting); err != nil {
			return spec, fmt.Errorf("decode accrual posting: %w", err)
		}
	}
	spec.Fields = []FieldPropertySpec{}
	spec.Accruals = []AccrualDefinitionSpec{}
	spec.DocumentImpactBindings = []DocumentImpactBinding{}
	if spec.RolePermissions == nil {
		spec.RolePermissions = []EntityRolePermission{}
	}

	fields, err := r.db.QueryContext(ctx, `
		SELECT field_key, column_ref, access, is_primary_key, is_derived, data_type, required,
			unique_value, nullable, reference_entity, searchable, filterable, default_value_json,
			options_json, length, precision, scale, display_config_json, import_config_json
		FROM entity_fields WHERE entity_key = ? ORDER BY rowid`, entityKey)
	if err != nil {
		return spec, fmt.Errorf("read entity fields: %w", err)
	}
	for fields.Next() {
		var field FieldPropertySpec
		var defaultJSON, optionsJSON, displayJSON, importJSON sql.NullString
		var precision, scale sql.NullInt64
		if err := fields.Scan(&field.FieldKey, &field.ColumnRef, &field.Access, &field.IsPrimaryKey,
			&field.IsDerived, &field.DataType, &field.Required, &field.Unique, &field.Nullable,
			&field.ReferenceEntity, &field.Searchable, &field.Filterable, &defaultJSON, &optionsJSON,
			&field.Length, &precision, &scale, &displayJSON, &importJSON); err != nil {
			_ = fields.Close()
			return spec, fmt.Errorf("scan entity field: %w", err)
		}
		if defaultJSON.Valid {
			if err := json.Unmarshal([]byte(defaultJSON.String), &field.DefaultValue); err != nil {
				_ = fields.Close()
				return spec, fmt.Errorf("decode default value for %s: %w", field.FieldKey, err)
			}
		}
		if optionsJSON.Valid {
			if err := json.Unmarshal([]byte(optionsJSON.String), &field.Options); err != nil {
				_ = fields.Close()
				return spec, fmt.Errorf("decode options for %s: %w", field.FieldKey, err)
			}
		}
		if precision.Valid && scale.Valid {
			field.PrecisionScale = &PrecisionScale{Precision: int(precision.Int64), Scale: int(scale.Int64)}
		}
		if displayJSON.Valid {
			if err := json.Unmarshal([]byte(displayJSON.String), &field.DisplayConfig); err != nil {
				_ = fields.Close()
				return spec, fmt.Errorf("decode display config for %s: %w", field.FieldKey, err)
			}
		}
		if importJSON.Valid {
			if err := json.Unmarshal([]byte(importJSON.String), &field.ImportConfig); err != nil {
				_ = fields.Close()
				return spec, fmt.Errorf("decode import config for %s: %w", field.FieldKey, err)
			}
		}
		spec.Fields = append(spec.Fields, field)
	}
	if err := fields.Err(); err != nil {
		_ = fields.Close()
		return spec, fmt.Errorf("iterate entity fields: %w", err)
	}
	if err := fields.Close(); err != nil {
		return spec, fmt.Errorf("close entity field rows: %w", err)
	}

	accrualRows, err := r.db.QueryContext(ctx, `
		SELECT accrual_key, metric_kind, entry_kind, currency_field_key, statement_template, rules_ref, label, unit, is_weight
		FROM entity_accruals WHERE entity_key = ? ORDER BY rowid`, entityKey)
	if err != nil {
		return spec, fmt.Errorf("read entity accruals: %w", err)
	}
	for accrualRows.Next() {
		var accrual AccrualDefinitionSpec
		if err := accrualRows.Scan(&accrual.AccrualKey, &accrual.MetricKind, &accrual.EntryKind,
			&accrual.CurrencyFieldKey, &accrual.StatementTemplate, &accrual.RulesRef, &accrual.Label, &accrual.Unit, &accrual.IsWeight); err != nil {
			_ = accrualRows.Close()
			return spec, fmt.Errorf("scan entity accrual: %w", err)
		}
		spec.Accruals = append(spec.Accruals, accrual)
	}
	if err := accrualRows.Err(); err != nil {
		_ = accrualRows.Close()
		return spec, fmt.Errorf("iterate entity accruals: %w", err)
	}
	if err := accrualRows.Close(); err != nil {
		return spec, fmt.Errorf("close entity accrual rows: %w", err)
	}

	linkRows, err := r.db.QueryContext(ctx, `
		SELECT document_key, source_field_key, accrual_key, direction, entry_kind, active
		FROM entity_document_links WHERE entity_key = ? ORDER BY rowid`, entityKey)
	if err != nil {
		return spec, fmt.Errorf("read entity document links: %w", err)
	}
	for linkRows.Next() {
		var binding DocumentImpactBinding
		if err := linkRows.Scan(&binding.DocumentKey, &binding.SourceFieldKey, &binding.AccrualKey,
			&binding.Direction, &binding.EntryKind, &binding.Active); err != nil {
			_ = linkRows.Close()
			return spec, fmt.Errorf("scan entity document link: %w", err)
		}
		spec.DocumentImpactBindings = append(spec.DocumentImpactBindings, binding)
	}
	if err := linkRows.Err(); err != nil {
		_ = linkRows.Close()
		return spec, fmt.Errorf("iterate entity document links: %w", err)
	}
	if err := linkRows.Close(); err != nil {
		return spec, fmt.Errorf("close entity document link rows: %w", err)
	}
	return spec, nil
}
