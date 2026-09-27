
package database

import (
    "time"

    "github.com/google/uuid"
    "gorm.io/datatypes"
)

type IdempotencyKey struct {
    ID             uuid.UUID      `gorm:"type:uuid;primaryKey"`
    IdempotencyKey string         `gorm:"type:varchar(255);not null;uniqueIndex"`
    ResponseBody   datatypes.JSON `gorm:"type:jsonb"`

    CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
    UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (IdempotencyKey) TableName() string {
    return "idempotency_keys"
}