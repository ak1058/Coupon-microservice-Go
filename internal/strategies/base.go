package strategies

import (
	"github.com/ak1058/coupon-service-go/internal/models"
	"github.com/ak1058/coupon-service-go/internal/schemas"
)

// DiscountStrategy interface defines the contract for all discount strategies
type DiscountStrategy interface {
	IsApplicable(cart schemas.Cart, coupon *models.Coupon) bool
	CalculateDiscount(cart schemas.Cart, coupon *models.Coupon) float64
	ApplyDiscount(cart schemas.Cart, coupon *models.Coupon) schemas.UpdatedCart
}

// CalculateCartTotal is a helper function used by all strategies
func CalculateCartTotal(cart schemas.Cart) float64 {
	total := 0.0
	for _, item := range cart.Items {
		total += float64(item.Quantity) * item.Price
	}
	return total
}
