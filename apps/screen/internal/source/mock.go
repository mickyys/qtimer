package source

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"quintatimer-screen/internal/model"
)

//go:embed testdata/participants.json
var mockParticipants []byte

// Mock reproduce una carrera completa, entregando un corredor nuevo cada
// `step`. Sirve para ensayar la pantalla sin depender de la fuente real.
type Mock struct {
	step  time.Duration
	start time.Time
	now   func() time.Time

	once    sync.Once
	runners []model.Runner
	initErr error
}

const mockInitial = 6

func NewMock(step time.Duration) *Mock {
	return &Mock{step: step, start: time.Now(), now: time.Now}
}

func (m *Mock) Name() string { return "Simulación" }

func (m *Mock) load() {
	var res apiParticipants
	if err := json.Unmarshal(mockParticipants, &res); err != nil {
		m.initErr = fmt.Errorf("fixture de simulación inválido: %w", err)
		return
	}
	rows := make([]Row, 0, len(res.Participants))
	for _, p := range res.Participants {
		rows = append(rows, Row{ID: p.ID, Data: p.Data})
	}
	runners, _ := RowsToRunners(rows)
	sort.SliceStable(runners, func(i, j int) bool { return runners[i].TimeMs < runners[j].TimeMs })
	m.runners = runners
}

func (m *Mock) Fetch(ctx context.Context) (*model.Snapshot, error) {
	m.once.Do(m.load)
	if m.initErr != nil {
		return nil, m.initErr
	}
	k := mockInitial + int(m.now().Sub(m.start)/m.step)
	if k > len(m.runners) {
		k = len(m.runners)
	}
	out := make([]model.Runner, k)
	copy(out, m.runners[:k])
	return &model.Snapshot{
		Event:   model.EventInfo{Name: "Trail Chena 2026 Naturaleza y Patrimonio", Date: "2026-11-21T00:00:00Z"},
		Runners: out,
	}, nil
}
