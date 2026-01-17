package models

// ProductCategories represents a product categories in the catalog.
// It includes a unique code and a price.
type ProductCategory struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"size:32;uniqueIndex;not null"`
	Name string `gorm:"size:100;not null"`
}

func (p *ProductCategory) TableName() string {
	return "product_categories"
}
