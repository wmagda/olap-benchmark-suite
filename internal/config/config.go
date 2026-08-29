package config

import (
	"flag"
	"os"
)

const (
	DefaultPostgresDSN     = "postgres://benchmark:benchmark@localhost:5432/backblaze?sslmode=disable"
	DefaultDuckDBPath      = "./benchmark.duckdb"
	DefaultDataDir         = "./data"
	DefaultPostgresDataDir = "/data"
	DefaultPostgresPort    = "8080"
	DefaultDuckDBPort      = "8081"
)

type LoaderConfig struct {
	DataDir         string
	PostgresDataDir string
	Fresh           bool
}

type PostgresConfig struct {
	DatabaseURL string
	Port        string
}

type DuckDBConfig struct {
	DatabasePath string
	Port         string
}

func PostgresFromEnv() PostgresConfig {
	return PostgresConfig{
		DatabaseURL: envOr("DATABASE_URL", DefaultPostgresDSN),
		Port:        envOr("PORT", DefaultPostgresPort),
	}
}

func DuckDBFromEnv() DuckDBConfig {
	return DuckDBConfig{
		DatabasePath: envOr("DUCKDB_PATH", DefaultDuckDBPath),
		Port:         envOr("PORT", DefaultDuckDBPort),
	}
}

func LoaderFromFlags() (LoaderConfig, PostgresConfig) {
	fs := flag.NewFlagSet("loader", flag.ExitOnError)
	dataDir := fs.String("data-dir", envOr("DATA_DIR", DefaultDataDir), "directory containing CSV files (host path, used to discover files)")
	postgresDataDir := fs.String("postgres-data-dir", envOr("POSTGRES_DATA_DIR", DefaultPostgresDataDir), "CSV directory as seen by the Postgres server (e.g. /data inside Docker)")
	fresh := fs.Bool("fresh", false, "truncate existing data before loading")
	_ = fs.Parse(os.Args[1:])

	return LoaderConfig{
			DataDir:         *dataDir,
			PostgresDataDir: *postgresDataDir,
			Fresh:           *fresh,
		}, PostgresConfig{
			DatabaseURL: envOr("DATABASE_URL", DefaultPostgresDSN),
		}
}

func DuckDBLoaderFromFlags() (LoaderConfig, DuckDBConfig) {
	fs := flag.NewFlagSet("loader", flag.ExitOnError)
	dataDir := fs.String("data-dir", envOr("DATA_DIR", DefaultDataDir), "directory containing CSV files")
	fresh := fs.Bool("fresh", false, "delete existing duckdb file before loading")
	_ = fs.Parse(os.Args[1:])

	return LoaderConfig{
			DataDir: *dataDir,
			Fresh:   *fresh,
		}, DuckDBConfig{
			DatabasePath: envOr("DUCKDB_PATH", DefaultDuckDBPath),
		}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
