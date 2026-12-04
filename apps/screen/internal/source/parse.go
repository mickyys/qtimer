package source

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"quintatimer-screen/internal/model"
)

// DataSource es la interfaz común de las fuentes. Fetch devuelve nil, nil
// cuando la fuente no cambió desde la última lectura.
type DataSource interface {
	Name() string
	Fetch(ctx context.Context) (*model.Snapshot, error)
}

// Row es un participante crudo: id de la fuente (informativo) más campos.
type Row struct {
	ID   string
	Data map[string]any
}

var aliases = map[string][]string{
	"bib":      {"DORSAL", "NUMERO", "NÚMERO", "BIB"},
	"name":     {"NOMBRE", "NAME"},
	"modality": {"MODALIDAD", "DISTANCIA"},
	"category": {"CATEGORIA", "CATEGORÍA"},
	"sex":      {"SEXO", "GENERO", "GÉNERO"},
	"position": {"POSICION", "POSICIÓN", "POS", "POS."},
	"catpos":   {"POS.CAT.", "POS.CAT", "POSCAT"},
	"time":     {"TIEMPO", "TIME", "TIEMPO OFICIAL"},
	"pace":     {"RITMO", "PACE"},
}

// ParseStats resume lo ocurrido al convertir filas crudas.
type ParseStats struct {
	Skipped    int
	Duplicates int
}

// RowsToRunners convierte filas crudas al modelo interno, validando y
// descartando registros inutilizables en vez de romper la vista.
func RowsToRunners(rows []Row) ([]model.Runner, ParseStats) {
	var stats ParseStats
	out := make([]model.Runner, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for _, row := range rows {
		get := lookup(row.Data)
		bib := toInt(get("bib"))
		ms := ParseClock(toString(get("time")))
		if bib <= 0 || ms <= 0 {
			stats.Skipped++
			continue
		}
		modality := strings.Join(strings.Fields(toString(get("modality"))), " ")
		if modality == "" {
			modality = "General"
		}
		key := modality + "#" + strconv.Itoa(bib)
		if seen[key] {
			stats.Duplicates++
			continue
		}
		seen[key] = true
		name := CleanName(toString(get("name")))
		if name == "" {
			name = "Sin nombre"
		}
		category := strings.Join(strings.Fields(toString(get("category"))), " ")
		// La identidad es modalidad+dorsal y no el id de la fuente: el backend
		// borra y reinserta todos los participantes en cada subida, así que
		// sus ids cambian aunque el corredor sea el mismo.
		id := key
		out = append(out, model.Runner{
			ID:               id,
			Bib:              bib,
			Name:             name,
			Modality:         modality,
			ModalityShort:    ModalityShort(modality),
			Category:         category,
			CategoryLabel:    CategoryLabel(modality, category),
			Sex:              strings.ToUpper(strings.TrimSpace(toString(get("sex")))),
			Position:         toInt(get("position")),
			CategoryPosition: toInt(get("catpos")),
			TimeMs:           ms,
			Time:             model.FormatDuration(ms),
			Pace:             paceValue(toString(get("pace"))),
		})
	}
	return out, stats
}

func lookup(data map[string]any) func(field string) any {
	norm := make(map[string]any, len(data))
	for k, v := range data {
		norm[strings.ToUpper(strings.TrimSpace(k))] = v
	}
	return func(field string) any {
		for _, a := range aliases[field] {
			if v, ok := norm[a]; ok {
				return v
			}
		}
		return nil
	}
}

func toString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(t)
	case float64:
		if t == math.Trunc(t) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		return strings.TrimSpace(fmt.Sprint(t))
	}
}

func toInt(v any) int {
	s := toString(v)
	n, err := strconv.Atoi(s)
	if err != nil {
		f, ferr := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
		if ferr != nil {
			return 0
		}
		return int(f)
	}
	return n
}

func paceValue(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	if ParseClock(f[0]) <= 0 {
		return ""
	}
	return f[0]
}

// ParseClock convierte "HH:MM:SS", "MM:SS" o con fracciones a milisegundos.
// Devuelve 0 si el valor es inválido o no positivo.
func ParseClock(s string) int64 {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0
	}
	var total float64
	for _, p := range parts {
		n, err := strconv.ParseFloat(p, 64)
		if err != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
			return 0
		}
		total = total*60 + n
	}
	return int64(math.Round(total * 1000))
}
