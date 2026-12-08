package harmonyos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestMemoryPressureLevel(t *testing.T) {
	cases := []struct {
		raw  int
		want driver.MemoryPressure
		ok   bool
	}{
		{0, 0, false},
		{1, driver.MemoryPressureWarning, true},
		{2, driver.MemoryPressureCritical, true},
		{3, 0, false},
		{-1, 0, false},
	}
	for _, c := range cases {
		got, ok := memoryPressureLevel(c.raw)
		if got != c.want || ok != c.ok {
			t.Errorf("memoryPressureLevel(%d) = (%v, %v), want (%v, %v)", c.raw, got, ok, c.want, c.ok)
		}
	}
}

func TestHarmonyTemplateMemoryPressureWiring(t *testing.T) {
	testhost.RequireSource(t)
	abilityPath := filepath.Join("..", "..", "..", "cmd", "nsgo", "harmony", "templates", "entry", "src", "main", "ets", "entryability", "EntryAbility.ets")
	ability, err := os.ReadFile(abilityPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"MEMORY_LEVEL_CRITICAL", "MEMORY_LEVEL_LOW", "MEMORY_LEVEL_MODERATE", "nsgoMemoryLevel", "nsgoMemoryVer"} {
		if !strings.Contains(string(ability), want) {
			t.Errorf("EntryAbility.ets missing %q", want)
		}
	}
	indexPath := filepath.Join("..", "..", "..", "cmd", "nsgo", "harmony", "templates", "entry", "src", "main", "ets", "pages", "Index.ets")
	index, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"nsgoMemoryVer", "nsgoMemoryPressure(", "canvasImageCache.trim()"} {
		if !strings.Contains(string(index), want) {
			t.Errorf("Index.ets missing %q", want)
		}
	}
}
