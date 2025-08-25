package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	router.HandlerFunc(http.MethodPost, "/users", app.handler.CreateUserHandler)
	router.HandlerFunc(http.MethodPost, "/loan", app.handler.CreateLoanHandler)
	router.HandlerFunc(http.MethodPost, "/payment", app.handler.CreatePaymentHandler)

	router.HandlerFunc(http.MethodGet, "/user/:user_id/loan/:loan_id/outstandings", app.handler.GetOutstandingsHandler)

	return router
}
