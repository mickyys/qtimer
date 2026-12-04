package source

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	rangeRe = regexp.MustCompile(`^(\d+) a (\d+)$`)
	plusRe  = regexp.MustCompile(`^(\d+) y m[aá]s$`)
)

var lowerParticles = map[string]bool{"de": true, "del": true, "la": true, "las": true, "los": true, "y": true, "e": true}

// CleanName colapsa espacios y, si el nombre viene todo en mayúsculas o todo
// en minúsculas, lo convierte a formato título.
func CleanName(s string) string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	hasLower, hasUpper := false, false
	for _, r := range s {
		hasLower = hasLower || unicode.IsLower(r)
		hasUpper = hasUpper || unicode.IsUpper(r)
	}
	if hasLower && hasUpper {
		return strings.Join(words, " ")
	}
	for i, w := range words {
		lw := strings.ToLower(w)
		if i > 0 && lowerParticles[lw] {
			words[i] = lw
			continue
		}
		words[i] = capitalizeParts(lw)
	}
	return strings.Join(words, " ")
}

func capitalizeParts(w string) string {
	rs := []rune(w)
	up := true
	for i, r := range rs {
		if up && unicode.IsLetter(r) {
			rs[i] = unicode.ToUpper(r)
			up = false
		}
		if r == '-' || r == '\'' || r == '’' {
			up = true
		}
	}
	return string(rs)
}

// ModalityShort devuelve la distancia ("13K Trail Chena" -> "13K"); si la
// modalidad no empieza con número ("CAD 3G"), devuelve el nombre completo.
func ModalityShort(modality string) string {
	f := strings.Fields(modality)
	if len(f) == 0 {
		return ""
	}
	if f[0][0] >= '0' && f[0][0] <= '9' {
		return f[0]
	}
	return strings.Join(f, " ")
}

// CategoryLabel acorta "13K Trail Chena 18 a 29  Masculino" a "18–29 M".
func CategoryLabel(modality, category string) string {
	c := strings.Join(strings.Fields(category), " ")
	m := strings.Join(strings.Fields(modality), " ")
	if m != "" && strings.HasPrefix(strings.ToLower(c), strings.ToLower(m)) {
		c = strings.TrimSpace(c[len(m):])
	}
	if c == "" {
		return "General"
	}
	words := strings.Fields(c)
	sex := ""
	switch strings.ToLower(words[len(words)-1]) {
	case "masculino":
		sex = "M"
	case "femenino":
		sex = "F"
	}
	if sex != "" {
		words = words[:len(words)-1]
	}
	rest := strings.Join(words, " ")
	switch {
	case rangeRe.MatchString(rest):
		rest = rangeRe.ReplaceAllString(rest, "$1–$2")
	case plusRe.MatchString(strings.ToLower(rest)):
		rest = plusRe.ReplaceAllString(strings.ToLower(rest), "$1+")
	}
	return strings.TrimSpace(rest + " " + sex)
}
