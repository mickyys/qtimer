package racecheck

import "testing"

const sample = "1|Carrera Test\r\n" +
	";1|CAD 3G\r\n" +
	";SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD\r\n" +
	"M|Ana Pérez|qt00066 |66|CAD 3G\r\n" +
	"F|Luisa|QT00067|67|CAD 3G\r\n" +
	"F|Mal formada|QT00068\r\n" +
	";2|CAD 5K\r\n" +
	";SEXO|NOMBRE|CHIP|DORSAL|MODALIDAD\r\n" +
	"M|Sin chip||70|CAD 5K\r\n"

func TestParse(t *testing.T) {
	f, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if f.EventName != "Carrera Test" {
		t.Errorf("evento = %q", f.EventName)
	}
	if len(f.Rows) != 3 {
		t.Fatalf("filas = %d, esperado 3 (la mal formada se descarta)", len(f.Rows))
	}
	if f.Rows[0]["NOMBRE"] != "Ana Pérez" {
		t.Errorf("nombre = %q", f.Rows[0]["NOMBRE"])
	}
}

func TestKey(t *testing.T) {
	f, _ := Parse([]byte(sample))
	if k, ok := f.Rows[0].Key(); !ok || k != "QT00066|66" {
		t.Errorf("key = %q ok=%v", k, ok)
	}
	if _, ok := f.Rows[2].Key(); ok {
		t.Error("una fila sin CHIP no debe tener clave")
	}
}

func TestHashChangesWithContent(t *testing.T) {
	a := Row{"CHIP": "A", "DORSAL": "1", "TIEMPO": "10:00"}
	b := Row{"CHIP": "A", "DORSAL": "1", "TIEMPO": "10:00"}
	c := Row{"CHIP": "A", "DORSAL": "1", "TIEMPO": "10:01"}
	if a.Hash() != b.Hash() {
		t.Error("filas iguales deben tener el mismo hash")
	}
	if a.Hash() == c.Hash() {
		t.Error("filas distintas deben tener hash distinto")
	}
}

func TestParseLatin1(t *testing.T) {
	raw := []byte("1|Evento\n;SEXO|NOMBRE|CHIP|DORSAL\nM|Mu\xf1oz|C1|1\n")
	f, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if f.Rows[0]["NOMBRE"] != "Muñoz" {
		t.Errorf("nombre = %q", f.Rows[0]["NOMBRE"])
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse(nil); err == nil {
		t.Error("un archivo vacío debe dar error")
	}
}
