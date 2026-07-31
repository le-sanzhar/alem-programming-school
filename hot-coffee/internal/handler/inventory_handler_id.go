package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

type InventoryHandlerID struct {
	Service *service.InventoryService
}

func NewInventoryHandlerID(service *service.InventoryService) *InventoryHandlerID {
	return &InventoryHandlerID{Service: service}
}

func (ihd *InventoryHandlerID) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/inventory/")
	if id == "" {
		http.Error(w, "ID not specified", http.StatusBadRequest)
		return
	}

	// Dispatch based on HTTP method
	switch r.Method {
	case http.MethodGet:
		ihd.GetItemByIDHandler(w, r, id)
	case http.MethodPut:
		ihd.UpdateItemHandler(w, r, id)
	case http.MethodDelete:
		ihd.DeleteItemHandler(w, r, id)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (ihd *InventoryHandlerID) GetItemByIDHandler(w http.ResponseWriter, r *http.Request, id string) {
	item, err := ihd.Service.GetItemByID(id)
	if err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(item)
}

func (ihd *InventoryHandlerID) UpdateItemHandler(w http.ResponseWriter, r *http.Request, id string) {
	var item models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	item.IngredientID = id
	if err := ihd.Service.UpdateItem(item); err != nil {
		http.Error(w, "Could not update item", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (ihd *InventoryHandlerID) DeleteItemHandler(w http.ResponseWriter, r *http.Request, id string) {
	if err := ihd.Service.DeleteItem(id); err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
