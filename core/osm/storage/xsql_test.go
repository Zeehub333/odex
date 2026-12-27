package storage

import (
	"reflect"
	"strings"
	"testing"
)

func TestAnalyzeXSQLFindsUniqueTypedParametersOutsideLiteralsAndComments(t *testing.T) {
	analysis, err := AnalyzeXSQL(`
		SELECT '{{ignored}}', amount
		FROM invoices
		WHERE issued_at >= {{start_date}}
		  AND amount >= {{min_amount}}
		  AND amount < {{min_amount}} -- {{commented_out}}
	`)
	if err != nil {
		t.Fatal(err)
	}
	expected := []XSQLParameter{
		{Key: "start_date", Label: "من تاريخ", Type: "date"},
		{Key: "min_amount", Label: "min amount", Type: "number"},
	}
	if !reflect.DeepEqual(analysis.Parameters, expected) {
		t.Fatalf("unexpected XSQL parameters: %#v", analysis.Parameters)
	}
}

func TestAnalyzeXSQLAcceptsOneSelectAndRejectsUnsupportedOrMalformedInput(t *testing.T) {
	valid := []string{
		"SELECT 1;",
		"WITH recent AS (SELECT id FROM invoices) SELECT id FROM recent",
		"SELECT $$; not a statement $$ AS value",
	}
	for _, query := range valid {
		if _, err := AnalyzeXSQL(query); err != nil {
			t.Errorf("expected query to pass analysis: %q: %v", query, err)
		}
	}
	invalid := []string{
		"",
		"DELETE FROM invoices",
		"SELECT 1; SELECT 2",
		"SELECT {{bad-name}}",
		"SELECT 'unterminated",
		"SELECT (1",
		"SELECT 1 /* unterminated",
	}
	for _, query := range invalid {
		if _, err := AnalyzeXSQL(query); err == nil {
			t.Errorf("expected query to fail analysis: %q", query)
		}
	}
}

func TestAnalyzeXSQLBoundsUnicodeQueryLength(t *testing.T) {
	if _, err := AnalyzeXSQL("SELECT '" + strings.Repeat("س", xsqlMaxQueryLength-9) + "'"); err != nil {
		t.Fatalf("query at the Unicode length bound was rejected: %v", err)
	}
	if _, err := AnalyzeXSQL("SELECT '" + strings.Repeat("س", xsqlMaxQueryLength-8) + "'"); err == nil {
		t.Fatal("query above the Unicode length bound was accepted")
	}
}

func TestEntityValidationRejectsMalformedXSQLWithoutExecution(t *testing.T) {
	spec := testEntitySpec()
	spec.EntityType = "report"
	spec.Report = &ReportDefinitionSpec{XSQLQuery: "SELECT 1; DELETE FROM invoices"}
	issues := ValidateEntityDefinition(spec, "admin")
	for _, issue := range issues {
		if issue.Code == "LGC-EENTITY-XSQL-SYNTAX" {
			return
		}
	}
	t.Fatalf("malformed XSQL was not reported: %#v", issues)
}
