package engines

import (
	"context"
	"testing"

	"rex/core/compilers"
)

type failingLogicRule struct{}

func (failingLogicRule) Name() string {
	return "test-rule"
}

func (failingLogicRule) Check(context.Context) []compilers.Diagnostic {
	return []compilers.Diagnostic{{
		Code:       "LGC-E001",
		Severity:   "error",
		Source:     "logic",
		File:       "workspace/report.json",
		Line:       1,
		Column:     1,
		MessageRaw: "test logic failure",
		MessageAr:  "فشل اختبار قاعدة منطقية.",
		HintOnly:   "راجع شروط قاعدة الاختبار.",
	}}
}

func TestRunLogicChecks(t *testing.T) {
	ResetLogicRules()
	RegisterLogicRule(failingLogicRule{})
	results := RunLogicChecks(context.Background())
	if len(results) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(results))
	}
	if results[0].Code != "LGC-E001" {
		t.Fatalf("expected LGC-E001, got %s", results[0].Code)
	}
	ResetLogicRules()
}
