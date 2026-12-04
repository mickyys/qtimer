package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"quintatimer-screen/internal/model"
)

const (
	eventsPageSize = 50
	eventsMaxPages = 40
)

var errNotFound = errors.New("recurso no encontrado")

// getJSON pide una URL y decodifica el JSON, con límite de tamaño.
func getJSON(ctx context.Context, client *http.Client, fullURL string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return fmt.Errorf("creando solicitud: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("consultando QuintaTimer: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("QuintaTimer respondió HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(out); err != nil {
		return fmt.Errorf("respuesta con formato inesperado: %w", err)
	}
	return nil
}

type apiEventList struct {
	Events     []apiEvent `json:"events"`
	TotalCount int        `json:"totalCount"`
}

// ListEvents devuelve los eventos publicados de QuintaTimer, del más reciente
// al más antiguo, siguiendo la paginación de la API.
func ListEvents(ctx context.Context, client *http.Client, apiBase string) ([]model.EventSummary, error) {
	base := strings.TrimRight(strings.TrimSpace(apiBase), "/")
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("la URL de la API no es válida")
	}

	var events []model.EventSummary
	received, total := 0, 0
	for page := 1; page <= eventsMaxPages; page++ {
		var res apiEventList
		path := fmt.Sprintf("/events?page=%d&limit=%d", page, eventsPageSize)
		if err := getJSON(ctx, client, base+path, &res); err != nil {
			if errors.Is(err, errNotFound) {
				return nil, errors.New("la API no expone la lista de eventos")
			}
			return nil, err
		}
		total = res.TotalCount
		received += len(res.Events)
		for _, ev := range res.Events {
			if ev.Slug == "" || (ev.Status != "" && ev.Status != "PUBLISHED") {
				continue
			}
			events = append(events, model.EventSummary{
				Name:         strings.Join(strings.Fields(ev.Name), " "),
				Slug:         ev.Slug,
				Date:         ev.Date,
				ImageURL:     ev.ImageURL,
				RecordsCount: ev.RecordsCount,
			})
		}
		if len(res.Events) == 0 || received >= total {
			break
		}
	}

	// Misma fecha u orden de la API: se conserva el orden recibido.
	sort.SliceStable(events, func(i, j int) bool { return events[i].Date > events[j].Date })
	return events, nil
}
