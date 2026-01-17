package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// Mock repository
type mockProductsRepo struct {
	product  *models.Product
	products []models.Product
	total    int64
	err      error
}

func (m *mockProductsRepo) GetByCode(
	ctx context.Context,
	code string,
) (*models.Product, error) {
	return m.product, m.err
}

func (m *mockProductsRepo) GetAllProducts(
	ctx context.Context,
	opts models.ProductListOptions,
) ([]models.Product, int64, error) {
	return m.products, m.total, m.err
}

// HandleGetByCode tests
func TestHandleGetByCode_Success_WithPriceInheritance(t *testing.T) {
	productPrice := decimal.NewFromInt(1000)
	variantPrice := decimal.NewFromInt(1200)

	repo := &mockProductsRepo{
		product: &models.Product{
			Code:  "PROD001",
			Price: productPrice,
			Category: models.ProductCategory{
				Code: "CLOTHING",
				Name: "Clothing",
			},
			Variants: []models.Variant{
				{
					Name:  "Variant A",
					SKU:   "VAR_A",
					Price: nil, // inherit
				},
				{
					Name:  "Variant B",
					SKU:   "VAR_B",
					Price: &variantPrice,
				},
			},
		},
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	w := httptest.NewRecorder()

	handler.HandleGetByCode(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp ProductDetailResponse
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.NoError(t, err)

	assert.Equal(t, "PROD001", resp.Product.Code)
	assert.Equal(t, "CLOTHING", resp.Product.Category.Code)
	assert.Len(t, resp.Product.Variants, 2)

	assert.Equal(t, 1000.0, resp.Product.Variants[0].Price)
	assert.Equal(t, 1200.0, resp.Product.Variants[1].Price)
}

func TestHandleGetByCode_NotFound(t *testing.T) {
	repo := &mockProductsRepo{
		err: gorm.ErrRecordNotFound,
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/catalog/INVALID", nil)
	req.SetPathValue("code", "INVALID")
	w := httptest.NewRecorder()

	handler.HandleGetByCode(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandleGetByCode_InternalError(t *testing.T) {
	repo := &mockProductsRepo{
		err: errors.New("db failure"),
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	w := httptest.NewRecorder()

	handler.HandleGetByCode(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// HandleGet tests
func TestHandleGet_DefaultPagination(t *testing.T) {
	repo := &mockProductsRepo{
		products: []models.Product{
			{Code: "PROD001", Price: decimal.NewFromInt(1000)},
			{Code: "PROD002", Price: decimal.NewFromInt(1500)},
		},
		total: 2,
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp Response
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.NoError(t, err)

	assert.Len(t, resp.Products, 2)
	assert.Equal(t, 0, resp.Meta.Offset)
	assert.Equal(t, 10, resp.Meta.Limit)
	assert.Equal(t, int64(2), resp.Meta.Total)
}

func TestHandleGet_WithOffsetAndLimit(t *testing.T) {
	repo := &mockProductsRepo{
		products: []models.Product{
			{Code: "PROD003", Price: decimal.NewFromInt(1500)},
		},
		total: 5,
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(
		http.MethodGet,
		"/catalog?offset=2&limit=1",
		nil,
	)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp Response
	_ = json.NewDecoder(w.Body).Decode(&resp)

	assert.Equal(t, 2, resp.Meta.Offset)
	assert.Equal(t, 1, resp.Meta.Limit)
	assert.Equal(t, int64(5), resp.Meta.Total)
}

func TestHandleGet_InvalidLimit(t *testing.T) {
	repo := &mockProductsRepo{}
	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(
		http.MethodGet,
		"/catalog?limit=200",
		nil,
	)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleGet_RepoError(t *testing.T) {
	repo := &mockProductsRepo{
		err: errors.New("db error"),
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// parseOffsetLimit tests
func TestParseOffsetLimit(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantOffset  int
		wantLimit   int
		expectError bool
	}{
		{"defaults", "", 0, 10, false},
		{"valid offset and limit", "offset=5&limit=20", 5, 20, false},
		{"invalid offset negative", "offset=-1", 0, 0, true},
		{"invalid offset non number", "offset=abc", 0, 0, true},
		{"invalid limit zero", "limit=0", 0, 0, true},
		{"invalid limit too large", "limit=101", 0, 0, true},
		{"invalid limit non number", "limit=abc", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, _ := url.ParseQuery(tt.query)
			offset, limit, err := parseOffsetLimit(values)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tt.wantOffset, offset)
			assert.Equal(t, tt.wantLimit, limit)
		})
	}
}

// productListOptionsFromRequest tests
func TestProductListOptionsFromRequest(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		expectError bool
		assertFn    func(t *testing.T, opts models.ProductListOptions)
	}{
		{
			name:  "defaults",
			query: "",
			assertFn: func(t *testing.T, opts models.ProductListOptions) {
				assert.Equal(t, 0, opts.Offset)
				assert.Equal(t, 10, opts.Limit)
				assert.Nil(t, opts.CategoryCode)
				assert.Nil(t, opts.PriceLessThan)
			},
		},
		{
			name:  "category filter",
			query: "category=CLOTHING",
			assertFn: func(t *testing.T, opts models.ProductListOptions) {
				assert.Equal(t, "CLOTHING", *opts.CategoryCode)
			},
		},
		{
			name:  "price_lt filter",
			query: "price_lt=1500.50",
			assertFn: func(t *testing.T, opts models.ProductListOptions) {
				assert.True(t, opts.PriceLessThan.Equal(
					decimal.RequireFromString("1500.50"),
				))
			},
		},
		{"invalid price_lt", "price_lt=abc", true, nil},
		{"invalid offset bubbles up", "offset=-1", true, nil},
		{"invalid limit bubbles up", "limit=200", true, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				"/catalog?"+tt.query,
				nil,
			)

			opts, err := productListOptionsFromRequest(req)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			tt.assertFn(t, opts)
		})
	}
}
