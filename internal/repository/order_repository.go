// internal/repository/order_repository.go

package repository

import (
	"database/sql"
	"golang-online-market/internal/models"
)

type OrderRepository interface {
	Create(order *models.Order, items []*models.OrderItem) error
	GetByID(id int32) (*models.Order, error)
	GetByUserID(userID int32) ([]*models.Order, error)

	GetOrdersWithItems(userID int32) ([]*models.OrderWithItems, error)
}

type orderRepo struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) OrderRepository {
	return &orderRepo{db: db}
}

func (r *orderRepo) Create(order *models.Order, items []*models.OrderItem) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO orders (user_id, delivery_address, order_status, created_at)
	          VALUES ($1, $2, $3, NOW()) RETURNING id, created_at`
	err = tx.QueryRow(query, order.UserID, order.DeliveryAddress, "pending").
		Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return err
	}

	for _, item := range items {
		item.OrderID = order.ID

		_, err = tx.Exec(`INSERT INTO order_items (order_id, product_id, quantity, price_at_order)
		                  VALUES ($1, $2, $3, $4)`,
			item.OrderID, item.ProductID, item.Quantity, item.PriceAtOrder)
		if err != nil {
			return err
		}

		_, err = tx.Exec(`UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1`,
			item.Quantity, item.ProductID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *orderRepo) GetByID(id int32) (*models.Order, error) {
	var order models.Order
	query := `SELECT id, user_id, delivery_address, order_status, created_at
	          FROM orders WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&order.ID, &order.UserID, &order.DeliveryAddress, &order.Status, &order.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepo) GetByUserID(userID int32) ([]*models.Order, error) {
	rows, err := r.db.Query(`SELECT id, user_id, delivery_address, order_status, created_at
	                         FROM orders WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var o models.Order
		err := rows.Scan(&o.ID, &o.UserID, &o.DeliveryAddress, &o.Status, &o.CreatedAt)
		if err != nil {
			return nil, err
		}
		orders = append(orders, &o)
	}
	return orders, nil
}

func (r *orderRepo) GetOrdersWithItems(userID int32) ([]*models.OrderWithItems, error) {
	rows, err := r.db.Query(`
        SELECT id, user_id, delivery_address, order_status, created_at
        FROM orders WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.OrderWithItems
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.DeliveryAddress, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		orderWithItems := &models.OrderWithItems{Order: o}

		itemRows, err := r.db.Query(`
            SELECT oi.id, oi.product_id, oi.quantity, oi.price_at_order, p.name
            FROM order_items oi
            JOIN products p ON oi.product_id = p.id
            WHERE oi.order_id = $1`, o.ID)
		if err != nil {
			return nil, err
		}
		defer itemRows.Close()

		for itemRows.Next() {
			var item models.OrderItemDetail
			if err := itemRows.Scan(&item.ID, &item.ProductID, &item.Quantity, &item.PriceAtOrder, &item.ProductName); err != nil {
				return nil, err
			}
			orderWithItems.Items = append(orderWithItems.Items, item)
		}
		orders = append(orders, orderWithItems)
	}
	return orders, nil
}
