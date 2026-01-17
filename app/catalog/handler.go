package catalog

import (
	"errors"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"gorm.io/gorm"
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
	Code     string           `json:"code"`
	Price    float64          `json:"price"`
	Category *ProductCategory `json:"category,omitempty"`
	Variants []ProductVariant `json:"variants,omitempty"`
}

type ProductVariant struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type ProductCategory struct {
	Code string `json:"code"`
	Name string `json:"name"`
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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			api.ErrorResponse(w, http.StatusNotFound, "product not found")
			return
		}
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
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
			Category: &ProductCategory{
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

	res, total, err := h.repo.GetAllProducts(r.Context(), opts)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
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
