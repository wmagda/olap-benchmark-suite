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

// LoadPostgres bulk-loads CSV files using Postgres server-side COPY FROM.
// postgresDataDir is the path as seen by the Postgres server (e.g. /data in Docker).
func LoadPostgres(ctx context.Context, db *sql.DB, files []string, postgresDataDir string) (Result, error) {
	var result Result
	startTotal := time.Now()

	for _, path := range files {
		fileStart := time.Now()
		serverPath := filepath.Join(postgresDataDir, filepath.Base(path))
		rows, err := copyCSVFile(ctx, db, serverPath)
		fmt.Println("file being loaded", path)
		if err != nil {
			return Result{}, fmt.Errorf("%s: %w", path, err)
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

func copyCSVFile(ctx context.Context, db *sql.DB, serverPath string) (int64, error) {
	escapedPath := strings.ReplaceAll(serverPath, "'", "''")
	query := fmt.Sprintf(`
COPY drive_stats (%s)
FROM '%s'
WITH (FORMAT csv, HEADER true, NULL '')`,
		schema.InsertColumnList(),
		escapedPath,
	)

	res, err := db.ExecContext(ctx, query)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
