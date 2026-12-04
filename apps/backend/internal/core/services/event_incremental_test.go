package services

import (
	"backend/internal/core/domain"
	"backend/internal/core/ports"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// fakeRepo implementa solo lo necesario para la carga incremental.
type fakeRepo struct {
	ports.EventRepository
	events    []*domain.Event
	rows      map[string]domain.EventData
	order     []string
	refreshed int
}

func (f *fakeRepo) FindByFileName(name string) (*domain.Event, error) {
	for _, e := range f.events {
		if e.FileName == name {
			return e, nil
		}
	}
	return nil, nil
}

func (f *fakeRepo) FindByName(name string) (*domain.Event, error) {
	for _, e := range f.events {
		if e.Name == name {
			return e, nil
		}
	}
	return nil, nil
}

func (f *fakeRepo) Save(e *domain.Event) error {
	f.events = append(f.events, e)
	return nil
}

func (f *fakeRepo) UpsertEventData(id primitive.ObjectID, rows []domain.EventData) (*ports.UpsertResult, error) {
	if f.rows == nil {
		f.rows = map[string]domain.EventData{}
	}
	res := &ports.UpsertResult{}
	for _, r := range rows {
		key := r.Data["CHIP"].(string) + "|" + r.Data["DORSAL"].(string)
		old, ok := f.rows[key]
		switch {
		case !ok:
			f.rows[key] = r
			f.order = append(f.order, key)
			res.Inserted++
		case old.RowHash == r.RowHash:
			res.Unchanged++
		default:
			f.rows[key] = r
			res.Updated++
		}
	}
	return res, nil
}

func (f *fakeRepo) RefreshEventStats(primitive.ObjectID) error {
	f.refreshed++
	return nil
}

func TestUploadIncremental(t *testing.T) {
	t.Setenv("RACECHECK_EXTENSION", ".racecheck")
	repo := &fakeRepo{}
	svc := NewEventService(repo)

	req := &ports.IncrementalUploadRequest{
		FileName:  "carrera.racecheck",
		EventName: "Carrera Test",
		Rows: []map[string]string{
			{"CHIP": " qt1 ", "DORSAL": "1", "TIEMPO": "10:00"},
			{"CHIP": "QT2", "DORSAL": "2", "TIEMPO": ""},
			{"CHIP": "", "DORSAL": "3"},
			{"CHIP": "QT1", "DORSAL": "1", "TIEMPO": "10:00"},
		},
	}

	res, err := svc.UploadIncremental(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Inserted != 2 || res.Skipped != 1 || res.Updated != 0 {
		t.Fatalf("primer envío: %+v", res)
	}
	if len(repo.events) != 1 || repo.events[0].FileName != "carrera" {
		t.Fatalf("debe crear un evento con el nombre de archivo sin extensión: %+v", repo.events)
	}
	if repo.refreshed != 1 {
		t.Errorf("estadísticas recalculadas %d veces", repo.refreshed)
	}

	// Mismo contenido: sin cambios y sin recalcular estadísticas.
	res, _ = svc.UploadIncremental(req)
	if res.Inserted != 0 || res.Unchanged != 2 || repo.refreshed != 1 {
		t.Fatalf("reenvío idéntico: %+v refreshed=%d", res, repo.refreshed)
	}

	// Una fila existente cambia: se actualiza, no se duplica.
	req.Rows = []map[string]string{{"CHIP": "QT2", "DORSAL": "2", "TIEMPO": "12:00"}}
	res, _ = svc.UploadIncremental(req)
	if res.Updated != 1 || res.Inserted != 0 || len(repo.rows) != 2 {
		t.Fatalf("actualización: %+v filas=%d", res, len(repo.rows))
	}
	if len(repo.events) != 1 {
		t.Errorf("no debe crear eventos duplicados: %d", len(repo.events))
	}
}

func TestUploadIncrementalValidation(t *testing.T) {
	t.Setenv("RACECHECK_EXTENSION", ".racecheck")
	svc := NewEventService(&fakeRepo{})

	if _, err := svc.UploadIncremental(&ports.IncrementalUploadRequest{FileName: "a.txt", EventName: "X"}); err != ErrInvalidFileExtension {
		t.Errorf("extensión inválida: %v", err)
	}
	if _, err := svc.UploadIncremental(&ports.IncrementalUploadRequest{FileName: "a.racecheck"}); err == nil {
		t.Error("sin eventName debe fallar")
	}
}

func TestRowContentHashIsOrderIndependent(t *testing.T) {
	a := rowContentHash(map[string]string{"A": "1", "B": "2"})
	b := rowContentHash(map[string]string{"B": "2", "A": "1"})
	if a != b {
		t.Error("el hash no debe depender del orden de las claves")
	}
}
