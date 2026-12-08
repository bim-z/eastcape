package eastcape

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/fang"
)

func Gruvbox(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#fbf1c7"), Front: hex("#3c3836"), Surface: hex("#ebdbb2"),
		Muted: hex("#7c6f64"), Accent: hex("#af3a03"), Red: hex("#cc241d"),
		Orange: hex("#d65d0e"), Yellow: hex("#d79921"), Green: hex("#98971a"),
		Cyan: hex("#689d6a"), Blue: hex("#458588"), Purple: hex("#b16286"),
	}
	dark := palette{
		Back: hex("#282828"), Front: hex("#ebdbb2"), Surface: hex("#3c3836"),
		Muted: hex("#a89984"), Accent: hex("#fe8019"), Red: hex("#fb4934"),
		Orange: hex("#fe8019"), Yellow: hex("#fabd2f"), Green: hex("#b8bb26"),
		Cyan: hex("#8ec07c"), Blue: hex("#83a598"), Purple: hex("#d3869b"),
	}
	return build(pick(c, light, dark))
}

func Catppuccin(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#eff1f5"), Front: hex("#4c4f69"), Surface: hex("#e6e9ef"),
		Muted: hex("#5c5f77"), Accent: hex("#8839ef"), Red: hex("#d20f39"),
		Orange: hex("#fe640b"), Yellow: hex("#df8e1d"), Green: hex("#40a02b"),
		Cyan: hex("#179299"), Blue: hex("#1e66f5"), Purple: hex("#8839ef"),
	}
	dark := palette{
		Back: hex("#1e1e2e"), Front: hex("#cdd6f4"), Surface: hex("#313244"),
		Muted: hex("#a6adc8"), Accent: hex("#cba6f7"), Red: hex("#f38ba8"),
		Orange: hex("#fab387"), Yellow: hex("#f9e2af"), Green: hex("#a6e3a1"),
		Cyan: hex("#94e2d5"), Blue: hex("#89b4fa"), Purple: hex("#cba6f7"),
	}
	return build(pick(c, light, dark))
}

func Tokyonight(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#e1e2e7"), Front: hex("#343b58"), Surface: hex("#d8daf0"),
		Muted: hex("#6d7397"), Accent: hex("#8f5bae"), Red: hex("#b43058"),
		Orange: hex("#b45c3d"), Yellow: hex("#966b23"), Green: hex("#4d7d39"),
		Cyan: hex("#0a8fa8"), Blue: hex("#34548a"), Purple: hex("#8f5bae"),
	}
	dark := palette{
		Back: hex("#1a1b26"), Front: hex("#c0caf5"), Surface: hex("#292e42"),
		Muted: hex("#565f89"), Accent: hex("#bb9af7"), Red: hex("#f7768e"),
		Orange: hex("#ff9e64"), Yellow: hex("#e0af68"), Green: hex("#9ece6a"),
		Cyan: hex("#73daca"), Blue: hex("#7aa2f7"), Purple: hex("#bb9af7"),
	}
	return build(pick(c, light, dark))
}

func Storm(lipgloss.LightDarkFunc) fang.ColorScheme {
	return build(palette{
		Back: hex("#24283b"), Front: hex("#c0caf5"), Surface: hex("#292e42"),
		Muted: hex("#565f89"), Accent: hex("#bb9af7"), Red: hex("#f7768e"),
		Orange: hex("#ff9e64"), Yellow: hex("#e0af68"), Green: hex("#9ece6a"),
		Cyan: hex("#73daca"), Blue: hex("#7aa2f7"), Purple: hex("#bb9af7"),
	})
}

func Dracula(lipgloss.LightDarkFunc) fang.ColorScheme {
	return build(palette{
		Back: hex("#282a36"), Front: hex("#f8f8f2"), Surface: hex("#44475a"),
		Muted: hex("#6272a4"), Accent: hex("#bd93f9"), Red: hex("#ff5555"),
		Orange: hex("#ffb86c"), Yellow: hex("#f1fa8c"), Green: hex("#50fa7b"),
		Cyan: hex("#8be9fd"), Blue: hex("#8be9fd"), Purple: hex("#bd93f9"),
	})
}

