package models

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetByCode(ctx context.Context, code string) (*Product, error) {
	var product Product

	err := r.db.
		WithContext(ctx).
		Preload("Variants").
		Preload("Category").
		Where("code = ?", code).
		First(&product).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if err != nil {
		return nil, fmt.Errorf("repo.products.get_by_code: %w", err)
	}

	return &product, nil
}

func (r *ProductsRepository) GetAllProducts(ctx context.Context, opts ProductListOptions) (products []Product, total int64, err error) {
	db := r.db.
		WithContext(ctx).
		Model(&Product{}).
		Preload("Variants")

	// Filter by category code
	if opts.CategoryCode != nil {
		db = db.
			Joins("JOIN product_categories ON product_categories.id = products.category_id").
			Where("product_categories.code = ?", *opts.CategoryCode)
	}

	// Filter by price
	if opts.PriceLessThan != nil {
		db = db.Where("products.price < ?", *opts.PriceLessThan)
	}

	// Total count
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("repo.products.count: %w", err)
	}

	// Pagination
	if err = db.
		Offset(opts.Offset).
		Limit(opts.Limit).
		Find(&products).
		Error; err != nil {
		return nil, 0, fmt.Errorf("repo.products.list: %w", err)
	}

	return products, total, nil
}
