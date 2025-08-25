package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"github.com/reynaldipane/loan-app/internal/common"
	"github.com/reynaldipane/loan-app/internal/model"
	"github.com/reynaldipane/loan-app/internal/service"
	mock_repo "github.com/reynaldipane/loan-app/mocks/repository"
)

func TestLoanService_CreateLoan(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mock_repo.NewMockUserRepository(ctrl)
	mockLoanRepo := mock_repo.NewMockLoanRepository(ctrl)
	mockPaymentRepo := mock_repo.NewMockPaymentRepository(ctrl)

	svc := service.NewLoanService(mockLoanRepo, mockPaymentRepo, mockUserRepo)

	t.Run("success", func(t *testing.T) {
		req := &service.CreateLoanRequest{
			UserID:       "user-1",
			Principal:    1000,
			InterestRate: 0.1, // 10%
			Weeks:        10,
		}

		mockUserRepo.EXPECT().
			GetByID(gomock.Any(), req.UserID).
			Return(&model.User{UserID: req.UserID}, nil)

		mockLoanRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(nil)

		loan, err := svc.CreateLoan(context.Background(), req)
		assert.NotNil(t, loan)
		assert.Nil(t, err)
		assert.Equal(t, req.UserID, loan.UserID)
		assert.Equal(t, int64(1100), loan.Outstanding) // 1000 + 10%
		assert.Equal(t, int64(110), loan.WeeklyPayment)
	})

	t.Run("user not found", func(t *testing.T) {
		req := &service.CreateLoanRequest{
			UserID:       "user-404",
			Principal:    500,
			InterestRate: 0.05,
			Weeks:        5,
		}

		mockUserRepo.EXPECT().
			GetByID(gomock.Any(), req.UserID).
			Return(nil, nil)

		loan, err := svc.CreateLoan(context.Background(), req)
		assert.Nil(t, loan)
		assert.NotNil(t, err)
		assert.Equal(t, common.ErrResourceNotFound, err.Code)
	})
}

func TestLoanService_GetOutstanding(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mock_repo.NewMockUserRepository(ctrl)
	mockLoanRepo := mock_repo.NewMockLoanRepository(ctrl)
	mockPaymentRepo := mock_repo.NewMockPaymentRepository(ctrl)

	svc := service.NewLoanService(mockLoanRepo, mockPaymentRepo, mockUserRepo)

	t.Run("success - with unpaid consecutive weeks", func(t *testing.T) {
		loan := &model.Loan{
			UserID:        "user-1",
			LoanID:        "loan-1",
			Weeks:         5,
			Outstanding:   500,
			WeeklyPayment: 100,
			StartDate:     time.Now().AddDate(0, 0, -12), // started around 2 weeks ago
		}

		mockLoanRepo.EXPECT().
			GetByIDAndUserID(gomock.Any(), loan.LoanID, loan.UserID).
			Return(loan, nil)

		mockPaymentRepo.EXPECT().
			GetByLoanID(gomock.Any(), loan.LoanID).
			Return([]*model.Payment{}, nil)

		resp, err := svc.GetOutstanding(context.Background(), loan.UserID, loan.LoanID)
		assert.Nil(t, err)
		assert.Equal(t, loan.Outstanding, resp.Outstanding)
		assert.Equal(t, int64(200), resp.MinPayment) // 2 consecutive unpaid weeks
		assert.True(t, resp.IsDelinquent)
	})

	t.Run("success - all weeks are paid", func(t *testing.T) {
		loan := &model.Loan{
			UserID:        "user-1",
			LoanID:        "loan-1",
			Weeks:         3,
			Outstanding:   300,
			WeeklyPayment: 100,
			StartDate:     time.Now().AddDate(0, 0, -12), // around 2 weeks ago
		}

		mockLoanRepo.EXPECT().
			GetByIDAndUserID(gomock.Any(), loan.LoanID, loan.UserID).
			Return(loan, nil)

		mockPaymentRepo.EXPECT().
			GetByLoanID(gomock.Any(), loan.LoanID).
			Return([]*model.Payment{
				{Week: 1, Paid: true},
				{Week: 2, Paid: true},
				{Week: 3, Paid: true},
			}, nil)

		resp, err := svc.GetOutstanding(context.Background(), loan.UserID, loan.LoanID)
		assert.Nil(t, err)
		assert.Equal(t, loan.Outstanding, resp.Outstanding)
		assert.Equal(t, int64(0), resp.MinPayment) // all paid
		assert.False(t, resp.IsDelinquent)
	})

	t.Run("loan not found", func(t *testing.T) {
		mockLoanRepo.EXPECT().
			GetByIDAndUserID(gomock.Any(), "loan-404", "user-1").
			Return(nil, nil)

		resp, err := svc.GetOutstanding(context.Background(), "user-1", "loan-404")
		assert.Nil(t, resp)
		assert.NotNil(t, err)
		assert.Equal(t, common.ErrResourceNotFound, err.Code)
	})

	t.Run("repo error", func(t *testing.T) {
		mockLoanRepo.EXPECT().
			GetByIDAndUserID(gomock.Any(), "loan-1", "user-1").
			Return(nil, errors.New("db error"))

		resp, err := svc.GetOutstanding(context.Background(), "user-1", "loan-1")
		assert.Nil(t, resp)
		assert.NotNil(t, err)
		assert.Equal(t, common.ErrInternalServerError, err.Code)
	})
}
