package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"quintatimer-screen/internal/fsutil"
	"quintatimer-screen/internal/model"
)

const FileName = "cache.json"

// Data es el último estado válido, persistido para sobrevivir a reinicios.
type Data struct {
	Snapshot model.Snapshot `json:"snapshot"`
	Seen     []string       `json:"seen"`
	Recent   []model.Runner `json:"recent"`
	Seeded   bool           `json:"seeded"`
	SavedAt  time.Time      `json:"savedAt"`
}

// Load devuelve nil, nil si no hay caché; un archivo dañado se aparta.
func Load(dir string) (*Data, error) {
	path := filepath.Join(dir, FileName)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leyendo caché: %w", err)
	}
	var d Data
	if err := json.Unmarshal(raw, &d); err != nil {
		_ = os.Rename(path, path+".bad")
		return nil, fmt.Errorf("caché dañada, se descartó: %w", err)
	}
	return &d, nil
}

func Save(dir string, d *Data) error {
	d.SavedAt = time.Now()
	raw, err := json.Marshal(d)
	if err != nil {
		return fmt.Errorf("serializando caché: %w", err)
	}
	return fsutil.WriteFileAtomic(filepath.Join(dir, FileName), raw, 0o600)
}
