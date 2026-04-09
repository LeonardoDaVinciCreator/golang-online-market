// internal/service/user_service.go
package service

import (
	"errors"
	"fmt"

	"golang-online-market/internal/models"
	"golang-online-market/internal/repository"
)

type UserService interface {
	Register(login, fullName, email, password string) (*models.User, error)
	Login(login, password string) (*models.User, error)
	GetUserByID(userID int32, profileID int32) (*models.User, error) // кто залогинен, профиль чей открывают
	GetAllUsers(profileID int32) ([]*models.User, error)
	UpdateUser(user *models.User) error
	DeleteUser(id int32) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) Register(login, fullName, email, password string) (*models.User, error) {
	existingUser, err := s.repo.GetByLogin(login)
	if err == nil && existingUser != nil {
		return nil, errors.New("login already exists")
	}

	hashedPassword, err := models.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	roleID, err := s.repo.GetRoleIDByName(models.RoleUser)
	if err != nil {
		return nil, fmt.Errorf("failed to get role ID: %w", err)
	}

	newUser := &models.User{
		Login:    login,
		FullName: fullName,
		Email:    email,
		Password: hashedPassword,
		RoleID:   &roleID,
	}

	err = s.repo.Create(newUser)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	newUser.Password = ""
	return newUser, nil
}

func (s *userService) Login(login, password string) (*models.User, error) {
	user, err := s.repo.GetByLogin(login)
	if err != nil {
		return nil, errors.New("invalid login or password")
	}

	if !models.CheckPasswordHash(password, user.Password) {
		return nil, errors.New("invalid login or password")
	}

	user.Password = ""
	return user, nil
}

func (s *userService) GetUserByID(userID int32, profileID int32) (*models.User, error) {

	user, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	//проверка если админ
	adminRoleID, err := s.repo.GetRoleIDByName(models.RoleAdmin)
	if err != nil {
		return nil, err
	}

	isAdmin := user.RoleID != nil && *user.RoleID == adminRoleID

	if userID != profileID && !isAdmin {
		return nil, errors.New("You can only view your own profile")
	}

	profileUser, err := s.repo.GetByID(profileID)
	if err != nil {
		return nil, err
	}

	profileUser.Password = ""
	return profileUser, nil
}

// команда для админа просмотреть всех пользователей, профиль должен быть админом
func (s *userService) GetAllUsers(profileID int32) ([]*models.User, error) {

	user, err := s.repo.GetByID(profileID)
	if err != nil {
		return nil, errors.New("unauthorized")
	}

	adminRoleID, err := s.repo.GetRoleIDByName(models.RoleAdmin)
	if err != nil {
		return nil, err
	}

	if user.RoleID == nil || *user.RoleID != adminRoleID {
		return nil, errors.New("Only admins can list all users")
	}

	users, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	for _, u := range users {
		u.Password = ""
	}
	return users, nil
}

func (s *userService) UpdateUser(user *models.User) error {
	return s.repo.Update(user)
}

func (s *userService) DeleteUser(id int32) error {
	return s.repo.Delete(id)
}
