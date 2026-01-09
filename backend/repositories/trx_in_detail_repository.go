package repositories

import (
	"warehouse/config"
	"warehouse/models"

	"gorm.io/gorm"
)

type TrxInDetailRepository struct {
	db *gorm.DB
}

func NewTrxInDetailRepository() *TrxInDetailRepository {
	return &TrxInDetailRepository{db: config.DBInit()}
}

func (r *TrxInDetailRepository) Create(detail *models.TrxInDetail) error {
	return r.db.Create(detail).Error
}

func (r *TrxInDetailRepository) FindByHeaderID(headerID uint) ([]models.TrxInDetail, error) {
	var details []models.TrxInDetail
	err := r.db.Where("trx_in_idf = ?", headerID).Find(&details).Error
	return details, err
}
