package repositories

import (
	"warehouse/config"
	"warehouse/models"

	"gorm.io/gorm"
)

type TrxOutDetailRepository struct {
	db *gorm.DB
}

func NewTrxOutDetailRepository() *TrxOutDetailRepository {
	return &TrxOutDetailRepository{db: config.DBInit()}
}

func (r *TrxOutDetailRepository) Create(detail *models.TrxOutDetail) error {
	return r.db.Create(detail).Error
}

func (r *TrxOutDetailRepository) FindByHeaderID(headerID uint) ([]models.TrxOutDetail, error) {
	var details []models.TrxOutDetail
	err := r.db.Where("trx_out_idf = ?", headerID).Find(&details).Error
	return details, err
}
