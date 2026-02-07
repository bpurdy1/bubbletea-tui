package style

import "github.com/caarlos0/env/v11"

type Style struct {
}

func NewStyleConfig() Style {
	var st Style
	if err := env.Parse(&st); err != nil {
		panic(err)
	}
	return st
}
