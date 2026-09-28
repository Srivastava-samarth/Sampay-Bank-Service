package main

import (
	"context"
	"log"
	"net/http"

	"sampay-bank/config"
	"sampay-bank/controllers"
	"sampay-bank/database"
	"sampay-bank/nats"
	"sampay-bank/repository"
	"sampay-bank/routes"
	"sampay-bank/services"
	"sampay-bank/temporal"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	ctx := context.Background()

	// Load configuration.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// Connect to database.
	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Initialize repository.
	repo := repository.NewRepository(db)

	// Initialize services.
	service := services.NewServices(repo)

	// Initialize controllers and routes.
	controller := controllers.NewControllers(service)
	_ = routes.NewRouter(controller)

	// Initialize Temporal client.
	temporalClient, err := temporal.NewClient(&cfg.Temporal)
	if err != nil {
		log.Fatalf("failed to create Temporal client: %v", err)
	}
	defer temporalClient.Close()

	// Initialize NATS client.
	natsClient, err := nats.NewClient(
		&cfg.Nats,
		service,
		temporalClient,
	)
	if err != nil {
		log.Fatalf("failed to create NATS client: %v", err)
	}
	defer natsClient.Close()

	// Create/update JetStream stream.
	_, err = natsClient.CreateBankingEventsStream(ctx)
	if err != nil {
		log.Fatalf("failed to create banking events stream: %v", err)
	}

	// Create durable consumer.
	consumer, err := natsClient.CreateBankingCommandsConsumer(ctx)
	if err != nil {
		log.Fatalf("failed to create banking commands consumer: %v", err)
	}

	// Start consuming banking commands.
	consumeContext, err := natsClient.ConsumeBankingCommands(consumer)
	if err != nil {
		log.Fatalf("failed to consume banking commands: %v", err)
	}
	defer consumeContext.Stop()

	// Health check.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	log.Println("Starting server on :8081")

	if err := router.Run(":8081"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
