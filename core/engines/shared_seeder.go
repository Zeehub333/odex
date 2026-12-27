package engines

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"database/sql"
	_ "modernc.org/sqlite"
)

type EntityFieldDefinition struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Required     bool   `json:"required"`
	PrimaryKey   bool   `json:"primaryKey"`
	Unique       bool   `json:"unique"`
	DocumentLink bool   `json:"documentLink"`
}

type EntityDefinition struct {
	Key              string                  `json:"key"`
	NameAr           string                  `json:"nameAr"`
	TableName        string                  `json:"tableName"`
	Fields           []EntityFieldDefinition `json:"fields"`
	DocumentBindings []string                `json:"documentBindings"`
}

type MigrationHistoryEntry struct {
	EntityKey string `json:"entityKey"`
	Checksum  string `json:"checksum"`
	AppliedAt string `json:"appliedAt"`
}

type MigrationHistory struct {
	Package string                  `json:"package"`
	History []MigrationHistoryEntry `json:"history"`
}

func entityChecksum(definition EntityDefinition) (string, error) {
	data, err := json.Marshal(definition)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

func sqliteColumnType(field EntityFieldDefinition) (string, error) {
	switch field.Type {
	case "string", "text", "email", "phone", "document":
		return "TEXT", nil
	case "integer", "int", "boolean", "bool":
		return "INTEGER", nil
	case "number", "decimal", "currency":
		return "REAL", nil
	case "date", "datetime", "timestamp":
		return "TEXT", nil
	default:
		return "", fmt.Errorf("unsupported field type %q", field.Type)
	}
}

func loadEntityDefinitions(packageRoot string) ([]EntityDefinition, error) {
	entityDir := filepath.Join(packageRoot, "data", "entities")
	var definitions []EntityDefinition
	roots := []string{
		filepath.Join(packageRoot, "data"),
		entityDir,
	}
	seenPaths := map[string]bool{}

	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || filepath.Ext(path) != ".json" {
				return nil
			}
			if seenPaths[path] {
				return nil
			}
			seenPaths[path] = true
			if filepath.Base(path) == "history.json" ||
				filepath.Base(path) == "entities.json" ||
				filepath.Base(path) == "app_status.json" ||
				filepath.Base(path) == "audit_logs.json" ||
				filepath.Base(path) == "users.json" {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var arrayEnvelope []EntityDefinition
			if err := json.Unmarshal(data, &arrayEnvelope); err == nil {
				for _, item := range arrayEnvelope {
					if item.Key != "" && item.TableName != "" && len(item.Fields) > 0 {
						definitions = append(definitions, item)
					}
				}
				return nil
			}
			var definition EntityDefinition
			if err := json.Unmarshal(data, &definition); err != nil {
				return fmt.Errorf("invalid entity JSON %s: %w", path, err)
			}
			if definition.Key == "" && definition.TableName == "" {
				var model struct {
					Key       string                  `json:"key"`
					TableName string                  `json:"tableName"`
					Fields    []EntityFieldDefinition `json:"fields"`
				}
				if err := json.Unmarshal(data, &model); err == nil &&
					(model.Key != "" || model.TableName != "") &&
					len(model.Fields) > 0 {
					definition = EntityDefinition{
						Key:       model.Key,
						TableName: model.TableName,
						Fields:    model.Fields,
					}
				}
			}
			if definition.Key == "" || definition.TableName == "" || len(definition.Fields) == 0 {
				return nil
			}
			definitions = append(definitions, definition)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(definitions, func(i, j int) bool {
		return definitions[i].Key < definitions[j].Key
	})
	return definitions, nil
}

func loadMigrationHistory(packageRoot string) (MigrationHistory, error) {
	path := filepath.Join(packageRoot, "data", "migrations", "history.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return MigrationHistory{}, err
	}
	var history MigrationHistory
	if err := json.Unmarshal(data, &history); err != nil {
		return MigrationHistory{}, err
	}
	return history, nil
}

func saveMigrationHistory(packageRoot string, history MigrationHistory) error {
	path := filepath.Join(packageRoot, "data", "migrations", "history.json")
	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0644)
}

func ensureEntityTable(db *sql.DB, definition EntityDefinition) error {
	for _, field := range definition.Fields {
		columnType, err := sqliteColumnType(field)
		if err != nil {
			return err
		}
		if field.PrimaryKey {
			if _, err := db.Exec(fmt.Sprintf(
				"CREATE TABLE IF NOT EXISTS %q (%q %s PRIMARY KEY)",
				definition.TableName,
				field.Name,
				columnType,
			)); err != nil {
				return err
			}
		}
	}

	tableInfo, err := db.Query(fmt.Sprintf("PRAGMA table_info(%q)", definition.TableName))
	if err != nil {
		return err
	}
	defer tableInfo.Close()

	existing := map[string]bool{}
	for tableInfo.Next() {
		var cid int
		var name, columnType string
		var notNull, primaryKey int
		var defaultValue any
		if err := tableInfo.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			return err
		}
		existing[name] = true
	}

	for _, field := range definition.Fields {
		if existing[field.Name] {
			continue
		}
		columnType, err := sqliteColumnType(field)
		if err != nil {
			return err
		}
		constraints := ""
		if field.Required {
			constraints += " NOT NULL"
		}
		if _, err := db.Exec(fmt.Sprintf(
			"ALTER TABLE %q ADD COLUMN %q %s%s",
			definition.TableName,
			field.Name,
			columnType,
			constraints,
		)); err != nil {
			return err
		}
	}
	for _, field := range definition.Fields {
		if !field.Unique {
			continue
		}
		indexName := fmt.Sprintf("ux_%s_%s", definition.TableName, field.Name)
		if _, err := db.Exec(fmt.Sprintf(
			"CREATE UNIQUE INDEX IF NOT EXISTS %q ON %q (%q)",
			indexName,
			definition.TableName,
			field.Name,
		)); err != nil {
			return err
		}
	}
	return nil
}

func RunEntityMigrator(packageRoot string) ([]MigrationHistoryEntry, error) {
	definitions, err := loadEntityDefinitions(packageRoot)
	if err != nil {
		return nil, err
	}
	history, err := loadMigrationHistory(packageRoot)
	if err != nil {
		return nil, err
	}

	dataDir := filepath.Join(packageRoot, "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dataDir, filepath.Base(packageRoot)+".db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return nil, err
	}

	applied := []MigrationHistoryEntry{}
	historyByEntity := map[string]MigrationHistoryEntry{}
	for _, entry := range history.History {
		historyByEntity[entry.EntityKey] = entry
	}

	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	for _, definition := range definitions {
		checksum, err := entityChecksum(definition)
		if err != nil {
			return nil, err
		}
		if previous, exists := historyByEntity[definition.Key]; exists && previous.Checksum == checksum {
			continue
		}
		if err := ensureEntityTable(db, definition); err != nil {
			return nil, err
		}
		entry := MigrationHistoryEntry{
			EntityKey: definition.Key,
			Checksum:  checksum,
			AppliedAt: time.Now().UTC().Format(time.RFC3339),
		}
		history.History = append(history.History, entry)
		applied = append(applied, entry)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if err := saveMigrationHistory(packageRoot, history); err != nil {
		return nil, err
	}
	return applied, nil
}
