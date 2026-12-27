package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePMAndMergeLocalization(t *testing.T) {
	tmp := t.TempDir()
	coreLoc := filepath.Join(tmp, "core", "localize")
	pkgLoc := filepath.Join(tmp, "packages", "rex", "localize")
	if err := os.MkdirAll(coreLoc, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(pkgLoc, 0755); err != nil {
		t.Fatal(err)
	}

	corePM := `msgid ""
msgstr ""
"Language: ar\n"
"Direction: rtl\n"

#: core/packages-manager.html
msgctxt "nav"
msgid "Connections"
msgstr "إدارة الاتصالات"

#: core/migrator
msgid "{count} package synced"
msgid_plural "{count} packages synced"
msgstr[0] "لا توجد حزم متزامنة"
msgstr[1] "تمت مزامنة حزمة واحدة"

#: core/packages-manager.html
msgctxt "field"
msgid "transform_rule_ref"
msgstr "مرجع قاعدة التحويل"
`
	pkgPM := `msgid "Package Manager"
msgstr "مدير حزمة REX"

msgctxt "field"
msgid "transform_rule_ref"
msgstr "مرجع التحويل المخصص"
`
	if err := os.WriteFile(filepath.Join(coreLoc, "ar.pm"), []byte(corePM), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgLoc, "ar.pm"), []byte(pkgPM), 0644); err != nil {
		t.Fatal(err)
	}

	bundle := loadMergedLocalization(tmp, "ar-SA", "rex")
	if bundle.Lang != "ar" || bundle.Dir != "rtl" {
		t.Fatalf("unexpected lang/dir: %+v", bundle)
	}
	if bundle.Messages["nav\u0004Connections"] != "إدارة الاتصالات" {
		t.Fatalf("expected msgctxt key, got %q", bundle.Messages["nav\u0004Connections"])
	}
	if len(bundle.Plurals["{count} package synced"]) != 2 {
		t.Fatalf("expected plural forms, got %+v", bundle.Plurals["{count} package synced"])
	}
	if bundle.Messages["Package Manager"] != "مدير حزمة REX" {
		t.Fatalf("expected package key, got %q", bundle.Messages["Package Manager"])
	}
	if bundle.Messages["field\u0004transform_rule_ref"] != "مرجع التحويل المخصص" {
		t.Fatalf("expected package override for field transform_rule_ref, got %q", bundle.Messages["field\u0004transform_rule_ref"])
	}
}
