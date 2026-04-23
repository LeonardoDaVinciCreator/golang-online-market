// internal/repository/transaction_repository.go

package repository

import (
	"database/sql"
	"golang-online-market/internal/models"
)

type TransactionRepository interface {
	Create(tx *models.Transaction) error
}

type transactionRepo struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) TransactionRepository {
	return &transactionRepo{db: db}
}

func (r *transactionRepo) Create(tx *models.Transaction) error {
	query := `INSERT INTO transactions (order_id, payment_method, amount, status, created_at)
	          VALUES ($1, $2, $3, $4, NOW()) RETURNING id, created_at`
	err := r.db.QueryRow(query, tx.OrderID, tx.PaymentMethod, tx.Amount, tx.Status).
		Scan(&tx.ID, &tx.CreatedAt)
	return err
}
