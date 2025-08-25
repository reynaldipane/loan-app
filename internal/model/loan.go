package model

import "time"

type Loan struct {
	LoanID        string `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID        string
	Principal     int64
	InterestRate  float64
	Weeks         int
	WeeklyPayment int64
	Outstanding   int64
	StartDate     time.Time
	EndDate       time.Time
	Payments      []Payment `gorm:"foreignKey:LoanID"`
}

func (loan *Loan) TableName() string {
	return "loans"
}
