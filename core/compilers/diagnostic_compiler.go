package compilers

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type Diagnostic struct {
	Code         string `json:"code"`
	Severity     string `json:"severity"`
	Source       string `json:"source"`
	File         string `json:"file"`
	Line         int    `json:"line"`
	Column       int    `json:"column"`
	MessageRaw   string `json:"message_raw"`
	MessageAr    string `json:"message_ar"`
	HintOnly     string `json:"hint_only"`
	ResolutionAr string `json:"resolution_ar"`
	VerifyStepAr string `json:"verify_step_ar"`
}

type CatalogEntry struct {
	Code          string   `json:"code"`
	Category      string   `json:"category"`
	Kind          string   `json:"kind"`
	Severity      string   `json:"severity"`
	MatchPatterns []string `json:"match_patterns"`
	MessageAr     string   `json:"message_ar"`
	HintOnly      string   `json:"hint_only"`
	ResolutionAr  string   `json:"resolution_ar"`
	VerifyStepAr  string   `json:"verify_step_ar"`
}

type DiagnosticCatalog struct {
	CategoryPolicy map[string]any `json:"category_policy"`
	Entries        []CatalogEntry `json:"entries"`
}

var (
	catalogOnce   sync.Once
	catalog       DiagnosticCatalog
	catalogByCode map[string]CatalogEntry
)

func loadDiagnosticCatalog() {
	catalogOnce.Do(func() {
		catalogByCode = map[string]CatalogEntry{}
		candidates := []string{
			"packages/shared/diagnostics/catalog.json",
			"../packages/shared/diagnostics/catalog.json",
			"../../packages/shared/diagnostics/catalog.json",
		}
		for _, path := range candidates {
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			if json.Unmarshal(data, &catalog) != nil {
				continue
			}
			for _, entry := range catalog.Entries {
				if _, exists := catalogByCode[entry.Code]; exists {
					continue
				}
				catalogByCode[entry.Code] = entry
			}
			return
		}
		catalog.CategoryPolicy = map[string]any{}
		catalog.Entries = []CatalogEntry{}
	})
}

func matchCatalog(category, raw string) (CatalogEntry, bool) {
	loadDiagnosticCatalog()
	text := strings.ToLower(raw)
	for _, entry := range catalog.Entries {
		if !strings.EqualFold(entry.Category, category) {
			continue
		}
		for _, pattern := range entry.MatchPatterns {
			if strings.Contains(text, strings.ToLower(pattern)) {
				return entry, true
			}
		}
	}
	return CatalogEntry{}, false
}

var (
	goDiagnosticPattern  = regexp.MustCompile(`^(.+?\.go):(\d+):(\d+):\s*(?:warning:\s*)?(.*)$`)
	goSimplePattern      = regexp.MustCompile(`^(.+?\.go):(\d+):\s*(?:warning:\s*)?(.*)$`)
	tsDiagnosticPattern  = regexp.MustCompile(`^(.+?\.[a-zA-Z]+)\((\d+),(\d+)\):\s*(error|warning)\s+(TS\d+):\s*(.*)$`)
	xmlDiagnosticPattern = regexp.MustCompile(`^(.+?\.(?:xml|XML)):(\d+):(\d+):\s*(.*)$`)
	xmlSimplePattern     = regexp.MustCompile(`(?i)(mismatched tag|unexpected token|syntax error|xml.*error)`)
	goWarningPattern     = regexp.MustCompile(`(?i)\b(warning|deprecated)\b`)
	tsWarningPattern     = regexp.MustCompile(`(?i)\bwarning\b`)
)

func normalizedSource(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "go", "osm", "typescript", "tsc", "xml", "browser", "logic":
		return strings.ToLower(strings.TrimSpace(source))
	default:
		return "osm"
	}
}

func severityFor(raw string, source string) string {
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "warning") || strings.Contains(lower, "deprecated") {
		return "warning"
	}
	if strings.Contains(lower, "warn") {
		return "warning"
	}
	return "error"
}

func parseLocation(fileLine string) (string, int, int) {
	return fileLine, 0, 0
}

func parseInt(value string) int {
	number, err := strconv.Atoi(value)
	if err != nil || number < 0 {
		return 0
	}
	return number
}

func applyCatalogEntry(diagnostic Diagnostic, category, raw string) Diagnostic {
	entry, ok := matchCatalog(category, raw)
	if !ok {
		diagnostic.ResolutionAr = ""
		diagnostic.VerifyStepAr = ""
		return diagnostic
	}
	diagnostic.Code = entry.Code
	diagnostic.Severity = entry.Kind
	diagnostic.MessageAr = entry.MessageAr
	diagnostic.HintOnly = entry.HintOnly
	diagnostic.ResolutionAr = entry.ResolutionAr
	diagnostic.VerifyStepAr = entry.VerifyStepAr
	return diagnostic
}

func CompileRaw(source, raw string) []Diagnostic {
	source = normalizedSource(source)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	if source == "browser" {
		return compileBrowser(raw)
	}

	if source == "xml" {
		return compileXML(raw)
	}

	if source == "typescript" || source == "tsc" {
		return compileTSC(raw)
	}

	return compileGoOrOSM(source, raw)
}

