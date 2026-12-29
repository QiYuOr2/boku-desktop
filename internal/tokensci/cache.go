package tokensci

import (
	"encoding/json"
	"errors"
	"os"

	"boku/internal/platform/atomicfile"
)

const cacheFileVersion = 1

type cacheDocument struct {
	Version int     `json:"version"`
	Data    Dataset `json:"data"`
}

func loadCache(path string) (Dataset, bool, error) {
	if path == "" {
		return Dataset{}, false, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Dataset{}, false, nil
		}
		return Dataset{}, false, err
	}
	var doc cacheDocument
	if err := json.Unmarshal(raw, &doc); err != nil || doc.Version != cacheFileVersion {
		return Dataset{}, false, nil
	}
	if doc.Data.Username == "" {
		return Dataset{}, false, nil
	}
	return doc.Data, true, nil
}

func saveCache(path string, data Dataset) error {
	if path == "" {
		return nil
	}
	encoded, err := json.Marshal(cacheDocument{
		Version: cacheFileVersion,
		Data:    data,
	})
	if err != nil {
		return err
	}
	return atomicfile.Write(path, encoded)
}
