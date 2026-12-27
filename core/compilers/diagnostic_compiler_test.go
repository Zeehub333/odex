package compilers

import "testing"

func TestCompileRawOSMError(t *testing.T) {
	results := CompileRaw("osm", "main.go:10:3: undefined: packageName")
	if len(results) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(results))
	}
	if results[0].Code != "OSM-E001" {
		t.Fatalf("expected OSM-E001, got %s", results[0].Code)
	}
}

func TestCompileRawUIError(t *testing.T) {
	results := CompileRaw("typescript", "src/App.tsx(12,5): error TS2304: Cannot find name 'buton'.")
	if len(results) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(results))
	}
	if results[0].Code != "UI-E001" {
		t.Fatalf("expected UI-E001, got %s", results[0].Code)
	}
	if results[0].Column != 5 {
		t.Fatalf("expected column 5, got %d", results[0].Column)
	}
}

func TestCompileRawBrowserError(t *testing.T) {
	results := CompileRaw("browser", `{"type":"UnhandledPromiseRejection","file":"src/app.ts","line":21,"column":8,"message":"TypeError: result is undefined","promise":true}`)
	if len(results) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(results))
	}
	if results[0].Code != "UNC-E001" {
		t.Fatalf("expected UNC-E001, got %s", results[0].Code)
	}
}

func TestDiagnosticCatalogIntegrity(t *testing.T) {
	loadDiagnosticCatalog()
	counts := map[string]int{"OSM": 0, "UI": 0, "UNC": 0}
	seen := map[string]bool{}
	for _, entry := range catalog.Entries {
		if seen[entry.Code] {
			t.Fatalf("duplicate diagnostic code: %s", entry.Code)
		}
		seen[entry.Code] = true
		counts[entry.Category]++
		if entry.ResolutionAr == "" {
			t.Fatalf("missing resolution for %s", entry.Code)
		}
		if entry.VerifyStepAr == "" {
			t.Fatalf("missing verify step for %s", entry.Code)
		}
	}
	for _, category := range []string{"OSM", "UI", "UNC"} {
		if counts[category] != 25 {
			t.Fatalf("expected 25 %s entries, got %d", category, counts[category])
		}
	}
}
