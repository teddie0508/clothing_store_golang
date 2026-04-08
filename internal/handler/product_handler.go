package handler

import (
	"clothing-store/internal/service"
	"encoding/json"
	"net/http"
	"strings"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
    return &ProductHandler{svc: svc}
}

//viet JSON
func writeJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

//lay ID tu URL
func extractID(r *http.Request, prefix string) string {
	id := strings.TrimPrefix(r.URL.Path, prefix)
	//bo phan "/image" neu co
	id = strings.TrimSuffix(id, "/image")
	return strings.TrimSpace(id)
}

//phan luong GET /api/products va POST /api/products
func (h *ProductHandler) HandleProducts(w http.ResponseWriter, r *http.Request) {
	//CORS header de cho phep browser goi api
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getAll(w, r)
	case http.MethodPost:
		h.create(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "phuong thuc khong duoc phep")
	}
}

//phan luong theo method cho /api/products/{id}
func (h *ProductHandler) HandleProductByID(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
    if r.Method == http.MethodOptions {
        w.WriteHeader(http.StatusNoContent)
        return
    }

    switch r.Method {
    case http.MethodGet:
        h.getByID(w, r)
    case http.MethodPut:
        h.update(w, r)
    case http.MethodDelete:
        h.delete(w, r)
    default:
        writeError(w, http.StatusMethodNotAllowed, "method not allowed")
    }
}

func (h *ProductHandler) getAll(w http.ResponseWriter, r *http.Request) {
    products, err := h.svc.GetAll()
    if err != nil {
        writeError(w, http.StatusInternalServerError, "failed to get products")
        return
    }
    writeJSON(w, http.StatusOK, map[string]any{
        "data":  products,
        "total": len(products),
    })
}

func (h *ProductHandler) getByID(w http.ResponseWriter, r *http.Request) {
    id := extractID(r, "/api/products/")
    product, err := h.svc.GetByID(id)
    if err != nil {
        writeError(w, http.StatusNotFound, err.Error())
        return
    }
    writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) create(w http.ResponseWriter, r *http.Request) {
    var input service.CreateProductInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        writeError(w, http.StatusBadRequest, "invalid request body")
        return
    }
    product, err := h.svc.Create(input)
    if err != nil {
        writeError(w, http.StatusBadRequest, err.Error())
        return
    }
    writeJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) update(w http.ResponseWriter, r *http.Request) {
    id := extractID(r, "/api/products/")
    var input service.UpdateProductInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        writeError(w, http.StatusBadRequest, "invalid request body")
        return
    }
    product, err := h.svc.Update(id, input)
    if err != nil {
        writeError(w, http.StatusBadRequest, err.Error())
        return
    }
    writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) delete(w http.ResponseWriter, r *http.Request) {
    id := extractID(r, "/api/products/")
    if err := h.svc.Delete(id); err != nil {
        writeError(w, http.StatusNotFound, err.Error())
        return
    }
    w.WriteHeader(http.StatusNoContent)
}