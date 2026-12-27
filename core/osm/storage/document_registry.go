package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type DocumentFieldSpec struct {
	FieldKey        string `json:"field_key"`
	DataType        string `json:"data_type"`
	ReferenceEntity string `json:"reference_entity,omitempty"`
	ChildDocument   string `json:"child_document,omitempty"`
}

type DocumentDefinitionSpec struct {
	DocumentKey string              `json:"document_key"`
	Submittable bool                `json:"submittable"`
	IsTable     bool                `json:"is_table"`
	Fields      []DocumentFieldSpec `json:"fields"`
}

type AccrualPostingDefinition struct {
	Category             string   `json:"category"`
	EntryKind            string   `json:"entry_kind"`
	Document             string   `json:"document"`
	StatementTemplate    string   `json:"statement_template"`
	AmountField          string   `json:"amount_field,omitempty"`
	CreditEntity         string   `json:"credit_entity,omitempty"`
	CreditField          string   `json:"credit_field,omitempty"`
	CreditEntitlement    string   `json:"credit_entitlement,omitempty"`
	DebitEntity          string   `json:"debit_entity,omitempty"`
	DebitField           string   `json:"debit_field,omitempty"`
	DebitEntitlement     string   `json:"debit_entitlement,omitempty"`
	CurrencyField        string   `json:"currency_field,omitempty"`
	ExchangeKind         string   `json:"exchange_kind,omitempty"`
	GridField            string   `json:"grid_field,omitempty"`
	PartyEntities        []string `json:"party_entities,omitempty"`
	LineEntityField      string   `json:"line_entity_field,omitempty"`
	LineEntitlementField string   `json:"line_entitlement_field,omitempty"`
	LineAccountField     string   `json:"line_account_field,omitempty"`
	LineAmountField      string   `json:"line_amount_field,omitempty"`
	LineDirectionField   string   `json:"line_direction_field,omitempty"`
	LineDescriptionField string   `json:"line_description_field,omitempty"`
	LineCurrencyField    string   `json:"line_currency_field,omitempty"`
}

func validateDocumentDefinition(spec DocumentDefinitionSpec) error {
	if !entityKeyPattern.MatchString(spec.DocumentKey) || spec.IsTable && spec.Submittable || len(spec.Fields) == 0 {
		return errors.New("document key, flags, or fields are invalid")
	}
	seen := map[string]bool{}
	for _, field := range spec.Fields {
		if !entityKeyPattern.MatchString(field.FieldKey) || seen[field.FieldKey] {
			return fmt.Errorf("document field %q is invalid or duplicated", field.FieldKey)
		}
		seen[field.FieldKey] = true
		switch field.DataType {
		case "text", "integer", "decimal", "boolean", "date", "datetime", "time", "dynamic_reference":
			if field.ReferenceEntity != "" || field.ChildDocument != "" {
				return fmt.Errorf("document field %q has incompatible references", field.FieldKey)
			}
		case "reference":
			if !entityKeyPattern.MatchString(field.ReferenceEntity) || field.ChildDocument != "" {
				return fmt.Errorf("document field %q requires a valid reference entity", field.FieldKey)
			}
		case "table":
			if spec.IsTable || !entityKeyPattern.MatchString(field.ChildDocument) || field.ReferenceEntity != "" {
				return fmt.Errorf("document field %q requires a valid child document", field.FieldKey)
			}
		default:
			return fmt.Errorf("document field %q has an unsupported type", field.FieldKey)
		}
	}
	return nil
}

func readDocumentTx(ctx context.Context, tx *sql.Tx, key string) (DocumentDefinitionSpec, error) {
	var raw string
	var doc DocumentDefinitionSpec
	if err := tx.QueryRowContext(ctx, `SELECT definition_json FROM documents WHERE document_key = ?`, key).Scan(&raw); err != nil {
		return doc, err
	}
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return doc, fmt.Errorf("decode document %s: %w", key, err)
	}
	return doc, nil
}

