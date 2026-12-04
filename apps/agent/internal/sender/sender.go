package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// IncrementalPayload es el cuerpo de la carga incremental: solo las filas
// nuevas o modificadas del archivo.
type IncrementalPayload struct {
	FileName  string              `json:"fileName"`
	EventName string              `json:"eventName"`
	Rows      []map[string]string `json:"rows"`
}

// IncrementalResult resume la respuesta del servidor.
type IncrementalResult struct {
	Inserted  int `json:"inserted"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Skipped   int `json:"skipped"`
}

// SendIncremental envía filas nuevas o modificadas como JSON.
func SendIncremental(ctx context.Context, endpoint string, payload IncrementalPayload, timeout time.Duration, installationID string) (*IncrementalResult, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if installationID != "" {
		req.Header.Set("X-Installation-Id", installationID)
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-OK status code: %d. Response: %s", resp.StatusCode, string(respBody))
	}

	var result IncrementalResult
	_ = json.Unmarshal(respBody, &result)
	return &result, nil
}

// SendFile sends a file to the specified endpoint with its hash. When
// installationID is non-empty it is attached as the X-Installation-Id header
// (identificador de instalación de la Fase 1, no es autenticación).
func SendFile(ctx context.Context, filePath, endpoint, fileHash string, timeout time.Duration, installationID string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add file
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return fmt.Errorf("failed to create form file: %w", err)
	}
	if _, err = io.Copy(part, file); err != nil {
		return fmt.Errorf("failed to copy file to buffer: %w", err)
	}

	// Add hash field
	if err := writer.WriteField("hash", fileHash); err != nil {
		return err
	}

	writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if installationID != "" {
		req.Header.Set("X-Installation-Id", installationID)
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Leer el cuerpo de la respuesta para obtener más detalles del error, si es posible
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("received non-OK status code: %d. Response: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}
