package models

import (
	"github.com/shopspring/decimal"
)

// Product represents a product in the catalog.
// It includes a unique code and a price.
type Product struct {
	ID         uint            `gorm:"primaryKey"`
	Code       string          `gorm:"uniqueIndex;not null"`
	Price      decimal.Decimal `gorm:"type:decimal(10,2);not null"`
	Variants   []Variant       `gorm:"foreignKey:ProductID"`
	CategoryID uint
	Category   ProductCategory `gorm:"foreignKey:CategoryID"`
}

func (p *Product) TableName() string {
	return "products"
}

// ProductListOptions defines pagination and filtering for product listing.
// Offset defaults to 0, Limit defaults to 10 if not provided.
type ProductListOptions struct {
	Offset        int
	Limit         int
	CategoryCode  *string
	PriceLessThan *decimal.Decimal
}
