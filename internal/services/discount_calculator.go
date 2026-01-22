package services

import (
	"github.com/ak1058/coupon-service-go/internal/errors"
	"github.com/ak1058/coupon-service-go/internal/models"
	"github.com/ak1058/coupon-service-go/internal/schemas"
	"github.com/ak1058/coupon-service-go/internal/strategies"
)

type DiscountCalculator struct {
	strategies map[string]strategies.DiscountStrategy
}

func NewDiscountCalculator() *DiscountCalculator {
	return &DiscountCalculator{
		strategies: map[string]strategies.DiscountStrategy{
			"cart-wise":    strategies.NewCartWiseStrategy(),
			"product-wise": strategies.NewProductWiseStrategy(),
			// "bxgy": strategies.NewBxGyStrategy(), // Will add later
		},
	}
}

func (dc *DiscountCalculator) RegisterStrategy(couponType string, strategy strategies.DiscountStrategy) {
	dc.strategies[couponType] = strategy
}

func (dc *DiscountCalculator) IsCouponApplicable(cart schemas.Cart, coupon *models.Coupon) (bool, error) {
	strategy, exists := dc.strategies[coupon.Type]
	if !exists {
		return false, errors.NewUnsupportedCouponTypeError(coupon.Type)
	}
	return strategy.IsApplicable(cart, coupon), nil
}

func (dc *DiscountCalculator) CalculateDiscount(cart schemas.Cart, coupon *models.Coupon) (float64, error) {
	strategy, exists := dc.strategies[coupon.Type]
	if !exists {
		return 0, errors.NewUnsupportedCouponTypeError(coupon.Type)
	}
	return strategy.CalculateDiscount(cart, coupon), nil
}

func (dc *DiscountCalculator) ApplyDiscount(cart schemas.Cart, coupon *models.Coupon) (schemas.UpdatedCart, error) {
	strategy, exists := dc.strategies[coupon.Type]
	if !exists {
		return schemas.UpdatedCart{}, errors.NewUnsupportedCouponTypeError(coupon.Type)
	}
	return strategy.ApplyDiscount(cart, coupon), nil
}
