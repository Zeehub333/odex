package storage

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAccrualPostingReferencesAndAtomicUpdates(t *testing.T) {
	ctx := context.Background()
	registry, err := OpenEntityRegistryAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	for _, key := range []string{"customers", "suppliers"} {
		spec := testEntitySpec()
		spec.EntityKey = key
		spec.Accruals[0].CurrencyFieldKey = ""
		spec.DocumentImpactBindings = nil
		if err := registry.UpsertEntityDefinition(ctx, spec, "test", "admin"); err != nil {
			t.Fatal(err)
		}
	}
	child := DocumentDefinitionSpec{DocumentKey: "invoice_line", IsTable: true, Fields: []DocumentFieldSpec{
		{FieldKey: "entity", DataType: "text"},
		{FieldKey: "measure", DataType: "text"},
		{FieldKey: "account", DataType: "dynamic_reference"},
		{FieldKey: "amount", DataType: "decimal"},
		{FieldKey: "direction", DataType: "text"},
		{FieldKey: "description", DataType: "text"},
	}}
	doc := DocumentDefinitionSpec{DocumentKey: "invoice", Submittable: true, Fields: []DocumentFieldSpec{
		{FieldKey: "amount", DataType: "decimal"},
		{FieldKey: "customer", DataType: "reference", ReferenceEntity: "customers"},
		{FieldKey: "supplier", DataType: "reference", ReferenceEntity: "suppliers"},
		{FieldKey: "currency", DataType: "reference", ReferenceEntity: "currencies"},
		{FieldKey: "lines", DataType: "table", ChildDocument: "invoice_line"},
	}}
	for _, definition := range []DocumentDefinitionSpec{child, doc} {
		if err := registry.UpsertDocumentDefinition(ctx, definition, "test"); err != nil {
			t.Fatal(err)
		}
	}
	simple := &AccrualPostingDefinition{
		Category: "financial", EntryKind: "simple", Document: "invoice", StatementTemplate: "{{ amount }}",
		AmountField: "amount", CreditEntity: "customers", CreditField: "customer", CreditEntitlement: "balance",
		DebitEntity: "suppliers", DebitField: "supplier", DebitEntitlement: "balance", CurrencyField: "currency", ExchangeKind: "buy",
	}
	spec := testEntitySpec()
	spec.EntityKey = "invoice_accrual"
	spec.EntityType = "accrual"
	spec.Accruals = nil
	spec.DocumentImpactBindings = nil
	spec.AccrualPosting = simple
	longTemplate := *simple
	longTemplate.StatementTemplate = strings.Repeat("س", 10_000)
	spec.AccrualPosting = &longTemplate
	if err := registry.ValidateEntityDefinition(ctx, spec, "test", "admin"); err != nil {
		t.Fatalf("valid unicode boundary was rejected: %v", err)
	}
	spec.AccrualPosting = simple
	if err := registry.ValidateEntityDefinition(ctx, spec, "test", "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.ReadEntityDefinition(ctx, spec.EntityKey); err == nil {
		t.Fatal("validation persisted the entity")
	}
	if err := registry.UpsertEntityDefinition(ctx, spec, "test", "admin"); err != nil {
		t.Fatal(err)
	}
	invalidTemplate := *simple
	invalidTemplate.StatementTemplate = "{% if type %}"
	spec.AccrualPosting = &invalidTemplate
	var templateError *EntityDefinitionValidationError
	if err := registry.UpsertEntityDefinition(ctx, spec, "test", "admin"); !errors.As(err, &templateError) ||
		templateError.Issues[0].Code != "LGC-EENTITY-ACCRUAL-TEMPLATE-SYNTAX" {
		t.Fatalf("expected template diagnostic: %v", err)
	}
	read, err := registry.ReadEntityDefinition(ctx, spec.EntityKey)
	if err != nil || read.AccrualPosting == nil || read.AccrualPosting.CreditEntity != "customers" ||
		read.AccrualPosting.StatementTemplate != simple.StatementTemplate {
		t.Fatalf("simple definition did not round-trip: %#v %v", read.AccrualPosting, err)
	}
	spec.AccrualPosting = nil
	if err := registry.UpsertEntityDefinition(ctx, spec, "test", "admin"); err != nil {
		t.Fatal(err)
	}
	read, err = registry.ReadEntityDefinition(ctx, spec.EntityKey)
	if err != nil || read.AccrualPosting == nil || read.AccrualPosting.CreditEntity != "customers" {
		t.Fatalf("edit erased existing posting: %#v %v", read.AccrualPosting, err)
	}
	broken := *simple
	broken.CreditEntity = "suppliers"
	spec.AccrualPosting = &broken
	var validationErr *EntityDefinitionValidationError
	if err := registry.UpsertEntityDefinition(ctx, spec, "test", "admin"); !errors.As(err, &validationErr) {
		t.Fatalf("expected invalid party reference rejection: %v", err)
	}
	doc.Fields[0].DataType = "text"
	if err := registry.UpsertDocumentDefinition(ctx, doc, "test"); err == nil {
		t.Fatal("document change broke an existing posting")
	}
	stored, err := registry.ReadDocumentDefinition(ctx, "invoice")
	if err != nil || stored.Fields[0].DataType != "decimal" {
		t.Fatalf("invalid document update was not rolled back: %#v %v", stored, err)
	}
	party := testEntitySpec()
	party.Accruals[0].CurrencyFieldKey = ""
	party.Accruals[0].MetricKind = "temporal"
	party.DocumentImpactBindings = nil
	if err := registry.ValidateEntityDefinition(ctx, party, "test", "admin"); err == nil {
		t.Fatal("validation failed to detect a breaking party measure change")
	}
	if err := registry.UpsertEntityDefinition(ctx, party, "test", "admin"); err == nil {
		t.Fatal("party measure change broke an existing posting")
	}

	spec.AccrualPosting = &AccrualPostingDefinition{
		Category: "financial", EntryKind: "compound", Document: "invoice", StatementTemplate: "{{ amount }}",
		GridField: "lines", PartyEntities: []string{"customers", "suppliers"},
		LineEntityField: "entity", LineEntitlementField: "measure", LineAccountField: "account",
		LineAmountField: "amount", LineDirectionField: "direction", LineDescriptionField: "description",
	}
	if err := registry.UpsertEntityDefinition(ctx, spec, "test", "admin"); err != nil {
		t.Fatal(err)
	}
	read, err = registry.ReadEntityDefinition(ctx, spec.EntityKey)
	if err != nil || read.AccrualPosting.EntryKind != "compound" || len(read.AccrualPosting.PartyEntities) != 2 {
		t.Fatalf("compound definition did not round-trip: %#v %v", read.AccrualPosting, err)
	}
	child.Fields[3].DataType = "text"
	if err := registry.UpsertDocumentDefinition(ctx, child, "test"); err == nil {
		t.Fatal("child document update broke compound posting")
	}
}
