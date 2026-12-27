package main

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/microsoft/go-mssqldb"
	_ "github.com/sijms/go-ora/v2"
)

func databaseDSN(db Database) (string, error) {
	host := db.Host
	port := db.Port
	if host == "" {
		return "", fmt.Errorf("database host is required")
	}

	switch normalizedDatabaseEngine(db.Engine) {
	case "mysql", "mariadb":
		if port == "" {
			port = "3306"
		}
		return fmt.Sprintf("%s:%s@tcp(%s)/", db.Username, db.Password, net.JoinHostPort(host, port)), nil
	case "postgres":
		if port == "" {
			port = "5432"
		}
		values := url.Values{}
		values.Set("sslmode", "disable")
		return fmt.Sprintf("postgres://%s:%s@%s/%s?%s",
			url.QueryEscape(db.Username),
			url.QueryEscape(db.Password),
			net.JoinHostPort(host, port),
			url.PathEscape(db.Name),
			values.Encode(),
		), nil
	case "sqlserver":
		if port == "" {
			port = "1433"
		}
		instance := ""
		if db.Instant != "" {
			instance = "/" + url.QueryEscape(db.Instant)
		}
		return fmt.Sprintf("sqlserver://%s:%s@%s%s?database=%s",
			url.QueryEscape(db.Username),
			url.QueryEscape(db.Password),
			net.JoinHostPort(host, port),
			instance,
			url.QueryEscape(db.Name),
		), nil
	case "oracle":
		if port == "" {
			port = "1521"
		}
		service := db.Name
		if db.Instant != "" {
			service = db.Instant
		}
		return fmt.Sprintf("oracle://%s:%s@%s/%s",
			url.QueryEscape(db.Username),
			url.QueryEscape(db.Password),
			net.JoinHostPort(host, port),
			url.PathEscape(service),
		), nil
	case "sqlite":
		return db.Name, nil
	default:
		return "", fmt.Errorf("unsupported database engine")
	}
}

func sqlDriverName(engine string) (string, error) {
	switch normalizedDatabaseEngine(engine) {
	case "mysql", "mariadb":
		return "mysql", nil
	case "postgres":
		return "pgx", nil
	case "sqlserver":
		return "sqlserver", nil
	case "oracle":
		return "oracle", nil
	case "sqlite":
		return "sqlite", nil
	default:
		return "", fmt.Errorf("unsupported database engine")
	}
}

func openDatabase(db Database) (*sql.DB, error) {
	driver, err := sqlDriverName(db.Engine)
	if err != nil {
		return nil, err
	}
	dsn, err := databaseDSN(db)
	if err != nil {
		return nil, err
	}
	connection, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	port, _ := strconv.Atoi(db.Port)
	if port == 0 {
		switch normalizedDatabaseEngine(db.Engine) {
		case "mysql", "mariadb":
			port = 3306
		case "postgres":
			port = 5432
		case "sqlserver":
			port = 1433
		case "oracle":
			port = 1521
		}
	}
	return connection, nil
}
