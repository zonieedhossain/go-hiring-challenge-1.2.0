package categories

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
)

type mockCategoriesRepo struct {
	categories []models.ProductCategory
	err        error
}

func (m *mockCategoriesRepo) List(ctx context.Context) ([]models.ProductCategory, error) {
	return m.categories, m.err
}

func (m *mockCategoriesRepo) Create(ctx context.Context, category *models.ProductCategory) error {
	return m.err
}

func TestHandleGet_Success(t *testing.T) {
	repo := &mockCategoriesRepo{
		categories: []models.ProductCategory{
			{Code: "CLOTHING", Name: "Clothing"},
			{Code: "SHOES", Name: "Shoes"},
		},
	}

	handler := NewCategoriesHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp Response
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.NoError(t, err)

	assert.Len(t, resp.Categories, 2)
	assert.Equal(t, "CLOTHING", resp.Categories[0].Code)
	assert.Equal(t, "Shoes", resp.Categories[1].Name)
}

func TestHandleGet_RepoError(t *testing.T) {
	repo := &mockCategoriesRepo{
		err: errors.New("internal server error"),
	}

	handler := NewCategoriesHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// success
func TestHandleCreate_Success(t *testing.T) {
	repo := &mockCategoriesRepo{}

	handler := NewCategoriesHandler(repo)

	body := []byte(`{
		"code": "ACCESSORIES",
		"name": "Accessories"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleCreate(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp models.ProductCategory
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.NoError(t, err)

	assert.Equal(t, "ACCESSORIES", resp.Code)
	assert.Equal(t, "Accessories", resp.Name)
}

// invalid JSON
func TestHandleCreate_InvalidJSON(t *testing.T) {
	repo := &mockCategoriesRepo{}
	handler := NewCategoriesHandler(repo)

	req := httptest.NewRequest(
		http.MethodPost,
		"/categories",
		bytes.NewBufferString("{invalid-json"),
	)
	w := httptest.NewRecorder()

	handler.HandleCreate(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// validation error
func TestHandleCreate_ValidationError(t *testing.T) {
	repo := &mockCategoriesRepo{}
	handler := NewCategoriesHandler(repo)

	body := []byte(`{"code": ""}`)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleCreate(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// repo error
func TestHandleCreate_RepoError(t *testing.T) {
	repo := &mockCategoriesRepo{
		err: errors.New("resource duplicate key"),
	}

	handler := NewCategoriesHandler(repo)

	body := []byte(`{
		"code": "CLOTHING",
		"name": "Clothing"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleCreate(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
