package repositories

import (
	"warehouse/config"
	"warehouse/models"

	"gorm.io/gorm"
)

type TrxInHeaderRepository struct {
	db *gorm.DB
}

func NewTrxInHeaderRepository() *TrxInHeaderRepository {
	return &TrxInHeaderRepository{db: config.DBInit()}
}

func (r *TrxInHeaderRepository) Create(header *models.TrxInHeader) error {
	return r.db.Create(header).Error
}

func (r *TrxInHeaderRepository) FindByID(id uint) (*models.TrxInHeader, error) {
	var header models.TrxInHeader
	err := r.db.Preload("Details").First(&header, id).Error
	return &header, err
}

func (r *TrxInHeaderRepository) GetAll() ([]models.TrxInHeader, error) {
	var headers []models.TrxInHeader
	err := r.db.Preload("Details").Find(&headers).Error
	return headers, err
}
