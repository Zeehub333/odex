package engines

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type ConnectionDefinition struct {
	ID     string `json:"id"`
	Engine string `json:"engine"`
	Host   string `json:"host"`
	Mode   string `json:"mode"`
}

type ConnectionsManifest struct {
	PackageID          string                 `json:"packageId"`
	DatabaseRef        string                 `json:"databaseRef"`
	EnabledConnections []ConnectionDefinition `json:"enabledConnections"`
	RuleKeys           []string               `json:"ruleKeys"`
	SyncPolicy         struct {
		Mode              string `json:"mode"`
		DryRunRequired    bool   `json:"dryRunRequired"`
		RollbackOnFailure bool   `json:"rollbackOnFailure"`
	} `json:"syncPolicy"`
}

type DatabaseRuleDefinition struct {
	Key        string         `json:"key"`
	NameAr     string         `json:"nameAr"`
	Version    string         `json:"version"`
	Definition map[string]any `json:"definition"`
}

type RuleSyncResult struct {
	RuleKey   string `json:"ruleKey"`
	Checksum  string `json:"checksum"`
	Status    string `json:"status"`
	AppliedAt string `json:"appliedAt,omitempty"`
}

func ruleChecksum(definition DatabaseRuleDefinition) string {
	data, _ := json.Marshal(definition)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func loadConnections(packageRoot string) (ConnectionsManifest, error) {
	path := filepath.Join(packageRoot, "data", "connections.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return ConnectionsManifest{}, err
	}
	var manifest ConnectionsManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return ConnectionsManifest{}, err
	}
	if manifest.PackageID == "" {
		return ConnectionsManifest{}, fmt.Errorf("packageId is required")
	}
	if len(manifest.RuleKeys) == 0 {
		return ConnectionsManifest{}, fmt.Errorf("ruleKeys cannot be empty")
	}
	return manifest, nil
}

func ensureRuleTables(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS osm_rules (
			rule_key TEXT PRIMARY KEY,
			version TEXT NOT NULL,
			checksum TEXT NOT NULL,
			definition_json TEXT NOT NULL,
			status TEXT NOT NULL,
			applied_at TEXT
		);
		CREATE TABLE IF NOT EXISTS osm_rule_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			rule_key TEXT NOT NULL,
			checksum TEXT NOT NULL,
			status TEXT NOT NULL,
			applied_at TEXT NOT NULL
		);
	`)
	return err
}

func dryRunRules(db *sql.DB, definitions []DatabaseRuleDefinition) ([]RuleSyncResult, error) {
	results := []RuleSyncResult{}
	for _, definition := range definitions {
		checksum := ruleChecksum(definition)
		var storedChecksum string
		err := db.QueryRow(
			"SELECT checksum FROM osm_rules WHERE rule_key = ?",
			definition.Key,
		).Scan(&storedChecksum)
		status := "applied"
		if err == nil && storedChecksum == checksum {
			status = "unchanged"
		} else if err == nil && storedChecksum != checksum {
			status = "drifted"
		} else if err != sql.ErrNoRows {
			return nil, err
		}
		results = append(results, RuleSyncResult{
			RuleKey:  definition.Key,
			Checksum: checksum,
			Status:   status,
		})
	}
	return results, nil
}

func applyRules(db *sql.DB, manifest ConnectionsManifest, definitions []DatabaseRuleDefinition) ([]RuleSyncResult, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	results, err := dryRunRules(db, definitions)
	if err != nil {
		return nil, err
	}

	for i, definition := range definitions {
		definitionJSON, err := json.Marshal(definition.Definition)
		if err != nil {
			return nil, err
		}
		appliedAt := time.Now().UTC().Format(time.RFC3339)
		_, err = tx.Exec(`
			INSERT INTO osm_rules(rule_key, version, checksum, definition_json, status, applied_at)
			VALUES (?, ?, ?, ?, 'synced', ?)
			ON CONFLICT(rule_key) DO UPDATE SET
				version = excluded.version,
				checksum = excluded.checksum,
				definition_json = excluded.definition_json,
				status = 'synced',
				applied_at = excluded.applied_at
		`,
			definition.Key,
			definition.Version,
			results[i].Checksum,
			string(definitionJSON),
			appliedAt,
		)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(`
			INSERT INTO osm_rule_history(rule_key, checksum, status, applied_at)
			VALUES (?, ?, 'applied', ?)
		`, definition.Key, results[i].Checksum, appliedAt)
		if err != nil {
			return nil, err
		}
		results[i].Status = "applied"
		results[i].AppliedAt = appliedAt
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return results, nil
}

func DryRunRuleMigrator(packageRoot string) ([]RuleSyncResult, error) {
	manifest, err := loadConnections(packageRoot)
	if err != nil {
		return nil, err
	}
	dataDir := filepath.Join(packageRoot, "data")
	dbPath := filepath.Join(dataDir, manifest.DatabaseRef)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return nil, err
	}
	if err := ensureRuleTables(db); err != nil {
		return nil, err
	}
	definitions := make([]DatabaseRuleDefinition, 0, len(manifest.RuleKeys))
	for _, ruleKey := range manifest.RuleKeys {
		definitions = append(definitions, DatabaseRuleDefinition{
			Key:        ruleKey,
			NameAr:     ruleKey,
			Version:    "1.0.0",
			Definition: map[string]any{"ruleKey": ruleKey, "source": "core/osm"},
		})
	}
	return dryRunRules(db, definitions)
}

func RunRuleMigrator(packageRoot string) ([]RuleSyncResult, error) {
	manifest, err := loadConnections(packageRoot)
	if err != nil {
		return nil, err
	}
	dataDir := filepath.Join(packageRoot, "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dataDir, manifest.DatabaseRef)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return nil, err
	}
	if err := ensureRuleTables(db); err != nil {
		return nil, err
	}

	definitions := make([]DatabaseRuleDefinition, 0, len(manifest.RuleKeys))
	for _, ruleKey := range manifest.RuleKeys {
		definitions = append(definitions, DatabaseRuleDefinition{
			Key:        ruleKey,
			NameAr:     ruleKey,
			Version:    "1.0.0",
			Definition: map[string]any{"ruleKey": ruleKey, "source": "core/osm"},
		})
	}
	return applyRules(db, manifest, definitions)
}
