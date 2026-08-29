package loader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type FileResult struct {
	File        string `json:"file"`
	Rows        int64  `json:"rows"`
	DurationMS  int64  `json:"duration_ms"`
}

type Result struct {
	TotalMS     int64        `json:"total_ms"`
	FilesLoaded int          `json:"files_loaded"`
	RowsLoaded  int64        `json:"rows_loaded"`
	PerFile     []FileResult `json:"per_file"`
}

func DiscoverCSVFiles(dataDir string) ([]string, error) {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return nil, fmt.Errorf("read data dir: %w", err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(strings.ToLower(name), ".csv") {
			files = append(files, filepath.Join(dataDir, name))
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no CSV files found in %s", dataDir)
	}
	return files, nil
}

func PrintResult(result Result) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}
