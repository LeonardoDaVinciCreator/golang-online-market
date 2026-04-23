// internal/service/order_service.go

package service

import (
	"errors"
	"golang-online-market/internal/models"
	"golang-online-market/internal/repository"
)

type OrderService interface {
	CreateOrder(userID int32, address, paymentMethod string) (*models.Order, error)
	GetOrderByID(orderID int32) (*models.Order, error)
	GetUserOrders(userID int32) ([]*models.Order, error)

	GetUserOrdersWithItems(userID int32) ([]*models.OrderWithItems, error)
	GetUserOrdersWithItemsAsAdmin(requesterID, targetUserID int32) ([]*models.OrderWithItems, error)
}

type orderService struct {
	orderRepo       repository.OrderRepository
	cartRepo        repository.CartRepository
	productRepo     repository.ProductRepository
	userRepo        repository.UserRepository
	transactionRepo repository.TransactionRepository
}

func NewOrderService(
	orderRepo repository.OrderRepository,
	cartRepo repository.CartRepository,
	productRepo repository.ProductRepository,
	userRepo repository.UserRepository,
	transactionRepo repository.TransactionRepository,
) OrderService {
	return &orderService{
		orderRepo:       orderRepo,
		cartRepo:        cartRepo,
		productRepo:     productRepo,
		userRepo:        userRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *orderService) CreateOrder(userID int32, address, paymentMethod string) (*models.Order, error) {

	isAdmin, err := s.isAdmin(userID)
	if err != nil {
		return nil, err
	}
	if isAdmin {
		return nil, errors.New("administrators cannot place orders")
	}

	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		return nil, errors.New("cart not found")
	}

	cartItems, err := s.cartRepo.GetCartItems(cart.ID)
	if err != nil {
		return nil, err
	}
	if len(cartItems) == 0 {
		return nil, errors.New("cart is empty")
	}

	var orderItems []*models.OrderItem
	var totalAmount float64

	for _, item := range cartItems {
		product, err := s.productRepo.GetByID(item.ProductID)
		if err != nil {
			return nil, errors.New("product not found")
		}
		if product.Stock < item.Quantity {
			return nil, errors.New("insufficient stock for product: " + product.Name)
		}

		orderItems = append(orderItems, &models.OrderItem{
			ProductID:    item.ProductID,
			Quantity:     item.Quantity,
			PriceAtOrder: product.Price,
		})
		totalAmount += product.Price * float64(item.Quantity)
	}

	order := &models.Order{
		UserID:          userID,
		DeliveryAddress: address,
		Status:          "pending",
	}
	err = s.orderRepo.Create(order, orderItems)
	if err != nil {
		return nil, err
	}

	transaction := &models.Transaction{
		OrderID:       order.ID,
		PaymentMethod: paymentMethod,
		Amount:        totalAmount,
		Status:        "pending",
	}
	err = s.transactionRepo.Create(transaction)
	if err != nil {
		return nil, err
	}

	err = s.cartRepo.ClearCart(cart.ID)
	if err != nil {
		// Если очистка корзины не удалась, откат транзации
	}

	return order, nil
}

func (s *orderService) isAdmin(userID int32) (bool, error) {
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

func (s *orderService) GetOrderByID(orderID int32) (*models.Order, error) {
	return s.orderRepo.GetByID(orderID)
}

func (s *orderService) GetUserOrders(userID int32) ([]*models.Order, error) {
	return s.orderRepo.GetByUserID(userID)
}

func (s *orderService) GetUserOrdersWithItems(userID int32) ([]*models.OrderWithItems, error) {
	return s.GetUserOrdersWithItemsAsAdmin(userID, userID)
}

func (s *orderService) GetUserOrdersWithItemsAsAdmin(requesterID, targetUserID int32) ([]*models.OrderWithItems, error) {
	isAdmin, err := s.isAdmin(requesterID)
	if err != nil {
		return nil, err
	}
	if !isAdmin && requesterID != targetUserID {
		return nil, errors.New("access denied")
	}
	return s.orderRepo.GetOrdersWithItems(targetUserID)
}
