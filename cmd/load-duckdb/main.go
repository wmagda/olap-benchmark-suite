package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/marcboeker/go-duckdb"

	"github.com/wojciechmagda/olap-benchmark-suite/internal/config"
	"github.com/wojciechmagda/olap-benchmark-suite/internal/loader"
	"github.com/wojciechmagda/olap-benchmark-suite/internal/schema"
)

func main() {
	loaderCfg, duckCfg := config.DuckDBLoaderFromFlags()

	if loaderCfg.Fresh {
		if err := os.Remove(duckCfg.DatabasePath); err != nil && !os.IsNotExist(err) {
			log.Fatalf("remove duckdb file: %v", err)
		}
	}

	db, err := sql.Open("duckdb", duckCfg.DatabasePath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}
	if err := schema.InitDB(db, schema.DialectDuckDB); err != nil {
		log.Fatalf("init schema: %v", err)
	}

	files, err := loader.DiscoverCSVFiles(loaderCfg.DataDir)
	if err != nil {
		log.Fatalf("discover csv files: %v", err)
	}

	result, err := loader.LoadDuckDB(ctx, db, files)
	if err != nil {
		log.Fatalf("load duckdb: %v", err)
	}
	if err := loader.PrintResult(result); err != nil {
		log.Fatalf("print result: %v", err)
	}
}
