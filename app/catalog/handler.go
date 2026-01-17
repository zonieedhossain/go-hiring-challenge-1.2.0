package catalog

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/app/categories"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

type ProductDetailResponse struct {
	Product Product `json:"product"`
}

type Response struct {
	Products []Product `json:"products"`
	Meta     Meta      `json:"meta"`
}

type Meta struct {
	Offset int   `json:"offset"`
	Limit  int   `json:"limit"`
	Total  int64 `json:"total"`
}

type Product struct {
	Code     string                      `json:"code"`
	Price    float64                     `json:"price"`
	Category *categories.ProductCategory `json:"category,omitempty"`
	Variants []ProductVariant            `json:"variants,omitempty"`
}

type ProductVariant struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type CatalogHandler struct {
	repo ProductsRepository
}

func NewCatalogHandler(r ProductsRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	product, err := h.repo.GetByCode(r.Context(), code)
	if err != nil {
		// Log internal error for observability and debugging.
		log.Printf(
			"catalog.get_by_code failed: err=%v",
			err,
		)
		status, msg := api.MapPostgresError(err)
		api.ErrorResponse(w, status, msg)
		return
	}

	// Map variants with price inheritance
	var variants []ProductVariant
	for _, v := range product.Variants {
		price := product.Price
		if v.Price != nil {
			price = *v.Price
		}

		variants = append(variants, ProductVariant{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price.InexactFloat64(),
		})
	}

	resp := ProductDetailResponse{
		Product: Product{
			Code:  product.Code,
			Price: product.Price.InexactFloat64(),
			Category: &categories.ProductCategory{
				Code: product.Category.Code,
				Name: product.Category.Name,
			},
			Variants: variants,
		},
	}

	api.OKResponse(w, resp)
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	//Parse query params with pagination options
	opts, err := productListOptionsFromRequest(r)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	res, total, err := h.repo.List(r.Context(), opts)
	if err != nil {
		// Log internal error for observability and debugging.
		log.Printf(
			"catalog.list failed: err=%v",
			err,
		)
		status, msg := api.MapPostgresError(err)
		api.ErrorResponse(w, status, msg)
		return
	}

	// Map response
	products := make([]Product, len(res))
	for i, p := range res {
		products[i] = Product{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
		}
	}

	response := Response{
		Products: products,
		Meta: Meta{
			Offset: opts.Offset,
			Limit:  opts.Limit,
			Total:  total,
		},
	}

	api.OKResponse(w, response)
}

func productListOptionsFromRequest(r *http.Request) (models.ProductListOptions, error) {
	q := r.URL.Query()

	offset, limit, err := parseOffsetLimit(q)
	if err != nil {
		return models.ProductListOptions{}, err
	}

	opts := models.ProductListOptions{
		Offset: offset,
		Limit:  limit,
	}

	if v := q.Get("category"); v != "" {
		opts.CategoryCode = &v
	}

	if v := q.Get("price_lt"); v != "" {
		price, err := decimal.NewFromString(v)
		if err != nil {
			return models.ProductListOptions{}, fmt.Errorf("price_lt must be a valid number")
		}
		opts.PriceLessThan = &price
	}

	return opts, nil
}

func parseOffsetLimit(q url.Values) (offset, limit int, err error) {
	offset = 0
	limit = 10

	if v := q.Get("offset"); v != "" {
		o, err := strconv.Atoi(v)
		if err != nil || o < 0 {
			return 0, 0, fmt.Errorf("offset must be >= 0")
		}
		offset = o
	}

	if v := q.Get("limit"); v != "" {
		l, err := strconv.Atoi(v)
		if err != nil || l < 1 || l > 100 {
			return 0, 0, fmt.Errorf("limit must be between 1 and 100")
		}
		limit = l
	}

	return offset, limit, nil
}
