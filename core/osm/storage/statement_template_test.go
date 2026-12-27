package storage

import (
	"strings"
	"testing"
)

func TestStatementTemplateValidation(t *testing.T) {
	tests := []struct {
		name     string
		template string
		valid    bool
	}{
		{"plain", "قيد استحقاق", true},
		{"expression", "{{ amount }} {{ currency }}", true},
		{"conditional", "{% if type == '+' %}لكم{% else %}عليكم{% endif %} {{ amount }}", true},
		{"nested loops", "{% for a in items %}{% for b in a %}{{ b }}{% endfor %}{% endfor %}", true},
		{"filter argument", "{{ amount | default('0') }}", true},
		{"grouping", "{% if (amount + tax) == total %}yes{% endif %}", true},
		{"malformed condition", "{% if type %}", false},
		{"malformed expression", "{{ amount + }}", false},
		{"unclosed expression", "{{ amount", false},
		{"too many loops", "{% for a in b %}{% for c in d %}{% for e in f %}{% endfor %}{% endfor %}{% endfor %}", false},
		{"function call", "{{ range(100) }}", false},
		{"method call", "{{ user.name() }}", false},
		{"private attribute", "{{ user.__class__ }}", false},
		{"include", "{% include 'secret' %}", false},
		{"macro", "{% macro hello() %}hi{% endmacro %}", false},
		{"raw block", "{% raw %}{{ foo }}{% endraw %}", false},
		{"markup", "<b>hello</b>", false},
		{"length", strings.Repeat("س", 10_001), false},
		{"valid boundary", strings.Repeat("س", 10_000), true},
		{"complexity", strings.Repeat("{{ amount }}", 1001), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStatementTemplate(tt.template)
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%v, error=%v", tt.valid, err)
			}
		})
	}
}
