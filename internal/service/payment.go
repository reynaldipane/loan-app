package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/reynaldipane/loan-app/internal/repository"

	"github.com/reynaldipane/loan-app/internal/common"
	"github.com/reynaldipane/loan-app/internal/model"
)

type PaymentService struct {
	paymentRepository repository.PaymentRepository
	loanRepository    repository.LoanRepository
}

type MakePaymentRequest struct {
	UserID string
	LoanID string
	Week   int
	Amount int64
}

func NewPaymentService(paymentRepository repository.PaymentRepository, loanRepository repository.LoanRepository) *PaymentService {
	return &PaymentService{
		paymentRepository: paymentRepository,
		loanRepository:    loanRepository,
	}
}

func (s *PaymentService) MakePayment(ctx context.Context, req *MakePaymentRequest) *common.AppError {
	loan, err := s.loanRepository.GetByIDAndUserID(ctx, req.LoanID, req.UserID)
	if err != nil {
		return common.NewError(common.ErrInternalServerError, err)
	}

	if loan == nil {
		return common.NewError(common.ErrResourceNotFound, errors.New("loan not found"))
	}

	if time.Now().Before(loan.StartDate) {
		return common.NewError(common.ErrInvalidParams, errors.New("loan has not started yet"))
	}

	weeksElapsed := int(time.Since(loan.StartDate).Hours()/24/7) + 1
	if weeksElapsed > loan.Weeks {
		weeksElapsed = loan.Weeks
	}

	payments, err := s.paymentRepository.GetByLoanID(ctx, req.LoanID)
	if err != nil {
		return common.NewError(common.ErrInternalServerError, err)
	}

	paidMap := make(map[int]bool)
	for _, p := range payments {
		if p.Paid {
			paidMap[p.Week] = true
		}
	}

	var consecutiveWeeks []int
	for week := 1; week <= weeksElapsed; week++ {
		if !paidMap[week] {
			for i := week; i <= weeksElapsed; i++ {
				if !paidMap[i] {
					consecutiveWeeks = append(consecutiveWeeks, i)
				} else {
					break
				}
			}
			break
		}
	}

	if len(consecutiveWeeks) == 0 {
		return common.NewError(common.ErrInvalidParams, errors.New("no pending payments at this time"))
	}

	expectedAmount := int64(len(consecutiveWeeks)) * loan.WeeklyPayment
	if req.Amount != expectedAmount {
		return common.NewError(common.ErrInvalidParams, fmt.Errorf("payment must be exactly %d for %d pending week(s)", expectedAmount, len(consecutiveWeeks)))
	}

	for _, week := range consecutiveWeeks {
		payment := &model.Payment{
			LoanID: req.LoanID,
			UserID: req.UserID,
			Week:   week,
			Amount: loan.WeeklyPayment,
			Paid:   true,
		}
		if err := s.paymentRepository.Create(ctx, payment); err != nil {
			return common.NewError(common.ErrInternalServerError, err)
		}
	}

	original := *loan
	loan.Outstanding -= req.Amount

	err = s.loanRepository.Update(ctx, original, loan)
	if err != nil {
		return common.NewError(common.ErrInternalServerError, err)
	}

	return nil
}
