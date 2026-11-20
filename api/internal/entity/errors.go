package entity

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidLogin       = errors.New("login must be 3 to 32 letters, digits or underscores")
	ErrShortPassword      = errors.New("password is too short")
	ErrPasswordsDiffer    = errors.New("passwords do not match")

	ErrCategoryNotFound    = errors.New("category not found")
	ErrCategoryExists      = errors.New("category already exists")
	ErrPickupPointNotFound = errors.New("pickup point not found")
	ErrPickupPointUsed     = errors.New("pickup point is used in orders")
	ErrInvalidName         = errors.New("name is required and too long names are rejected")
	ErrInvalidAddress      = errors.New("address is required and too long addresses are rejected")
	ErrInvalidProduct      = errors.New("invalid product data")

	ErrProductNotFound    = errors.New("product not found")
	ErrProductUnavailable = errors.New("product is unavailable")
	ErrNotEnoughStock     = errors.New("not enough stock")

	ErrReviewNotFound = errors.New("review not found")
	ErrInvalidRating  = errors.New("rating is out of range")
	ErrReviewTooLong  = errors.New("review is too long")

	ErrInvalidQuantity = errors.New("quantity must be positive")
	ErrNotInCart       = errors.New("product is not in the cart")
	ErrNotInFavorites  = errors.New("product is not in favorites")
	ErrEmptyCart       = errors.New("cart is empty")

	ErrOrderNotFound         = errors.New("order not found")
	ErrOrderCancelled        = errors.New("canceled order cannot be changed")
	ErrInvalidStatus         = errors.New("unknown order status")
	ErrInvalidDeliveryMethod = errors.New("unknown delivery method")
	ErrDeliveryThreshold     = errors.New("delivery needs a bigger order")
	ErrInvalidDelivery       = errors.New("delivery address is invalid")
	ErrPickupPointRequired   = errors.New("pickup point is required")
)
