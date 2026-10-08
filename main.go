package main

import (
	"context"
	"encoding/base64"
	"log"
	"net/http"

	"sampay-bank/config"
	"sampay-bank/controllers"
	"sampay-bank/database"
	"sampay-bank/middleware"
	"sampay-bank/nats"
	"sampay-bank/repository"
	"sampay-bank/routes"
	"sampay-bank/security"
	"sampay-bank/services"
	"sampay-bank/temporal"
	"sampay-bank/temporal/activities"

	"github.com/gin-gonic/gin"
	"go.temporal.io/sdk/worker"
)

func main() {
	ctx := context.Background()

	// Load configuration.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	bankingPublicKey, bankingPrivateKey, err :=
		security.GenerateKeyPair()
	if err != nil {
		log.Fatalf("generate banking service keys: %v", err)
	}

	// Test-only SamPay public key.
	// This corresponds to the private key used by the test publisher.
	sampayPublicKey, err := base64.StdEncoding.DecodeString(
		"njO4rOktOezIMmmnNklKtu1JjZYid8seyjqzTMMSiGo=",
	)
	if err != nil {
		log.Fatalf("decode SamPay public key: %v", err)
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
	controller := controllers.NewControllers(cfg, service)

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
		bankingPrivateKey,
		sampayPublicKey,
	)
	if err != nil {
		log.Fatalf("failed to create NATS client: %v", err)
	}
	if err != nil {
		log.Fatalf("failed to create NATS client: %v", err)
	}
	defer natsClient.Close()

	_ = bankingPublicKey // Will be used/distributed later.

	if err := natsClient.DeleteBankingEventsStream(ctx); err != nil {
		log.Printf("delete banking events stream: %v", err)
	}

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
	consumeContext, err := natsClient.ConsumeBankingCommands(
		ctx,
		consumer,
	)
	if err != nil {
		log.Fatalf("failed to consume banking commands: %v", err)
	}
	defer consumeContext.Stop()

	activityRegistry := activities.NewRegistry(
		db,
		service,
		repo,
		natsClient,
		&cfg.Internal,
	)

	workers := temporal.StartWorkers(
		temporalClient,
		activityRegistry,
	)

	for _, w := range workers {
		go func(w worker.Worker) {
			if err := w.Run(worker.InterruptCh()); err != nil {
				log.Fatalf("Temporal worker failed: %v", err)
			}
		}(w)
	}

	middlewares := middleware.NewAuthMiddleware(&cfg.Internal)

	router := gin.Default()

	api := router.Group("/api/v1")

	mainRouter := routes.NewRouter(middlewares, controller)

	mainRouter.RegisterRoutes(api, middlewares.ValidateXApiKey())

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
