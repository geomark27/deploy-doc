// Package sunset holds the end-of-support policy of gtt: when support ends,
// what DRACO (its replacement) calls each command, how to install DRACO, and
// the once-a-day confirmation required to keep using gtt after the end date.
//
// Everything here is pure or touches only ~/.config/gtt/sunset.json, so the
// policy is testable without a terminal. Rendering lives in cmd/sunset.go.
package sunset

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Last supported day: 31/12/2026. From 01/01/2027 gtt has no support. The
// dates are product facts of gtt itself, not corporate data (P-001/P-008).
const (
	lastDayYear  = 2026
	lastDayMonth = time.December
	lastDayDay   = 31

	// LastDayLabel and EndLabel are the same dates as written to the user.
	LastDayLabel = "31/12/2026"
	EndLabel     = "01/01/2027"
)

// DRACO's public distribution channel, the same kind of value as the
// updater's own repo constant: where the product is published, not topology.
const (
	ReleasesURL       = "https://github.com/kaelence-01/draco-hq/releases"
	installUnix       = "curl -fsSL https://raw.githubusercontent.com/kaelence-01/draco-hq/main/scripts/install.sh | sh"
	installPowerShell = "iwr -useb https://raw.githubusercontent.com/kaelence-01/draco-hq/main/scripts/install.ps1 | iex"
)

// endOfSupport is the first unsupported moment, 01/01/2027 00:00 in the
// user's own time zone: the deadline is a calendar day, not an instant.
func endOfSupport(loc *time.Location) time.Time {
	return time.Date(lastDayYear, lastDayMonth, lastDayDay+1, 0, 0, 0, 0, loc)
}

// Expired reports whether support has already ended at now.
func Expired(now time.Time) bool {
	return !now.Before(endOfSupport(now.Location()))
}

// DaysLeft counts the supported days left, today included: 1 on 31/12/2026,
// 0 once support has ended.
func DaysLeft(now time.Time) int {
	if Expired(now) {
		return 0
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	hours := endOfSupport(now.Location()).Sub(today).Hours()
	return int(hours/24 + 0.5) // +0.5 absorbs a DST hour
}

// InstallCommand returns the one-line DRACO installer for goos. It is shown
// to the user, never executed by gtt: the script is not checksum-verified the
// way gtt verifies its own downloads (P-006).
func InstallCommand(goos string) string {
	if goos == "windows" {
		return installPowerShell
	}
	return installUnix
}

// InstallShell names where InstallCommand(goos) must be pasted.
func InstallShell(goos string) string {
	if goos == "windows" {
		return "PowerShell"
	}
	return "Terminal (Linux, macOS o WSL)"
}

// noEquivalent lists the gtt commands that have no DRACO counterpart to
// suggest: they manage gtt itself.
var noEquivalent = map[string]bool{
	"update": true, "draco": true,
	"version": true, "--version": true, "-v": true,
	"help": true, "--help": true, "-h": true,
}

// Equivalent returns the DRACO command line for a gtt invocation (args
// without the program name), or "" when there is none. DRACO keeps gtt's
// command names and flags, so only the program changes.
func Equivalent(args []string) string {
	if len(args) == 0 || noEquivalent[args[0]] {
		return ""
	}
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, "draco")
	for _, a := range args {
		parts = append(parts, shellQuote(a))
	}
	return strings.Join(parts, " ")
}

// shellQuote wraps an argument in double quotes when copying it unquoted
// would split it or let the shell interpret it.
func shellQuote(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\"'$`\\|&;<>()*?!#~") {
		return s
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`").Replace(s) + `"`
}

// state is persisted to ~/.config/gtt/sunset.json.
type state struct {
	Confirmed string `json:"confirmed"` // YYYY-MM-DD of the last "sí, continuar"
}

func statePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gtt", "sunset.json"), nil
}

func dayKey(t time.Time) string { return t.Format("2006-01-02") }

// NeedsConfirmation reports whether, at now, the user must confirm again that
// they want to keep using gtt: only after support ended, once a day.
func NeedsConfirmation(now time.Time) bool {
	if !Expired(now) {
		return false
	}
	path, err := statePath()
	if err != nil {
		return true
	}
	var st state
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &st)
	}
	return st.Confirmed != dayKey(now)
}

// MarkConfirmed records that the user chose to continue today. Best-effort:
// if it cannot be saved, the question is simply asked again next time.
func MarkConfirmed(now time.Time) {
	path, err := statePath()
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	data, err := json.Marshal(state{Confirmed: dayKey(now)})
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0600)
}
