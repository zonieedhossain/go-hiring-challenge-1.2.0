package categories

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type CategoriesHandler struct {
	repo CategoriesRepository
}

func NewCategoriesHandler(r CategoriesRepository) *CategoriesHandler {
	return &CategoriesHandler{
		repo: r,
	}
}

type Response struct {
	Categories []ProductCategory `json:"categories"`
}
type ProductCategory struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (h *CategoriesHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.List(r.Context())
	if err != nil {
		// Log internal error for observability and debugging.
		log.Printf(
			"categories.list failed: err=%v",
			err,
		)
		status, msg := api.MapPostgresError(err)
		api.ErrorResponse(w, status, msg)
		return
	}

	// Map response
	productCategories := make([]ProductCategory, len(categories))
	for i, p := range categories {
		productCategories[i] = ProductCategory{
			Code: p.Code,
			Name: p.Name,
		}
	}

	response := Response{
		Categories: productCategories,
	}

	api.OKResponse(w, response)
}

func (h *CategoriesHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var category models.ProductCategory

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// basic validation
	if category.Code == "" || category.Name == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "code and name are required")
		return
	}

	if err := h.repo.Create(r.Context(), &category); err != nil {
		// Log internal error for observability and debugging.
		log.Printf(
			"categories.create failed: code=%s err=%v",
			category.Code,
			err,
		)
		status, msg := api.MapPostgresError(err)
		api.ErrorResponse(w, status, msg)
		return
	}

	api.OKResponse(w, category)
}
