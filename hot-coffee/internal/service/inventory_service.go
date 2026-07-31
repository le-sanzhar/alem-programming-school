package service

import (
	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type InventoryService struct {
	repo *dal.InventoryRepository
}

// NewInventoryService initializes a new service for managing inventory
func NewInventoryService(repo *dal.InventoryRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (is *InventoryService) GetAllItems() ([]models.InventoryItem, error) {
	return is.repo.GetAll()
}

func (is *InventoryService) GetItemByID(id string) (*models.InventoryItem, error) {
	return is.repo.GetByID(id)
}

func (is *InventoryService) AddItem(item models.InventoryItem) error {
	// Additional business logic, if any
	return is.repo.Add(item)
}

func (is *InventoryService) UpdateItem(item models.InventoryItem) error {
	// Additional business logic, if any
	return is.repo.Update(item)
}

func (is *InventoryService) DeleteItem(id string) error {
	return is.repo.Delete(id)
}
