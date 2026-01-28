package model
import "time"
type TransactionType string
const (
	TypeCredit TransactionType = "credit"
	TypeDebit  TransactionType = "debit"
)
type Transaction struct {
	ID          uint            `gorm:"primaryKey" json:"id"`
	WalletID    uint            `gorm:"not null;index" json:"wallet_id"`
	Type        TransactionType `gorm:"type:varchar(10);not null" json:"type"`
	Amount      int64           `gorm:"type:bigint;not null" json:"amount"`
	ReferenceID string          `gorm:"type:varchar(100);not null" json:"reference_id"`
	Timestamp   time.Time       `gorm:"autoCreateTime" json:"timestamp"`
}
