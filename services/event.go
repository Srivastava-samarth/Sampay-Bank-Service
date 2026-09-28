package services

import (
	"context"
	"errors"
	models "sampay-bank/database/models"
	"sampay-bank/dto"

	"github.com/google/uuid"
)

func (s *Services) CreateEvent(
	ctx context.Context,
	request *dto.CreateEventRequest,
) (*models.Event, error) {
	if request.EventID == uuid.Nil {
		return nil, errors.New("event_id is required")
	}

	if request.Direction == "" {
		return nil, errors.New("direction is required")
	}

	if request.EventType == "" {
		return nil, errors.New("event_type is required")
	}

	if len(request.Payload) == 0 {
		return nil, errors.New("payload is required")
	}

	if request.Status == ""{
		return nil, errors.New("status is required")
	}

	event, errE := s.Repo.CreateEvent(ctx, request)
	if errE != nil{
		return nil, errE
	}

	return event, nil
}

func (s *Services) GetEventByEventID(
	ctx context.Context,
	eventID uuid.UUID,
) (*models.Event, error){
	if eventID == uuid.Nil{
		return nil, errors.New("event_id is required")
	}

	event, errE := s.Repo.GetEventByEventID(ctx, eventID)
	if errE != nil{
		return nil, errE
	}

	return event, nil
}

func (s *Services) UpdateEventStatus(
	ctx context.Context,
	eventID uuid.UUID,
	status string,
) (*models.Event, error) {
	if eventID == uuid.Nil{
		return nil, errors.New("event_id is required")
	}

	if status == ""{
		return nil, errors.New("status is required")
	}

	event, errE := s.Repo.UpdateEventStatus(ctx, eventID, status)
	if errE != nil{
		return nil, errE
	}

	return event, nil
}
