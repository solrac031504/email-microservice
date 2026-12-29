// Package repository contains functions for basic CRUD operations on database entities.
package repository

import (
	"context"

	"gorm.io/gorm"
)

// BaseRepo is the base generic repository wrapper which has multiple simple CRUD functions.
type BaseRepo[T any] struct {
	db *gorm.DB
}

// GetById retrieves the entity with the specified ID.
func (r BaseRepo[T]) GetById(ctx context.Context, id int64) (T, error) {
	return gorm.G[T](r.db).Where("id = ?", id).First(ctx)
}

// List retrieves all entities of the repository's type.
func (r BaseRepo[T]) List(ctx context.Context) ([]T, error) {
	return gorm.G[T](r.db).Find(ctx)
}

// Add inserts an entity into the database.
func (r BaseRepo[T]) Add(ctx context.Context, entity *T) error {
	return gorm.G[T](r.db).Create(ctx, entity)
}

// AddMany inserts entities in batches of up to 100 records.
func (r BaseRepo[T]) AddMany(ctx context.Context, entities []T) error {
	return gorm.G[T](r.db).CreateInBatches(ctx, &entities, 100)
}

// Update replaces the entity's updatable fields, including zero values.
// The entity must contain its primary key; if no matching record exists,
// Update returns gorm.ErrRecordNotFound.
func (r BaseRepo[T]) Update(ctx context.Context, entity *T) error {
	result := r.db.WithContext(ctx).Model(entity).Select("*").Updates(entity)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// Delete removes the entity with the specified ID from the database.
func (r BaseRepo[T]) Delete(ctx context.Context, id int64) error {
	_, err := gorm.G[T](r.db).Where("id = ?", id).Delete(ctx)

	return err
}
