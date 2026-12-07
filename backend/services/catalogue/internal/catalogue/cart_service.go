package catalogue

import (
	"context"
	"errors"
	"fmt"
)

var errInvalidQuantity = errors.New("quantity must be at least 1")
var errCartEmpty = errors.New("cart is empty")

// CartService holds the cart rules.
type CartService struct {
	repo *CartRepository
}

type InsufficientStockError struct {
	Items []StockShortage
}

func NewCartService(repo *CartRepository) *CartService {
	return &CartService{repo: repo}
}

// addItem adds an article to the user's cart and returns the updated cart.
func (s *CartService) addItem(ctx context.Context, userID, articleID, quantity int) (Cart, error) {
	if quantity < 1 {
		return Cart{}, errInvalidQuantity
	}
	if err := s.repo.addItem(ctx, userID, articleID, quantity); err != nil {
		return Cart{}, fmt.Errorf("add item to cart: %w", err)
	}
	return s.fetchCart(ctx, userID)
}

// fetchCart returns the active cart with item and cart totals (in cents).
func (s *CartService) fetchCart(ctx context.Context, userID int) (Cart, error) {
	cart, err := s.repo.fetchByUser(ctx, userID)
	if err != nil {
		return Cart{}, fmt.Errorf("fetch cart: %w", err)
	}
	for i := range cart.Items {
		item := &cart.Items[i]
		item.TotalPrice = item.UnitPrice * int64(item.Quantity)
		cart.TotalPrice += item.TotalPrice
	}
	return cart, nil
}

// removeItem removes an article from the user's cart and returns the updated cart.
func (s *CartService) removeItem(ctx context.Context, userID, articleID int) (Cart, error) {
	if err := s.repo.removeItem(ctx, userID, articleID); err != nil {
		return Cart{}, fmt.Errorf("remove item from cart: %w", err)
	}
	return s.fetchCart(ctx, userID)
}

func (s *CartService) clearCart(ctx context.Context, userID int) (Cart, error) {
	if err := s.repo.clear(ctx, userID); err != nil {
		return Cart{}, fmt.Errorf("clear cart: %w", err)
	}
	return s.fetchCart(ctx, userID)
}

// updateQuantity sets the quantity of an article in the user's cart and returns
// the updated cart with recalculated totals.
func (s *CartService) updateQuantity(ctx context.Context, userID, articleID, quantity int) (Cart, error) {

	if quantity < 1 {
		return Cart{}, errInvalidQuantity
	}

	if err := s.repo.setQuantity(ctx, userID, articleID, quantity); err != nil {
		return Cart{}, fmt.Errorf("update item quantity: %w", err)
	}
	return s.fetchCart(ctx, userID)
}

func (s *CartService) confirm(ctx context.Context, userID int) (Cart, error) {
	cart, err := s.fetchCart(ctx, userID)
	if err != nil {
		return Cart{}, fmt.Errorf("load cart for confirmation: %w", err)
	}
	if len(cart.Items) == 0 {
		return Cart{}, errCartEmpty
	}

	shortages, err := s.repo.findShortages(ctx, userID)
	if err != nil {
		return Cart{}, fmt.Errorf("check stock: %w", err)
	}
	if len(shortages) > 0 {
		return Cart{}, &InsufficientStockError{Items: shortages}
	}

	return cart, nil
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("insufficient stock for %d article(s)", len(e.Items))
}
