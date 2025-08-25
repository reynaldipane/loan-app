package model

import (
	"time"
)

type Payment struct {
	PaymentID string `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	LoanID    string
	UserID    string
	Week      int
	Amount    int64
	Paid      bool
	PaidAt    time.Time
}

func (payment *Payment) TableName() string {
	return "payments"
}
