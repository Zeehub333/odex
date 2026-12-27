package storage

import (
	"fmt"
	"regexp"
	"strings"
)

const xsqlMaxQueryLength = 100_000

var xsqlParameterName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
var xsqlDollarQuote = regexp.MustCompile(`^\$[A-Za-z_][A-Za-z0-9_]*\$|^\$\$`)

type XSQLParameter struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

type XSQLAnalysis struct {
	Parameters []XSQLParameter `json:"parameters"`
}

func AnalyzeXSQL(query string) (XSQLAnalysis, error) {
	if strings.TrimSpace(query) == "" {
		return XSQLAnalysis{}, fmt.Errorf("XSQL query is required")
	}
	if len([]rune(query)) > xsqlMaxQueryLength {
		return XSQLAnalysis{}, fmt.Errorf("XSQL query exceeds the maximum length")
	}

	visible := []byte(query)
	parameters := make([]XSQLParameter, 0)
	seen := make(map[string]bool)
	semicolon := -1

	for i := 0; i < len(query); {
		switch {
		case strings.HasPrefix(query[i:], "--"):
			start := i
			end := strings.IndexByte(query[i:], '\n')
			if end < 0 {
				end = len(query) - i
			}
			i += end
			for j := start; j < i; j++ {
				visible[j] = ' '
			}
		case strings.HasPrefix(query[i:], "/*"):
			start := i
			i += 2
			depth := 1
			for i < len(query) && depth > 0 {
				switch {
				case strings.HasPrefix(query[i:], "/*"):
					depth++
					i += 2
				case strings.HasPrefix(query[i:], "*/"):
					depth--
					i += 2
				default:
					i++
				}
			}
			if depth != 0 {
				return XSQLAnalysis{}, fmt.Errorf("SQL block comment is not closed")
			}
			for j := start; j < i; j++ {
				visible[j] = ' '
			}
		case query[i] == '\'' || query[i] == '"':
			quote := query[i]
			start := i
			i++
			closed := false
			for i < len(query) {
				if query[i] == quote {
					if i+1 < len(query) && query[i+1] == quote {
						i += 2
						continue
					}
					i++
					closed = true
					break
				}
				if query[i] == '\\' && i+1 < len(query) {
					i += 2
				} else {
					i++
				}
			}
			if !closed {
				return XSQLAnalysis{}, fmt.Errorf("SQL quoted value is not closed")
			}
			for j := start; j < i; j++ {
				visible[j] = ' '
			}
		case query[i] == '$':
			tag := xsqlDollarQuote.FindString(query[i:])
			if tag == "" {
				visible[i] = query[i]
				i++
				continue
			}
			end := strings.Index(query[i+len(tag):], tag)
			if end < 0 {
				return XSQLAnalysis{}, fmt.Errorf("SQL dollar-quoted value is not closed")
			}
			finish := i + len(tag) + end + len(tag)
			for j := i; j < finish; j++ {
				visible[j] = ' '
			}
			i = finish
		case strings.HasPrefix(query[i:], "{{"):
			end := strings.Index(query[i+2:], "}}")
			if end < 0 {
				return XSQLAnalysis{}, fmt.Errorf("XSQL parameter is not closed")
			}
			name := strings.TrimSpace(query[i+2 : i+2+end])
			if !xsqlParameterName.MatchString(name) {
				return XSQLAnalysis{}, fmt.Errorf("invalid XSQL parameter name %q", name)
			}
			for j := i; j < i+end+4; j++ {
				visible[j] = ' '
			}
			if !seen[name] {
				seen[name] = true
				parameters = append(parameters, XSQLParameter{
					Key: name, Label: xsqlParameterLabel(name), Type: inferXSQLParameterType(name),
				})
			}
			i += end + 4
		case query[i] == ';':
			if semicolon >= 0 {
				return XSQLAnalysis{}, fmt.Errorf("only one SQL statement is allowed")
			}
			semicolon = i
			visible[i] = ';'
			i++
		default:
			visible[i] = query[i]
			i++
		}
	}

	statement := string(visible)
	if semicolon >= 0 && strings.TrimSpace(statement[semicolon+1:]) != "" {
		return XSQLAnalysis{}, fmt.Errorf("only one SQL statement is allowed")
	}
	if !regexp.MustCompile(`(?is)^\s*(SELECT|WITH)\b`).MatchString(statement) {
		return XSQLAnalysis{}, fmt.Errorf("only SELECT or WITH queries are supported")
	}
	if err := validateXSQLParentheses(statement); err != nil {
		return XSQLAnalysis{}, err
	}
	return XSQLAnalysis{Parameters: parameters}, nil
}

func validateXSQLParentheses(statement string) error {
	depth := 0
	for _, character := range statement {
		switch character {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return fmt.Errorf("SQL parentheses are unbalanced")
			}
		}
	}
	if depth != 0 {
		return fmt.Errorf("SQL parentheses are unbalanced")
	}
	return nil
}

func inferXSQLParameterType(name string) string {
	normalized := strings.ToLower(name)
	switch {
	case strings.HasSuffix(normalized, "_datetime"), strings.HasSuffix(normalized, "_timestamp"):
		return "datetime"
	case strings.HasSuffix(normalized, "_date"), normalized == "date":
		return "date"
	case strings.HasPrefix(normalized, "is_"), strings.HasPrefix(normalized, "has_"):
		return "boolean"
	case strings.Contains(normalized, "amount"), strings.Contains(normalized, "quantity"),
		strings.Contains(normalized, "count"), strings.Contains(normalized, "rate"),
		strings.Contains(normalized, "limit"):
		return "number"
	default:
		return "text"
	}
}

func xsqlParameterLabel(name string) string {
	switch name {
	case "start_date":
		return "من تاريخ"
	case "end_date":
		return "إلى تاريخ"
	case "date":
		return "التاريخ"
	case "status":
		return "الحالة"
	case "branch_id":
		return "الفرع"
	case "company_id":
		return "الشركة"
	default:
		return strings.ReplaceAll(name, "_", " ")
	}
}