func Nord(lipgloss.LightDarkFunc) fang.ColorScheme {
	return build(palette{
		Back: hex("#2e3440"), Front: hex("#d8dee9"), Surface: hex("#3b4252"),
		Muted: hex("#4c566a"), Accent: hex("#88c0d0"), Red: hex("#bf616a"),
		Orange: hex("#d08770"), Yellow: hex("#ebcb8b"), Green: hex("#a3be8c"),
		Cyan: hex("#88c0d0"), Blue: hex("#81a1c1"), Purple: hex("#b48ead"),
	})
}

func Onedark(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#fafafa"), Front: hex("#383a42"), Surface: hex("#f0f0f0"),
		Muted: hex("#a0a1a7"), Accent: hex("#a626a4"), Red: hex("#e45649"),
		Orange: hex("#b15c00"), Yellow: hex("#c18401"), Green: hex("#50a14f"),
		Cyan: hex("#0184bc"), Blue: hex("#4078f2"), Purple: hex("#a626a4"),
	}
	dark := palette{
		Back: hex("#282c34"), Front: hex("#abb2bf"), Surface: hex("#383a42"),
		Muted: hex("#5c6370"), Accent: hex("#c678dd"), Red: hex("#e06c75"),
		Orange: hex("#d19a66"), Yellow: hex("#e5c07b"), Green: hex("#98c379"),
		Cyan: hex("#56b6c2"), Blue: hex("#61afef"), Purple: hex("#c678dd"),
	}
	return build(pick(c, light, dark))
}

func Solarized(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#fdf6e3"), Front: hex("#657b83"), Surface: hex("#eee8d5"),
		Muted: hex("#93a1a1"), Accent: hex("#6c71c4"), Red: hex("#dc322f"),
		Orange: hex("#cb4b16"), Yellow: hex("#b58900"), Green: hex("#859900"),
		Cyan: hex("#2aa198"), Blue: hex("#268bd2"), Purple: hex("#d33682"),
	}
	dark := palette{
		Back: hex("#002b36"), Front: hex("#839496"), Surface: hex("#073642"),
		Muted: hex("#586e75"), Accent: hex("#6c71c4"), Red: hex("#dc322f"),
		Orange: hex("#cb4b16"), Yellow: hex("#b58900"), Green: hex("#859900"),
		Cyan: hex("#2aa198"), Blue: hex("#268bd2"), Purple: hex("#d33682"),
	}
	return build(pick(c, light, dark))
}

func Everforest(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#fdf6e3"), Front: hex("#5c6a72"), Surface: hex("#f2e5bc"),
		Muted: hex("#829581"), Accent: hex("#df8e1d"), Red: hex("#f85552"),
		Orange: hex("#df8e1d"), Yellow: hex("#c9a227"), Green: hex("#8da101"),
		Cyan: hex("#35a77c"), Blue: hex("#3a94c5"), Purple: hex("#df69ba"),
	}
	dark := palette{
		Back: hex("#2d353b"), Front: hex("#d3c6aa"), Surface: hex("#3d484d"),
		Muted: hex("#7a8478"), Accent: hex("#e69875"), Red: hex("#e67e80"),
		Orange: hex("#e69875"), Yellow: hex("#dbbc7f"), Green: hex("#a7c080"),
		Cyan: hex("#83c092"), Blue: hex("#7fbbb3"), Purple: hex("#d699b6"),
	}
	return build(pick(c, light, dark))
}

func Kanagawa(lipgloss.LightDarkFunc) fang.ColorScheme {
	return build(palette{
		Back: hex("#1f1f28"), Front: hex("#dcd7ba"), Surface: hex("#2a2a37"),
		Muted: hex("#727169"), Accent: hex("#957fb8"), Red: hex("#e46876"),
		Orange: hex("#ffa066"), Yellow: hex("#e6c384"), Green: hex("#98bb6c"),
		Cyan: hex("#7aa89f"), Blue: hex("#7e9cd8"), Purple: hex("#957fb8"),
	})
}

