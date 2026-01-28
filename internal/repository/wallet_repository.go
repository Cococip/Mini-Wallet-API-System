package repository
import (
	"mini-wallet-api/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)
type WalletRepository interface {
	GetByUserID(db *gorm.DB, userID uint) (*model.Wallet, error)
	GetByUserIDWithLock(db *gorm.DB, userID uint) (*model.Wallet, error)
	UpdateBalance(db *gorm.DB, walletID uint, newBalance int64) error
	Create(db *gorm.DB, wallet *model.Wallet) error
}
type walletRepository struct{}
func NewWalletRepository() WalletRepository {
	return &walletRepository{}
}
func (r *walletRepository) GetByUserID(db *gorm.DB, userID uint) (*model.Wallet, error) {
	var wallet model.Wallet
	err := db.Where("user_id = ?", userID).First(&wallet).Error
	return &wallet, err
}
func (r *walletRepository) GetByUserIDWithLock(db *gorm.DB, userID uint) (*model.Wallet, error) {
	var wallet model.Wallet
	err := db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).First(&wallet).Error
	return &wallet, err
}
func (r *walletRepository) UpdateBalance(db *gorm.DB, walletID uint, newBalance int64) error {
	return db.Model(&model.Wallet{}).Where("id = ?", walletID).Update("balance", newBalance).Error
}
func (r *walletRepository) Create(db *gorm.DB, wallet *model.Wallet) error {
	return db.Create(wallet).Error
}
