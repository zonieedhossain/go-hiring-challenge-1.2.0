package catalog

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/models"
)

type ProductsRepository interface {
	GetByCode(ctx context.Context, code string) (*models.Product, error)
	GetAllProducts(ctx context.Context, opts models.ProductListOptions) ([]models.Product, int64, error)
}
