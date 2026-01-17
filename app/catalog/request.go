package catalog

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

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
