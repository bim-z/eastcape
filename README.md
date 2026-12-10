# eastcape

Color schemes for [fang](https://github.com/charmbracelet/fang), inspired by Neovim and Helix themes.

## Usage

```go
import (
	"github.com/bim-z/mathrock/eastcape"
	"github.com/charmbracelet/fang"
)

_ = fang.Execute(cmd.Context(), cmd, fang.WithColorSchemeFunc(eastcape.Use(cmd)))
```

`Use` registers a persistent `--theme` flag, so the theme can be picked at runtime without recompiling.

```sh
myapp --theme catppuccin
EASTCAPE_THEME=dracula myapp
```

When no flag or environment is given, the theme is read from `~/.config/mathrock/eastcape.json`. Save a default with `eastcape.Set("nord")`, or point `EASTCAPE_CONFIG` at another file.

Every theme is a `fang.ColorSchemeFunc`, so it follows the terminal light or dark background automatically. Themes with both variants switch between their light and dark palettes; dark-only themes keep their palette in both modes.

```go
scheme, ok := eastcape.Get("catppuccin")
for _, theme := range eastcape.All() {
	fmt.Println(theme.Name)
}
```

## Themes

| Name | Function | Source | Variants |
| --- | --- | --- | --- |
| gruvbox | `Gruvbox` | gruvbox | dark, light |
| catppuccin | `Catppuccin` | catppuccin | mocha, latte |
| tokyonight | `Tokyonight` | tokyonight | night, day |
| storm | `Storm` | tokyonight-storm | dark |
| dracula | `Dracula` | dracula | dark |
| nord | `Nord` | nord | dark |
| onedark | `Onedark` | one dark | dark, light |
| solarized | `Solarized` | solarized | dark, light |
| everforest | `Everforest` | everforest | dark, light |
| kanagawa | `Kanagawa` | kanagawa | dark |
| rosepine | `Rosepine` | rose-pine | main, dawn |
| nightfox | `Nightfox` | nightfox | nightfox, dayfox |
| monokai | `Monokai` | monokai | dark |
| zenburn | `Zenburn` | zenburn | dark |
| ayu | `Ayu` | ayu | dark, light |
| mirage | `Mirage` | ayu-mirage | dark |
| github | `Github` | github theme | dark, light |
| base16 | `Base16` | base16 default | dark, light |
| material | `Material` | material theme | ocean, light |
| horizon | `Horizon` | horizon | dark, light |
