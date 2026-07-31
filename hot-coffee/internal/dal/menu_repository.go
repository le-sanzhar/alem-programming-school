// Menu_repository.go
package dal

import (
	"fmt"
	"path/filepath"
	"sync"

	"hot-coffee/models"
)

type MenuRepository struct {
	filePath string
	mutex    sync.Mutex
}

// NewMenuRepository initializes a new repository for Menu management
func NewMenuRepository(baseDir string) *MenuRepository {
	return &MenuRepository{
		filePath: filepath.Join(baseDir, "menu_items.json"),
	}
}

// GetAll retrieves all Menu items
func (mr *MenuRepository) GetAll() ([]models.MenuItem, error) {
	var items []models.MenuItem
	if err := ReadJSONFile(mr.filePath, &items); err != nil {
		return nil, fmt.Errorf("could not load Menu: %v", err)
	}
	return items, nil
}

// GetByID retrieves an Menu item by IngredientID
func (mr *MenuRepository) GetByID(id string) (*models.MenuItem, error) {
	items, err := mr.GetAll()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.ID == id {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

// Save stores the Menu items list
func (mr *MenuRepository) Save(items []models.MenuItem) error {
	return WriteJSONFile(mr.filePath, items)
}

// Add inserts a new Menu item
func (mr *MenuRepository) Add(item models.MenuItem) error {
	mr.mutex.Lock()
	defer mr.mutex.Unlock()

	items, err := mr.GetAll()
	if err != nil {
		return err
	}
	items = append(items, item)
	return mr.Save(items)
}

// Update modifies an existing Menu item
func (mr *MenuRepository) Update(updatedItem models.MenuItem) error {
	mr.mutex.Lock()
	defer mr.mutex.Unlock()

	items, err := mr.GetAll()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.ID == updatedItem.ID {
			items[i] = updatedItem
			return mr.Save(items)
		}
	}
	return fmt.Errorf("item with ID %s not found", updatedItem.ID)
}

// Delete removes an Menu item by ID
func (mr *MenuRepository) Delete(id string) error {
	mr.mutex.Lock()
	defer mr.mutex.Unlock()

	items, err := mr.GetAll()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.ID == id {
			items = append(items[:i], items[i+1:]...)
			return mr.Save(items)
		}
	}
	return fmt.Errorf("item with ID %s not found", id)
}
