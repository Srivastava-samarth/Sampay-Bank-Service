package activities

import (
	"context"
	"sampay-bank/repository"
	"sampay-bank/services"

	"gorm.io/gorm"
)

type EventPublisher interface {
	Publish(
		ctx context.Context,
		subject string,
		data []byte,
	) error
}

type Registry struct {
	DB       *gorm.DB
	Repo     *repository.Repository
	Services *services.Services
	Publisher EventPublisher
}

func NewRegistry(
	db *gorm.DB,
	services *services.Services,
	repo *repository.Repository,
	publisher EventPublisher,
) *Registry {
	return &Registry{
		DB:       db,
		Services: services,
		Repo:     repo,
		Publisher: publisher,
	}
}
