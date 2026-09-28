package repository

import (
	"context"
	"errors"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"sampay-bank/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *Repository) CreateEvent(
	ctx context.Context,
	request *dto.CreateEventRequest,
) (*models.Event, error) {
	eventPayload := &models.Event{
		ID:        utils.GenerateUUID(),
		EventID:   request.EventID,
		Direction: request.Direction,
		EventType: request.EventType,
		Status:    request.Status,
		Payload:   request.Payload,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := r.DB.WithContext(ctx).Create(&eventPayload).Error; err != nil {
		return nil, err
	}

	return eventPayload, nil
}

func (r *Repository) GetEventByEventID(
	ctx context.Context,
	eventID uuid.UUID,
) (*models.Event, error) {
	var event *models.Event

	if err := r.DB.WithContext(ctx).Where("event_id = ?", eventID).Take(&event).Error; err != nil {
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return nil, nil
		}

		return nil, err
	}

	return event, nil
}

func (r *Repository) UpdateEventStatus(
	ctx context.Context,
	eventID uuid.UUID,
	status string,
) (*models.Event, error) {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	err := r.DB.
		WithContext(ctx).
		Model(&models.Event{}).
		Where("event_id = ?", eventID).
		Updates(updates).Error

	if err != nil {
		return nil, err
	}

	var event *models.Event
	if errE := r.DB.WithContext(ctx).Where("event_id = ?", eventID).Take(&event).Error; errE != nil {
		return nil, errE
	}

	return event, nil
}
