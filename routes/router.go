package routes

import "sampay-bank/controllers"

type Router struct {
	Controller *controllers.Controllers
}

func NewRouter (
	controller *controllers.Controllers,
) *Router{
	return &Router{
		Controller: controller,
	}
}