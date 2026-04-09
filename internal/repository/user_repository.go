// internal/repository/user_repository.go
package repository

import (
	"database/sql"
	"fmt"
	"time"

	"golang-online-market/internal/models"
)

type UserRepository interface {
	Create(user *models.User) error
	GetByID(id int32) (*models.User, error)
	GetByLogin(login string) (*models.User, error)
	GetAll() ([]*models.User, error)
	Update(user *models.User) error
	Delete(id int32) error
	GetRoleIDByName(name string) (int32, error) // admin / user
}

type userRepo struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(user *models.User) error {
	query := `
		INSERT INTO users (login, full_name, email, image, password_hash, role_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		user.Login,
		user.FullName,
		user.Email,
		user.Image,
		user.Password,
		user.RoleID,
		time.Now(),
	).Scan(&user.ID, &user.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *userRepo) GetByID(id int32) (*models.User, error) {
	var user models.User
	var roleID sql.NullInt32
	var image sql.NullString

	query := `SELECT id, login, full_name, email, image, password_hash, role_id, created_at FROM users WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Login, &user.FullName, &user.Email,
		&image, &user.Password, &roleID, &user.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	if image.Valid {
		user.Image = &image.String
	}
	if roleID.Valid {
		user.RoleID = &roleID.Int32
	}

	return &user, nil
}

func (r *userRepo) GetByLogin(login string) (*models.User, error) {
	var user models.User
	var roleID sql.NullInt32
	var image sql.NullString

	query := `SELECT id, login, full_name, email, image, password_hash, role_id, created_at FROM users WHERE login = $1`
	err := r.db.QueryRow(query, login).Scan(
		&user.ID, &user.Login, &user.FullName, &user.Email,
		&image, &user.Password, &roleID, &user.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	if image.Valid {
		user.Image = &image.String
	}
	if roleID.Valid {
		user.RoleID = &roleID.Int32
	}

	return &user, nil
}

func (r *userRepo) GetAll() ([]*models.User, error) {
	rows, err := r.db.Query(`SELECT id, login, full_name, email, image, password_hash, role_id, created_at FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		var roleID sql.NullInt32
		var image sql.NullString

		err := rows.Scan(
			&user.ID, &user.Login, &user.FullName, &user.Email,
			&image, &user.Password, &roleID, &user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if image.Valid {
			user.Image = &image.String
		}
		if roleID.Valid {
			user.RoleID = &roleID.Int32
		}
		users = append(users, &user)
	}
	return users, nil
}

func (r *userRepo) Update(user *models.User) error {
	query := `UPDATE users SET login=$2, full_name=$3, email=$4, image=$5, role_id=$6 WHERE id=$1`
	_, err := r.db.Exec(query, user.ID, user.Login, user.FullName, user.Email, user.Image, user.RoleID)
	return err
}

func (r *userRepo) Delete(id int32) error {
	_, err := r.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	return err
}

func (r *userRepo) GetRoleIDByName(name string) (int32, error) {
	var id int32
	err := r.db.QueryRow("SELECT id FROM roles WHERE name = $1", name).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to get role ID: %w", err)
	}
	return id, nil
}
