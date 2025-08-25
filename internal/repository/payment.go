package repository

import (
	"context"

	"github.com/reynaldipane/loan-app/internal/model"

	"gorm.io/gorm"
)

type PaymentRepository interface {
	Create(ctx context.Context, payment *model.Payment) error
	GetByLoanID(ctx context.Context, loanID string) ([]*model.Payment, error)
	GetByLoanIDAndWeek(ctx context.Context, loanID string, week int) (*model.Payment, error)
	Update(ctx context.Context, original *model.Payment, updated *model.Payment) error
}

type DBPaymentRepository struct {
	dbConnector *gorm.DB
}

func NewPaymentRepository(dbConnector *gorm.DB) PaymentRepository {
	return &DBPaymentRepository{
		dbConnector: dbConnector,
	}
}

func (p *DBPaymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	return p.dbConnector.Create(payment).Error
}

func (p *DBPaymentRepository) GetByLoanID(ctx context.Context, loanID string) ([]*model.Payment, error) {
	payments := make([]*model.Payment, 0)
	if err := p.dbConnector.Where("loan_id = ?", loanID).Find(&payments).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return payments, nil
}

func (p *DBPaymentRepository) GetByLoanIDAndWeek(ctx context.Context, loanID string, week int) (*model.Payment, error) {
	var payment *model.Payment
	if err := p.dbConnector.Where("loan_id = ? AND week = ?", loanID, week).First(&payment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return payment, nil
}

func (p *DBPaymentRepository) Update(ctx context.Context, original *model.Payment, updated *model.Payment) error {
	result := p.dbConnector.Model(original).Where("loan_id = ? AND week = ?", original.LoanID, original.Week).
		Update("paid", updated.Paid)

	return result.Error
}
