package service
import (
	"errors"
	"fmt"
	"mini-wallet-api/internal/model"
	"mini-wallet-api/internal/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)
type WalletService interface {
	TopUp(userID uint, amount int64) error
	Transfer(fromUserID uint, toUserID uint, amount int64) error
	GetHistory(userID uint) ([]model.Transaction, error)
}
type walletService struct {
	db              *gorm.DB
	walletRepo      repository.WalletRepository
	transactionRepo repository.TransactionRepository
}
func NewWalletService(db *gorm.DB, walletRepo repository.WalletRepository, transactionRepo repository.TransactionRepository) WalletService {
	return &walletService{
		db:              db,
		walletRepo:      walletRepo,
		transactionRepo: transactionRepo,
	}
}
func (s *walletService) TopUp(userID uint, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		wallet, err := s.walletRepo.GetByUserIDWithLock(tx, userID)
		if err != nil {
			return fmt.Errorf("wallet not found: %w", err)
		}
		newBalance := wallet.Balance + amount
		if err := s.walletRepo.UpdateBalance(tx, wallet.ID, newBalance); err != nil {
			return err
		}
		history := &model.Transaction{
			WalletID:    wallet.ID,
			Type:        model.TypeCredit,
			Amount:      amount,
			ReferenceID: uuid.New().String(),
		}
		return s.transactionRepo.Create(tx, history)
	})
}
func (s *walletService) Transfer(fromUserID uint, toUserID uint, amount int64) error {
	if fromUserID == toUserID {
		return errors.New("cannot transfer to self")
	}
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		fromWallet, err := s.walletRepo.GetByUserIDWithLock(tx, fromUserID)
		if err != nil {
			return fmt.Errorf("sender wallet not found: %w", err)
		}
		if fromWallet.Balance < amount {
			return errors.New("insufficient balance")
		}
		toWallet, err := s.walletRepo.GetByUserIDWithLock(tx, toUserID)
		if err != nil {
			return fmt.Errorf("recipient wallet not found: %w", err)
		}
		if err := s.walletRepo.UpdateBalance(tx, fromWallet.ID, fromWallet.Balance-amount); err != nil {
			return err
		}
		if err := s.walletRepo.UpdateBalance(tx, toWallet.ID, toWallet.Balance+amount); err != nil {
			return err
		}
		//ini bust cek log transaksi
		refID := uuid.New().String()
		//ini buat cek log transaksi debit
		senderLog := &model.Transaction{
			WalletID:    fromWallet.ID,
			Type:        model.TypeDebit,
			Amount:      amount,
			ReferenceID: refID,
		}
		if err := s.transactionRepo.Create(tx, senderLog); err != nil {
			return err
		}
		// ini buat cek log transaksi credit
		recipientLog := &model.Transaction{
			WalletID:    toWallet.ID,
			Type:        model.TypeCredit,
			Amount:      amount,
			ReferenceID: refID,
		}
		if err := s.transactionRepo.Create(tx, recipientLog); err != nil {
			return err
		}
		return nil
	})
}
func (s *walletService) GetHistory(userID uint) ([]model.Transaction, error) {
	wallet, err := s.walletRepo.GetByUserID(s.db, userID)
	if err != nil {
		return nil, fmt.Errorf("wallet not found: %w", err)
	}
	return s.transactionRepo.GetByWalletID(s.db, wallet.ID)
}
