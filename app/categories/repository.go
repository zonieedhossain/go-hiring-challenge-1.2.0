package categories

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/models"
)

type CategoriesRepository interface {
	List(ctx context.Context) ([]models.ProductCategory, error)
	Create(ctx context.Context, category *models.ProductCategory) error
}
