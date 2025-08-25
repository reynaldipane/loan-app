package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/reynaldipane/loan-app/internal/common"
	"github.com/reynaldipane/loan-app/internal/logger"
	"github.com/reynaldipane/loan-app/internal/service"
)

type Handler struct {
	logger         *logger.Logger
	loanService    *service.LoanService
	paymentService *service.PaymentService
	userService    *service.UserService
}

func NewHandler(
	logger *logger.Logger,
	loanService *service.LoanService,
	paymentService *service.PaymentService,
	userService *service.UserService) *Handler {
	return &Handler{
		logger:         logger,
		loanService:    loanService,
		paymentService: paymentService,
		userService:    userService,
	}
}

func (h *Handler) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	err := h.readJSON(w, r, &req)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	createUserRequest := &service.CreateUserRequest{
		Name:  req.Name,
		Email: req.Email,
	}

	user, appErr := h.userService.CreateUser(r.Context(), createUserRequest)
	if appErr != nil {
		h.serverErrorResponse(w, r, err)
	}

	response := struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}{
		ID:    user.UserID,
		Name:  user.Name,
		Email: user.Email,
	}

	err = h.writeJSON(w, http.StatusCreated, envelope{"user": response}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) CreateLoanHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Principal    int64   `json:"principal"`
		InterestRate float64 `json:"interest_rate"`
		Weeks        int     `json:"weeks"`
		UserID       string  `json:"user_id"`
	}

	err := h.readJSON(w, r, &req)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	createLoanRequest := &service.CreateLoanRequest{
		Principal:    req.Principal,
		InterestRate: req.InterestRate,
		Weeks:        req.Weeks,
		UserID:       req.UserID,
	}

	loan, appErr := h.loanService.CreateLoan(r.Context(), createLoanRequest)
	if appErr != nil {
		if appErr.Code == common.ErrResourceNotFound {
			h.errorResponse(w, r, http.StatusNotFound, appErr.Error())
			return
		}

		h.serverErrorResponse(w, r, err)
	}

	response := struct {
		LoanID        string    `json:"loan_id"`
		UserID        string    `json:"user_id"`
		Principal     int64     `json:"principal"`
		InterestRate  float64   `json:"interest_rate"`
		Weeks         int       `json:"weeks"`
		Outstanding   int64     `json:"outstanding"`
		WeeklyPayment int64     `json:"weekly_payment"`
		StartDate     time.Time `json:"start_date"`
		EndDate       time.Time `json:"end_date"`
	}{
		LoanID:        loan.LoanID,
		UserID:        loan.UserID,
		Principal:     loan.Principal,
		InterestRate:  loan.InterestRate,
		Weeks:         loan.Weeks,
		Outstanding:   loan.Outstanding,
		WeeklyPayment: loan.WeeklyPayment,
		StartDate:     loan.StartDate,
		EndDate:       loan.EndDate,
	}

	err = h.writeJSON(w, http.StatusCreated, envelope{"loan": response}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) CreatePaymentHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LoanID string `json:"loan_id"`
		Amount int64  `json:"amount"`
		UserID string `json:"user_id"`
	}

	err := h.readJSON(w, r, &req)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	makePaymentRequest := &service.MakePaymentRequest{
		LoanID: req.LoanID,
		Amount: req.Amount,
		UserID: req.UserID,
	}

	appErr := h.paymentService.MakePayment(r.Context(), makePaymentRequest)
	if appErr != nil {
		switch appErr.Code {
		case common.ErrResourceNotFound:
			h.errorResponse(w, r, http.StatusNotFound, appErr.Error())
			return
		case common.ErrInvalidParams:
			h.badRequestResponse(w, r, appErr)
			return
		}

		h.serverErrorResponse(w, r, appErr)
		return
	}

	paymentResponse := struct {
		LoanID string `json:"loan_id"`
		Paid   bool   `json:"paid"`
	}{
		LoanID: req.LoanID,
		Paid:   true,
	}

	err = h.writeJSON(w, http.StatusOK, envelope{"payment": paymentResponse}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) GetOutstandingsHandler(w http.ResponseWriter, r *http.Request) {
	userID := h.readParam(r, "user_id")
	if userID == "" {
		h.badRequestResponse(w, r, errors.New("user_id is missing"))
		return
	}

	loanID := h.readParam(r, "loan_id")
	if loanID == "" {
		h.badRequestResponse(w, r, errors.New("loan_id is missing"))
		return
	}

	h.logger.PrintInfo("get-outstandings-request", map[string]string{
		"userID": userID,
		"loanID": loanID,
	})

	getOutstandingRsp, appErr := h.loanService.GetOutstanding(r.Context(), userID, loanID)
	if appErr != nil {
		if appErr.Code == common.ErrResourceNotFound {
			h.errorResponse(w, r, http.StatusNotFound, appErr.Error())
			return
		}

		h.serverErrorResponse(w, r, appErr)
		return
	}

	response := struct {
		UserID       string `json:"user_id"`
		LoanID       string `json:"loan_id"`
		Outstanding  int64  `json:"outstanding"`
		MinPayment   int64  `json:"min_payment"`
		IsDelinquent bool   `json:"is_delinquent"`
	}{
		UserID:       getOutstandingRsp.UserID,
		LoanID:       getOutstandingRsp.LoanID,
		Outstanding:  getOutstandingRsp.Outstanding,
		MinPayment:   getOutstandingRsp.MinPayment,
		IsDelinquent: getOutstandingRsp.IsDelinquent,
	}

	err := h.writeJSON(w, http.StatusOK, envelope{"loan": response}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}