func (r *EntityRegistry) UpsertDocumentDefinition(ctx context.Context, spec DocumentDefinitionSpec, actor string) error {
	if err := validateDocumentDefinition(spec); err != nil {
		return fmt.Errorf("invalid document definition: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	encoded, err := json.Marshal(spec)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO documents(document_key, definition_json) VALUES (?, ?)
		ON CONFLICT(document_key) DO UPDATE SET definition_json = excluded.definition_json`, spec.DocumentKey, string(encoded)); err != nil {
		return fmt.Errorf("save document definition: %w", err)
	}
	if err := validateAllDocumentReferences(ctx, tx); err != nil {
		return fmt.Errorf("document references are invalid: %w", err)
	}
	if err := validateAllPostingDefinitions(ctx, tx); err != nil {
		return fmt.Errorf("document update invalidates an accrual definition: %w", err)
	}
	if err := insertAudit(ctx, tx, spec.DocumentKey, "", "document.definition.upsert", actor, "{}", time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit()
}

func validateAllDocumentReferences(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT definition_json FROM documents`)
	if err != nil {
		return err
	}
	var docs []DocumentDefinitionSpec
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return err
		}
		var doc DocumentDefinitionSpec
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			rows.Close()
			return err
		}
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, doc := range docs {
		for _, field := range doc.Fields {
			if field.DataType != "table" {
				continue
			}
			child, err := readDocumentTx(ctx, tx, field.ChildDocument)
			if err != nil {
				return fmt.Errorf("document %q field %q: %w", doc.DocumentKey, field.FieldKey, err)
			}
			if !child.IsTable {
				return fmt.Errorf("document %q field %q must reference a table", doc.DocumentKey, field.FieldKey)
			}
		}
	}
	return nil
}

func (r *EntityRegistry) ReadDocumentDefinition(ctx context.Context, key string) (DocumentDefinitionSpec, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return DocumentDefinitionSpec{}, err
	}
	defer tx.Rollback()
	doc, err := readDocumentTx(ctx, tx, key)
	if err != nil {
		return doc, fmt.Errorf("read document definition: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return doc, err
	}
	return doc, nil
}

