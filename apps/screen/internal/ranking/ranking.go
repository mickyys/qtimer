package ranking

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"quintatimer-screen/internal/model"
)

const TopN = 7

var leadingNumber = regexp.MustCompile(`^(\d+(?:[.,]\d+)?)`)

// modalityKey ordena modalidades por distancia ("5K" < "13K" < "21K").
func modalityKey(name string) (float64, bool) {
	m := leadingNumber.FindString(strings.TrimSpace(name))
	if m == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(m, ",", "."), 64)
	return f, err == nil
}

func modalityLess(a, b string) bool {
	fa, oka := modalityKey(a)
	fb, okb := modalityKey(b)
	switch {
	case oka && okb && fa != fb:
		return fa < fb
	case oka != okb:
		return oka
	default:
		return a < b
	}
}

// Rank calcula posiciones, empates y el Top N de cada modalidad. La lista
// devuelta conserva el orden de entrada (orden de llegada); solo los tableros
// se ordenan por posición y tiempo. Se respeta POSICION de la fuente cuando
// existe y las faltantes se completan por tiempo.
func Rank(runners []model.Runner) ([]model.Runner, []model.ModalityBoard) {
	out := append([]model.Runner(nil), runners...)
	groups := map[string][]int{}
	for i, r := range out {
		groups[r.Modality] = append(groups[r.Modality], i)
	}
	names := make([]string, 0, len(groups))
	for n := range groups {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return modalityLess(names[i], names[j]) })

	boards := make([]model.ModalityBoard, 0, len(names))
	for _, name := range names {
		idx := groups[name]
		g := make([]model.Runner, len(idx))
		for k, i := range idx {
			g[k] = out[i]
		}
		fillPositions(g)
		order := make([]int, len(g))
		for k := range order {
			order[k] = k
		}
		sort.SliceStable(order, func(a, b int) bool {
			x, y := g[order[a]], g[order[b]]
			if x.Position != y.Position {
				return x.Position < y.Position
			}
			if x.TimeMs != y.TimeMs {
				return x.TimeMs < y.TimeMs
			}
			return x.Bib < y.Bib
		})
		for n, k := range order {
			g[k].Tie = (n > 0 && g[k].TimeMs == g[order[n-1]].TimeMs) || (n+1 < len(order) && g[k].TimeMs == g[order[n+1]].TimeMs)
		}
		for k, i := range idx {
			out[i] = g[k]
		}
		top := make([]model.Runner, 0, TopN)
		for _, k := range order {
			if len(top) == TopN {
				break
			}
			top = append(top, g[k])
		}
		boards = append(boards, model.ModalityBoard{
			Name:  name,
			Short: g[0].ModalityShort,
			Total: len(g),
			Top:   top,
		})
	}
	return out, boards
}

// MergeArrival fusiona la lectura nueva con los corredores ya vistos
// conservando el orden de llegada: un ID conocido actualiza sus datos en su
// sitio, uno nuevo se agrega al final (en el orden en que aparece) y nunca se
// elimina a nadie.
func MergeArrival(prev, incoming []model.Runner) []model.Runner {
	out := make([]model.Runner, 0, len(prev)+len(incoming))
	index := make(map[string]int, len(prev)+len(incoming))
	for _, r := range prev {
		if _, ok := index[r.ID]; ok {
			continue
		}
		index[r.ID] = len(out)
		out = append(out, r)
	}
	for _, r := range incoming {
		if i, ok := index[r.ID]; ok {
			out[i] = r
			continue
		}
		index[r.ID] = len(out)
		out = append(out, r)
	}
	return out
}

// fillPositions asigna posición por tiempo a quienes la tengan en cero.
func fillPositions(g []model.Runner) {
	for i := range g {
		if g[i].Position > 0 {
			continue
		}
		pos := 1
		for j := range g {
			if g[j].TimeMs < g[i].TimeMs {
				pos++
			}
		}
		g[i].Position = pos
	}
}
