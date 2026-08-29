package loader

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/wojciechmagda/olap-benchmark-suite/internal/schema"
)

func LoadDuckDB(ctx context.Context, db *sql.DB, files []string) (Result, error) {
	var result Result
	startTotal := time.Now()

	columnsSpec := duckDBColumnsSpec()
	insertCols := schema.InsertColumnList()

	for _, path := range files {
		fileStart := time.Now()
		fmt.Println("file being loaded", path)
		escapedPath := strings.ReplaceAll(path, "'", "''")
		query := fmt.Sprintf(`
INSERT INTO drive_stats (%s)
SELECT %s
FROM read_csv('%s', header=true, nullstr='', columns=%s)`,
			insertCols,
			insertCols,
			escapedPath,
			columnsSpec,
		)

		res, err := db.ExecContext(ctx, query)
		if err != nil {
			return Result{}, fmt.Errorf("%s: %w", path, err)
		}
		rows, err := res.RowsAffected()
		if err != nil {
			return Result{}, fmt.Errorf("%s rows affected: %w", path, err)
		}

		result.PerFile = append(result.PerFile, FileResult{
			File:       filepath.Base(path),
			Rows:       rows,
			DurationMS: time.Since(fileStart).Milliseconds(),
		})
		result.RowsLoaded += rows
		result.FilesLoaded++
	}

	result.TotalMS = time.Since(startTotal).Milliseconds()
	return result, nil
}

func duckDBColumnsSpec() string {
	parts := make([]string, 0, len(schema.DataColumns))
	for _, col := range schema.DataColumns {
		switch col {
		case "date":
			parts = append(parts, fmt.Sprintf("'%s': 'DATE'", col))
		case "serial_number", "model":
			parts = append(parts, fmt.Sprintf("'%s': 'VARCHAR'", col))
		case "capacity_bytes":
			parts = append(parts, fmt.Sprintf("'%s': 'BIGINT'", col))
		case "failure":
			parts = append(parts, fmt.Sprintf("'%s': 'SMALLINT'", col))
		default:
			parts = append(parts, fmt.Sprintf("'%s': 'BIGINT'", col))
		}
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