func validateAllPostingDefinitions(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT entity_key, accrual_posting_json FROM entities WHERE accrual_posting_json <> ''`)
	if err != nil {
		return err
	}
	type item struct{ key, raw string }
	var items []item
	for rows.Next() {
		var current item
		if err := rows.Scan(&current.key, &current.raw); err != nil {
			rows.Close()
			return err
		}
		items = append(items, current)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, current := range items {
		var posting AccrualPostingDefinition
		if err := json.Unmarshal([]byte(current.raw), &posting); err != nil {
			return fmt.Errorf("decode accrual %s: %w", current.key, err)
		}
		if err := validatePostingReferences(ctx, tx, posting); err != nil {
			return fmt.Errorf("accrual %s: %w", current.key, err)
		}
	}
	return nil
}

func validatePostingReferences(ctx context.Context, tx *sql.Tx, posting AccrualPostingDefinition) error {
	if posting.Category != "financial" && posting.Category != "temporal" && posting.Category != "quantitative" {
		return errors.New("invalid accrual category")
	}
	if posting.EntryKind != "simple" && posting.EntryKind != "compound" {
		return errors.New("invalid accrual entry kind")
	}
	if strings.TrimSpace(posting.StatementTemplate) == "" || utf8.RuneCountInString(posting.StatementTemplate) > 10_000 ||
		strings.ContainsAny(posting.StatementTemplate, "<>") {
		return errors.New("invalid plain-text accrual statement template")
	}
	doc, err := readDocumentTx(ctx, tx, posting.Document)
	if err != nil {
		return fmt.Errorf("read accrual document: %w", err)
	}
	if !doc.Submittable || doc.IsTable {
		return errors.New("accrual document must be submittable")
	}
	field := func(doc DocumentDefinitionSpec, key string) (DocumentFieldSpec, error) {
		for _, item := range doc.Fields {
			if item.FieldKey == key {
				return item, nil
			}
		}
		return DocumentFieldSpec{}, fmt.Errorf("field %q not found in document %q", key, doc.DocumentKey)
	}
	numeric := func(doc DocumentDefinitionSpec, key string) error {
		item, err := field(doc, key)
		if err != nil {
			return err
		}
		if item.DataType != "integer" && item.DataType != "decimal" {
			return fmt.Errorf("field %q must be numeric", key)
		}
		return nil
	}
	party := func(key, measure string) error {
		var kind string
		if err := tx.QueryRowContext(ctx, `SELECT entity_type FROM entities WHERE entity_key = ?`, key).Scan(&kind); err != nil {
			return fmt.Errorf("read party %q: %w", key, err)
		}
		if kind != "standard" && kind != "contact" {
			return fmt.Errorf("invalid party entity %q", key)
		}
		var count int
		query := `SELECT COUNT(*) FROM entity_accruals WHERE entity_key = ? AND metric_kind = ?`
		args := []any{key, posting.Category}
		if measure != "" {
			query += ` AND accrual_key = ?`
			args = append(args, measure)
		}
		if err := tx.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("party %q has no matching accrual measure %q", key, measure)
		}
		return nil
	}
	currency := func(doc DocumentDefinitionSpec, key string) error {
		if key == "" {
			if posting.ExchangeKind != "" {
				return errors.New("exchange kind requires a currency field")
			}
			return nil
		}
		item, err := field(doc, key)
		if err != nil {
			return err
		}
		if posting.Category != "financial" || item.DataType != "reference" || item.ReferenceEntity != "currencies" ||
			(posting.ExchangeKind != "buy" && posting.ExchangeKind != "sell") {
			return errors.New("invalid currency field or exchange kind")
		}
		return nil
	}
	if posting.EntryKind == "simple" {
		if err := numeric(doc, posting.AmountField); err != nil {
			return err
		}
		for _, role := range []struct{ entity, field, measure string }{
			{posting.CreditEntity, posting.CreditField, posting.CreditEntitlement},
			{posting.DebitEntity, posting.DebitField, posting.DebitEntitlement},
		} {
			if role.measure == "" {
				return errors.New("party accrual measure is required")
			}
			if err := party(role.entity, role.measure); err != nil {
				return err
			}
			item, err := field(doc, role.field)
			if err != nil {
				return err
			}
			if item.DataType != "reference" || item.ReferenceEntity != role.entity {
				return fmt.Errorf("field %q must reference party %q", role.field, role.entity)
			}
		}
		return currency(doc, posting.CurrencyField)
	}
	grid, err := field(doc, posting.GridField)
	if err != nil {
		return err
	}
	if grid.DataType != "table" {
		return errors.New("compound accrual requires a child table")
	}
	child, err := readDocumentTx(ctx, tx, grid.ChildDocument)
	if err != nil {
		return fmt.Errorf("read child document: %w", err)
	}
	if !child.IsTable {
		return errors.New("compound accrual child document must be a table")
	}
	if err := numeric(child, posting.LineAmountField); err != nil {
		return err
	}
	for _, key := range []string{posting.LineEntityField, posting.LineEntitlementField, posting.LineAccountField, posting.LineDirectionField, posting.LineDescriptionField} {
		if _, err := field(child, key); err != nil {
			return err
		}
		account, err := field(child, posting.LineAccountField)
		if err != nil {
			return err
		}
		if account.DataType != "reference" && account.DataType != "dynamic_reference" {
			return errors.New("compound accrual account field must be a reference")
		}
	}
	if len(posting.PartyEntities) == 0 {
		return errors.New("compound accrual requires party entities")
	}
	seen := map[string]bool{}
	for _, key := range posting.PartyEntities {
		if seen[key] {
			return fmt.Errorf("duplicate party %q", key)
		}
		seen[key] = true
		if err := party(key, ""); err != nil {
			return err
		}
	}
	return currency(child, posting.LineCurrencyField)
}
