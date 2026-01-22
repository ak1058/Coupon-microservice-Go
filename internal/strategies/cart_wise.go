package strategies

import (
	"encoding/json"
	"math"

	"github.com/ak1058/coupon-service-go/internal/models"
	"github.com/ak1058/coupon-service-go/internal/schemas"
)

type CartWiseStrategy struct{}

func NewCartWiseStrategy() *CartWiseStrategy {
	return &CartWiseStrategy{}
}

func (s *CartWiseStrategy) IsApplicable(cart schemas.Cart, coupon *models.Coupon) bool {
	var details schemas.CartWiseDetails
	if err := json.Unmarshal(coupon.Details, &details); err != nil {
		return false
	}

	cartTotal := CalculateCartTotal(cart)
	return cartTotal >= details.Threshold
}

func (s *CartWiseStrategy) CalculateDiscount(cart schemas.Cart, coupon *models.Coupon) float64 {
	if !s.IsApplicable(cart, coupon) {
		return 0.0
	}

	var details schemas.CartWiseDetails
	if err := json.Unmarshal(coupon.Details, &details); err != nil {
		return 0.0
	}

	cartTotal := CalculateCartTotal(cart)
	discount := details.Discount
	discountType := details.DiscountType

	var calculatedDiscount float64

	if discountType == "percentage" {
		calculatedDiscount = (cartTotal * discount) / 100

		// Apply discount cap if specified
		maxDiscount := details.MaxDiscount
		if maxDiscount == nil {
			maxDiscount = details.DiscountCap
		}
		if maxDiscount != nil {
			calculatedDiscount = math.Min(calculatedDiscount, *maxDiscount)
		}
	} else { // fixed amount
		calculatedDiscount = math.Min(discount, cartTotal)
	}

	return calculatedDiscount
}

func (s *CartWiseStrategy) ApplyDiscount(cart schemas.Cart, coupon *models.Coupon) schemas.UpdatedCart {
	totalDiscount := s.CalculateDiscount(cart, coupon)
	cartTotal := CalculateCartTotal(cart)

	itemsResponse := []schemas.CartItemResponse{}

	// Distribute discount proportionally across items
	for _, item := range cart.Items {
		itemTotal := float64(item.Quantity) * item.Price
		itemDiscountRatio := 0.0
		if cartTotal > 0 {
			itemDiscountRatio = itemTotal / cartTotal
		}
		itemDiscount := totalDiscount * itemDiscountRatio

		discountedPrice := item.Price
		if item.Quantity > 0 {
			discountedPrice = item.Price - (itemDiscount / float64(item.Quantity))
		}

		itemsResponse = append(itemsResponse, schemas.CartItemResponse{
			ProductID:       item.ProductID,
			Quantity:        item.Quantity,
			Price:           item.Price,
			TotalDiscount:   roundToTwoDecimals(itemDiscount),
			DiscountedPrice: &discountedPrice,
		})
	}

	return schemas.UpdatedCart{
		Items:         itemsResponse,
		TotalPrice:    roundToTwoDecimals(cartTotal),
		TotalDiscount: roundToTwoDecimals(totalDiscount),
		FinalPrice:    roundToTwoDecimals(cartTotal - totalDiscount),
	}
}

func roundToTwoDecimals(value float64) float64 {
	return math.Round(value*100) / 100
}
