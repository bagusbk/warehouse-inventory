package repositories

import (
	"warehouse/config"
	"warehouse/models"

	"gorm.io/gorm"
)

type TrxOutHeaderRepository struct {
	db *gorm.DB
}

func NewTrxOutHeaderRepository() *TrxOutHeaderRepository {
	return &TrxOutHeaderRepository{db: config.DBInit()}
}

func (r *TrxOutHeaderRepository) Create(header *models.TrxOutHeader) error {
	return r.db.Create(header).Error
}

func (r *TrxOutHeaderRepository) FindByID(id uint) (*models.TrxOutHeader, error) {
	var header models.TrxOutHeader
	err := r.db.Preload("Details").First(&header, id).Error
	return &header, err
}

func (r *TrxOutHeaderRepository) GetAll() ([]models.TrxOutHeader, error) {
	var headers []models.TrxOutHeader
	err := r.db.Preload("Details").Find(&headers).Error
	return headers, err
}
