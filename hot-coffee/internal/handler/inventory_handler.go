// inventory_handler.go
package handler

import (
	"encoding/json"
	"net/http"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

type InventoryHandler struct {
	Service *service.InventoryService
}

// NewInventoryHandler initializes a new inventory handler
func NewInventoryHandler(service *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{Service: service}
}

// ServeInventory handles requests to "/inventory" for POST and GET
func (ih *InventoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		ih.AddItemHandler(w, r)
	case http.MethodGet:
		ih.GetAllItemsHandler(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (h *InventoryHandler) AddItemHandler(w http.ResponseWriter, r *http.Request) {
	var item models.InventoryItem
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

func (h *InventoryHandler) GetAllItemsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.Service.GetAllItems()
	if err != nil {
		http.Error(w, "Could not retrieve inventory", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(items)
}
