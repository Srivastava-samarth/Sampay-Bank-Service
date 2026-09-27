package controllers

import "sampay-bank/services"

type Controllers struct {
	Services *services.Services
}

func NewControllers (
	services *services.Services,
) *Controllers{
	return &Controllers{
		Services: services,
	}
}