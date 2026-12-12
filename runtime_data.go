package main

import (
	"io/fs"
	"os"
	"path/filepath"
)

// runtimeData selects the local data directory if explicitly requested.
// Public builds otherwise use data/ next to the executable (or in the working
// directory for go run); private builds use the embedded data by default.
func runtimeData(explicit string) (fs.FS, error) {
	if explicit != "" {
		return os.DirFS(explicit), nil
	}
	if local := os.Getenv("LINEARB_DATA_DIR"); local != "" {
		return os.DirFS(local), nil
	}
	if data := embeddedRuntimeData(); data != nil {
		return data, nil
	}
	if exe, err := os.Executable(); err == nil {
		for _, dir := range []string{filepath.Join(filepath.Dir(exe), "data"), filepath.Join(filepath.Dir(filepath.Dir(exe)), "data")} {
			if _, err := os.Stat(filepath.Join(dir, "lexicon.json.gz")); err == nil {
				return os.DirFS(dir), nil
			}
		}
	}
	return os.DirFS("data"), nil
}
