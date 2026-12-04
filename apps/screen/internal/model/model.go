package model

import "fmt"

// Runner es el modelo interno y estable de un corredor con llegada registrada.
type Runner struct {
	ID               string `json:"id"`
	Bib              int    `json:"bib"`
	Name             string `json:"name"`
	Modality         string `json:"modality"`
	ModalityShort    string `json:"modalityShort"`
	Category         string `json:"category"`
	CategoryLabel    string `json:"categoryLabel"`
	Sex              string `json:"sex"`
	Position         int    `json:"position"`
	CategoryPosition int    `json:"categoryPosition"`
	TimeMs           int64  `json:"timeMs"`
	Time             string `json:"time"`
	Pace             string `json:"pace"`
	Tie              bool   `json:"tie"`
}

// EventInfo describe el evento mostrado en pantalla.
type EventInfo struct {
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Date         string `json:"date"`
	ImageURL     string `json:"imageUrl"`
	ImageVersion string `json:"imageVersion"`
}

// EventSummary es un evento publicado de QuintaTimer para el selector de
// configuración.
type EventSummary struct {
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Date         string `json:"date"`
	ImageURL     string `json:"imageUrl"`
	RecordsCount int    `json:"recordsCount"`
}

// Snapshot es una lectura completa de una fuente de datos.
type Snapshot struct {
	Event   EventInfo `json:"event"`
	Runners []Runner  `json:"runners"`
}

// ModalityBoard es el Top N de una modalidad.
type ModalityBoard struct {
	Name  string   `json:"name"`
	Short string   `json:"short"`
	Total int      `json:"total"`
	Top   []Runner `json:"top"`
}

// Status describe la salud de la conexión con la fuente.
type Status struct {
	Online     bool   `json:"online"`
	Loaded     bool   `json:"loaded"`
	Waiting    bool   `json:"waiting"`
	LastUpdate string `json:"lastUpdate"`
	Error      string `json:"error"`
	Source     string `json:"source"`
}

// State es todo lo que necesita el frontend para dibujar la pantalla.
type State struct {
	Event      EventInfo       `json:"event"`
	Modalities []ModalityBoard `json:"modalities"`
	Recent     []Runner        `json:"recent"`
	Status     Status          `json:"status"`
	Version    int64           `json:"version"`
}

// LookupResult es la respuesta de la búsqueda por dorsal.
type LookupResult struct {
	Found   bool   `json:"found"`
	Runner  Runner `json:"runner"`
	Message string `json:"message"`
}

// FormatDuration formatea milisegundos como HH:MM:SS.
func FormatDuration(ms int64) string {
	s := ms / 1000
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s%3600)/60, s%60)
}
