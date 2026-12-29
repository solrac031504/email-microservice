// Package models bundles all database entities.
package models

import (
	"database/sql"
	"time"
	"uuid"

	"gorm.io/datatypes"
)

// Email represents a single email submitted to the system.
type Email struct {
	ID                int64     `gorm:"primaryKey"`
	UUID              uuid.UUID `gorm:"type:uuid"`
	CreatedDt         time.Time
	UpdatedDt         time.Time
	From              datatypes.JSON
	To                datatypes.JSON
	Cc                datatypes.JSON
	Bcc               datatypes.JSON
	ReplyTo           datatypes.JSON
	Subject           string `gorm:"size:256"`
	Body              string `gorm:"type:text"`
	IsBodyHtml        bool
	ProcessedDt       sql.NullTime
	ResponseCode      sql.NullString
	ResponseJson      datatypes.JSON
	ApplicationID     int64
	BatchId           sql.NullInt64
	Status            string         `gorm:"size:20"`
	IdempotencyKey    string         `gorm:"size:255"`
	RequestHash       []byte         `gorm:"type:bytea"`
	ProviderMessageID sql.NullString `gorm:"size:255"`
	AttemptCount      int32
	NextAttemptDt     time.Time
	StatusSortKey     int16
}

// TableName maps the Email record to the database table.
func (Email) TableName() string {
	return "email"
}
