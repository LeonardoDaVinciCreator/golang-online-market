// internal/service/product_service.go
package service

import (
	"errors"
	"golang-online-market/internal/models"
	"golang-online-market/internal/repository"
)

type ProductService interface {
	CreateProduct(adminID int32, product *models.Product) error
	GetAllProducts() ([]*models.Product, error)
	GetProductByID(id int32) (*models.Product, error)
	DeleteProduct(adminID int32, id int32) error
}

type productService struct {
	repo     repository.ProductRepository
	userRepo repository.UserRepository
}

func NewProductService(prodRepo repository.ProductRepository, userRepo repository.UserRepository) ProductService {
	return &productService{
		repo:     prodRepo,
		userRepo: userRepo,
	}
}

// isAdmin проверяет, является ли пользователь администратором
func (s *productService) isAdmin(userID int32) (bool, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return false, err
	}

	adminRoleID, err := s.userRepo.GetRoleIDByName(models.RoleAdmin)
	if err != nil {
		return false, err
	}

	return user.RoleID != nil && *user.RoleID == adminRoleID, nil
}

func (s *productService) CreateProduct(adminID int32, product *models.Product) error {
	isAdmin, err := s.isAdmin(adminID)
	if err != nil {
		return err
	}
	if !isAdmin {
		return errors.New("permission denied: only admins can create products")
	}
	return s.repo.Create(product)
}

func (s *productService) GetAllProducts() ([]*models.Product, error) {
	return s.repo.GetAll()
}

func (s *productService) GetProductByID(id int32) (*models.Product, error) {
	return s.repo.GetByID(id)
}

func (s *productService) DeleteProduct(adminID int32, id int32) error {
	isAdmin, err := s.isAdmin(adminID)
	if err != nil {
		return err
	}
	if !isAdmin {
		return errors.New("permission denied: only admins can delete products")
	}
	return s.repo.Delete(id)
}
