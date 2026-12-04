package source

import (
	"bufio"
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ParseRaceCheck lee el formato .racecheck: texto delimitado por "|".
//
//	1|Nombre del evento
//	;1|CAD 3G                          <- inicio de sección (modalidad)
//	;SEXO|NOMBRE|CHIP|DORSAL|...       <- cabecera (puede repetirse)
//	M|Ana Pérez|QT00066|66|CAD 3G|...  <- una fila por corredor
//
// Devuelve las filas y el nombre del evento de la primera línea.
func ParseRaceCheck(raw []byte) ([]Row, string, error) {
	sc := bufio.NewScanner(bytes.NewReader(toUTF8(raw)))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)

	var (
		rows   []Row
		event  string
		header []string
		first  = true
	)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if first {
			first = false
			if id, name, ok := strings.Cut(line, "|"); ok && !strings.HasPrefix(line, ";") {
				if _, err := strconv.Atoi(strings.TrimSpace(id)); err == nil {
					event = strings.Join(strings.Fields(name), " ")
					continue
				}
			}
		}
		if strings.HasPrefix(line, ";") {
			fields := strings.Split(strings.TrimPrefix(line, ";"), "|")
			if _, err := strconv.Atoi(strings.TrimSpace(fields[0])); err == nil {
				continue // marcador de sección
			}
			header = fields
			for i := range header {
				header[i] = strings.TrimSpace(header[i])
			}
			continue
		}
		if header == nil {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) != len(header) {
			continue // igual que el backend: filas mal formadas se descartan
		}
		data := make(map[string]any, len(header))
		for i, h := range header {
			data[h] = fields[i]
		}
		rows = append(rows, Row{Data: data})
	}
	if err := sc.Err(); err != nil {
		return nil, "", err
	}
	return rows, event, nil
}

// toUTF8 devuelve el texto en UTF-8; si los bytes no lo son, se asume
// Windows-1252/Latin-1, habitual en archivos generados en Windows.
func toUTF8(raw []byte) []byte {
	if utf8.Valid(raw) {
		return raw
	}
	var b strings.Builder
	b.Grow(len(raw) * 2)
	for _, c := range raw {
		b.WriteRune(rune(c))
	}
	return []byte(b.String())
}
