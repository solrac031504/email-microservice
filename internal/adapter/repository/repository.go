package repository

import (
	"github.com/solrac031504/email-microservice/internal/adapter/models"
	"gorm.io/gorm"
)

// ApiKeyRepo provides CRUD operations for API key records.
type ApiKeyRepo struct {
	BaseRepo[models.ApiKey]
}

// NewApiKeyRepo creates an API key repository backed by db.
func NewApiKeyRepo(db *gorm.DB) ApiKeyRepo {
	return ApiKeyRepo{
		BaseRepo[models.ApiKey]{db: db},
	}
}

// ApplicationRepo provides CRUD operations for application records.
type ApplicationRepo struct {
	BaseRepo[models.Application]
}

// NewApplicationRepo creates an application repository backed by db.
func NewApplicationRepo(db *gorm.DB) ApplicationRepo {
	return ApplicationRepo{
		BaseRepo[models.Application]{db: db},
	}
}

// AttachmentRepo provides CRUD operations for attachment records.
type AttachmentRepo struct {
	BaseRepo[models.Attachment]
}

// NewAttachmentRepo creates an attachment repository backed by db.
func NewAttachmentRepo(db *gorm.DB) AttachmentRepo {
	return AttachmentRepo{
		BaseRepo[models.Attachment]{db: db},
	}
}

// BatchRepo provides CRUD operations for batch records.
type BatchRepo struct {
	BaseRepo[models.Batch]
}

// NewBatchRepo creates a batch repository backed by db.
func NewBatchRepo(db *gorm.DB) BatchRepo {
	return BatchRepo{
		BaseRepo[models.Batch]{db: db},
	}
}

// CampaignRepo provides CRUD operations for campaign records.
type CampaignRepo struct {
	BaseRepo[models.Campaign]
}

// NewCampaignRepo creates a campaign repository backed by db.
func NewCampaignRepo(db *gorm.DB) CampaignRepo {
	return CampaignRepo{
		BaseRepo[models.Campaign]{db: db},
	}
}

// EmailRepo provides CRUD operations for email records.
type EmailRepo struct {
	BaseRepo[models.Email]
}

// NewEmailRepo creates an email repository backed by db.
func NewEmailRepo(db *gorm.DB) EmailRepo {
	return EmailRepo{
		BaseRepo[models.Email]{db: db},
	}
}
