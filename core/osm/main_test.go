package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"rex/core/osm/storage"
)

func TestConfigPortsPreservesBackendAndFrontend(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".rex"), 0700); err != nil {
		t.Fatal(err)
	}
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	if err := configPorts([]string{"--corePort", "8080", "--uiPort", "10000"}); err != nil {
		t.Fatal(err)
	}
	store, err := loadStore()
	if err != nil {
		t.Fatal(err)
	}
	if store.Config.CorePort != 8080 || store.Config.UIPort != 10000 {
		t.Fatalf("ports not preserved: %#v", store.Config)
	}
	settings, err := loadCoreSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Network.BackendPort != 8080 || settings.Network.FrontendPort != 10000 {
		t.Fatalf("core network settings not synchronized: %#v", settings.Network)
	}
}

func TestGitAddCommandStoresMetadataWithoutPassword(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	t.Setenv("REX_HOME", home)

	init := exec.Command("git", "-C", root, "init")
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v: %s", err, out)
	}
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	err = gitAddGit([]string{
		"--repo", "https://github.com/Zeehub333/odex.git",
		"--username", "Zeehub333",
	})
	if err != nil {
		t.Fatal(err)
	}

	out, err := exec.Command("git", "-C", root, "remote", "get-url", "origin").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != "https://github.com/Zeehub333/odex.git" {
		t.Fatalf("unexpected remote: %s", out)
	}
	config, err := loadGitCredentialConfig()
	if err != nil {
		t.Fatal(err)
	}
	if config.Repository != "https://github.com/Zeehub333/odex.git" || config.Username != "Zeehub333" {
		t.Fatalf("unexpected git config: %#v", config)
	}
	configPath, err := gitCredentialConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "password") {
		t.Fatalf("password metadata was stored in plaintext: %s", data)
	}
}

func TestEntityDefinitionsAPIListsRegistrySummariesReadOnly(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".rex"), 0700); err != nil {
		t.Fatal(err)
	}
	registry, err := storage.OpenEntityRegistryAt(root)
	if err != nil {
		t.Fatal(err)
	}
	spec := storage.EntityDefinitionSpec{
		EntityKey: "customers", EntityType: "standard", DatasourceID: "primary_db",
		AppKey: "crm", Label: "العملاء", Status: "active",
		Fields: []storage.FieldPropertySpec{{
			FieldKey: "id", ColumnRef: "id", Access: "readonly", IsPrimaryKey: true,
			DataType: "text", Required: true, Unique: true,
		}},
		Accruals:               []storage.AccrualDefinitionSpec{},
		DocumentImpactBindings: []storage.DocumentImpactBinding{},
		RolePermissions:        []storage.EntityRolePermission{},
	}
	if err := registry.UpsertEntityDefinition(context.Background(), spec, "test", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := registry.Close(); err != nil {
		t.Fatal(err)
	}

	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(workingDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	response := httptest.NewRecorder()
	entityDefinitionsAPIHandler(response, httptest.NewRequest(http.MethodGet, "/api/entity-definitions", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET returned %d: %s", response.Code, response.Body.String())
	}
	var summaries []entityDefinitionSummary
	if err := json.Unmarshal(response.Body.Bytes(), &summaries); err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 1 || summaries[0].EntityKey != "customers" ||
		summaries[0].DatasourceID != "primary_db" || summaries[0].FieldCount != 1 {
		t.Fatalf("unexpected registry summaries: %#v", summaries)
	}
	if strings.Contains(response.Body.String(), "xsql_query") {
		t.Fatal("summary endpoint exposed stored XSQL text")
	}

	response = httptest.NewRecorder()
	entityDefinitionsAPIHandler(response, httptest.NewRequest(http.MethodPost, "/api/entity-definitions", strings.NewReader("{}")))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST returned %d, want method not allowed", response.Code)
	}
}

func TestDocumentCLIHelper(t *testing.T) {
	action := os.Getenv("REX_TEST_DOCUMENT_ACTION")
	if action == "" {
		return
	}
	var args []string
	if action == "upsert" {
		args = []string{"upsert", "--definition", "-"}
	} else {
		args = []string{"read", "invoice"}
	}
	if err := documentCommand(args); err != nil {
		t.Fatal(err)
	}
}

func TestDocumentCommandStdinAndRead(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".rex"), 0700); err != nil {
		t.Fatal(err)
	}
	run := func(action, input string) []byte {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestDocumentCLIHelper$")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "REX_TEST_DOCUMENT_ACTION="+action)
		cmd.Stdin = strings.NewReader(input)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s failed: %s (%v)", action, output, err)
		}
		return output
	}
	run("upsert", `{"document_key":"invoice","submittable":true,"is_table":false,"fields":[{"field_key":"amount","data_type":"decimal"}]}`)
	output := run("read", "")
	var doc storage.DocumentDefinitionSpec
	decoder := json.NewDecoder(strings.NewReader(string(output)))
	if err := decoder.Decode(&doc); err != nil || doc.DocumentKey != "invoice" || len(doc.Fields) != 1 {
		t.Fatalf("unexpected document result: %s (%v)", output, err)
	}
}

func TestEntityDefinitionFromStdinEnvelope(t *testing.T) {
	input := `{"definition":{"entity_key":"customer","entity_type":"standard","datasource_id":"primary_db","app_key":"sales","label":"Customer","status":"active","classification":{},"fields":[],"accruals":[],"document_impact_bindings":[],"role_permissions":[]},"icon_svg":"<svg></svg>"}`
	stdin, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = stdin
	t.Cleanup(func() {
		os.Stdin = oldStdin
		_ = stdin.Close()
	})
	if _, err := writer.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	spec, iconSVG, err := entityDefinitionFromFile("-")
	if err != nil {
		t.Fatal(err)
	}
	if spec.EntityKey != "customer" || iconSVG != "<svg></svg>" {
		t.Fatalf("unexpected stdin envelope: spec=%#v icon=%q", spec, iconSVG)
	}
}
