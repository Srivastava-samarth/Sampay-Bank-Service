package services

import "sampay-bank/repository"

type Services struct {
	Repo *repository.Repository
}

func NewServices (
	repo *repository.Repository,
) *Services{
	return &Services{
		Repo: repo,
	}
}