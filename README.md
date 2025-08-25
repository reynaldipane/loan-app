# Loan App

This is a simple loan management service built in Go.  
It provides APIs for creating users, creating loans, making payments, and checking loan status (outstandings and delinquency).

---

## 📖 Assumptions
1. **Loan Start & Duration**
   - A loan has a defined StartDate and a fixed number of weeks (Weeks).
   - Repayments are scheduled weekly, starting immediately from the loan start date (i.e., week 1 payment is due at loan start).
   - Payments cannot be made before the loan start date.

2. **Weekly Payments**
   - Each loan defines a fixed WeeklyPayment amount.
   - At any given time, the number of weeks elapsed is calculated as: `weeksElapsed = floor((now - StartDate)/7 days) + 1`
   - The `weeksElapsed` is capped at the total loan duration (Weeks).

3. **Outstanding Calculations**
   - The system tracks paid weeks and determines the minimum outstanding payment based on the first unpaid consecutive weeks up to the current weeksElapsed.
   - MinPayment is the sum of those consecutive unpaid weeks.
   - A loan is considered delinquent if: `MinPayment >= 2 * WeeklyPayment`

4. **Payment Rules**
   - A payment must exactly match the total due amount for all consecutive unpaid weeks starting from the first unpaid week.
        - Example: If weeks 1 and 2 are unpaid, the required payment is 2 * WeeklyPayment.
   - Partial payments (e.g., only covering week 1 when week 1 and 2 are both unpaid) are not allowed.
   - If no weeks are pending payment, any payment attempt will be rejected.

5. **Loan Outstanding**
   - Each successful payment reduces the Outstanding balance by the total payment amount.
   - Payment records are created per week (one record per unpaid week paid).
   - Loan updates are persisted transactionally along with payment records.


## 🚀 Getting Started

### Prerequisites
- [Docker](https://www.docker.com/get-started)  
- [Docker Compose](https://docs.docker.com/compose/)  

## 📦 Running with Docker

The project includes a `docker-compose.yaml` and `Dockerfile` to run both the API and PostgreSQL database.

1. **Clone the repository**
   ```bash
    git clone https://github.com/reynaldipane/loan-app.git
    cd loan-app
   ```

2 **Start Services**
   ```bash
   make run-app
   ```

This will start:
* PostgreSQL on port `5432`
* Loan API on port `3000`

---

## 🚀 API Endpoints

### 1. Create User
`POST /user`

**Request**
```json
{
  "name": "Alice",
  "email": "alice@example.com"
}
```

**Response**
```json
{
  "user": {
    "id": "uuid-1234",
    "name": "Alice",
    "email": "alice@example.com"
  }
}
```

### 2. Create Loan
`POST /loan`

**Request**
```json
{
  "principal": 1000,
  "interest_rate": 0.1,
  "weeks": 10,
  "user_id": "uuid-1234"
}

```

**Response**
```json
{
  "loan": {
    "loan_id": "loan-uuid-5678",
    "user_id": "uuid-1234",
    "principal": 1000,
    "interest_rate": 0.1,
    "weeks": 10,
    "outstanding": 1100,
    "weekly_payment": 110,
    "start_date": "2025-08-19T12:00:00Z",
    "end_date": "2025-10-28T12:00:00Z"
  }
}
```

### 3. Make Payment
`POST /payment`

**Request**
```json
{
  "loan_id": "loan-uuid-5678",
  "amount": 110,
  "user_id": "uuid-1234"
}

```

**Response**
```json
{
  "payment": {
    "loan_id": "loan-uuid-5678",
    "paid": true
  }
}
```


### 5. Get Outstandings
`GET /user/:user_id/loan/:loan_id/outstandings`

**Response**
```json
{
  "loan": {
    "user_id": "uuid-1234",
    "loan_id": "loan-uuid-5678",
    "outstanding": 990,
    "min_payment": 0
  }
}
```
