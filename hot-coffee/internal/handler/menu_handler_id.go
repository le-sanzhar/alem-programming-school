package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

type MenuHandlerID struct {
	Service *service.MenuService
}

func NewMenuHandlerID(service *service.MenuService) *MenuHandlerID {
	return &MenuHandlerID{Service: service}
}

func (mhd *MenuHandlerID) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/menu/")
	if id == "" {
		http.Error(w, "ID not specified", http.StatusBadRequest)
		return
	}

	// Dispatch based on HTTP method
	switch r.Method {
	case http.MethodGet:
		mhd.GetItemByIDHandler(w, r, id)
	case http.MethodPut:
		mhd.UpdateItemHandler(w, r, id)
	case http.MethodDelete:
		mhd.DeleteItemHandler(w, r, id)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (mhd *MenuHandlerID) GetItemByIDHandler(w http.ResponseWriter, r *http.Request, id string) {
	item, err := mhd.Service.GetItemByID(id)
	if err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(item)
}

func (mhd *MenuHandlerID) UpdateItemHandler(w http.ResponseWriter, r *http.Request, id string) {
	var item models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	item.ID = id
	if err := mhd.Service.UpdateItem(item); err != nil {
		http.Error(w, "Could not update item", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (mhd *MenuHandlerID) DeleteItemHandler(w http.ResponseWriter, r *http.Request, id string) {
	if err := mhd.Service.DeleteItem(id); err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
