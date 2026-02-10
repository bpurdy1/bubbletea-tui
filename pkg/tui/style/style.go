package style

import (
	"github.com/caarlos0/env/v11"
	"github.com/charmbracelet/lipgloss"
)

type Config struct {
	AccentColor     string `env:"TUI_ACCENT_COLOR" envDefault:"170"`
	ResultColor     string `env:"TUI_RESULT_COLOR" envDefault:"34"`
	BreadcrumbColor string `env:"TUI_BREADCRUMB_COLOR" envDefault:"241"`
}

type Styles struct {
	Title        lipgloss.Style
	Item         lipgloss.Style
	SelectedItem lipgloss.Style
	Result       lipgloss.Style
	Breadcrumb   lipgloss.Style
}

func NewStyles() Styles {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		panic(err)
	}

	accent := lipgloss.Color(cfg.AccentColor)

	return Styles{
		Title:        lipgloss.NewStyle().MarginLeft(2).Bold(true).Foreground(accent),
		Item:         lipgloss.NewStyle().PaddingLeft(4),
		SelectedItem: lipgloss.NewStyle().PaddingLeft(2).Foreground(accent),
		Result:       lipgloss.NewStyle().MarginLeft(2).Foreground(lipgloss.Color(cfg.ResultColor)),
		Breadcrumb:   lipgloss.NewStyle().MarginLeft(2).Foreground(lipgloss.Color(cfg.BreadcrumbColor)),
	}
}
