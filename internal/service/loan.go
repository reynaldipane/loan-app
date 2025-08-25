package service

import (
	"context"
	"errors"
	"time"

	"github.com/reynaldipane/loan-app/internal/common"
	"github.com/reynaldipane/loan-app/internal/model"
	"github.com/reynaldipane/loan-app/internal/repository"
)

type LoanService struct {
	loanRepository    repository.LoanRepository
	paymentRepository repository.PaymentRepository
	userRepository    repository.UserRepository
}

func NewLoanService(
	loanRepository repository.LoanRepository,
	paymentRepository repository.PaymentRepository,
	userRepository repository.UserRepository,
) *LoanService {
	return &LoanService{
		loanRepository:    loanRepository,
		paymentRepository: paymentRepository,
		userRepository:    userRepository,
	}
}

type CreateLoanRequest struct {
	Principal    int64
	InterestRate float64
	Weeks        int
	UserID       string
}

type GetOutstandingResponse struct {
	UserID       string
	LoanID       string
	Outstanding  int64
	MinPayment   int64
	IsDelinquent bool
}

func (s *LoanService) CreateLoan(ctx context.Context, req *CreateLoanRequest) (*model.Loan, *common.AppError) {
	user, err := s.userRepository.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, common.NewError(common.ErrInternalServerError, err)
	}

	if user == nil {
		return nil, common.NewError(common.ErrResourceNotFound, errors.New("user not found"))
	}

	principal := float64(req.Principal)
	totalLoan := principal + (principal * req.InterestRate)
	weeklyPayment := int64(totalLoan) / int64(req.Weeks)

	loan := &model.Loan{
		UserID:        req.UserID,
		Principal:     req.Principal,
		InterestRate:  req.InterestRate,
		Weeks:         req.Weeks,
		Outstanding:   int64(totalLoan),
		WeeklyPayment: weeklyPayment,
		StartDate:     time.Now(),
		EndDate:       time.Now().AddDate(0, 0, 7*req.Weeks),
	}

	err = s.loanRepository.Create(ctx, loan)
	if err != nil {
		return nil, common.NewError(common.ErrInternalServerError, err)
	}

	return loan, nil
}

func (s *LoanService) GetOutstanding(ctx context.Context, userID, loanID string) (*GetOutstandingResponse, *common.AppError) {
	loan, err := s.loanRepository.GetByIDAndUserID(ctx, loanID, userID)
	if err != nil {
		return nil, common.NewError(common.ErrInternalServerError, err)
	}

	if loan == nil {
		return nil, common.NewError(common.ErrResourceNotFound, errors.New("loan not found"))
	}

	payments, err := s.paymentRepository.GetByLoanID(ctx, loan.LoanID)
	if err != nil {
		return nil, common.NewError(common.ErrInternalServerError, err)
	}

	now := time.Now()

	weeksElapsed := int(now.Sub(loan.StartDate).Hours()/24/7) + 1
	if weeksElapsed > loan.Weeks {
		weeksElapsed = loan.Weeks
	}

	paidMap := make(map[int]bool)
	for _, p := range payments {
		if p.Paid {
			paidMap[p.Week] = true
		}
	}

	var minPayment int64
	for week := 1; week <= weeksElapsed; week++ {
		if !paidMap[week] {

			for i := week; i <= weeksElapsed; i++ {
				if !paidMap[i] {
					minPayment += loan.WeeklyPayment
				} else {
					break
				}
			}
			break
		}
	}

	isDelinquent := minPayment >= loan.WeeklyPayment*2

	return &GetOutstandingResponse{
		UserID:       loan.UserID,
		LoanID:       loan.LoanID,
		Outstanding:  loan.Outstanding,
		MinPayment:   minPayment,
		IsDelinquent: isDelinquent,
	}, nil
}
