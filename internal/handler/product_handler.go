package handler

import (
	"net/http"

	"e-commerce/internal/model"
	"e-commerce/internal/service"
)

// internal/handler/product_handler.go (lines 1–4 and imports are cropped in the screenshot)

type ProductHandler struct {
	products service.ProductService
}

func NewProductHandler(products service.ProductService) *ProductHandler {
	return &ProductHandler{products: products}
}

// Search handles GET /api/v1/products?q=&category=&min_price=&max_price=&sort=&limit=&offset=.
// Prices are in cents. sort is one of newest, price_asc, price_desc, name.
func (h *ProductHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := model.ProductFilter{
		Query:        q.Get("q"),
		CategorySlug: q.Get("category"),
		Sort:         q.Get("sort"),
	}

	var err error
	if filter.MinPriceCents, err = queryInt64Ptr(r, "min_price"); err != nil {
		writeServiceError(w, r, err)
		return
	}
	if filter.MaxPriceCents, err = queryInt64Ptr(r, "max_price"); err != nil {
		writeServiceError(w, r, err)
		return
	}
	if filter.Limit, err = queryInt(r, "limit"); err != nil {
		writeServiceError(w, r, err)
		return
	}
	if filter.Offset, err = queryInt(r, "offset"); err != nil {
		writeServiceError(w, r, err)
		return
	}

	page, err := h.products.Search(r.Context(), filter)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

// Get handles GET /api/v1/products/{id}.
func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	product, err := h.products.GetByID(r.Context(), id)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.products.ListCategories(r.Context())
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, categories)
}