func compileGoOrOSM(source, raw string) []Diagnostic {
	var diagnostics []Diagnostic
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		file, lineNumber, columnNumber, message := "", 0, 0, line
		if matches := goDiagnosticPattern.FindStringSubmatch(line); matches != nil {
			file, lineNumber, columnNumber, message = matches[1], parseInt(matches[2]), parseInt(matches[3]), matches[4]
		} else if matches := goSimplePattern.FindStringSubmatch(line); matches != nil {
			file, lineNumber, message = matches[1], parseInt(matches[2]), matches[3]
		} else {
			if lower := strings.ToLower(line); !strings.Contains(lower, "undefined") &&
				!strings.Contains(lower, "cannot") &&
				!strings.Contains(lower, "failed") &&
				!strings.Contains(lower, "error") &&
				!strings.Contains(lower, "osm") &&
				!strings.Contains(lower, "warning") &&
				!strings.Contains(lower, "deprecated") {
				continue
			}
		}

		severity := severityFor(line, source)
		code := "OSM-E001"
		if severity == "warning" || goWarningPattern.MatchString(line) {
			code = "OSM-W001"
		}
		diagnostics = append(diagnostics, applyCatalogEntry(Diagnostic{
			Code:       code,
			Severity:   severity,
			Source:     "osm",
			File:       file,
			Line:       lineNumber,
			Column:     columnNumber,
			MessageRaw: message,
			MessageAr:  message,
			HintOnly:   "",
		}, "OSM", line))
	}
	return diagnostics
}

func compileTSC(raw string) []Diagnostic {
	var diagnostics []Diagnostic
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		file, lineNumber, columnNumber, message, severity := "", 0, 0, line, "error"
		if matches := tsDiagnosticPattern.FindStringSubmatch(line); matches != nil {
			file = matches[1]
			lineNumber = parseInt(matches[2])
			columnNumber = parseInt(matches[3])
			if strings.EqualFold(matches[4], "warning") {
				severity = "warning"
			}
			message = matches[5]
		} else if !strings.Contains(line, "TS") &&
			!strings.Contains(strings.ToLower(line), "syntax error") &&
			!strings.Contains(strings.ToLower(line), "unexpected token") &&
			!strings.Contains(strings.ToLower(line), "mismatched tag") {
			continue
		}

		code := "UI-E001"
		if severity == "warning" || tsWarningPattern.MatchString(line) {
			code = "UI-W001"
		}
		diagnostics = append(diagnostics, applyCatalogEntry(Diagnostic{
			Code:       code,
			Severity:   severity,
			Source:     "typescript",
			File:       file,
			Line:       lineNumber,
			Column:     columnNumber,
			MessageRaw: message,
			MessageAr:  message,
			HintOnly:   "",
		}, "UI", line))
	}
	return diagnostics
}

func compileXML(raw string) []Diagnostic {
	var diagnostics []Diagnostic
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		file, lineNumber, columnNumber, message := "", 0, 0, line
		if matches := xmlDiagnosticPattern.FindStringSubmatch(line); matches != nil {
			file = matches[1]
			lineNumber = parseInt(matches[2])
			columnNumber = parseInt(matches[3])
			message = matches[4]
		} else if !xmlSimplePattern.MatchString(line) {
			continue
		}
		severity := severityFor(line, "xml")
		code := "UI-E001"
		if severity == "warning" {
			code = "UI-W001"
		}
		diagnostics = append(diagnostics, applyCatalogEntry(Diagnostic{
			Code:       code,
			Severity:   severity,
			Source:     "xml",
			File:       file,
			Line:       lineNumber,
			Column:     columnNumber,
			MessageRaw: message,
			MessageAr:  message,
			HintOnly:   "",
		}, "UI", line))
	}
	return diagnostics
}

func compileBrowser(raw string) []Diagnostic {
	var payload struct {
		File    string `json:"file"`
		Line    int    `json:"line"`
		Column  int    `json:"column"`
		Message string `json:"message"`
		Promise bool   `json:"promise"`
		Type    string `json:"type"`
	}
	message := strings.TrimSpace(raw)
	file := ""
	lineNumber, columnNumber := 0, 0
	if json.Unmarshal([]byte(raw), &payload) == nil {
		if payload.File != "" {
			file = payload.File
		}
		lineNumber = payload.Line
		columnNumber = payload.Column
		if payload.Message != "" {
			message = payload.Message
		}
	}

	lower := strings.ToLower(message)
	if !strings.Contains(lower, "typeerror") &&
		!strings.Contains(lower, "referenceerror") &&
		!strings.Contains(lower, "unhandledpromiserejection") &&
		!strings.Contains(lower, "promise rejection") &&
		payload.Type == "" {
		return nil
	}

	severity := "error"
	code := "UNC-E001"
	if strings.Contains(lower, "warning") {
		severity = "warning"
		code = "UNC-W001"
	}
	return []Diagnostic{applyCatalogEntry(Diagnostic{
		Code:       code,
		Severity:   severity,
		Source:     "browser",
		File:       file,
		Line:       lineNumber,
		Column:     columnNumber,
		MessageRaw: message,
		MessageAr:  message,
		HintOnly:   "",
	}, "UNC", message)}
}
