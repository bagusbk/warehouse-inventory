package repositories

import (
	"warehouse/config"
	"warehouse/models"

	"gorm.io/gorm"
)

type WarehouseRepository struct {
	db *gorm.DB
}

func NewWarehouseRepository() *WarehouseRepository {
	return &WarehouseRepository{db: config.DBInit()}
}

func (r *WarehouseRepository) Create(whs *models.Warehouse) error {
	return r.db.Create(whs).Error
}

func (r *WarehouseRepository) Update(whs *models.Warehouse) error {
	return r.db.Save(whs).Error
}

func (r *WarehouseRepository) Delete(id uint) error {
	return r.db.Delete(&models.Warehouse{}, id).Error
}

func (r *WarehouseRepository) FindByID(id uint) (*models.Warehouse, error) {
	var whs models.Warehouse
	err := r.db.First(&whs, id).Error
	return &whs, err
}

func (r *WarehouseRepository) GetAll() ([]models.Warehouse, error) {
	var whs []models.Warehouse
	err := r.db.Find(&whs).Error
	return whs, err
}
