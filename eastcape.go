package eastcape

import (
	"encoding/json"
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
)

const fallback = "gruvbox"

type setting struct {
	Theme string `json:"theme"`
}

type Theme struct {
	Name string
	Func fang.ColorSchemeFunc
}

type palette struct {
	Back    color.Color
	Front   color.Color
	Surface color.Color
	Muted   color.Color
	Accent  color.Color
	Red     color.Color
	Orange  color.Color
	Yellow  color.Color
	Green   color.Color
	Cyan    color.Color
	Blue    color.Color
	Purple  color.Color
}

func All() []Theme {
	return []Theme{
		{Name: "gruvbox", Func: Gruvbox},
		{Name: "catppuccin", Func: Catppuccin},
		{Name: "tokyonight", Func: Tokyonight},
		{Name: "storm", Func: Storm},
		{Name: "dracula", Func: Dracula},
		{Name: "nord", Func: Nord},
		{Name: "onedark", Func: Onedark},
		{Name: "solarized", Func: Solarized},
		{Name: "everforest", Func: Everforest},
		{Name: "kanagawa", Func: Kanagawa},
		{Name: "rosepine", Func: Rosepine},
		{Name: "nightfox", Func: Nightfox},
		{Name: "monokai", Func: Monokai},
		{Name: "zenburn", Func: Zenburn},
		{Name: "ayu", Func: Ayu},
		{Name: "mirage", Func: Mirage},
		{Name: "github", Func: Github},
		{Name: "base16", Func: Base16},
		{Name: "material", Func: Material},
		{Name: "horizon", Func: Horizon},
	}
}

func Get(name string) (fang.ColorSchemeFunc, bool) {
	for _, theme := range All() {
		if strings.EqualFold(theme.Name, name) {
			return theme.Func, true
		}
	}
	return nil, false
}

func Path() (string, error) {
	if custom := strings.TrimSpace(os.Getenv("EASTCAPE_CONFIG")); custom != "" {
		return custom, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "mathrock", "eastcape.json"), nil
}

func Name() string {
	name := strings.TrimSpace(os.Getenv("EASTCAPE_THEME"))
	if name != "" {
		if _, ok := Get(name); ok {
			return strings.ToLower(name)
		}
	}
	var cfg setting
	path, err := Path()
	if err == nil {
		data, err := os.ReadFile(path)
		if err == nil && json.Unmarshal(data, &cfg) == nil {
			if _, ok := Get(cfg.Theme); ok {
				return strings.ToLower(cfg.Theme)
			}
		}
	}
	return fallback
}

func Set(name string) error {
	name = strings.TrimSpace(name)
	if _, ok := Get(name); !ok {
		return errors.New("unknown theme: " + name)
	}
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(setting{Theme: strings.ToLower(name)}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func Resolve() fang.ColorSchemeFunc {
	fn, _ := Get(Name())
	return fn
}

func Use(cmd *cobra.Command) fang.ColorSchemeFunc {
	var name string
	cmd.PersistentFlags().StringVar(&name, "theme", Name(), "Color theme")
	return func(c lipgloss.LightDarkFunc) fang.ColorScheme {
		fn, ok := Get(name)
		if !ok {
			fn, _ = Get(fallback)
		}
		return fn(c)
	}
}

func hex(s string) color.Color {
	return lipgloss.Color(s)
}

func pick(c lipgloss.LightDarkFunc, light palette, dark palette) palette {
	return palette{
		Back:    c(light.Back, dark.Back),
		Front:   c(light.Front, dark.Front),
		Surface: c(light.Surface, dark.Surface),
		Muted:   c(light.Muted, dark.Muted),
		Accent:  c(light.Accent, dark.Accent),
		Red:     c(light.Red, dark.Red),
		Orange:  c(light.Orange, dark.Orange),
		Yellow:  c(light.Yellow, dark.Yellow),
		Green:   c(light.Green, dark.Green),
		Cyan:    c(light.Cyan, dark.Cyan),
		Blue:    c(light.Blue, dark.Blue),
		Purple:  c(light.Purple, dark.Purple),
	}
}

func build(p palette) fang.ColorScheme {
	return fang.ColorScheme{
		Base:           p.Front,
		Title:          p.Accent,
		Description:    p.Front,
		Codeblock:      p.Surface,
		Program:        p.Blue,
		DimmedArgument: p.Muted,
		Comment:        p.Muted,
		Flag:           p.Green,
		FlagDefault:    p.Muted,
		Command:        p.Purple,
		QuotedString:   p.Yellow,
		Argument:       p.Front,
		Help:           p.Front,
		Dash:           p.Muted,
		ErrorHeader:    [2]color.Color{p.Back, p.Red},
		ErrorDetails:   p.Red,
	}
}
