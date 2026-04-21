package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"golang-online-market/internal/models"
)

type CartRepository interface {
	GetOrCreateCart(userID int32) (*models.Cart, error)
	GetCartByUserID(userID int32) (*models.Cart, error)
	GetCartItems(cartID int32) ([]*models.CartItem, error)
	AddItem(cartID, productID, quantity int32) error
	UpdateItemQuantity(itemID, quantity int32) error
	RemoveItem(itemID int32) error
	GetItemByID(itemID int32) (*models.CartItem, error)
	ClearCart(cartID int32) error
}

type cartRepo struct {
	db *sql.DB
}

func NewCartRepository(db *sql.DB) CartRepository {
	return &cartRepo{db: db}
}

func (r *cartRepo) GetOrCreateCart(userID int32) (*models.Cart, error) {
	cart, err := r.GetCartByUserID(userID)
	if err == nil {
		return cart, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	var newCart models.Cart
	query := `INSERT INTO cart (user_id) VALUES ($1) RETURNING id, user_id, created_at`
	err = r.db.QueryRow(query, userID).Scan(&newCart.ID, &newCart.UserID, &newCart.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create cart: %w", err)
	}
	return &newCart, nil
}

func (r *cartRepo) GetCartByUserID(userID int32) (*models.Cart, error) {
	var cart models.Cart
	query := `SELECT id, user_id, created_at FROM cart WHERE user_id = $1`
	err := r.db.QueryRow(query, userID).Scan(&cart.ID, &cart.UserID, &cart.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *cartRepo) GetCartItems(cartID int32) ([]*models.CartItem, error) {
	rows, err := r.db.Query(`SELECT id, cart_id, product_id, quantity FROM cart_items WHERE cart_id = $1`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*models.CartItem
	for rows.Next() {
		var item models.CartItem
		if err := rows.Scan(&item.ID, &item.CartID, &item.ProductID, &item.Quantity); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, nil
}

func (r *cartRepo) AddItem(cartID, productID, quantity int32) error {
	// Проверяем, есть ли уже такой товар в корзине
	var existingID int32
	err := r.db.QueryRow(`SELECT id FROM cart_items WHERE cart_id = $1 AND product_id = $2`, cartID, productID).Scan(&existingID)
	if err == nil {
		_, err = r.db.Exec(`UPDATE cart_items SET quantity = quantity + $1 WHERE id = $2`, quantity, existingID)
		return err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = r.db.Exec(`INSERT INTO cart_items (cart_id, product_id, quantity) VALUES ($1, $2, $3)`, cartID, productID, quantity)
	return err
}

func (r *cartRepo) UpdateItemQuantity(itemID, quantity int32) error {
	_, err := r.db.Exec(`UPDATE cart_items SET quantity = $1 WHERE id = $2`, quantity, itemID)
	return err
}

func (r *cartRepo) RemoveItem(itemID int32) error {
	_, err := r.db.Exec(`DELETE FROM cart_items WHERE id = $1`, itemID)
	return err
}

func (r *cartRepo) GetItemByID(itemID int32) (*models.CartItem, error) {
	var item models.CartItem
	err := r.db.QueryRow(`SELECT id, cart_id, product_id, quantity FROM cart_items WHERE id = $1`, itemID).
		Scan(&item.ID, &item.CartID, &item.ProductID, &item.Quantity)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *cartRepo) ClearCart(cartID int32) error {
	_, err := r.db.Exec(`DELETE FROM cart_items WHERE cart_id = $1`, cartID)
	return err
}
