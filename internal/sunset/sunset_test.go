package sunset

import (
	"testing"
	"time"
)

func at(y int, m time.Month, d, h int) time.Time {
	return time.Date(y, m, d, h, 0, 0, 0, time.UTC)
}

func TestExpiredAndDaysLeft(t *testing.T) {
	cases := []struct {
		now     time.Time
		expired bool
		days    int
	}{
		{at(2026, time.December, 14, 9), false, 18},
		{at(2026, time.December, 30, 23), false, 2},
		{at(2026, time.December, 31, 0), false, 1},
		{at(2026, time.December, 31, 23), false, 1},
		{at(2027, time.January, 1, 0), true, 0},
		{at(2027, time.March, 5, 12), true, 0},
	}
	for _, c := range cases {
		if got := Expired(c.now); got != c.expired {
			t.Errorf("Expired(%v) = %v, want %v", c.now, got, c.expired)
		}
		if got := DaysLeft(c.now); got != c.days {
			t.Errorf("DaysLeft(%v) = %d, want %d", c.now, got, c.days)
		}
	}
}

// The deadline is a calendar day in the user's zone: 31/12 23:30 in Ecuador
// is already 01/01 in UTC, and must still count as supported.
func TestExpiredUsesLocalCalendarDay(t *testing.T) {
	gye := time.FixedZone("ECT", -5*3600)
	now := time.Date(2026, time.December, 31, 23, 30, 0, 0, gye)
	if Expired(now) {
		t.Errorf("Expired(%v) = true, want false (todavía es 31/12 para el usuario)", now)
	}
}

func TestEquivalent(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"g", "-i", "APP-1", "-b", "abc123"}, "draco g -i APP-1 -b abc123"},
		{[]string{"qa", "-s", "Sprint 12", "-m", "3"}, `draco qa -s "Sprint 12" -m 3`},
		{[]string{"project", "ls"}, "draco project ls"},
		{[]string{"f", "-i", `a"b`}, `draco f -i "a\"b"`},
		{[]string{"f", "-i", ""}, `draco f -i ""`},
		{[]string{"update"}, ""},
		{[]string{"draco"}, ""},
		{[]string{"version"}, ""},
		{[]string{"-h"}, ""},
		{nil, ""},
	}
	for _, c := range cases {
		if got := Equivalent(c.args); got != c.want {
			t.Errorf("Equivalent(%q) = %q, want %q", c.args, got, c.want)
		}
	}
}

func TestInstallCommand(t *testing.T) {
	if got := InstallCommand("windows"); got != installPowerShell {
		t.Errorf("windows: %q", got)
	}
	for _, goos := range []string{"linux", "darwin"} {
		if got := InstallCommand(goos); got != installUnix {
			t.Errorf("%s: %q", goos, got)
		}
	}
}

func TestConfirmationOncePerDay(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	before := at(2026, time.December, 20, 10)
	if NeedsConfirmation(before) {
		t.Fatal("antes del fin de soporte no se pide confirmación")
	}

	day1 := at(2027, time.January, 4, 9)
	if !NeedsConfirmation(day1) {
		t.Fatal("después del fin de soporte, sin confirmar, debe pedirla")
	}
	MarkConfirmed(day1)
	if NeedsConfirmation(day1.Add(8 * time.Hour)) {
		t.Error("ya confirmó hoy: no debe volver a pedirla el mismo día")
	}
	if !NeedsConfirmation(day1.Add(24 * time.Hour)) {
		t.Error("al día siguiente debe volver a pedirla")
	}
}
