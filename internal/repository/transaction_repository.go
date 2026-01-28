package repository
import (
	"mini-wallet-api/internal/model"
	"gorm.io/gorm"
)
type TransactionRepository interface {
	Create(db *gorm.DB, tx *model.Transaction) error
	GetByWalletID(db *gorm.DB, walletID uint) ([]model.Transaction, error)
}
type transactionRepository struct{}
func NewTransactionRepository() TransactionRepository {
	return &transactionRepository{}
}
func (r *transactionRepository) Create(db *gorm.DB, tx *model.Transaction) error {
	return db.Create(tx).Error
}
func (r *transactionRepository) GetByWalletID(db *gorm.DB, walletID uint) ([]model.Transaction, error) {
	var transactions []model.Transaction
	err := db.Where("wallet_id = ?", walletID).Order("timestamp desc").Find(&transactions).Error
	return transactions, err
}
