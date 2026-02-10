package config

import (
	"github.com/caarlos0/env/v11"

	"github.com/bpurdy1/bubbletea-tui/internal/logging"
	"github.com/bpurdy1/bubbletea-tui/pkg/tui/style"
)

type Config struct {
	logging.Config
	style.Styles
	Dev bool `env:"DEV" envDefault:"false"`
	Dry bool `env:"DRY" envDefault:"false"`
}

func NewConfig() Config {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		panic(err)
	}
	return cfg
}
