package services

import (
	"backend/internal/core/domain"
	"backend/internal/core/ports"
	"backend/internal/utils"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// rowContentHash calcula un hash estable del contenido de una fila (claves ordenadas).
func rowContentHash(row map[string]string) string {
	keys := make([]string, 0, len(row))
	for k := range row {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
		h.Write([]byte(row[k]))
		h.Write([]byte{1})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// UploadIncremental inserta o actualiza solo las filas recibidas. La identidad de
// una fila es CHIP+DORSAL dentro del evento; no se borran los datos existentes.
func (s *eventService) UploadIncremental(req *ports.IncrementalUploadRequest) (*ports.IncrementalUploadResult, error) {
	ext := filepath.Ext(req.FileName)
	if req.FileName == "" || ext != os.Getenv("RACECHECK_EXTENSION") {
		return nil, ErrInvalidFileExtension
	}
	fileNameWithoutExt := strings.TrimSuffix(req.FileName, ext)

	eventName := strings.TrimSpace(req.EventName)
	if eventName == "" {
		return nil, fmt.Errorf("%w: eventName is required", ErrInvalidIncremental)
	}

	// Resolver el evento igual que la carga completa: por nombre de archivo, luego por nombre.
	event, err := s.eventRepository.FindByFileName(fileNameWithoutExt)
	if err != nil {
		return nil, fmt.Errorf("could not check for existing event by filename: %w", err)
	}
	if event == nil {
		event, err = s.eventRepository.FindByName(eventName)
		if err != nil {
			return nil, fmt.Errorf("could not check for existing event: %w", err)
		}
	}
	if event == nil {
		slug := utils.GenerateSlug(eventName)
		if slug == "" {
			return nil, fmt.Errorf("%w: event name must contain at least one valid character", ErrInvalidIncremental)
		}
		event = &domain.Event{
			ID:            primitive.NewObjectID(),
			Name:          eventName,
			Slug:          slug,
			FileName:      fileNameWithoutExt,
			FileExtension: ext,
			Date:          time.Now(),
			Status:        "PUBLISHED",
		}
		if err := s.eventRepository.Save(event); err != nil {
			return nil, fmt.Errorf("could not save new event: %w", err)
		}
	}

	// Normalizar filas y descartar las que no tengan CHIP o DORSAL. Si una clave
	// llega repetida en el mismo envío, se conserva la última.
	byKey := make(map[string]int)
	rows := make([]domain.EventData, 0, len(req.Rows))
	skipped := 0
	for _, raw := range req.Rows {
		clean := make(map[string]string, len(raw))
		for k, v := range raw {
			clean[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
		chip := strings.ToUpper(clean["CHIP"])
		dorsal := clean["DORSAL"]
		if chip == "" || dorsal == "" {
			skipped++
			continue
		}
		clean["CHIP"] = chip
		clean["DORSAL"] = dorsal

		item := domain.EventData{
			EventID: event.ID,
			Data:    validateAndConvertData(clean),
			RowHash: rowContentHash(clean),
		}
		key := chip + "|" + dorsal
		if i, ok := byKey[key]; ok {
			rows[i] = item
			continue
		}
		byKey[key] = len(rows)
		rows = append(rows, item)
	}

	result := &ports.IncrementalUploadResult{EventID: event.ID.Hex(), Skipped: skipped}
	if len(rows) == 0 {
		result.Message = "No hay filas con CHIP y DORSAL para procesar."
		return result, nil
	}

	up, err := s.eventRepository.UpsertEventData(event.ID, rows)
	if up != nil {
		result.Inserted, result.Updated, result.Unchanged = up.Inserted, up.Updated, up.Unchanged
	}
	if err != nil {
		return result, fmt.Errorf("could not save event data: %w", err)
	}

	if result.Inserted > 0 || result.Updated > 0 {
		if err := s.eventRepository.RefreshEventStats(event.ID); err != nil {
			return result, fmt.Errorf("could not update event stats: %w", err)
		}
	}

	result.Message = fmt.Sprintf("Carga incremental: %d nuevos, %d actualizados, %d sin cambios, %d omitidos.",
		result.Inserted, result.Updated, result.Unchanged, result.Skipped)
	return result, nil
}
