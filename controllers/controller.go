package controllers

import (
	"sampay-bank/config"
	"sampay-bank/services"
)

type Controllers struct {
	cfg 	*config.Config
	Services *services.Services
}

func NewControllers (
	cfg *config.Config,
	services *services.Services,
) *Controllers{
	return &Controllers{
		cfg: cfg,
		Services: services,
	}
}