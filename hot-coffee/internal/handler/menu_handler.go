// Menu_handler.go
package handler

import (
	"encoding/json"
	"net/http"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

type MenuHandler struct {
	Service *service.MenuService
}

// NewMenuHandler initializes a new Menu handler
func NewMenuHandler(service *service.MenuService) *MenuHandler {
	return &MenuHandler{Service: service}
}

// ServeMenu handles requests to "/Menu" for POST and GET
func (ih *MenuHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		ih.AddItemHandler(w, r)
	case http.MethodGet:
		ih.GetAllItemsHandler(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (h *MenuHandler) AddItemHandler(w http.ResponseWriter, r *http.Request) {
	var item models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	if err := h.Service.AddItem(item); err != nil {
		http.Error(w, "Could not add item", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *MenuHandler) GetAllItemsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.Service.GetAllItems()
	if err != nil {
		http.Error(w, "Could not retrieve Menu", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(items)
}
