package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/geomark27/deploy-doc/internal/sunset"
)

// End-of-support notices. gtt is replaced by DRACO: until 31/12/2026 every
// command ends with a yellow notice; from 01/01/2027 every command starts with
// a red one and, once a day, asks for confirmation before running. Notices go
// to stderr and only to a terminal, so they never leak into redirected output,
// pipes or CI, and a script is never left waiting on a question.

// sunsetSkip lists what never shows the notices: the version string, help
// screens and `gtt draco` itself (which is the notice in full).
func sunsetSkip(args []string) bool {
	if len(args) == 0 {
		return true // the general help carries its own notice
	}
	switch args[0] {
	case "draco", "version", "--version", "-v":
		return true
	}
	return isHelpArg(args[0]) || wantsHelp(args[1:])
}

// SunsetGate runs before the command. After the end of support it shows the
// red notice and, once a day, asks whether to continue; it returns false when
// the user declines and the command must not run. Before the end date it does
// nothing.
func SunsetGate(args []string) bool {
	now := time.Now()
	if sunsetSkip(args) || !sunset.Expired(now) || !stderrIsTerminal() {
		return true
	}

	fmt.Fprint(os.Stderr, box(clRed, expiredLines(args))+"\n")

	// update stays reachable without the question: it is how a user gets a
	// gtt fix, if one were ever published, and it points to DRACO itself.
	if args[0] == "update" || !stdinIsTerminal() || !sunset.NeedsConfirmation(now) {
		return true
	}

	fmt.Fprint(os.Stderr, clBold+"¿Continuar con gtt de todas formas? [s/N]: "+clReset)
	answer := strings.ToLower(strings.TrimSpace(readLine(os.Stdin)))
	if answer == "s" || answer == "si" || answer == "sí" {
		sunset.MarkConfirmed(now)
		fmt.Fprintln(os.Stderr, clYellow+"De acuerdo. No volveré a preguntar hasta mañana."+clReset)
		fmt.Fprintln(os.Stderr)
		return true
	}

	fmt.Fprintln(os.Stderr)
	if _, err := exec.LookPath("draco"); err == nil {
		next := "draco init"
		if eq := knownEquivalent(args); eq != "" {
			next = eq
		}
		fmt.Fprintln(os.Stderr, "DRACO ya está instalado. Ejecuta: "+clCyan+next+clReset)
	} else {
		printInstallSteps(os.Stderr)
	}
	return false
}

// PrintSunsetNotice runs after the command: the yellow notice before the end
// of support, a one-line red reminder after it.
func PrintSunsetNotice(args []string) {
	now := time.Now()
	if sunsetSkip(args) || !stderrIsTerminal() {
		return
	}
	if sunset.Expired(now) {
		line := "gtt no tiene soporte. Pásate a DRACO: gtt draco"
		if eq := knownEquivalent(args); eq != "" {
			line = "gtt no tiene soporte. Este comando en DRACO: " + eq
		}
		fmt.Fprint(os.Stderr, "\n"+clr(clRed+clBold, line)+"\n")
		return
	}
	fmt.Fprint(os.Stderr, "\n"+box(clYellow, noticeLines(args, now))+"\n")
}

// noticeLines is the content of the yellow notice shown until 31/12/2026.
func noticeLines(args []string, now time.Time) []string {
	days := sunset.DaysLeft(now)
	left := fmt.Sprintf("quedan %d días", days)
	if days == 1 {
		left = "hoy es el último día"
	}
	lines := []string{
		fmt.Sprintf("AVISO: gtt deja de tener soporte el %s (%s).", sunset.LastDayLabel, left),
		"Su reemplazo es DRACO: mismos comandos y mismos flags, y `draco init`",
		"importa tu configuración de gtt sin volver a escribirla.",
		"",
	}
	return append(lines, dracoTail(args)...)
}

// expiredLines is the content of the red notice shown from 01/01/2027.
func expiredLines(args []string) []string {
	lines := []string{
		fmt.Sprintf("gtt NO TIENE SOPORTE desde el %s.", sunset.EndLabel),
		"No recibirá más versiones: ni correcciones, ni parches de seguridad, ni",
		"ajustes a cambios de Atlassian. Su reemplazo es DRACO, con los mismos",
		"comandos; `draco init` importa tu configuración de gtt.",
		"",
	}
	return append(lines, dracoTail(args)...)
}

// dracoTail is the actionable tail of both notices: what to type in DRACO, or how
// to get it.
func dracoTail(args []string) []string {
	var lines []string
	if eq := knownEquivalent(args); eq != "" {
		lines = append(lines, "Este comando en DRACO:  "+eq)
	}
	if path, err := exec.LookPath("draco"); err == nil {
		lines = append(lines, "DRACO ya está instalado en tu equipo ("+path+"): úsalo.")
	} else {
		lines = append(lines, "Cómo instalarlo:        gtt draco")
	}
	return lines
}

