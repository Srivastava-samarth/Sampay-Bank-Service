package routes

import (
	"sampay-bank/controllers"
	"sampay-bank/middleware"
)

type Router struct {
	Middlewares *middleware.AuthMiddleware
	Controller *controllers.Controllers
}

func NewRouter (
	middlewares *middleware.AuthMiddleware,
	controller *controllers.Controllers,
) *Router{
	return &Router{
		Middlewares: middlewares,
		Controller: controller,
	}
}