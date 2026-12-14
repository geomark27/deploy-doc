package cmd

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// stripANSI removes the color codes so widths can be measured.
func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\033' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// Every row of the box must have the same visible width, accents included.
func TestBoxAligned(t *testing.T) {
	out := stripANSI(box(clYellow, []string{"configuración", "días", "", "una línea bastante más larga"}))
	rows := strings.Split(out, "\n")
	if len(rows) != 6 {
		t.Fatalf("filas = %d, want 6:\n%s", len(rows), out)
	}
	want := utf8.RuneCountInString(rows[0])
	for _, r := range rows {
		if got := utf8.RuneCountInString(r); got != want {
			t.Errorf("fila de ancho %d, want %d: %q", got, want, r)
		}
	}
}

func TestSunsetSkip(t *testing.T) {
	cases := map[string]bool{
		"":             true,
		"draco":        true,
		"version":      true,
		"-v":           true,
		"help":         true,
		"-h":           true,
		"g -h":         true,
		"qa --help":    true,
		"g -i APP-1":   false,
		"qa":           false,
		"update":       false,
		"project ls":   false,
		"backlog scan": false,
		"init":         false,
		"no-existe":    false,
	}
	for line, want := range cases {
		if got := sunsetSkip(strings.Fields(line)); got != want {
			t.Errorf("sunsetSkip(%q) = %v, want %v", line, got, want)
		}
	}
}

func TestNoticeLines(t *testing.T) {
	args := []string{"g", "-i", "APP-1", "-b", "abc"}

	early := strings.Join(noticeLines(args, time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)), "\n")
	for _, want := range []string{"31/12/2026", "quedan 18 días", "draco g -i APP-1 -b abc"} {
		if !strings.Contains(early, want) {
			t.Errorf("aviso del 14/12 sin %q:\n%s", want, early)
		}
	}

	last := strings.Join(noticeLines(args, time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)), "\n")
	if !strings.Contains(last, "hoy es el último día") {
		t.Errorf("aviso del 31/12 sin «hoy es el último día»:\n%s", last)
	}

	expired := strings.Join(expiredLines(args), "\n")
	for _, want := range []string{"NO TIENE SOPORTE", "01/01/2027", "draco g -i APP-1 -b abc"} {
		if !strings.Contains(expired, want) {
			t.Errorf("aviso vencido sin %q:\n%s", want, expired)
		}
	}
}

func TestReadLineStopsAtNewline(t *testing.T) {
	r := strings.NewReader("s\r\nresto")
	if got := readLine(r); got != "s" {
		t.Errorf("readLine = %q, want %q", got, "s")
	}
	rest := make([]byte, 16)
	n, _ := r.Read(rest)
	if string(rest[:n]) != "resto" {
		t.Errorf("readLine consumió de más: quedó %q", rest[:n])
	}
}
