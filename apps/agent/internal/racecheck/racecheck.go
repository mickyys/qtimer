// Package racecheck interpreta el formato .racecheck con las mismas reglas que
// el backend: primera línea "id|Evento", secciones ";N|Modalidad", cabecera
// ";SEXO|..." y una fila por corredor; las filas con distinto número de
// columnas se descartan.
package racecheck

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"unicode/utf8"
)

// Row es una fila de participante: nombre de columna → valor (sin espacios sobrantes).
type Row map[string]string

// File es el contenido interpretado de un .racecheck.
type File struct {
	EventName string
	Rows      []Row
}

// Parse lee un .racecheck completo.
func Parse(raw []byte) (*File, error) {
	sc := bufio.NewScanner(bytes.NewReader(toUTF8(raw)))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)

	out := &File{}
	if !sc.Scan() {
		if err := sc.Err(); err != nil {
			return nil, err
		}
		return nil, errors.New("el archivo está vacío")
	}
	name := strings.TrimRight(sc.Text(), "\r")
	if idx := strings.Index(name, "|"); idx != -1 {
		name = name[idx+1:]
	}
	out.EventName = strings.TrimSpace(name)
	if out.EventName == "" {
		return nil, errors.New("el nombre del evento en la cabecera está vacío")
	}

	var headers []string
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")

		if strings.HasPrefix(line, ";") && strings.Contains(line, "|") && !strings.HasPrefix(line, ";SEXO") {
			headers = nil // inicio de una nueva sección (modalidad)
			continue
		}
		if strings.HasPrefix(line, ";SEXO|") {
			headers = strings.Split(strings.TrimPrefix(line, ";"), "|")
			for i := range headers {
				headers[i] = strings.TrimSpace(headers[i])
			}
			continue
		}
		if len(headers) == 0 {
			continue
		}

		values := strings.Split(line, "|")
		if len(values) != len(headers) {
			continue
		}
		row := make(Row, len(headers))
		for i, h := range headers {
			row[h] = strings.TrimSpace(values[i])
		}
		out.Rows = append(out.Rows, row)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Key devuelve la identidad de la fila (CHIP|DORSAL) y false si le falta alguno.
func (r Row) Key() (string, bool) {
	chip := strings.ToUpper(strings.TrimSpace(r["CHIP"]))
	dorsal := strings.TrimSpace(r["DORSAL"])
	if chip == "" || dorsal == "" {
		return "", false
	}
	return chip + "|" + dorsal, true
}

// Hash devuelve un hash corto y estable del contenido de la fila.
func (r Row) Hash() string {
	keys := make([]string, 0, len(r))
	for k := range r {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
		h.Write([]byte(r[k]))
		h.Write([]byte{1})
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// toUTF8 devuelve el texto en UTF-8; si los bytes no lo son se asume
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
