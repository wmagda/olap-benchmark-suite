package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/wojciechmagda/olap-benchmark-suite/internal/config"
	"github.com/wojciechmagda/olap-benchmark-suite/internal/loader"
	"github.com/wojciechmagda/olap-benchmark-suite/internal/schema"
)

func main() {
	loaderCfg, pgCfg := config.LoaderFromFlags()

	db, err := sql.Open("pgx", pgCfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}
	if err := schema.InitDB(db, schema.DialectPostgres); err != nil {
		log.Fatalf("init schema: %v", err)
	}
	if loaderCfg.Fresh {
		if err := schema.ResetData(db, schema.DialectPostgres); err != nil {
			log.Fatalf("reset data: %v", err)
		}
	}

	files, err := loader.DiscoverCSVFiles(loaderCfg.DataDir)
	if err != nil {
		log.Fatalf("discover csv files: %v", err)
	}

	result, err := loader.LoadPostgres(ctx, db, files, loaderCfg.PostgresDataDir)
	if err != nil {
		log.Fatalf("load postgres: %v", err)
	}
	if err := loader.PrintResult(result); err != nil {
		log.Fatalf("print result: %v", err)
	}
}