func Rosepine(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#faf4ed"), Front: hex("#575279"), Surface: hex("#f2e9e1"),
		Muted: hex("#797593"), Accent: hex("#907aa9"), Red: hex("#b4637a"),
		Orange: hex("#ea9d34"), Yellow: hex("#ea9d34"), Green: hex("#6d8f89"),
		Cyan: hex("#56949f"), Blue: hex("#286983"), Purple: hex("#907aa9"),
	}
	dark := palette{
		Back: hex("#191724"), Front: hex("#e0def4"), Surface: hex("#1f1d2e"),
		Muted: hex("#908caa"), Accent: hex("#c4a7e7"), Red: hex("#eb6f92"),
		Orange: hex("#f6c177"), Yellow: hex("#f6c177"), Green: hex("#95b1ac"),
		Cyan: hex("#9ccfd8"), Blue: hex("#31748f"), Purple: hex("#c4a7e7"),
	}
	return build(pick(c, light, dark))
}

func Nightfox(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#fdfaf1"), Front: hex("#343a52"), Surface: hex("#f4f1ed"),
		Muted: hex("#8994a5"), Accent: hex("#9057a1"), Red: hex("#c8516a"),
		Orange: hex("#d9734b"), Yellow: hex("#b48829"), Green: hex("#507c3c"),
		Cyan: hex("#35879b"), Blue: hex("#5079a6"), Purple: hex("#9057a1"),
	}
	dark := palette{
		Back: hex("#192230"), Front: hex("#c9c5ca"), Surface: hex("#2b3a52"),
		Muted: hex("#62779a"), Accent: hex("#c48cf0"), Red: hex("#f47e72"),
		Orange: hex("#f5a97f"), Yellow: hex("#f4bf75"), Green: hex("#92d192"),
		Cyan: hex("#7ce0c3"), Blue: hex("#7aafe0"), Purple: hex("#c48cf0"),
	}
	return build(pick(c, light, dark))
}

func Monokai(lipgloss.LightDarkFunc) fang.ColorScheme {
	return build(palette{
		Back: hex("#272822"), Front: hex("#f8f8f2"), Surface: hex("#3e3d32"),
		Muted: hex("#75715e"), Accent: hex("#f92672"), Red: hex("#f92672"),
		Orange: hex("#fd971f"), Yellow: hex("#f4bf75"), Green: hex("#a6e22e"),
		Cyan: hex("#66d9ef"), Blue: hex("#66d9ef"), Purple: hex("#ae81ff"),
	})
}

func Zenburn(lipgloss.LightDarkFunc) fang.ColorScheme {
	return build(palette{
		Back: hex("#3f3f3f"), Front: hex("#dcdccc"), Surface: hex("#4d4d4d"),
		Muted: hex("#7f7f7f"), Accent: hex("#dc8cc3"), Red: hex("#dca3a3"),
		Orange: hex("#dfaf8f"), Yellow: hex("#e0cf9f"), Green: hex("#7f9f7f"),
		Cyan: hex("#93b3a3"), Blue: hex("#8cd0d3"), Purple: hex("#dc8cc3"),
	})
}

func Ayu(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#fcfcfc"), Front: hex("#5c6174"), Surface: hex("#f2f3f5"),
		Muted: hex("#a6a8b3"), Accent: hex("#f09235"), Red: hex("#e85568"),
		Orange: hex("#f09235"), Yellow: hex("#d9af17"), Green: hex("#80aa3c"),
		Cyan: hex("#00a4a6"), Blue: hex("#3982cc"), Purple: hex("#a35cc7"),
	}
	dark := palette{
		Back: hex("#0a0e14"), Front: hex("#b3b1ad"), Surface: hex("#131820"),
		Muted: hex("#5c6773"), Accent: hex("#ff9940"), Red: hex("#ff3333"),
		Orange: hex("#ff9940"), Yellow: hex("#fad078"), Green: hex("#aad94c"),
		Cyan: hex("#4db5bd"), Blue: hex("#61afef"), Purple: hex("#c792ea"),
	}
	return build(pick(c, light, dark))
}

func Mirage(lipgloss.LightDarkFunc) fang.ColorScheme {
	return build(palette{
		Back: hex("#1f2430"), Front: hex("#cbccc6"), Surface: hex("#232734"),
		Muted: hex("#707a8c"), Accent: hex("#ffb454"), Red: hex("#ff6666"),
		Orange: hex("#ffb454"), Yellow: hex("#ffd366"), Green: hex("#bae68b"),
		Cyan: hex("#59b2c4"), Blue: hex("#6ba9e0"), Purple: hex("#c2a2e7"),
	})
}

