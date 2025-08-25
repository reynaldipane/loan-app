package repository

import (
	"context"

	"github.com/reynaldipane/loan-app/internal/model"

	"gorm.io/gorm"
)

type LoanRepository interface {
	GetByIDAndUserID(ctx context.Context, id, userID string) (*model.Loan, error)
	Update(ctx context.Context, original model.Loan, updated *model.Loan) error
	Create(ctx context.Context, loan *model.Loan) error
}

type DBLoanRepository struct {
	dbConnector *gorm.DB
}

func NewLoanRepository(dbConnector *gorm.DB) LoanRepository {
	return &DBLoanRepository{
		dbConnector: dbConnector,
	}
}

func (l *DBLoanRepository) Create(ctx context.Context, loan *model.Loan) error {
	return l.dbConnector.Create(loan).Error
}

func (l *DBLoanRepository) GetByIDAndUserID(ctx context.Context, id, userID string) (*model.Loan, error) {
	var loan *model.Loan
	if err := l.dbConnector.Preload("Payments").First(&loan, "loan_id = ? AND user_id =?", id, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return loan, nil
}

func (l *DBLoanRepository) Update(ctx context.Context, original model.Loan, updated *model.Loan) error {
	result := l.dbConnector.Model(original).Where("loan_id = ? AND user_id = ?", original.LoanID, original.UserID).Update("outstanding", updated.Outstanding)
	return result.Error
}
