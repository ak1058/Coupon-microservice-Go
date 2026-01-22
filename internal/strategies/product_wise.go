package strategies

import (
	"encoding/json"
	"math"

	"github.com/ak1058/coupon-service-go/internal/models"
	"github.com/ak1058/coupon-service-go/internal/schemas"
)

type ProductWiseStrategy struct{}

func NewProductWiseStrategy() *ProductWiseStrategy {
	return &ProductWiseStrategy{}
}

func (s *ProductWiseStrategy) IsApplicable(cart schemas.Cart, coupon *models.Coupon) bool {
	var details schemas.ProductWiseDetails
	if err := json.Unmarshal(coupon.Details, &details); err != nil {
		return false
	}

	targetProductIDs := details.ProductID
	quantityThreshold := 1
	if details.QuantityThreshold != nil {
		quantityThreshold = *details.QuantityThreshold
	}

	// Check if any cart item matches the target products
	for _, item := range cart.Items {
		if contains(targetProductIDs, item.ProductID) && item.Quantity >= quantityThreshold {
			return true
		}
	}

	return false
}

func (s *ProductWiseStrategy) CalculateDiscount(cart schemas.Cart, coupon *models.Coupon) float64 {
	if !s.IsApplicable(cart, coupon) {
		return 0.0
	}

	var details schemas.ProductWiseDetails
	if err := json.Unmarshal(coupon.Details, &details); err != nil {
		return 0.0
	}

	targetProductIDs := details.ProductID
	discount := details.Discount
	discountType := details.DiscountType

	totalDiscount := 0.0

	for _, item := range cart.Items {
		if contains(targetProductIDs, item.ProductID) {
			itemTotal := float64(item.Quantity) * item.Price

			if discountType == "percentage" {
				totalDiscount += (itemTotal * discount) / 100
			} else { // fixed amount per item
				totalDiscount += math.Min(discount*float64(item.Quantity), itemTotal)
			}
		}
	}

	return totalDiscount
}

func (s *ProductWiseStrategy) ApplyDiscount(cart schemas.Cart, coupon *models.Coupon) schemas.UpdatedCart {
	var details schemas.ProductWiseDetails
	if err := json.Unmarshal(coupon.Details, &details); err != nil {
		return schemas.UpdatedCart{}
	}

	targetProductIDs := details.ProductID
	discount := details.Discount
	discountType := details.DiscountType

	cartTotal := CalculateCartTotal(cart)
	totalDiscount := 0.0
	itemsResponse := []schemas.CartItemResponse{}

	for _, item := range cart.Items {
		itemDiscount := 0.0

		if contains(targetProductIDs, item.ProductID) {
			itemTotal := float64(item.Quantity) * item.Price

			if discountType == "percentage" {
				itemDiscount = (itemTotal * discount) / 100
			} else { // fixed amount
				itemDiscount = math.Min(discount*float64(item.Quantity), itemTotal)
			}

			totalDiscount += itemDiscount
		}

		var discountedPrice *float64
		if itemDiscount > 0 && item.Quantity > 0 {
			price := item.Price - (itemDiscount / float64(item.Quantity))
			discountedPrice = &price
		} else {
			discountedPrice = &item.Price
		}

		itemsResponse = append(itemsResponse, schemas.CartItemResponse{
			ProductID:       item.ProductID,
			Quantity:        item.Quantity,
			Price:           item.Price,
			TotalDiscount:   roundToTwoDecimals(itemDiscount),
			DiscountedPrice: discountedPrice,
		})
	}

	return schemas.UpdatedCart{
		Items:         itemsResponse,
		TotalPrice:    roundToTwoDecimals(cartTotal),
		TotalDiscount: roundToTwoDecimals(totalDiscount),
		FinalPrice:    roundToTwoDecimals(cartTotal - totalDiscount),
	}
}

// Helper function to check if slice contains an element
func contains(slice []int, item int) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}
