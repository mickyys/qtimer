package ranking

import "quintatimer-screen/internal/model"

// RecentCount es la cantidad de "últimos en meta" que se muestran.
const RecentCount = 3

// Tracker detecta corredores nuevos entre lecturas. La API no entrega la hora
// de llegada, así que el orden de llegada es el orden de aparición.
type Tracker struct {
	seen   map[string]struct{}
	recent []model.Runner // más antiguo primero
	seeded bool
}

// NewTracker restaura el estado persistido. Si seeded es falso, la primera
// lectura se toma como línea base y no se anuncian llegadas.
func NewTracker(seen []string, recent []model.Runner, seeded bool) *Tracker {
	t := &Tracker{seen: make(map[string]struct{}, len(seen)), seeded: seeded}
	for _, id := range seen {
		t.seen[id] = struct{}{}
	}
	if len(recent) > RecentCount {
		recent = recent[len(recent)-RecentCount:]
	}
	t.recent = append([]model.Runner(nil), recent...)
	return t
}

// Update recibe los corredores en orden de llegada (salida de Rank) y devuelve
// las llegadas nuevas en ese mismo orden.
func (t *Tracker) Update(ordered []model.Runner) []model.Runner {
	byID := make(map[string]model.Runner, len(ordered))
	var fresh []model.Runner
	for _, r := range ordered {
		byID[r.ID] = r
		if _, ok := t.seen[r.ID]; !ok {
			fresh = append(fresh, r)
		}
	}

	kept := t.recent[:0]
	for _, r := range t.recent {
		if cur, ok := byID[r.ID]; ok {
			kept = append(kept, cur)
		}
	}
	t.recent = kept

	for _, r := range fresh {
		t.seen[r.ID] = struct{}{}
	}
	if !t.seeded {
		t.seeded = true
		return nil
	}
	t.recent = append(t.recent, fresh...)
	if len(t.recent) > RecentCount {
		t.recent = t.recent[len(t.recent)-RecentCount:]
	}
	return fresh
}

// Recent devuelve los últimos en meta, el más reciente primero.
func (t *Tracker) Recent() []model.Runner {
	out := make([]model.Runner, len(t.recent))
	for i, r := range t.recent {
		out[len(t.recent)-1-i] = r
	}
	return out
}

// Seen devuelve los identificadores ya vistos (para persistir).
func (t *Tracker) Seen() []string {
	out := make([]string, 0, len(t.seen))
	for id := range t.seen {
		out = append(out, id)
	}
	return out
}

func (t *Tracker) Seeded() bool { return t.seeded }

// RecentOldestFirst devuelve la lista para persistir.
func (t *Tracker) RecentOldestFirst() []model.Runner {
	return append([]model.Runner(nil), t.recent...)
}
