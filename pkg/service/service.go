package service

import "github.com/caarlos0/env/v11"

type Service struct {
}

func NewService() Service {
	var s Service
	if err := env.Parse(&s); err != nil {
		panic(err)
	}
	return s
}
