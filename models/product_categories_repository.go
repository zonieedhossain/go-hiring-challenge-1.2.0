package models

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{
		db: db,
	}
}

func (r *CategoryRepository) List(ctx context.Context) ([]ProductCategory, error) {

	var categories []ProductCategory

	if err := r.db.
		WithContext(ctx).
		Find(&categories).
		Error; err != nil {
		return nil, fmt.Errorf("repo.categories.list: %w", err)
	}

	return categories, nil
}

func (r *CategoryRepository) Create(ctx context.Context, category *ProductCategory) error {
	if err := r.db.
		WithContext(ctx).
		Create(category).
		Error; err != nil {
		return fmt.Errorf("repo.categories.create: %w", err)
	}

	return nil
}
