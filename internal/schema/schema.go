package schema

import (
	"database/sql"
	"fmt"
	"strings"
)

type Dialect string

const (
	DialectPostgres Dialect = "postgres"
	DialectDuckDB   Dialect = "duckdb"
)

func InitDB(db *sql.DB, dialect Dialect) error {
	if dialect == DialectDuckDB {
		if _, err := db.Exec(`CREATE SEQUENCE IF NOT EXISTS drive_stats_id_seq START 1`); err != nil {
			return fmt.Errorf("create sequence: %w", err)
		}
	}
	if _, err := db.Exec(createTableSQL(dialect)); err != nil {
		return fmt.Errorf("create table: %w", err)
	}
	if dialect == DialectPostgres {
		if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_drive_stats_model_failure ON drive_stats (model, failure)`); err != nil {
			return fmt.Errorf("create index: %w", err)
		}
		if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_drive_stats_model ON drive_stats (model)`); err != nil {
			return fmt.Errorf("create model index: %w", err)
		}
		if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_drive_stats_date ON drive_stats (date)`); err != nil {
			return fmt.Errorf("create date index: %w", err)
		}
		if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_drive_stats_serial_number ON drive_stats (serial_number)`); err != nil {
			return fmt.Errorf("create serial index: %w", err)
		}
	}
	return nil
}

func ResetData(db *sql.DB, dialect Dialect) error {
	switch dialect {
	case DialectPostgres:
		if _, err := db.Exec(`TRUNCATE TABLE drive_stats RESTART IDENTITY`); err != nil {
			return fmt.Errorf("truncate table: %w", err)
		}
	case DialectDuckDB:
		if _, err := db.Exec(`DELETE FROM drive_stats`); err != nil {
			return fmt.Errorf("delete rows: %w", err)
		}
	default:
		return fmt.Errorf("unsupported dialect: %s", dialect)
	}
	return nil
}

func createTableSQL(dialect Dialect) string {
	cols := make([]string, 0, len(DataColumns)+2)

	switch dialect {
	case DialectPostgres:
		cols = append(cols, "id BIGSERIAL PRIMARY KEY")
	case DialectDuckDB:
		cols = append(cols, "id BIGINT PRIMARY KEY DEFAULT nextval('drive_stats_id_seq')")
	default:
		cols = append(cols, "id BIGINT PRIMARY KEY")
	}

	for _, col := range DataColumns {
		switch col {
		case "date":
			cols = append(cols, "date DATE NOT NULL")
		case "serial_number", "model":
			cols = append(cols, fmt.Sprintf("%s TEXT NOT NULL", col))
		case "capacity_bytes":
			cols = append(cols, "capacity_bytes BIGINT NOT NULL")
		case "failure":
			cols = append(cols, "failure SMALLINT NOT NULL")
		default:
			cols = append(cols, fmt.Sprintf("%s BIGINT", col))
		}
	}

	if dialect == DialectPostgres {
		cols = append(cols, "UNIQUE (date, serial_number)")
	}

	return "CREATE TABLE IF NOT EXISTS drive_stats (\n  " + strings.Join(cols, ",\n  ") + "\n)"
}

func SelectColumnList() string {
	cols := make([]string, 0, len(DataColumns)+1)
	cols = append(cols, "id")
	cols = append(cols, DataColumns...)
	return strings.Join(cols, ", ")
}

func InsertColumnList() string {
	return strings.Join(DataColumns, ", ")
}

func InsertPlaceholders(dialect Dialect) string {
	placeholders := make([]string, len(DataColumns))
	for i := range DataColumns {
		switch dialect {
		case DialectPostgres:
			placeholders[i] = fmt.Sprintf("$%d", i+1)
		default:
			placeholders[i] = "?"
		}
	}
	return strings.Join(placeholders, ", ")
}
