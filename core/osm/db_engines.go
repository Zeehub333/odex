package main

var SupportedDatabaseEngines = []string{
	"oracle",
	"sqlserver",
	"postgres",
	"postgresql",
	"mariadb",
	"mysql",
	"sqlite",
}

func normalizedDatabaseEngine(engine string) string {
	switch engine {
	case "sqlite":
		return "sqlite"
	case "oracle":
		return "oracle"
	case "postgres", "postgresql", "pg":
		return "postgres"
	case "mariadb":
		return "mariadb"
	case "mysql":
		return "mysql"
	case "sqlserver":
		return "sqlserver"
	case "mssql":
		return "sqlserver"
	default:
		return ""
	}
}