// knownEquivalent is sunset.Equivalent limited to real gtt commands: a typo
// gets no "draco <typo>" suggestion.
func knownEquivalent(args []string) string {
	if len(args) == 0 {
		return ""
	}
	if _, ok := commands[args[0]]; !ok {
		return ""
	}
	return sunset.Equivalent(args)
}

// box frames lines in a single-line border of the given color. Width is
// counted in runes so accented text stays aligned.
func box(color string, lines []string) string {
	width := 0
	for _, l := range lines {
		if n := utf8.RuneCountInString(l); n > width {
			width = n
		}
	}
	var b strings.Builder
	bar := strings.Repeat("─", width+2)
	b.WriteString(color + "┌" + bar + "┐" + clReset + "\n")
	for _, l := range lines {
		pad := strings.Repeat(" ", width-utf8.RuneCountInString(l))
		b.WriteString(color + "│" + clReset + " " + clBold + l + clReset + pad + " " + color + "│" + clReset + "\n")
	}
	b.WriteString(color + "└" + bar + "┘" + clReset)
	return b.String()
}

// runDraco is `gtt draco`: how to move from gtt to DRACO.
func runDraco(_ []string) error {
	fmt.Println(clCyan + clBold + "── De gtt a DRACO ──" + clReset)
	fmt.Println()
	if sunset.Expired(time.Now()) {
		fmt.Printf("gtt no tiene soporte desde el %s.\n", sunset.EndLabel)
	} else {
		fmt.Printf("gtt deja de tener soporte el %s. Desde el %s no recibirá más versiones.\n",
			sunset.LastDayLabel, sunset.EndLabel)
	}
	fmt.Println("Su reemplazo es DRACO: nació del mismo núcleo, con los mismos comandos y flags.")
	fmt.Println()
	if path, err := exec.LookPath("draco"); err == nil {
		fmt.Println(clGreen + "✓" + clReset + " DRACO ya está instalado: " + path)
		fmt.Println()
		fmt.Println(clBold + "Siguiente paso:" + clReset)
		fmt.Println("  draco init    # importa tu configuración de gtt")
		fmt.Println()
		printEquivalences(os.Stdout)
		return nil
	}
	printInstallSteps(os.Stdout)
	fmt.Println()
	printEquivalences(os.Stdout)
	return nil
}

// printInstallSteps shows the DRACO installer for this OS (and the other, for
// whoever reads it from a different machine), then what to do next.
func printInstallSteps(w io.Writer) {
	other := "linux"
	if runtime.GOOS != "windows" {
		other = "windows"
	}
	fmt.Fprintln(w, clBold+"1. Instala DRACO"+clReset+" — "+sunset.InstallShell(runtime.GOOS)+":")
	fmt.Fprintln(w, "     "+clCyan+sunset.InstallCommand(runtime.GOOS)+clReset)
	fmt.Fprintln(w, "   En "+sunset.InstallShell(other)+":")
	fmt.Fprintln(w, "     "+sunset.InstallCommand(other))
	fmt.Fprintln(w, "   O descarga el binario: "+sunset.ReleasesURL)
	fmt.Fprintln(w)
	fmt.Fprintln(w, clBold+"2. Abre una terminal nueva y ejecuta:"+clReset)
	fmt.Fprintln(w, "     draco init    # detecta tu configuración de gtt y la importa")
}

func printEquivalences(w io.Writer) {
	fmt.Fprintln(w, clBold+"Los comandos son los mismos, solo cambia el nombre:"+clReset)
	for _, ex := range [][]string{
		{"g", "-i", "APP-1999", "-b", "27cefd86"},
		{"qa"},
		{"f", "-i", "APP-1981"},
		{"project", "ls"},
	} {
		fmt.Fprintf(w, "  gtt %-28s →  %s\n", strings.Join(ex, " "), sunset.Equivalent(ex))
	}
}

// readLine reads one line byte by byte, so nothing past the newline is taken
// from stdin before the command gets to read its own prompts.
func readLine(r io.Reader) string {
	var b strings.Builder
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n == 1 {
			if buf[0] == '\n' {
				break
			}
			b.WriteByte(buf[0])
		}
		if err != nil {
			break
		}
	}
	return strings.TrimRight(b.String(), "\r")
}

func stderrIsTerminal() bool { return isCharDevice(os.Stderr) }
func stdinIsTerminal() bool  { return isCharDevice(os.Stdin) }

func isCharDevice(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
