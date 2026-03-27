// internal/services/user_service.go
package services

import (
	"database/sql"
	"fmt"

	"golang-online-market/internal/models"
)

type UserDB interface {
	InsertUser(user *models.User) error
	GetUserByID(id int32) (*models.User, error)
	GetAllUsers() ([]*models.User, error)
	UpdateUser(user *models.User) error
	DeleteUser(id int32) error
}

type userDB struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) UserDB {
	return &userDB{db: db}
}

func (u *userDB) InsertUser(user *models.User) error {
	// начальное значение для role_id = NULL, если не задано
	query := `
		INSERT INTO users (login, full_name, email, image, password_hash, role_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`
	err := u.db.QueryRow(
		query,
		user.Login,
		user.FullName,
		user.Email,
		user.Image,
		user.Password,
		user.RoleID,
		user.CreatedAt,
	).Scan(&user.ID, &user.CreatedAt)

	return err
}

func (u *userDB) GetUserByID(id int32) (*models.User, error) {
	var user models.User
	var roleID sql.NullInt32
	var image sql.NullString

	query := `
		SELECT id, login, full_name, email, image, password_hash, role_id, created_at
		FROM users
		WHERE id = $1
	`

	err := u.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Login,
		&user.FullName,
		&user.Email,
		&image,
		&user.Password,
		&roleID,
		&user.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	if image.Valid {
		user.Image = &image.String
	} else {
		user.Image = nil
	}

	if roleID.Valid {
		user.RoleID = &roleID.Int32
	} else {
		user.RoleID = nil
	}

	return &user, nil
}

func (u *userDB) GetAllUsers() ([]*models.User, error) {
	rows, err := u.db.Query(`
		SELECT id, login, full_name, email, image, password_hash, role_id, created_at
		FROM users
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		var image sql.NullString
		var roleID sql.NullInt32

		err := rows.Scan(
			&user.ID,
			&user.Login,
			&user.FullName,
			&user.Email,
			&image,
			&user.Password,
			&roleID,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if image.Valid {
			user.Image = &image.String
		} else {
			user.Image = nil
		}

		if roleID.Valid {
			user.RoleID = &roleID.Int32
		} else {
			user.RoleID = nil
		}

		users = append(users, &user)
	}

	return users, nil
}

func (u *userDB) UpdateUser(user *models.User) error {
	query := `
		UPDATE users
		SET login = $2, full_name = $3, email = $4, image = $5, role_id = $6
		WHERE id = $1
	`
	_, err := u.db.Exec(
		query,
		user.ID,
		user.Login,
		user.FullName,
		user.Email,
		user.Image,
		user.RoleID,
	)

	return err
}

func (u *userDB) DeleteUser(id int32) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := u.db.Exec(query, id)
	return err
}
