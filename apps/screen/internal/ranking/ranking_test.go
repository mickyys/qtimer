package ranking

import (
	"testing"

	"quintatimer-screen/internal/model"
)

func r(id string, bib int, mod string, pos int, ms int64) model.Runner {
	short := mod
	return model.Runner{ID: id, Bib: bib, Modality: mod, ModalityShort: short, Position: pos, TimeMs: ms}
}

func TestRankGroupsAndOrdersModalities(t *testing.T) {
	in := []model.Runner{
		r("a", 1, "21K", 1, 5000), r("b", 2, "5K", 2, 2000), r("c", 3, "5K", 1, 1000),
		r("d", 4, "13K", 1, 3000), r("e", 5, "Open", 1, 100),
	}
	ordered, boards := Rank(in)
	var names []string
	for _, b := range boards {
		names = append(names, b.Name)
	}
	want := []string{"5K", "13K", "21K", "Open"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("orden de modalidades %v, quiero %v", names, want)
		}
	}
	for i, want := range []int{1, 2, 3, 4, 5} {
		if ordered[i].Bib != want {
			t.Fatalf("la lista debe conservar el orden de llegada: %+v", ordered)
		}
	}
	if boards[0].Top[0].Bib != 3 || boards[0].Top[1].Bib != 2 {
		t.Errorf("Top 5K incorrecto: %+v", boards[0].Top)
	}
}

func TestRankTopNAndTies(t *testing.T) {
	var in []model.Runner
	for i := 1; i <= 10; i++ {
		in = append(in, r(string(rune('a'+i)), i, "5K", i, int64(i*1000)))
	}
	in[3].TimeMs = in[2].TimeMs // empate entre posiciones 3 y 4
	_, boards := Rank(in)
	if len(boards[0].Top) != TopN || boards[0].Total != 10 {
		t.Fatalf("Top=%d Total=%d", len(boards[0].Top), boards[0].Total)
	}
	if !boards[0].Top[2].Tie || !boards[0].Top[3].Tie || boards[0].Top[0].Tie {
		t.Errorf("empates mal marcados: %+v", boards[0].Top)
	}
}

func TestRankFillsMissingPositionsByTime(t *testing.T) {
	in := []model.Runner{r("a", 1, "5K", 0, 3000), r("b", 2, "5K", 0, 1000), r("c", 3, "5K", 0, 2000)}
	ordered, _ := Rank(in)
	if ordered[0].Bib != 1 || ordered[0].Position != 3 || ordered[1].Bib != 2 || ordered[1].Position != 1 {
		t.Errorf("posiciones por tiempo: %+v", ordered)
	}
}

func TestRankEmpty(t *testing.T) {
	o, b := Rank(nil)
	if len(o) != 0 || len(b) != 0 {
		t.Error("esperaba vacío")
	}
}

func TestTrackerSeedThenArrivals(t *testing.T) {
	tr := NewTracker(nil, nil, false)
	base := []model.Runner{r("a", 1, "5K", 1, 1000), r("b", 2, "5K", 2, 2000)}
	if got := tr.Update(base); len(got) != 0 || len(tr.Recent()) != 0 {
		t.Fatalf("la primera lectura es línea base: %v %v", got, tr.Recent())
	}
	next := append(append([]model.Runner(nil), base...), r("c", 3, "5K", 3, 3000))
	got := tr.Update(next)
	if len(got) != 1 || got[0].ID != "c" {
		t.Fatalf("llegadas: %+v", got)
	}
	if again := tr.Update(next); len(again) != 0 {
		t.Error("no debe repetir llegadas")
	}

	batch := append(append([]model.Runner(nil), next...),
		r("d", 4, "5K", 4, 4000), r("e", 5, "5K", 5, 5000), r("f", 6, "5K", 6, 6000))
	got = tr.Update(batch)
	if len(got) != 3 || got[0].ID != "d" || got[2].ID != "f" {
		t.Fatalf("lote en orden de posición: %+v", got)
	}
	rec := tr.Recent()
	if len(rec) != RecentCount || rec[0].ID != "f" || rec[2].ID != "d" {
		t.Errorf("recientes (más nuevo primero): %+v", rec)
	}
}

func TestTrackerRestoreAnnouncesOnlyNew(t *testing.T) {
	seen := []string{"a", "b"}
	tr := NewTracker(seen, []model.Runner{r("b", 2, "5K", 2, 2000)}, true)
	got := tr.Update([]model.Runner{r("a", 1, "5K", 1, 1000), r("b", 2, "5K", 2, 2000), r("c", 3, "5K", 3, 3000)})
	if len(got) != 1 || got[0].ID != "c" {
		t.Errorf("tras restaurar: %+v", got)
	}
}

func TestTrackerDropsRemovedAndRefreshes(t *testing.T) {
	tr := NewTracker([]string{"a", "b"}, []model.Runner{r("a", 1, "5K", 1, 1000), r("b", 2, "5K", 2, 2000)}, true)
	tr.Update([]model.Runner{r("b", 2, "5K", 2, 1999)})
	rec := tr.Recent()
	if len(rec) != 1 || rec[0].ID != "b" || rec[0].TimeMs != 1999 {
		t.Errorf("recientes: %+v", rec)
	}
}

func TestMergeArrivalKeepsArrivalOrder(t *testing.T) {
	prev := []model.Runner{r("francisco", 1, "5K", 1, 6060000)}
	in := []model.Runner{r("vicente", 2, "5K", 1, 5400000), r("francisco", 1, "5K", 2, 6060000)}
	got := MergeArrival(prev, in)
	if len(got) != 2 || got[0].ID != "francisco" || got[1].ID != "vicente" {
		t.Fatalf("el nuevo debe quedar al final: %+v", got)
	}
	_, boards := Rank(got)
	if boards[0].Top[0].ID != "vicente" {
		t.Errorf("el Top 7 va por tiempo: %+v", boards[0].Top)
	}
	got = MergeArrival(got, []model.Runner{r("c", 3, "5K", 1, 1), r("b", 4, "5K", 2, 2)})
	if got[2].ID != "c" || got[3].ID != "b" {
		t.Errorf("lote en orden de aparición: %+v", got)
	}
	if again := MergeArrival(got, nil); len(again) != 4 {
		t.Errorf("nunca se elimina a nadie: %+v", again)
	}
}
