package main

import (
	"flag"
	"os"
	"sync"

	"github.com/reynaldipane/loan-app/internal/handler"
	"github.com/reynaldipane/loan-app/internal/logger"
	"github.com/reynaldipane/loan-app/internal/model"
	"github.com/reynaldipane/loan-app/internal/repository"
	"github.com/reynaldipane/loan-app/internal/service"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type config struct {
	port int
	db   struct {
		dsn string
	}
}

type application struct {
	logger  *logger.Logger
	config  config
	wg      sync.WaitGroup
	handler *handler.Handler
}

func main() {
	var cfg config
	flag.IntVar(&cfg.port, "port", 3000, "API server port")
	flag.StringVar(&cfg.db.dsn, "db-dsn", "", "PostgreSQL DSN")
	flag.Parse()

	logger := logger.New(os.Stdout, logger.LevelInfo)

	db, err := openDB(cfg)
	if err != nil {
		logger.PrintFatal(err, nil)
	}

	db.AutoMigrate(&model.User{}, &model.Loan{}, &model.Payment{})

	logger.PrintInfo("database connection pool established", nil)

	loanRepository := repository.NewLoanRepository(db)
	paymentRepository := repository.NewPaymentRepository(db)
	userRepository := repository.NewUserRepository(db)

	loanService := service.NewLoanService(loanRepository, paymentRepository, userRepository)
	paymentService := service.NewPaymentService(paymentRepository, loanRepository)
	userService := service.NewUserService(userRepository)

	handler := handler.NewHandler(logger, loanService, paymentService, userService)

	app := &application{
		config:  cfg,
		logger:  logger,
		handler: handler,
	}

	err = app.serve()
	if err != nil {
		logger.PrintFatal(err, nil)
	}

}

func openDB(cfg config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.db.dsn))
	if err != nil {
		return nil, err
	}

	return db, nil
}
