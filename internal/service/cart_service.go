package service

import (
	"errors"
	"golang-online-market/internal/models"
	"golang-online-market/internal/repository"
)

type CartService interface {
	GetCart(userID, requestedUserID int32) (*models.Cart, []*models.CartItem, error)
	AddToCart(userID, productID, quantity int32) error
	UpdateCartItem(userID, itemID, quantity int32) error
	RemoveCartItem(userID, itemID int32) error
	ClearCart(userID int32) error
}

type cartService struct {
	cartRepo    repository.CartRepository
	userRepo    repository.UserRepository
	productRepo repository.ProductRepository
}

func NewCartService(
	cartRepo repository.CartRepository,
	userRepo repository.UserRepository,
	productRepo repository.ProductRepository,
) CartService {
	return &cartService{
		cartRepo:    cartRepo,
		userRepo:    userRepo,
		productRepo: productRepo,
	}
}

func (s *cartService) isAdmin(userID int32) (bool, error) {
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

func (s *cartService) GetCart(userID, requestedUserID int32) (*models.Cart, []*models.CartItem, error) {
	isAdmin, err := s.isAdmin(userID)
	if err != nil {
		return nil, nil, err
	}

	targetUserID := requestedUserID
	if targetUserID == 0 {
		targetUserID = userID
	}

	if !isAdmin && targetUserID != userID {
		return nil, nil, errors.New("access denied: you can only view your own cart")
	}

	cart, err := s.cartRepo.GetOrCreateCart(targetUserID)
	if err != nil {
		return nil, nil, err
	}

	items, err := s.cartRepo.GetCartItems(cart.ID)
	if err != nil {
		return nil, nil, err
	}

	return cart, items, nil
}

func (s *cartService) AddToCart(userID, productID, quantity int32) error {
	// Проверяем, что товар существует
	_, err := s.productRepo.GetByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	// Администратор не может добавлять товары в корзину (только пользователи)
	isAdmin, err := s.isAdmin(userID)
	if err != nil {
		return err
	}
	if isAdmin {
		return errors.New("administrators cannot add items to cart")
	}

	cart, err := s.cartRepo.GetOrCreateCart(userID)
	if err != nil {
		return err
	}

	return s.cartRepo.AddItem(cart.ID, productID, quantity)
}

func (s *cartService) UpdateCartItem(userID, itemID, quantity int32) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	item, err := s.cartRepo.GetItemByID(itemID)
	if err != nil {
		return err
	}

	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		return err
	}

	if item.CartID != cart.ID {
		return errors.New("item does not belong to your cart")
	}

	return s.cartRepo.UpdateItemQuantity(itemID, quantity)
}

func (s *cartService) RemoveCartItem(userID, itemID int32) error {
	item, err := s.cartRepo.GetItemByID(itemID)
	if err != nil {
		return err
	}

	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		return err
	}

	if item.CartID != cart.ID {
		return errors.New("item does not belong to your cart")
	}

	return s.cartRepo.RemoveItem(itemID)
}

func (s *cartService) ClearCart(userID int32) error {
	cart, err := s.cartRepo.GetOrCreateCart(userID)
	if err != nil {
		return err
	}
	return s.cartRepo.ClearCart(cart.ID)
}
