package service

import (
	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type MenuService struct {
	repo *dal.MenuRepository
}

// NewMenuService initializes a new service for managing Menu
func NewMenuService(repo *dal.MenuRepository) *MenuService {
	return &MenuService{repo: repo}
}

func (ms *MenuService) GetAllItems() ([]models.MenuItem, error) {
	return ms.repo.GetAll()
}

func (ms *MenuService) GetItemByID(id string) (*models.MenuItem, error) {
	return ms.repo.GetByID(id)
}

func (ms *MenuService) AddItem(item models.MenuItem) error {
	// Additional business logic, if any
	return ms.repo.Add(item)
}

func (ms *MenuService) UpdateItem(item models.MenuItem) error {
	// Additional business logic, if any
	return ms.repo.Update(item)
}

func (ms *MenuService) DeleteItem(id string) error {
	return ms.repo.Delete(id)
}

// Add msunuque Validate Update
