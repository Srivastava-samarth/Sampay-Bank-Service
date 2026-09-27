package main

import (
	"log"
	"net/http"
	"sampay-bank/config"
	"sampay-bank/controllers"
	"sampay-bank/database"
	"sampay-bank/repository"
	"sampay-bank/routes"
	"sampay-bank/services"
	"sampay-bank/temporal"

	"github.com/gin-gonic/gin"
)

func main(){
	router := gin.Default()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	repo := repository.NewRepository(db)
	service := services.NewServices(repo)
	controller := controllers.NewControllers(service)
	_ = routes.NewRouter(controller)

	temporalClient, err := temporal.NewClient(&cfg.Temporal)
	if err != nil {
		log.Fatalf("Failed to create Temporal client: %v", err)
	}
	defer temporalClient.Close()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	log.Println("Starting server on :8081")

	if err := router.Run(":8081"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}