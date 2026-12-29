// Package models bundles all database entities.
package models

import (
	"time"
	"uuid"

	"gorm.io/datatypes"
)

// ApiKey represents an API key issued to an application.
type ApiKey struct {
	ID        int64     `gorm:"primaryKey"`
	UUID      uuid.UUID `gorm:"type:uuid;default:uuidv7()"`
	CreatedDt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	RevokedDt *time.Time
	KeyHash   []byte `gorm:"type:bytea;not null"`
}

// TableName maps the ApiKey struct to the database table.
func (ApiKey) TableName() string {
	return "api_key"
}

// Application represents an application that uses the microservice.
type Application struct {
	ID        int64     `gorm:"primaryKey"`
	UUID      uuid.UUID `gorm:"type:uuid;default:uuidv7()"`
	CreatedDt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedDt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	Name      string    `gorm:"size:255;not null"`
	IsActive  bool      `gorm:"not null"`
	ApiKeyID  int64     `gorm:"not null"`
}

// TableName maps the Application struct to the database table.
func (Application) TableName() string {
	return "application"
}

// Attachment represents an email attachment.
type Attachment struct {
	ID            int64     `gorm:"primaryKey"`
	UUID          uuid.UUID `gorm:"type:uuid;default:uuidv7()"`
	CreatedDt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedDt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	Name          string    `gorm:"size:500;not null"`
	Type          string    `gorm:"size:500;not null"`
	Data          []byte    `gorm:"type:bytea;not null"`
	EmailID       int64     `gorm:"not null"`
	ApplicationID int64     `gorm:"not null"`
}

// TableName maps the Attachment struct to the database table.
func (Attachment) TableName() string {
	return "attachment"
}

// Batch represents a batch of related emails either processed or queued at the same time in the calling system.
type Batch struct {
	ID            int64     `gorm:"primaryKey"`
	UUID          uuid.UUID `gorm:"type:uuid;default:uuidv7()"`
	CreatedDt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedDt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	ApplicationID int64     `gorm:"not null"`
	Name          *string
}

// TableName maps the Batch struct to the database table.
func (Batch) TableName() string {
	return "batch"
}

// Campaign represents a single campaign or source associated with an email.
// Helps trace related emails over time.
type Campaign struct {
	ID            int64     `gorm:"primaryKey"`
	UUID          uuid.UUID `gorm:"type:uuid;default:uuidv7()"`
	CreatedDt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedDt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	Name          string    `gorm:"size:255;not null"`
	SourceID      string    `gorm:"size:255;not null"`
	Description   string    `gorm:"size:255;not null"`
	ApplicationID int64     `gorm:"not null"`
}

// TableName maps the Campaign struct to the database table.
func (Campaign) TableName() string {
	return "campaign"
}

// Email represents a single email submitted to the system.
type Email struct {
	ID                int64           `gorm:"primaryKey"`
	UUID              uuid.UUID       `gorm:"type:uuid;default:uuidv7()"`
	CreatedDt         time.Time       `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedDt         time.Time       `gorm:"default:CURRENT_TIMESTAMP"`
	From              datatypes.JSON  `gorm:"type:jsonb;not null"`
	To                datatypes.JSON  `gorm:"type:jsonb:not null"`
	Cc                *datatypes.JSON `gorm:"type:jsonb"`
	Bcc               *datatypes.JSON `gorm:"type:jsonb"`
	ReplyTo           *datatypes.JSON `gorm:"type:jsonb"`
	Subject           string          `gorm:"size:256;not null"`
	Body              string          `gorm:"type:text;not null"`
	IsBodyHtml        bool            `gorm:"not null"`
	ProcessedDt       *time.Time
	ResponseCode      *string         `gorm:"size:100"`
	ResponseJson      *datatypes.JSON `gorm:"type:json"`
	ApplicationID     int64           `gorm:"not null"`
	BatchId           *int64
	Status            string    `gorm:"size:20;not null;default:pending"`
	IdempotencyKey    string    `gorm:"size:255;not null"`
	RequestHash       []byte    `gorm:"type:bytea;not null"`
	ProviderMessageID *string   `gorm:"size:255"`
	AttemptCount      int32     `gorm:"not null;default:0"`
	NextAttemptDt     time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	StatusSortKey     int16     `gorm:"->"`
}

// TableName maps the Email struct to the database table.
func (Email) TableName() string {
	return "email"
}
