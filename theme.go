package main

import "github.com/charmbracelet/lipgloss"

// Theme holds the app colors so they can be tweaked in one place.
type Theme struct {
	HeaderFG     lipgloss.Color
	HeaderBG     lipgloss.Color
	BodyFG       lipgloss.Color
	BodyMuted    lipgloss.Color
	BodyBG       lipgloss.Color
	Accent       lipgloss.Color
	DirFG        lipgloss.Color
	FileFG       lipgloss.Color
	SelectedBG   lipgloss.Color
	SelectedFG   lipgloss.Color
	ErrorFG      lipgloss.Color
	ProgressFull lipgloss.Color
	ProgressEmpty lipgloss.Color
}

// DefaultTheme is the single source of truth for app colors.
var DefaultTheme = Theme{
	HeaderFG:      lipgloss.Color("#F8F7F2"),
	HeaderBG:      lipgloss.Color(""),
	BodyFG:        lipgloss.Color("#EEEEEE"),
	BodyMuted:     lipgloss.Color("#9AA1AC"),
	BodyBG:        lipgloss.Color("#0F141A"),
	Accent:        lipgloss.Color("#F2C14E"),
	DirFG:         lipgloss.Color("#EEEEEE"),
	FileFG:        lipgloss.Color("#EEEEEE"),
	SelectedBG:    lipgloss.Color("#163A66"),
	SelectedFG:    lipgloss.Color("#F2C14E"),
	ErrorFG:       lipgloss.Color("#F25C54"),
	ProgressFull:  lipgloss.Color("#F2C14E"),
	ProgressEmpty: lipgloss.Color("#3A4A5A"),
}

// Styles bundles all lipgloss styles used by the UI.
type Styles struct {
	Header      lipgloss.Style
	ListItem    lipgloss.Style
	ListDir     lipgloss.Style
	ListUp      lipgloss.Style
	ListSelected lipgloss.Style
	ListPlaying lipgloss.Style
	Footer      lipgloss.Style
	Muted       lipgloss.Style
	Error       lipgloss.Style
}

// NewStyles builds UI styles from a theme.
func NewStyles(theme Theme) Styles {
	return Styles{
		Header: lipgloss.NewStyle().
			Foreground(theme.HeaderFG).
			Background(theme.HeaderBG).
			Padding(0, 1),
		ListItem: lipgloss.NewStyle().
			Foreground(theme.FileFG),
		ListDir: lipgloss.NewStyle().
			Foreground(theme.DirFG),
		ListUp: lipgloss.NewStyle().
			Foreground(theme.DirFG).
			Bold(true),
		ListSelected: lipgloss.NewStyle().
			Foreground(theme.SelectedFG).
			Bold(true),
		ListPlaying: lipgloss.NewStyle().
			Foreground(theme.SelectedFG).
			Background(theme.SelectedBG).
			Bold(true),
		Footer: lipgloss.NewStyle().
			Foreground(theme.BodyFG).
			Padding(0, 1),
		Muted: lipgloss.NewStyle().
			Foreground(theme.BodyMuted),
		Error: lipgloss.NewStyle().
			Foreground(theme.ErrorFG).
			Bold(true),
	}
}
