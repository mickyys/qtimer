package source

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"quintatimer-screen/internal/model"
)

const (
	maxBody         = 20 << 20
	pageSize        = 1000
	maxPages        = 50
	eventRefreshTTL = 10 * time.Minute
	userAgent       = "QuintaTimer-Screen/1.0"
)

// QuintaTimer lee resultados de la API pública de quintatimer.cl.
type QuintaTimer struct {
	base   string
	slug   string
	client *http.Client

	mu        sync.Mutex
	event     model.EventInfo
	eventAt   time.Time
	lastHash  string
	lastCount int
}

func NewQuintaTimer(base, slug string, client *http.Client) *QuintaTimer {
	return &QuintaTimer{base: strings.TrimRight(base, "/"), slug: slug, client: client}
}

func (q *QuintaTimer) Name() string { return "QuintaTimer.cl" }

type apiEvent struct {
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Date         string `json:"date"`
	ImageURL     string `json:"imageUrl"`
	Status       string `json:"status"`
	RecordsCount int    `json:"recordsCount"`
}

type apiParticipants struct {
	Participants []struct {
		ID   string         `json:"id"`
		Data map[string]any `json:"data"`
	} `json:"participants"`
	TotalCount int `json:"totalCount"`
}

func (q *QuintaTimer) get(ctx context.Context, path string, out any) error {
	err := getJSON(ctx, q.client, q.base+path, out)
	if errors.Is(err, errNotFound) {
		return fmt.Errorf("evento %q no encontrado en QuintaTimer", q.slug)
	}
	return err
}

func (q *QuintaTimer) refreshEvent(ctx context.Context) error {
	var ev apiEvent
	if err := q.get(ctx, "/events/"+url.PathEscape(q.slug), &ev); err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(ev.ImageURL))
	q.event = model.EventInfo{
		Name:         strings.Join(strings.Fields(ev.Name), " "),
		Slug:         q.slug,
		Date:         ev.Date,
		ImageURL:     ev.ImageURL,
		ImageVersion: hex.EncodeToString(sum[:4]),
	}
	q.eventAt = time.Now()
	return nil
}

func (q *QuintaTimer) Fetch(ctx context.Context) (*model.Snapshot, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.event.Name == "" || time.Since(q.eventAt) > eventRefreshTTL {
		if err := q.refreshEvent(ctx); err != nil && q.event.Name == "" {
			return nil, err
		}
	}

	var rows []Row
	total := 0
	for page := 1; page <= maxPages; page++ {
		var res apiParticipants
		path := fmt.Sprintf("/events/%s/participants?page=%d&limit=%d", url.PathEscape(q.slug), page, pageSize)
		if err := q.get(ctx, path, &res); err != nil {
			return nil, err
		}
		total = res.TotalCount
		for _, p := range res.Participants {
			rows = append(rows, Row{ID: p.ID, Data: p.Data})
		}
		if len(res.Participants) == 0 || len(rows) >= total {
			break
		}
	}
	if total > 0 && len(rows) == 0 {
		return nil, fmt.Errorf("QuintaTimer informa %d participantes pero no entregó datos", total)
	}

	runners, _ := RowsToRunners(rows)
	return &model.Snapshot{Event: q.event, Runners: runners}, nil
}
