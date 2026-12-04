package source

import (
	"fmt"
	"net/http"
	"time"

	"quintatimer-screen/internal/config"
)

// NewHTTPClient crea un cliente con timeout (nunca se usa uno sin límite).
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Second}
}

// FromConfig construye la fuente configurada. stateDir es la carpeta donde la
// fuente de archivo guarda su copia propia; vacía significa no mantener copia.
func FromConfig(cfg config.Config, client *http.Client, stateDir string) (DataSource, error) {
	switch cfg.Source {
	case config.SourceQuintaTimer:
		return NewQuintaTimer(cfg.APIBase, cfg.EventSlug, client), nil
	case config.SourceNetFile:
		return NewNetFile(cfg.NetFilePath, cfg.NetFileBackup, cfg.NetFileEvent, stateDir), nil
	case config.SourceMock:
		return NewMock(time.Duration(cfg.MockStepSec) * time.Second), nil
	default:
		return nil, fmt.Errorf("origen de datos desconocido %q", cfg.Source)
	}
}
