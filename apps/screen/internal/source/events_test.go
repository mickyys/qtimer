package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListEventsPaginatesFiltersAndSorts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/events" {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Query().Get("page") {
		case "1":
			_, _ = w.Write([]byte(`{"events":[
				{"name":"Evento  Viejo ","slug":"viejo","date":"2024-01-01T00:00:00Z","imageUrl":"https://x/v.jpg","status":"PUBLISHED","recordsCount":10},
				{"name":"Borrador","slug":"borrador","date":"2026-01-01T00:00:00Z","status":"DRAFT"}
			],"totalCount":3}`))
		case "2":
			_, _ = w.Write([]byte(`{"events":[
				{"name":"Evento Nuevo","slug":"nuevo","date":"2026-05-01T00:00:00Z","status":"PUBLISHED","recordsCount":20}
			],"totalCount":3}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	events, err := ListEvents(context.Background(), srv.Client(), srv.URL+"/api")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("esperaba 2 eventos publicados, obtuve %d: %+v", len(events), events)
	}
	if events[0].Slug != "nuevo" || events[0].RecordsCount != 20 {
		t.Errorf("orden o datos incorrectos: %+v", events[0])
	}
	if events[1].Name != "Evento Viejo" {
		t.Errorf("nombre sin normalizar: %q", events[1].Name)
	}
}

func TestListEventsRejectsBadBase(t *testing.T) {
	for _, base := range []string{"", "ftp://x", "no-url"} {
		if _, err := ListEvents(context.Background(), http.DefaultClient, base); err == nil {
			t.Errorf("base %q debía fallar", base)
		}
	}
}

func TestListEventsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	if _, err := ListEvents(context.Background(), srv.Client(), srv.URL); err == nil {
		t.Error("esperaba error HTTP")
	}
}