func Github(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#ffffff"), Front: hex("#24292f"), Surface: hex("#f6f8fa"),
		Muted: hex("#6e7781"), Accent: hex("#8250df"), Red: hex("#cf222e"),
		Orange: hex("#bc4c00"), Yellow: hex("#9a6700"), Green: hex("#1a7f37"),
		Cyan: hex("#0969da"), Blue: hex("#0969da"), Purple: hex("#8250df"),
	}
	dark := palette{
		Back: hex("#0d1117"), Front: hex("#c9d1d9"), Surface: hex("#161b22"),
		Muted: hex("#8b949e"), Accent: hex("#d2a8ff"), Red: hex("#ff7b72"),
		Orange: hex("#ffa657"), Yellow: hex("#e3b341"), Green: hex("#7ee787"),
		Cyan: hex("#79c0ff"), Blue: hex("#58a6ff"), Purple: hex("#d2a8ff"),
	}
	return build(pick(c, light, dark))
}

func Base16(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#f8f8f8"), Front: hex("#383838"), Surface: hex("#e8e8e8"),
		Muted: hex("#b8b8b8"), Accent: hex("#ba8baf"), Red: hex("#ab4642"),
		Orange: hex("#dc9656"), Yellow: hex("#f7ca88"), Green: hex("#a1b56c"),
		Cyan: hex("#86c1b9"), Blue: hex("#7cafc2"), Purple: hex("#ba8baf"),
	}
	dark := palette{
		Back: hex("#181818"), Front: hex("#d8d8d8"), Surface: hex("#282828"),
		Muted: hex("#585858"), Accent: hex("#ba8baf"), Red: hex("#ab4642"),
		Orange: hex("#dc9656"), Yellow: hex("#f7ca88"), Green: hex("#a1b56c"),
		Cyan: hex("#86c1b9"), Blue: hex("#7cafc2"), Purple: hex("#ba8baf"),
	}
	return build(pick(c, light, dark))
}

func Material(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#fafafa"), Front: hex("#37474f"), Surface: hex("#eceff1"),
		Muted: hex("#90a4ae"), Accent: hex("#7c4dff"), Red: hex("#e53935"),
		Orange: hex("#f57c00"), Yellow: hex("#fdd835"), Green: hex("#7cb342"),
		Cyan: hex("#00acc1"), Blue: hex("#1e88e5"), Purple: hex("#7c4dff"),
	}
	dark := palette{
		Back: hex("#263238"), Front: hex("#eeffff"), Surface: hex("#37474f"),
		Muted: hex("#546e7a"), Accent: hex("#c792ea"), Red: hex("#f07178"),
		Orange: hex("#f78c6c"), Yellow: hex("#ffcb6b"), Green: hex("#c3e88d"),
		Cyan: hex("#89ddff"), Blue: hex("#82aaff"), Purple: hex("#c792ea"),
	}
	return build(pick(c, light, dark))
}

func Horizon(c lipgloss.LightDarkFunc) fang.ColorScheme {
	light := palette{
		Back: hex("#f5f5f3"), Front: hex("#403c42"), Surface: hex("#e8e6e3"),
		Muted: hex("#9c9aa4"), Accent: hex("#9d7cd8"), Red: hex("#e95678"),
		Orange: hex("#fab795"), Yellow: hex("#c9a227"), Green: hex("#59a875"),
		Cyan: hex("#26a5a3"), Blue: hex("#5b8fb9"), Purple: hex("#9d7cd8"),
	}
	dark := palette{
		Back: hex("#1c1e26"), Front: hex("#d5d8da"), Surface: hex("#262a33"),
		Muted: hex("#6c6f85"), Accent: hex("#9d7cd8"), Red: hex("#e95678"),
		Orange: hex("#fab795"), Yellow: hex("#f4bf75"), Green: hex("#59f0b0"),
		Cyan: hex("#26a5a3"), Blue: hex("#59a5d8"), Purple: hex("#9d7cd8"),
	}
	return build(pick(c, light, dark))
}
