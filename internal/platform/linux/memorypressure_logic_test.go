package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestParseMemoryPSI(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    driver.MemoryPressure
		ok      bool
	}{
		{
			name:    "idle",
			content: "some avg10=0.00 avg60=0.00 avg300=0.00 total=0\nfull avg10=0.00 avg60=0.00 avg300=0.00 total=0\n",
			want:    0,
			ok:      false,
		},
		{
			name:    "some warning",
			content: "some avg10=22.50 avg60=10.00 avg300=1.00 total=1234\nfull avg10=0.50 avg60=0.00 avg300=0.00 total=10\n",
			want:    driver.MemoryPressureWarning,
			ok:      true,
		},
		{
			name:    "full warning",
			content: "some avg10=12.00 avg60=5.00 avg300=1.00 total=1234\nfull avg10=6.00 avg60=1.00 avg300=0.00 total=100\n",
			want:    driver.MemoryPressureWarning,
			ok:      true,
		},
		{
			name:    "some critical",
			content: "some avg10=65.00 avg60=20.00 avg300=5.00 total=9999\nfull avg10=10.00 avg60=2.00 avg300=1.00 total=500\n",
			want:    driver.MemoryPressureCritical,
			ok:      true,
		},
		{
			name:    "full critical",
			content: "some avg10=30.00 avg60=10.00 avg300=1.00 total=9999\nfull avg10=28.10 avg60=5.00 avg300=1.00 total=800\n",
			want:    driver.MemoryPressureCritical,
			ok:      true,
		},
		{
			name:    "empty",
			content: "",
			want:    0,
			ok:      false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := parseMemoryPSI(c.content)
			if got != c.want || ok != c.ok {
				t.Errorf("parseMemoryPSI = (%v, %v), want (%v, %v)", got, ok, c.want, c.ok)
			}
		})
	}
}

func TestMemoryPSITracker(t *testing.T) {
	tr := memoryPSITracker{cooldown: 30 * time.Second}
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	if _, ok := tr.step(0, now); ok {
		t.Fatal("idle emitted event")
	}
	if lvl, ok := tr.step(driver.MemoryPressureWarning, now); !ok || lvl != driver.MemoryPressureWarning {
		t.Fatalf("first warning = (%v, %v), want (Warning, true)", lvl, ok)
	}
	// Sustained warning inside cooldown does not spam.
	if _, ok := tr.step(driver.MemoryPressureWarning, now.Add(5*time.Second)); ok {
		t.Fatal("sustained warning fired within cooldown")
	}
	// Escalation to critical fires immediately.
	if lvl, ok := tr.step(driver.MemoryPressureCritical, now.Add(6*time.Second)); !ok || lvl != driver.MemoryPressureCritical {
		t.Fatalf("escalation to critical = (%v, %v), want (Critical, true)", lvl, ok)
	}
	// Sustained critical fires again once cooldown elapses.
	if lvl, ok := tr.step(driver.MemoryPressureCritical, now.Add(36*time.Second)); !ok || lvl != driver.MemoryPressureCritical {
		t.Fatalf("post-cooldown critical = (%v, %v), want (Critical, true)", lvl, ok)
	}
	// Recovery resets state so a later warning fires immediately.
	if _, ok := tr.step(0, now.Add(38*time.Second)); ok {
		t.Fatal("recovery emitted event")
	}
	if lvl, ok := tr.step(driver.MemoryPressureWarning, now.Add(40*time.Second)); !ok || lvl != driver.MemoryPressureWarning {
		t.Fatalf("warning after recovery = (%v, %v), want (Warning, true)", lvl, ok)
	}
}
