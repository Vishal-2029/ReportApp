package repo

import (
	"github.com/Vishal-2029/internal/models"
	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

// GetAccountWithDeals loads account with its deals and each deal's symbol.
// You can optionally filter by date range or limit.
func (r *Repository) GetAccountWithDeals(accountID uint) (*models.Account, error) {
	var acc models.Account
	// Preload deals and preload nested symbol
	err := r.DB.
		Preload("Deals", func(db *gorm.DB) *gorm.DB {
			// optionally order or limit
			return db.Order("closed_at DESC")
		}).
		Preload("Deals.Symbol").
		First(&acc, accountID).Error

	if err != nil {
		return nil, err
	}
	return &acc, nil
}
