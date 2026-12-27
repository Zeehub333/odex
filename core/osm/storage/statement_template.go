package storage

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/nikolalohinski/gonja/v2/builtins"
	"github.com/nikolalohinski/gonja/v2/config"
	"github.com/nikolalohinski/gonja/v2/parser"
	"github.com/nikolalohinski/gonja/v2/tokens"
)

type statementControls struct{}

func (statementControls) Get(name string) (parser.ControlStructureParser, bool) {
	if name != "if" && name != "for" {
		return nil, false
	}
	return builtins.ControlStructures.Get(name)
}

func validateStatementTemplate(template string) error {
	if strings.TrimSpace(template) == "" || utf8.RuneCountInString(template) > 10_000 ||
		!utf8.ValidString(template) || strings.ContainsAny(template, "<>") {
		return fmt.Errorf("statement template must be plain text of at most 10000 characters")
	}

	cfg := config.New()
	stream := tokens.Lex(template, cfg)
	var all []*tokens.Token
	for !stream.End() {
		all = append(all, stream.Next())
	}
	if stream.IsError() {
		return fmt.Errorf("invalid statement template: %s", stream.Current().Val)
	}
	if len(all) > 1000 {
		return fmt.Errorf("statement template exceeds the 1000-token limit")
	}

	loopDepth := 0
	for index, token := range all {
		if token.Type == tokens.RawBegin {
			return fmt.Errorf("raw blocks are not permitted in statement templates")
		}
		if token.Type == tokens.BlockBegin && index+1 < len(all) {
			switch all[index+1].Val {
			case "for":
				loopDepth++
				if loopDepth > 2 {
					return fmt.Errorf("statement template exceeds the nested loop limit")
				}
			case "endfor":
				loopDepth--
				if loopDepth < 0 {
					return fmt.Errorf("statement template has an unmatched endfor")
				}
			case "if", "elif", "else", "endif":
			default:
				return fmt.Errorf("statement template control %q is not permitted", all[index+1].Val)
			}
		}
		if token.Type == tokens.Name && strings.HasPrefix(token.Val, "_") && index > 0 && all[index-1].Type == tokens.Dot {
			return fmt.Errorf("statement template cannot access private attributes")
		}
		if token.Type == tokens.LeftParenthesis && index > 0 {
			previous := all[index-1]
			if previous.Type == tokens.RightParenthesis || previous.Type == tokens.RightBracket ||
				(previous.Type == tokens.Name && previous.Val != "if" && previous.Val != "elif" &&
					(index < 2 || (all[index-2].Type != tokens.Pipe && all[index-2].Type != tokens.Is))) {
				return fmt.Errorf("statement template function calls are not permitted")
			}
		}
	}
	if loopDepth != 0 {
		return fmt.Errorf("statement template has an unclosed for loop")
	}
	if _, err := parser.NewParser("statement", tokens.NewStream(all), cfg, nil, statementControls{}).Parse(); err != nil {
		return fmt.Errorf("invalid statement template syntax: %w", err)
	}
	return nil
}
