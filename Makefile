run-app:
	docker-compose up --build

test:
	go test -v ./...   

gen-mock:
	mockgen -source=internal/repository/payment.go -destination=mocks/repository/mock_payment_repository.go -package=mock_repository
	mockgen -source=internal/repository/loan.go -destination=mocks/repository/mock_loan_repository.go -package=mock_repository
	mockgen -source=internal/repository/user.go -destination=mocks/repository/mock_user_repository.go -package=mock_repository