// internal/repository/product_repository.go
package repository

import (
	"database/sql"
	"fmt"
	"golang-online-market/internal/models"
)

type ProductRepository interface {
	Create(product *models.Product) error
	GetAll() ([]*models.Product, error)
	GetByID(id int32) (*models.Product, error)
	Delete(id int32) error
}

type productRepo struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepo{db: db}
}

func (r *productRepo) Create(product *models.Product) error {
	query := `
		INSERT INTO products (name, type, image, price, category_id, stock)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	err := r.db.QueryRow(
		query,
		product.Name,
		product.Type,
		product.Image,
		product.Price,
		product.CategoryID,
		product.Stock,
	).Scan(&product.ID)

	if err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}
	return nil
}

func (r *productRepo) GetAll() ([]*models.Product, error) {
	rows, err := r.db.Query(`SELECT id, name, type, image, price, category_id, stock FROM products`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		var p models.Product
		var categoryID sql.NullInt32
		var image sql.NullString

		err := rows.Scan(
			&p.ID, &p.Name, &p.Type,
			&image, &p.Price, &categoryID, &p.Stock,
		)
		if err != nil {
			return nil, err
		}

		if image.Valid {
			p.Image = &image.String
		}
		if categoryID.Valid {
			p.CategoryID = &categoryID.Int32
		}
		products = append(products, &p)
	}
	return products, nil
}

func (r *productRepo) GetByID(id int32) (*models.Product, error) {
	var p models.Product
	var categoryID sql.NullInt32
	var image sql.NullString

	query := `SELECT id, name, type, image, price, category_id, stock FROM products WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.Type,
		&image, &p.Price, &categoryID, &p.Stock,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product not found")
		}
		return nil, err
	}

	if image.Valid {
		p.Image = &image.String
	}
	if categoryID.Valid {
		p.CategoryID = &categoryID.Int32
	}

	return &p, nil
}

func (r *productRepo) Delete(id int32) error {
	_, err := r.db.Exec(`DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	return nil
}
