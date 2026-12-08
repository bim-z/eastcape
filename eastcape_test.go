package eastcape

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestThemes(t *testing.T) {
	themes := All()
	if len(themes) != 20 {
		t.Fatalf("expected 20 themes, got %d", len(themes))
	}
	seen := make(map[string]bool)
	for _, theme := range themes {
		if seen[theme.Name] {
			t.Errorf("duplicate theme: %s", theme.Name)
		}
		seen[theme.Name] = true
		if theme.Func == nil {
			t.Errorf("missing scheme: %s", theme.Name)
		}
		if _, ok := Get(theme.Name); !ok {
			t.Errorf("theme not found: %s", theme.Name)
		}
		for _, dark := range []bool{true, false} {
			s := theme.Func(lipgloss.LightDark(dark))
			if s.Base == nil || s.Title == nil || s.ErrorHeader[0] == nil || s.ErrorHeader[1] == nil {
				t.Errorf("incomplete scheme: %s", theme.Name)
			}
		}
	}
	if _, ok := Get("missing"); ok {
		t.Error("unknown theme must not resolve")
	}
}
