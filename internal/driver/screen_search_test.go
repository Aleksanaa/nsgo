package driver

import "testing"

func TestScreenSearchConfigAndValidateBatch(t *testing.T) {
	a := &ScreenSearchConfig{
		Text:              "apple",
		Placeholder:       "Search fruit",
		HideWhenScrolling: true,
		Scopes:            []string{"All", "Citrus"},
		SelectedScope:     1,
		TestID:            "fruit-search",
	}
	b := &ScreenSearchConfig{
		Text:              "apple",
		Placeholder:       "Search fruit",
		HideWhenScrolling: true,
		Scopes:            []string{"All", "Citrus"},
		SelectedScope:     1,
		TestID:            "fruit-search",
	}
	if !a.Equal(b) {
		t.Fatal("identical ScreenSearchConfig reported not equal")
	}
	var nilCfg *ScreenSearchConfig
	if !nilCfg.Equal(nil) || a.Equal(nil) || nilCfg.Equal(a) {
		t.Fatal("nil ScreenSearchConfig equality failed")
	}
	b.HideWhenScrolling = false
	if a.Equal(b) {
		t.Fatal("HideWhenScrolling change should make ScreenSearchConfig unequal")
	}
	b.HideWhenScrolling = true
	b.Scopes = []string{"All", "Berries"}
	if a.Equal(b) {
		t.Fatal("Scopes change should make ScreenSearchConfig unequal")
	}

	s1 := ScreenConfig{Title: "Fruit", Search: a}
	s2 := ScreenConfig{Title: "Fruit", Search: &ScreenSearchConfig{
		Text: "apple", Placeholder: "Search fruit", HideWhenScrolling: true,
		Scopes: []string{"All", "Citrus"}, SelectedScope: 1, TestID: "fruit-search",
	}}
	if !s1.Equal(s2) {
		t.Fatal("ScreenConfig.Equal returned false for identical Search configs")
	}
	s2.Search.SelectedScope = 0
	if s1.Equal(s2) {
		t.Fatal("ScreenConfig.Equal returned true for differing SelectedScope")
	}

	batch := &MountBatch{
		Root: 1,
		Items: []MountItem{
			NewScreenItem(1, &s1),
		},
	}
	if err := ValidateBatch(batch); err != nil {
		t.Fatalf("ValidateBatch rejected ItemScreen with Search: %v", err)
	}
	if got := EventScreenSearch.String(); got != "EventScreenSearch" {
		t.Fatalf("EventScreenSearch.String() = %q, want EventScreenSearch", got)
	}
}
