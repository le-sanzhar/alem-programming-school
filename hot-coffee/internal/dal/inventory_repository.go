// inventory_repository.go
package dal

import (
	"fmt"
	"path/filepath"
	"sync"

	"hot-coffee/models"
)

type InventoryRepository struct {
	filePath string
	mutex    sync.Mutex
}

// NewInventoryRepository initializes a new repository for inventory management
func NewInventoryRepository(baseDir string) *InventoryRepository {
	return &InventoryRepository{
		filePath: filepath.Join(baseDir, "inventory.json"),
	}
}

// GetAll retrieves all inventory items
func (ir *InventoryRepository) GetAll() ([]models.InventoryItem, error) {
	var items []models.InventoryItem
	if err := ReadJSONFile(ir.filePath, &items); err != nil {
		return nil, fmt.Errorf("could not load inventory: %v", err)
	}
	return items, nil
}

// GetByID retrieves an inventory item by IngredientID
func (ir *InventoryRepository) GetByID(id string) (*models.InventoryItem, error) {
	items, err := ir.GetAll()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.IngredientID == id {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

// Save stores the inventory items list
func (ir *InventoryRepository) Save(items []models.InventoryItem) error {
	return WriteJSONFile(ir.filePath, items)
}

// Add inserts a new inventory item
func (ir *InventoryRepository) Add(item models.InventoryItem) error {
	ir.mutex.Lock()
	defer ir.mutex.Unlock()

	items, err := ir.GetAll()
	if err != nil {
		return err
	}
	items = append(items, item)
	return ir.Save(items)
}

// Update modifies an existing inventory item
func (ir *InventoryRepository) Update(updatedItem models.InventoryItem) error {
	ir.mutex.Lock()
	defer ir.mutex.Unlock()

	items, err := ir.GetAll()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.IngredientID == updatedItem.IngredientID {
			items[i] = updatedItem
			return ir.Save(items)
		}
	}
	return fmt.Errorf("item with ID %s not found", updatedItem.IngredientID)
}

// Delete removes an inventory item by ID
func (ir *InventoryRepository) Delete(id string) error {
	ir.mutex.Lock()
	defer ir.mutex.Unlock()

	items, err := ir.GetAll()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.IngredientID == id {
			items = append(items[:i], items[i+1:]...)
			return ir.Save(items)
		}
	}
	return fmt.Errorf("item with ID %s not found", id)
}
