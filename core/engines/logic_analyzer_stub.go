package engines

import (
	"context"
	"sync"

	"rex/core/compilers"
)

type LogicRule interface {
	Name() string
	Check(ctx context.Context) []compilers.Diagnostic
}

type LogicRuleDefinition struct {
	RuleID       string `json:"ruleId"`
	Code         string `json:"code"`
	Category     string `json:"category"`
	Severity     string `json:"severity"`
	TargetSlot   string `json:"targetSlot"`
	Blocking     bool   `json:"blocking"`
	MessageAr    string `json:"messageAr"`
	HintOnly     string `json:"hintOnly"`
	ResolutionAr string `json:"resolutionAr"`
	VerifyStepAr string `json:"verifyStepAr"`
}

type LogicRuleRegistryDefinition struct {
	mu          sync.RWMutex
	definitions map[string]LogicRuleDefinition
}

var dynamicLogicDefinitions = &LogicRuleRegistryDefinition{
	definitions: map[string]LogicRuleDefinition{},
}

func DeclareLogicRule(definition LogicRuleDefinition) {
	dynamicLogicDefinitions.mu.Lock()
	defer dynamicLogicDefinitions.mu.Unlock()
	dynamicLogicDefinitions.definitions[definition.RuleID] = definition
}

func LookupLogicRule(ruleID string) (LogicRuleDefinition, bool) {
	dynamicLogicDefinitions.mu.RLock()
	defer dynamicLogicDefinitions.mu.RUnlock()
	definition, found := dynamicLogicDefinitions.definitions[ruleID]
	return definition, found
}

type logicRuleRegistry struct {
	mu    sync.RWMutex
	rules []LogicRule
}

var logicRules = &logicRuleRegistry{}

func RegisterLogicRule(rule LogicRule) {
	if rule == nil {
		return
	}
	logicRules.mu.Lock()
	defer logicRules.mu.Unlock()
	logicRules.rules = append(logicRules.rules, rule)
}

func ResetLogicRules() {
	logicRules.mu.Lock()
	defer logicRules.mu.Unlock()
	logicRules.rules = nil
}

func RunLogicChecks(ctx context.Context) []compilers.Diagnostic {
	if ctx == nil {
		ctx = context.Background()
	}
	logicRules.mu.RLock()
	rules := append([]LogicRule(nil), logicRules.rules...)
	logicRules.mu.RUnlock()

	var diagnostics []compilers.Diagnostic
	for _, rule := range rules {
		results := rule.Check(ctx)
		for _, diagnostic := range results {
			if diagnostic.Code != "" {
				definition, declared := LookupLogicRule(rule.Name())
				if declared {
					if definition.Code != "" {
						diagnostic.Code = definition.Code
					}
					if definition.Severity == "warning" {
						diagnostic.Severity = "warning"
					} else if definition.Severity == "error" {
						diagnostic.Severity = "error"
					}
					if definition.MessageAr != "" {
						diagnostic.MessageAr = definition.MessageAr
					}
					if definition.HintOnly != "" {
						diagnostic.HintOnly = definition.HintOnly
					}
					if definition.ResolutionAr != "" {
						diagnostic.ResolutionAr = definition.ResolutionAr
					}
					if definition.VerifyStepAr != "" {
						diagnostic.VerifyStepAr = definition.VerifyStepAr
					}
				}
				if diagnostic.ResolutionAr == "" {
					diagnostic.ResolutionAr = "افحص سياق قاعدة المنطق والبيانات المتغيرة، وحسّن القاعدة أو الإدخال دون إصلاح تلقائي."
				}
				if diagnostic.VerifyStepAr == "" {
					diagnostic.VerifyStepAr = "أعد تشغيل قاعدة المنطق وتأكد من اختفاء تشخيص LGC المرتبط."
				}
				diagnostics = append(diagnostics, diagnostic)
			}
		}
	}
	return diagnostics
}
