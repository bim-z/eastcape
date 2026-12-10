package eastcape

import (
	"path/filepath"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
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

func TestName(t *testing.T) {
	t.Setenv("EASTCAPE_CONFIG", filepath.Join(t.TempDir(), "eastcape.json"))
	t.Setenv("EASTCAPE_THEME", "")
	if Name() != fallback {
		t.Fatalf("expected fallback theme, got %s", Name())
	}
	t.Setenv("EASTCAPE_THEME", "Nord")
	if Name() != "nord" {
		t.Fatalf("expected env theme, got %s", Name())
	}
	t.Setenv("EASTCAPE_THEME", "missing")
	if Name() != fallback {
		t.Fatalf("expected fallback for unknown env theme, got %s", Name())
	}
	if err := Set("dracula"); err != nil {
		t.Fatal(err)
	}
	if Name() != "dracula" {
		t.Fatalf("expected saved theme for unknown env theme, got %s", Name())
	}
}

func TestSet(t *testing.T) {
	t.Setenv("EASTCAPE_CONFIG", filepath.Join(t.TempDir(), "eastcape.json"))
	t.Setenv("EASTCAPE_THEME", "")
	if err := Set("catppuccin"); err != nil {
		t.Fatal(err)
	}
	if Name() != "catppuccin" {
		t.Fatalf("expected saved theme, got %s", Name())
	}
	if err := Set("missing"); err == nil {
		t.Fatal("expected unknown theme error")
	}
}

func TestUse(t *testing.T) {
	t.Setenv("EASTCAPE_CONFIG", filepath.Join(t.TempDir(), "eastcape.json"))
	t.Setenv("EASTCAPE_THEME", "")
	cmd := &cobra.Command{Use: "test"}
	scheme := Use(cmd)
	if cmd.PersistentFlags().Lookup("theme") == nil {
		t.Fatal("expected theme flag")
	}
	if scheme(lipgloss.LightDark(true)).Base == nil {
		t.Fatal("expected default scheme")
	}
	if err := cmd.PersistentFlags().Set("theme", "dracula"); err != nil {
		t.Fatal(err)
	}
	dracula := Dracula(lipgloss.LightDark(true))
	picked := scheme(lipgloss.LightDark(true))
	if picked.Title != dracula.Title {
		t.Fatal("expected flag theme to override default")
	}
}
