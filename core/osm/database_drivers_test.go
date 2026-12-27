package main

import "testing"

func TestNormalizedDatabaseEngines(t *testing.T) {
	tests := map[string]string{
		"oracle":     "oracle",
		"sqlserver":  "sqlserver",
		"mssql":      "sqlserver",
		"postgres":   "postgres",
		"postgresql": "postgres",
		"mariadb":    "mariadb",
		"mysql":      "mysql",
	}
	for input, expected := range tests {
		if actual := normalizedDatabaseEngine(input); actual != expected {
			t.Fatalf("normalized %s: expected %s, got %s", input, expected, actual)
		}
	}
}

func TestDatabaseDSN(t *testing.T) {
	tests := []Database{
		{Name: "accounts", Engine: "oracle", Host: "localhost", Port: "1521", Username: "system", Password: "secret", Instant: "ORCL"},
		{Name: "accounts", Engine: "sqlserver", Host: "localhost", Port: "1433", Username: "sa", Password: "secret", Instant: "MSSQLSERVER"},
		{Name: "accounts", Engine: "postgres", Host: "localhost", Port: "5432", Username: "postgres", Password: "secret"},
		{Name: "accounts", Engine: "mariadb", Host: "localhost", Port: "3306", Username: "root", Password: "secret"},
	}
	for _, db := range tests {
		if _, err := databaseDSN(db); err != nil {
			t.Fatalf("databaseDSN %s: %v", db.Engine, err)
		}
	}
}
