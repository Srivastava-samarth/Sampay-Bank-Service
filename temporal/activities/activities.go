package activities

import (
	"context"
	"sampay-bank/config"
	"sampay-bank/constants"
	"sampay-bank/repository"
	"sampay-bank/security"
	"sampay-bank/services"

	"gorm.io/gorm"
)

type EventPublisher interface {
	Publish(
		ctx context.Context,
		subject constants.EventType,
		event security.EventEnvelope,
	) error
}

type Registry struct {
	DB        *gorm.DB
	Repo      *repository.Repository
	Services  *services.Services
	Publisher EventPublisher
	Config    *config.InternalConfig
}

func NewRegistry(
	db *gorm.DB,
	services *services.Services,
	repo *repository.Repository,
	publisher EventPublisher,
	config *config.InternalConfig,
) *Registry {
	return &Registry{
		DB:        db,
		Services:  services,
		Repo:      repo,
		Publisher: publisher,
		Config:    config,
	}
}
